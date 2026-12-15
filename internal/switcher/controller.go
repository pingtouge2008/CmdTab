// Package switcher runs a switch: it lists the windows when a shortcut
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

// retinaTest shows the panel on the display of the highest scale, for the
// memory test (CMDTAB_MEMTEST_RETINA=1).
var retinaTest = os.Getenv("CMDTAB_MEMTEST_RETINA") != ""

func init() {
	if debug {
		log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	}
}

// Controller owns the switching state. Run serves it on one goroutine.
type Controller struct {
	machine *hotkey.Machine
	panel   *Panel
	preview *Preview
	pics    *windows.Pictures
	mru     *windows.MRU
	// searches is nil until SetSearchMemory.
	searches *searchMemory

	mu       sync.Mutex
	settings config.Settings

	internal chan func()
	active   atomic.Bool
	// ignored is set while the frontmost app keeps the shortcuts.
	ignored atomic.Bool

	// Run's goroutine only.
	gen        int
	st         config.Settings  // the settings of this switch
	full       []windows.Window // the windows of this switch
	query      string           // what the user typed to filter them
	list       []windows.Window // those matching query, as shown
	sel        int
	lay        layout
	look       look
	shown      bool
	area       windows.Rect // the work area of the display the panel is on
	panelRect  windows.Rect
	scale      float64
	previewKey uint64
	bigKey     uint64      // the window the panel shows large
	bigImg     *image.RGBA // the large picture shown, of window bigImgKey
	bigImgKey  uint64
	bigBusy    bool                   // a large picture is being taken
	thumbs     map[uint32]*image.RGBA // pictures taken, waiting to show
	keys       []rune                 // the quick jump keys, nil when off
	codes      map[uint64]string      // the windows' quick jump codes
	scrolled   float64                // lines scrolled, not yet a step
}

// New makes a controller; call it on the main thread once the app is ready.
func New(m *hotkey.Machine, s config.Settings) *Controller {
	c := &Controller{
		machine:  m,
		pics:     windows.NewPictures(440, 275, 128),
		mru:      &windows.MRU{},
		settings: s,
		internal: make(chan func(), 16),
	}
	c.panel = NewPanel(
		func(key uint64) { c.post(func() { c.clicked(key) }) },
		func(key uint64) { c.post(func() { c.hovered(key) }) },
		func(key uint64, act rune) { c.post(func() { c.action(key, act) }) },
	)
	c.preview = NewPreview()
	c.searches = &searchMemory{}
	m.SetConfig(Bindings(s))
	m.SetScroll(s.MouseScroll)
	m.SetIgnore(c.ignored.Load)
	return c
}

// SetSettings applies new settings to the next switch.
func (c *Controller) SetSettings(s config.Settings) {
	c.mu.Lock()
	c.settings = s
	c.mu.Unlock()
	c.machine.SetConfig(Bindings(s))
	c.machine.SetScroll(s.MouseScroll)
}

// SetSearchMemory loads, and keeps saving at path, which window the user
// switched to after each query; call it before Run.
func (c *Controller) SetSearchMemory(path string) { c.searches = loadSearchMemory(path) }

func (c *Controller) current() config.Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.settings
}

