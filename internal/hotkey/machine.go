// Package hotkey turns the keyboard into switcher commands: a shortcut
// (⌘Tab by default) opens the switcher, held until its modifiers are
// released.
package hotkey

import "sync"

// Kind is a switcher command.
type Kind int

const (
	Open        Kind = iota // start switching; Reverse when Shift was held
	Next                    // select the next window
	Prev                    // select the previous window
	Up                      // select the window a row up
	Down                    // select the window a row down
	Commit                  // focus the selection
	Cancel                  // close without switching
	Type                    // add Char to the filter
	Backspace               // remove the filter's last character
	ClearFilter             // empty the filter
	Action                  // act on the selected window: Char is the action
	MouseDown               // a mouse button went down at X, Y while switching
	Scroll                  // the mouse or trackpad scrolled by Delta lines while switching
)

func (k Kind) String() string {
	return [...]string{"Open", "Next", "Prev", "Up", "Down", "Commit", "Cancel", "Type", "Backspace", "ClearFilter", "Action", "MouseDown", "Scroll"}[k]
}

// Window actions: F1 to F5 while switching, or their letters with
// ActionModifier.
const (
	ActClose      = 'w'
	ActMinimize   = 'm'
	ActHide       = 'h'
	ActFullscreen = 'f'
	ActQuit       = 'q'
)

// ActionKeys maps the function keys to the window actions.
var ActionKeys = map[int]rune{
	KeyF1: ActClose, KeyF2: ActMinimize, KeyF3: ActHide, KeyF4: ActFullscreen, KeyF5: ActQuit,
}

func isAction(r rune) bool {
	switch r {
	case ActClose, ActMinimize, ActQuit, ActHide, ActFullscreen:
		return true
	}
	return false
}

// Event is a command for the switcher.
type Event struct {
	Kind Kind
	// Shortcut is the index of the shortcut that opened the switch.
	Shortcut int
	Reverse  bool
	// Char is the character typed, for Type, or the action, for Action.
	Char rune
	// X and Y are where the mouse went down, for MouseDown, in global
	// screen points from the top left of the main display.
	X, Y float64
	// Delta is how far a Scroll went, in lines: positive up, negative
	// down; fractions from a trackpad.
	Delta float64
}

// Event types and modifier flags, as CoreGraphics numbers them.
const (
	LeftMouseDown  = 1
	RightMouseDown = 3
	ScrollWheel    = 22
	KeyDown        = 10
	KeyUp          = 11
	FlagsChanged   = 12

	FlagShift   = 1 << 17
	FlagControl = 1 << 18
	FlagOption  = 1 << 19
	FlagCommand = 1 << 20

	// Modifiers are the flags a shortcut may hold.
	Modifiers = FlagShift | FlagControl | FlagOption | FlagCommand
)

// Virtual key codes.
const (
	KeyTab           = 48
	KeyGrave         = 50
	KeyReturn        = 36
	KeyKeypadEnter   = 76
	KeyEscape        = 53
	KeyDelete        = 51 // backspace
	KeyForwardDelete = 117
	KeyLeft          = 123
	KeyRight         = 124
	KeyDown_         = 125
	KeyUp_           = 126
	KeyF1            = 122
	KeyF2            = 120
	KeyF3            = 99
	KeyF4            = 118
	KeyF5            = 96
)

// Binding is one shortcut: Hold, a set of modifier flags, plus the key
// Next opens the switcher.
type Binding struct {
	Enabled bool
	// Hold holds the modifier flags kept down through the switch.
	Hold uint64
	// Next is the key code pressed with Hold, -1 for none.
	Next int
	// KeepOpen keeps the switcher open when Hold is released: Return or a
	// click switches, Escape closes.
	KeepOpen bool
}

// held reports whether flags hold exactly b's modifiers, Shift aside when
// b doesn't hold it (Shift then reverses), and whether to reverse.
func (b Binding) held(flags uint64) (ok, reverse bool) {
	mods := flags & Modifiers
	if b.Hold&FlagShift != 0 {
		return mods == b.Hold, false
	}
	return mods&^FlagShift == b.Hold, mods&FlagShift != 0
}

