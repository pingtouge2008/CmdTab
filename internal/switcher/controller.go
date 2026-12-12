// Package switcher runs a switch: it lists the windows when ⌘Tab or ⌥Tab
// starts one, moves the selection, shows the panel and focuses the choice.
package switcher

import (
	"image"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
	"cmdtab/internal/windows"
)

// debug logs every command (CMDTAB_DEBUG=1).
var debug = os.Getenv("CMDTAB_DEBUG") != ""

func init() {
	if debug {
		log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	}
}

// Controller owns the switching state. Run serves it on one goroutine.
type Controller struct {
	machine *hotkey.Machine
	panel   *Panel
	pics    *windows.Pictures
	mru     *windows.MRU

	mu       sync.Mutex
	settings config.Settings

	internal chan func()
	active   atomic.Bool

	// Run's goroutine only.
	gen   int
	full  []windows.Window // the windows of this switch
	query string           // what the user typed to filter them
	list  []windows.Window // those matching query, as shown
	sel   int
	lay   layout
	shown bool
	area  windows.Rect
}

// New makes a controller; call it on the main thread once the app is ready.
func New(m *hotkey.Machine, s config.Settings) *Controller {
	c := &Controller{
		machine:  m,
		pics:     windows.NewPictures(440, 275, 64),
		mru:      &windows.MRU{},
		settings: s,
		internal: make(chan func(), 16),
	}
	c.panel = NewPanel(func(id uint32) { c.post(func() { c.clicked(id) }) })
	return c
}

// SetSettings applies new settings to the next switch.
func (c *Controller) SetSettings(s config.Settings) {
	c.mu.Lock()
	c.settings = s
	c.mu.Unlock()
	c.machine.SetConfig(hotkey.Config{CmdTab: s.CmdTabEnabled, OptTab: s.OptTabEnabled})
}

func (c *Controller) current() config.Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.settings
}

func (c *Controller) post(fn func()) {
	select {
	case c.internal <- fn:
	default:
	}
}

// Run serves the commands of events until it closes. It also follows which
// window has focus, for the order of recent use.
func (c *Controller) Run(events <-chan hotkey.Event) {
	go c.trackFocus()
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return
			}
			c.handle(ev)
		case fn := <-c.internal:
			fn()
		}
	}
}

func (c *Controller) trackFocus() {
	t := time.NewTicker(400 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		if !c.active.Load() {
			c.mru.Touch(windows.FocusedWindow())
		}
	}
}

func (c *Controller) handle(ev hotkey.Event) {
	if debug {
		defer func() {
			log.Printf("switcher: %v %q → %d/%d windows, sel %d, query %q, shown %v", ev.Kind, ev.Char, len(c.list), len(c.full), c.sel, c.query, c.shown)
		}()
	}
	switch ev.Kind {
	case hotkey.Open:
		c.open(ev)
	case hotkey.Next:
		c.move(1)
	case hotkey.Prev:
		c.move(-1)
	case hotkey.Down:
		c.moveRow(1)
	case hotkey.Up:
		c.moveRow(-1)
	case hotkey.Type:
		c.setQuery(c.query + string(ev.Char))
	case hotkey.Backspace:
		if r := []rune(c.query); len(r) > 0 {
			c.setQuery(string(r[:len(r)-1]))
		}
	case hotkey.Commit:
		c.commit()
	case hotkey.Cancel:
		c.end()
	}
}