// post has Run's goroutine run fn, unless it's flooded, and reports
// whether it will.
func (c *Controller) post(fn func()) bool {
	select {
	case c.internal <- fn:
		return true
	default:
		return false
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

// trackFocus notes the focused window for the order of recent use, and
// whether the frontmost app keeps the shortcuts.
func (c *Controller) trackFocus() {
	t := time.NewTicker(400 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		if c.active.Load() {
			continue
		}
		c.mru.Touch(windows.FocusedWindow())
		st := c.current()
		app := windows.FrontmostApp()
		c.ignored.Store(ShouldIgnore(st, app.BundleID, app.Name, func() bool {
			return windows.FrontmostFullScreen(app.PID)
		}))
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
	case hotkey.ClearFilter:
		c.setQuery("")
	case hotkey.Action:
		if c.sel < len(c.list) {
			c.action(c.list[c.sel].Key(), ev.Char)
		}
	case hotkey.Scroll:
		c.scroll(ev.Delta)
	case hotkey.MouseDown:
		// A click outside the panel ends the switch; one on it is the panel's.
		if c.active.Load() && (!c.shown || !c.panelRect.Contains(ev.X, ev.Y)) {
			c.machine.Reset()
			c.end()
		}
	case hotkey.Commit:
		c.commit()
	case hotkey.Cancel:
		c.end()
	}
}

func toRect(r mygo.Rectangle) windows.Rect {
	return windows.Rect{X: float64(r.X), Y: float64(r.Y), W: float64(r.Width), H: float64(r.Height)}
}

// display picks the display to show the panel on.
func (c *Controller) display(screen config.Screen, focused uint32) mygo.Display {
	if retinaTest {
		var best mygo.Display
		for _, d := range mygo.Screen.Displays() {
			if d.ScaleFactor > best.ScaleFactor {
				best = d
			}
		}
		return best
	}
	switch screen {
	case config.ScreenMain:
		return mygo.Screen.PrimaryDisplay()
	case config.ScreenActive:
		if r, ok := windows.Bounds(focused); ok {
			x, y := r.Center()
			return mygo.Screen.DisplayNearestPoint(mygo.Point{X: int(x), Y: int(y)})
		}
	}
	return mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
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
	c.st = st
	sc := st.Shortcuts[min(ev.Shortcut, len(st.Shortcuts)-1)]
	// The keyboard layout may have changed since the last switch; it is
	// read on the main thread, in time for the first key typed.
	go mygo.RunOnMain(hotkey.RefreshKeymap)

	// The window the user is in comes first.
	focused := windows.FocusedWindow()
	c.mru.Touch(focused)

	o := windows.Options{
		AllSpaces:         sc.AllSpaces,
		IncludeMinimized:  st.IncludeMinimized,
		IncludeHidden:     st.IncludeHidden,
		IncludeFullscreen: st.IncludeFullscreen,
		Excluded:          st.ExcludedApps,
	}
	if sc.Apps == config.AppsActive {
		o.OnlyPID = windows.FrontmostPID()
	}
	d := c.display(st.Screen, focused)
	c.area = toRect(d.WorkArea)
	c.scale = max(d.ScaleFactor, 1)
	if st.ActiveDisplayOnly {
		b := toRect(d.Bounds)
		o.Display = &b
	}

	list, all := windows.List(o, st.Order, st.WindowlessApps && sc.Apps == config.AppsAll, c.mru)
	if st.MinimizedLast && len(list) > 1 {
		list = append(list[:1:1], minimizedLast(list[1:])...) // the window the user is in stays first
	}
	c.scrolled = 0
	c.full, c.list, c.query = list, list, ""
	c.pics.Retain(append(all, list...))
	c.sel = 0
	if len(list) > 1 {
		c.sel = 1
		if ev.Reverse {
			c.sel = len(list) - 1
		}
	}
	c.keys, c.codes = nil, nil
	if st.QuickJump {
		c.keys = config.QuickKeyRunes(st.QuickKeys)
		c.codes = assignCodes(list, c.keys)
	}
	c.look = lookOf(st)
	c.lay = c.layout()
	c.shown = false
	c.previewKey, c.bigKey = 0, 0
	if len(list) == 0 {
		return
	}

	// The icons, for when the panel shows; the first switch after a trim
	// renders them anew.
	go func() {
		for _, w := range list {
			c.pics.Icon(w.PID)
		}
	}()

	c.bigKey, c.bigImg, c.bigBusy = 0, nil, false
	c.thumbs = nil
	if st.Style == config.StyleThumbnails || st.Style == config.StyleTitlesPreview {
		tw := float64(c.lay.ThumbW)
		if st.Style == config.StyleTitlesPreview {
			tw = 240 // a stand-in until the large picture comes
		}
		c.pics.SetSize(int(tw*c.scale), int(tw*thumbAR*c.scale))
		go c.pics.Capture(list, func(id uint32, img *image.RGBA) {
			c.post(func() {
				if c.gen == gen && c.shown {
					c.newThumb(gen, id, img)
				}
			})
		})
	}

	delay := time.Duration(st.ShowDelayMs) * time.Millisecond
	if sc.OnRelease == config.ReleaseKeepOpen {
		delay = 0 // nothing happens on release: show at once
	}
	time.AfterFunc(delay, func() { c.post(func() { c.show(gen) }) })
}

// newThumb shows a picture just taken, with the others taken in the next
// thumbBatch: one frame for them all, rather than one each. Frames drawn
// back to back make the panel's window keep more buffers, each as large as
// the panel.
func (c *Controller) newThumb(gen int, id uint32, img *image.RGBA) {
	if c.thumbs == nil {
		c.thumbs = map[uint32]*image.RGBA{}
		time.AfterFunc(thumbBatch, func() {
			c.post(func() {
				thumbs := c.thumbs
				c.thumbs = nil
				if c.gen == gen && c.shown {
					c.panel.SetThumbs(thumbs)
				}
			})
		})
	}
	c.thumbs[id] = img
}

// thumbBatch is how long new pictures wait for others to show with.
const thumbBatch = 60 * time.Millisecond

func (c *Controller) show(gen int) {
	if gen != c.gen || !c.active.Load() || c.shown || len(c.list) == 0 {
		return
	}
	c.render()
}

func (c *Controller) layout() layout {
	if c.st.Style == config.StyleTitlesPreview {
		return computePreviewLayout(len(c.list), c.area, c.query != "")
	}
	w, ar := pictureSize(c.st.Style, c.st.ThumbnailWidth)
	cols := 0
	if c.st.Style == config.StyleTitles {
		cols = c.st.ListColumns
	}
	return computeLayout(len(c.list), w, ar, c.area, c.query != "", cols)
}

// render shows the panel as the state is.
func (c *Controller) render() {
	if debug {
		t0 := time.Now()
		defer func() {
			log.Printf("switcher: render took %v, panel %dx%d, thumbs %vx%v, scale %v", time.Since(t0), c.lay.W, c.lay.H, c.lay.ThumbW, c.lay.ThumbH, c.scale)
		}()
	}
	icons := map[int32]*image.RGBA{}
	thumbs := map[uint32]*image.RGBA{}
	for _, w := range c.list {
		if _, ok := icons[w.PID]; !ok {
			icons[w.PID] = c.pics.Icon(w.PID)
		}
		if w.Windowless {
			continue
		}
		if img := c.pics.Thumb(w.ID); img != nil {
			thumbs[w.ID] = img
		}
	}
	c.shown = true
	c.panelRect = c.panel.Show(c.list, c.selectedKey(), c.lay, c.look, c.area, icons, thumbs, c.codes, c.query)
	c.updatePreview()
	c.updateBig()
}

func (c *Controller) selectedKey() uint64 {
	if c.sel < len(c.list) {
		return c.list[c.sel].Key()
	}
	return 0
}

// setQuery filters the windows by q and shows the result at once, even
// before the panel would have shown.
func (c *Controller) setQuery(q string) {
	if !c.active.Load() || q == c.query {
		return
	}
	c.query = q
	c.list = c.filter()
	c.sel = 0 // the best match: the window coded q, if any
	if q == "" && len(c.list) > 1 {
		c.sel = 1
	}
	if c.st.QuickJumpSwitch {
		if _, ok := exactCode(c.list, c.codes, q); ok {
			c.machine.Reset()
			c.commit()
			return
		}
	}
	c.lay = c.layout()
	c.render()
}

// filter returns the windows of the switch matching the query, those
// coded by it first.
func (c *Controller) filter() []windows.Window {
	ws := filterWithCodes(c.full, c.codes, c.keys, c.query,
		windows.FilterOptions{Pinyin: c.st.PinyinSearch, PinyinFuzzy: c.st.PinyinFuzzy})
	if c.st.RememberSearches && c.query != "" && !isCodePrefix(c.query, c.keys) {
		ws = c.searches.promote(c.query, ws)
	}
	return ws
}

// scroll moves the selection a step for each line scrolled: down to the
// next window, up to the one before.
func (c *Controller) scroll(delta float64) {
	if !c.active.Load() || len(c.list) == 0 {
		return
	}
	c.scrolled += delta
	for c.scrolled >= 1 {
		c.scrolled--
		c.move(-1)
	}
	for c.scrolled <= -1 {
		c.scrolled++
		c.move(1)
	}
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
	if i == c.sel {
		return
	}
	c.sel = i
	if c.shown {
		c.panel.Select(c.list[c.sel].Key())
		c.updatePreview()
		c.updateBig()
	}
}

// updatePreview shows the selected window at full size, when set and it
// can be pictured: on the current Space and not minimized.
func (c *Controller) updatePreview() {
	if !c.st.PreviewSelected || !c.shown || c.sel >= len(c.list) {
		return
	}
	w := c.list[c.sel]
	key := w.Key()
	if key == c.previewKey {
		return
	}
	c.previewKey = key
	if w.Windowless || w.Minimized || !w.OnCurrentSpace || w.AppHidden {
		c.preview.Hide()
		return
	}
	gen := c.gen
	go func() {
		img := windows.CaptureImage(w)
		posted := c.post(func() {
			if c.gen != gen || c.previewKey != key || !c.active.Load() {
				windows.ReleaseImage(img)
				return
			}
			if img == 0 {
				c.preview.Hide()
				return
			}
			c.preview.Show(img, w.Bounds)
			c.panel.Raise()
		})
		if !posted {
			windows.ReleaseImage(img)
		}
	}()
}

// updateBig shows the selected window large beside the list, in the titles
// and preview style, taking its picture the first time.
func (c *Controller) updateBig() {
	if c.st.Style != config.StyleTitlesPreview || !c.shown || c.sel >= len(c.list) {
		return
	}
	w := c.list[c.sel]
	key := w.Key()
	if key == c.bigKey {
		return
	}
	c.bigKey = key
	if c.bigImg != nil && c.bigImgKey == key {
		c.panel.SetBig(key, c.bigImg)
		return
	}
	if w.Windowless || w.Minimized {
		c.panel.SetBig(key, nil) // its thumbnail or icon shows
		return
	}
	c.captureBig(w)
}

// captureBig takes the large picture of w, one at a time: each holds a
// whole window's image while it scales it. Pressing on past windows while
// one is taken skips them, and takes the window selected once it's done.
// Only the picture shown is kept, some MB: going back takes it again.
func (c *Controller) captureBig(w windows.Window) {
	if c.bigBusy {
		return
	}
	c.bigBusy = true
	gen, key := c.gen, w.Key()
	pw, ph := float64(c.lay.PreviewW)*c.scale, float64(c.lay.PreviewH)*c.scale
	go func() {
		img := windows.CaptureFull(w, int(pw), int(ph))
		c.post(func() {
			if c.gen != gen {
				return // end reset bigBusy
			}
			c.bigBusy = false
			if c.bigKey == key {
				c.bigImg, c.bigImgKey = img, key
				c.panel.SetBig(key, img)
				return
			}
			// The selection moved on meanwhile.
			if c.sel < len(c.list) && c.list[c.sel].Key() == c.bigKey {
				c.bigKey = 0
				c.updateBig()
			}
		})
	}()
}

// action acts on window key: close, minimize, quit, hide or full screen.
func (c *Controller) action(key uint64, act rune) {
	if !c.active.Load() {
		return
	}
	i := c.indexOf(key)
	if i < 0 {
		return
	}
	w := c.list[i]
	if debug {
		log.Printf("switcher: action %q on %q", act, w.Label())
	}
	change := func(match func(windows.Window) bool, edit func(*windows.Window) bool) {
		var out []windows.Window
		for _, x := range c.full {
			if match(x) && !edit(&x) {
				continue // dropped
			}
			out = append(out, x)
		}
		c.full = out
	}
	sameWindow := func(x windows.Window) bool { return x.Key() == key }
	sameApp := func(x windows.Window) bool { return x.PID == w.PID }
	switch act {
	case hotkey.ActClose:
		if w.Windowless {
			return
		}
		go windows.Close(w)
		change(sameWindow, func(*windows.Window) bool { return false })
	case hotkey.ActMinimize:
		if w.Windowless {
			return
		}
		go windows.ToggleMinimized(w)
		change(sameWindow, func(x *windows.Window) bool { x.Minimized = !x.Minimized; return true })
	case hotkey.ActQuit:
		go windows.Quit(w)
		change(sameApp, func(*windows.Window) bool { return false })
	case hotkey.ActHide:
		go windows.ToggleHidden(w)
		change(sameApp, func(x *windows.Window) bool { x.AppHidden = !w.AppHidden; return true })
	case hotkey.ActFullscreen:
		if w.Windowless {
			return
		}
		go windows.ToggleFullScreen(w)
		change(sameWindow, func(x *windows.Window) bool { x.FullScreen = !x.FullScreen; return true })
	default:
		return
	}
	c.list = c.filter()
	if len(c.full) == 0 {
		c.machine.Reset()
		c.end()
		return
	}
	c.sel = min(c.sel, max(len(c.list)-1, 0))
	c.lay = c.layout()
	c.previewKey, c.bigKey = 0, 0
	c.render()
}

func (c *Controller) indexOf(key uint64) int {
	for i, w := range c.list {
		if w.Key() == key {
			return i
		}
	}
	return -1
}

func (c *Controller) commit() {
	if !c.active.Load() {
		return
	}
	var target *windows.Window
	if c.sel < len(c.list) {
		target = &c.list[c.sel]
	}
	query := c.query
	c.end()
	if target == nil {
		return
	}
	// A quick jump code says which window already: nothing to learn.
	if c.st.RememberSearches && query != "" && !isCodePrefix(query, c.keys) {
		c.searches.remember(query, *target)
	}
	windows.Focus(*target)
	c.mru.Touch(target.ID)
	c.followCursor(*target)
}

// followCursor moves the mouse to the window switched to, as set.
func (c *Controller) followCursor(w windows.Window) {
	if w.Windowless || c.st.CursorFollow == config.CursorNever {
		return
	}
	x, y := w.Bounds.Center()
	if c.st.CursorFollow == config.CursorOtherScreen {
		cur := mygo.Screen.CursorScreenPoint()
		here := toRect(mygo.Screen.DisplayNearestPoint(cur).Bounds)
		if here.Contains(x, y) {
			return
		}
	}
	windows.WarpCursor(x, y)
}

func (c *Controller) clicked(key uint64) {
	if debug {
		log.Printf("switcher: click on window %#x (active %v)", key, c.active.Load())
	}
	if !c.active.Load() {
		return
	}
	if i := c.indexOf(key); i >= 0 {
		c.sel = i
		c.machine.Reset()
		c.commit()
	}
}

func (c *Controller) hovered(key uint64) {
	if !c.active.Load() || !c.st.MouseHover {
		return
	}
	if i := c.indexOf(key); i >= 0 {
		c.selectIndex(i)
	}
}

func (c *Controller) end() {
	c.active.Store(false)
	c.gen++
	c.previewKey, c.bigKey = 0, 0
	c.bigImg, c.bigBusy = nil, false
	if c.shown {
		c.panel.Hide()
		c.preview.Hide()
		c.shown = false
	}
	gen := c.gen
	time.AfterFunc(trimAfter, func() {
		c.post(func() {
			if c.gen == gen && !c.active.Load() {
				c.trim()
			}
		})
	})
}

// trimAfter is how long the switcher stays idle before it lets go of the
// pictures it keeps for the next switch.
const trimAfter = time.Second

// trim lets go of the pictures, and gives the memory back to the system.
func (c *Controller) trim() {
	c.pics.Drop()
	go windows.ReleaseMemory()
}

// Simulate handles ev as if the keyboard had sent it, for the memory test.
func (c *Controller) Simulate(ev hotkey.Event) { c.post(func() { c.handle(ev) }) }