// Config holds the shortcuts.
type Config struct {
	Shortcuts []Binding
}

// ActionModifier is the modifier pressed, with hold, with a window action
// letter: Control, or Option when hold has Control, or none when it has
// both. Plain letters filter the windows.
func ActionModifier(hold uint64) uint64 {
	switch {
	case hold&FlagControl == 0:
		return FlagControl
	case hold&FlagOption == 0:
		return FlagOption
	}
	return 0
}

// Machine decides, for each keyboard event, whether to swallow it and which
// command it makes. It is safe for concurrent use.
type Machine struct {
	mu       sync.Mutex
	cfg      Config
	active   bool
	released bool // a KeepOpen switch whose Hold is up
	shortcut int
	typed    int // characters in the filter
	// translate gives the character key code key types, without modifiers
	// but Shift, or 0; nil types nothing.
	translate func(key int, shift bool) rune
	// ignore, when it reports true, leaves the shortcuts to the frontmost app.
	ignore func() bool
	// record, while set, takes the next key pressed with a modifier.
	record func(flags uint64, key int)
	// scroll is set when scrolling moves the selection.
	scroll bool
	// paused leaves every shortcut to the system and the apps.
	paused bool
}

// NewMachine returns a machine with cfg; translate, which may be nil,
// maps key codes to the characters that filter the windows.
func NewMachine(cfg Config, translate func(key int, shift bool) rune) *Machine {
	return &Machine{cfg: cfg, translate: translate}
}

// SetConfig changes the shortcuts.
func (m *Machine) SetConfig(cfg Config) {
	m.mu.Lock()
	m.cfg = cfg
	if m.active && m.shortcut >= len(cfg.Shortcuts) {
		m.end()
	}
	m.mu.Unlock()
}

// SetIgnore sets the function that, reporting true, leaves the shortcuts to
// the frontmost app. It runs in the event tap and must return at once.
func (m *Machine) SetIgnore(f func() bool) {
	m.mu.Lock()
	m.ignore = f
	m.mu.Unlock()
}

// Record takes the next key pressed with at least one of ⌘⌥⌃ (with ⇧ or
// not) for a new shortcut, swallowing it, and calls fn with its modifier
// flags and key code; Escape alone cancels, calling fn with key -1. While
// recording, the shortcuts don't open the switcher. fn runs in the event
// tap and must return at once. Record(nil) stops recording.
func (m *Machine) Record(fn func(flags uint64, key int)) {
	m.mu.Lock()
	m.record = fn
	m.mu.Unlock()
}

// Recording reports whether Record is waiting for a key.
func (m *Machine) Recording() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.record != nil
}

// Active reports whether a switch is under way.
func (m *Machine) Active() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active
}

// Reset ends a switch the switcher ended itself, as by a click.
func (m *Machine) Reset() {
	m.mu.Lock()
	m.end()
	m.mu.Unlock()
}

func (m *Machine) end() {
	m.active, m.released, m.typed = false, false, 0
}

// SetPaused stops (true) or resumes taking the shortcuts; a switch under
// way finishes.
func (m *Machine) SetPaused(on bool) {
	m.mu.Lock()
	m.paused = on
	m.mu.Unlock()
}

// Paused reports whether the shortcuts are left alone.
func (m *Machine) Paused() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.paused
}

// SetScroll sets whether scrolling while switching moves the selection.
func (m *Machine) SetScroll(on bool) {
	m.mu.Lock()
	m.scroll = on
	m.mu.Unlock()
}

// HandleScroll takes a scroll by delta lines. While switching, with
// scrolling on, it makes a Scroll and is swallowed, so that the window
// under the mouse doesn't scroll too.
func (m *Machine) HandleScroll(delta float64) (ev Event, swallow bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.active || !m.scroll {
		return ev, false
	}
	return Event{Kind: Scroll, Shortcut: m.shortcut, Delta: delta}, true
}