func (c *Controller) open(ev hotkey.Event) {
	if debug {
		t0 := time.Now()
		defer func() { log.Printf("switcher: open took %v", time.Since(t0)) }()
	}
	c.active.Store(true)
	c.gen++
	gen := c.gen
	st := c.current()
	// The keyboard layout may have changed since the last switch; it is
	// read on the main thread, in time for the first key typed.
	go mygo.RunOnMain(hotkey.RefreshKeymap)

	// The window the user is in comes first.
	c.mru.Touch(windows.FocusedWindow())

	o := windows.Options{
		AllSpaces:        st.CmdTabScope == config.ScopeAllSpaces,
		IncludeMinimized: st.IncludeMinimized,
		IncludeHidden:    st.IncludeHidden,
		Excluded:         st.ExcludedApps,
	}
	if ev.Mode == hotkey.ModeApp {
		o.OnlyPID = windows.FrontmostPID()
		o.AllSpaces = st.OptTabAllSpaces
	}
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	c.area = windows.Rect{X: float64(d.WorkArea.X), Y: float64(d.WorkArea.Y), W: float64(d.WorkArea.Width), H: float64(d.WorkArea.Height)}
	if st.ActiveDisplayOnly {
		b := windows.Rect{X: float64(d.Bounds.X), Y: float64(d.Bounds.Y), W: float64(d.Bounds.Width), H: float64(d.Bounds.Height)}
		o.Display = &b
	}

	list, all := windows.List(o, c.mru)
	c.full, c.list, c.query = list, list, ""
	c.pics.Retain(all)
	c.sel = 0
	if len(list) > 1 {
		c.sel = 1
		if ev.Reverse {
			c.sel = len(list) - 1
		}
	}
	c.lay = c.layout()
	c.shown = false
	if len(list) == 0 {
		return
	}

	scale := max(d.ScaleFactor, 1)
	tw := float64(st.ThumbnailWidth)
	c.pics.SetSize(int(tw*scale), int(tw*thumbAR*scale))
	go c.pics.Capture(list, func(id uint32, img *image.RGBA) {
		c.post(func() {
			if c.gen == gen && c.shown {
				c.panel.SetThumb(id, img)
			}
		})
	})

	delay := time.Duration(st.ShowDelayMs) * time.Millisecond
	time.AfterFunc(delay, func() { c.post(func() { c.show(gen) }) })
}

func (c *Controller) show(gen int) {
	if gen != c.gen || !c.active.Load() || c.shown || len(c.list) == 0 {
		return
	}
	c.render()
}

func (c *Controller) layout() layout {
	return computeLayout(len(c.list), float32(c.current().ThumbnailWidth), c.area, c.query != "")
}

// render shows the panel as the state is.
func (c *Controller) render() {
	if debug {
		t0 := time.Now()
		defer func() { log.Printf("switcher: render took %v", time.Since(t0)) }()
	}
	icons := map[int32]*image.RGBA{}
	thumbs := map[uint32]*image.RGBA{}
	for _, w := range c.list {
		if _, ok := icons[w.PID]; !ok {
			icons[w.PID] = c.pics.Icon(w.PID)
		}
		if img := c.pics.Thumb(w.ID); img != nil {
			thumbs[w.ID] = img
		}
	}
	var sel uint32
	if c.sel < len(c.list) {
		sel = c.list[c.sel].ID
	}
	c.shown = true
	c.panel.Show(c.list, sel, c.lay, c.area, icons, thumbs, c.query)
}

// setQuery filters the windows by q and shows the result at once, even
// before the panel would have shown.
func (c *Controller) setQuery(q string) {
	if !c.active.Load() || q == c.query {
		return
	}
	c.query = q
	c.list = windows.Filter(c.full, q)
	c.sel = 0 // the best match
	if q == "" && len(c.list) > 1 {
		c.sel = 1
	}
	c.lay = c.layout()
	c.render()
}

func (c *Controller) move(by int) {
	if !c.active.Load() || len(c.list) == 0 {
		return
	}
	c.selectIndex(step(c.sel, len(c.list), by))
}

func (c *Controller) moveRow(dir int) {
	if !c.active.Load() || len(c.list) == 0 {
		return
	}
	c.selectIndex(gridStep(c.sel, len(c.list), c.lay.Cols, dir))
}

func (c *Controller) selectIndex(i int) {
	c.sel = i
	if c.shown {
		c.panel.Select(c.list[c.sel].ID)
	}
}

func (c *Controller) commit() {
	if !c.active.Load() {
		return
	}
	var target *windows.Window
	if c.sel < len(c.list) {
		target = &c.list[c.sel]
	}
	c.end()
	if target != nil {
		windows.Focus(*target)
		c.mru.Touch(target.ID)
	}
}

func (c *Controller) clicked(id uint32) {
	if debug {
		log.Printf("switcher: click on window %d (active %v)", id, c.active.Load())
	}
	if !c.active.Load() {
		return
	}
	for i, w := range c.list {
		if w.ID == id {
			c.sel = i
			c.machine.Reset()
			c.commit()
			return
		}
	}
}

func (c *Controller) end() {
	c.active.Store(false)
	c.gen++
	if c.shown {
		c.panel.Hide()
		c.shown = false
	}
}