// HandleMouse takes a mouse button press at x, y. It is never swallowed;
// while switching it makes a MouseDown, as a click outside the panel ends
// the switch.
func (m *Machine) HandleMouse(x, y float64) (ev Event, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.active {
		return ev, false
	}
	return Event{Kind: MouseDown, Shortcut: m.shortcut, X: x, Y: y}, true
}

func (m *Machine) handleRecord(typ, key int, flags uint64) bool {
	switch typ {
	case KeyDown:
		mods := flags & Modifiers
		switch {
		case key == KeyEscape && mods == 0:
			fn := m.record
			m.record = nil
			fn(0, -1)
		case mods&(FlagCommand|FlagOption|FlagControl) != 0:
			fn := m.record
			m.record = nil
			fn(mods, key)
		}
		return true // keys without a modifier go nowhere while recording
	case KeyUp:
		return true
	}
	return false
}

// Handle takes an event of type typ for key code key with modifier flags.
// It returns whether to swallow the event and the command it makes, if any.
func (m *Machine) Handle(typ int, key int, flags uint64) (swallow bool, ev Event, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.record != nil && !m.active {
		return m.handleRecord(typ, key, flags), ev, false
	}
	shift := flags&FlagShift != 0

	if !m.active {
		if typ != KeyDown || m.paused {
			return false, ev, false
		}
		for i, b := range m.cfg.Shortcuts {
			if !b.Enabled || b.Next < 0 || key != b.Next {
				continue
			}
			held, reverse := b.held(flags)
			if !held {
				continue
			}
			if m.ignore != nil && m.ignore() {
				return false, ev, false
			}
			m.end()
			m.active, m.shortcut = true, i
			return true, Event{Kind: Open, Shortcut: i, Reverse: reverse}, true
		}
		return false, ev, false
	}

	b := m.cfg.Shortcuts[m.shortcut]
	ev.Shortcut = m.shortcut
	switch typ {
	case FlagsChanged:
		if flags&b.Hold != b.Hold && !m.released {
			if b.KeepOpen {
				m.released = true
				return false, ev, false
			}
			m.end()
			ev.Kind = Commit
			return false, ev, true
		}
		return false, ev, false
	case KeyUp:
		return true, ev, false
	case KeyDown:
		if act, ok := ActionKeys[key]; ok {
			ev.Kind, ev.Char = Action, act
			return true, ev, true
		}
		reverse := shift && b.Hold&FlagShift == 0
		switch key {
		case KeyTab, b.Next:
			ev.Kind = Next
			if reverse {
				ev.Kind = Prev
			}
		case KeyRight:
			ev.Kind = Next
		case KeyLeft:
			ev.Kind = Prev
		case KeyDown_:
			ev.Kind = Down
		case KeyUp_:
			ev.Kind = Up
		case KeyEscape:
			if m.typed > 0 {
				m.typed = 0
				ev.Kind = ClearFilter
				break
			}
			m.end()
			ev.Kind = Cancel
		case KeyReturn, KeyKeypadEnter:
			m.end()
			ev.Kind = Commit
		case KeyDelete, KeyForwardDelete:
			ev.Kind = Backspace
			m.typed = max(m.typed-1, 0)
		default:
			// Other keys type into the filter, or with the action modifier
			// act on the selection; keys that do neither are swallowed all
			// the same, as ⌘Q must not quit the app below.
			var r rune
			if m.translate != nil {
				r = m.translate(key, shift)
			}
			if r == 0 {
				return true, ev, false
			}
			if am := ActionModifier(b.Hold); am != 0 && flags&am != 0 {
				lower := r
				if m.translate != nil {
					lower = m.translate(key, false)
				}
				if !isAction(lower) {
					return true, ev, false
				}
				ev.Kind, ev.Char = Action, lower
				return true, ev, true
			}
			ev.Kind, ev.Char = Type, r
			m.typed++
		}
		return true, ev, true
	}
	return false, ev, false
}
