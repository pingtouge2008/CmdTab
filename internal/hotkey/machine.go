// Package hotkey turns the keyboard into switcher commands: a shortcut
// (⌘Tab by default) opens the switcher, held until its modifier is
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
	Action                  // act on the selected window: Char is the action key
	MouseDown               // a mouse button went down at X, Y while switching
)

func (k Kind) String() string {
	return [...]string{"Open", "Next", "Prev", "Up", "Down", "Commit", "Cancel", "Type", "Backspace", "ClearFilter", "Action", "MouseDown"}[k]
}

// Window actions, the keys pressed with ActionModifier while switching.
const (
	ActClose      = 'w'
	ActMinimize   = 'm'
	ActQuit       = 'q'
	ActHide       = 'h'
	ActFullscreen = 'f'
)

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
	// Char is the character typed, for Type, or the action key, for Action.
	Char rune
	// X and Y are where the mouse went down, for MouseDown, in global
	// screen points from the top left of the main display.
	X, Y float64
}

// Event types and modifier flags, as CoreGraphics numbers them.
const (
	LeftMouseDown  = 1
	RightMouseDown = 3
	KeyDown        = 10
	KeyUp          = 11
	FlagsChanged   = 12

	FlagShift   = 1 << 17
	FlagControl = 1 << 18
	FlagOption  = 1 << 19
	FlagCommand = 1 << 20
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
)

// Binding is one shortcut: Hold plus Next opens the switcher.
type Binding struct {
	Enabled bool
	// Hold is the modifier flag held through the switch.
	Hold uint64
	// Next is the key code pressed with Hold.
	Next int
	// KeepOpen keeps the switcher open when Hold is released: Return or a
	// click switches, Escape closes.
	KeepOpen bool
}

// Config holds the shortcuts.
type Config struct {
	Shortcuts []Binding
}

// ActionModifier is the modifier pressed, with hold, with a window action
// key: Control, or Option when Control is the hold modifier. Plain letters
// filter the windows.
func ActionModifier(hold uint64) uint64 {
	if hold == FlagControl {
		return FlagOption
	}
	return FlagControl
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
	m.mu.Unlock()
}

// SetIgnore sets the function that, reporting true, leaves the shortcuts to
// the frontmost app. It runs in the event tap and must return at once.
func (m *Machine) SetIgnore(f func() bool) {
	m.mu.Lock()
	m.ignore = f
	m.mu.Unlock()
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
	m.active = false
	m.mu.Unlock()
}

func (m *Machine) end() {
	m.active, m.released, m.typed = false, false, 0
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

// Handle takes an event of type typ for key code key with modifier flags.
// It returns whether to swallow the event and the command it makes, if any.
func (m *Machine) Handle(typ int, key int, flags uint64) (swallow bool, ev Event, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	shift := flags&FlagShift != 0
	mods := flags & (FlagCommand | FlagOption | FlagControl)

	if !m.active {
		if typ != KeyDown {
			return false, ev, false
		}
		for i, b := range m.cfg.Shortcuts {
			if b.Enabled && key == b.Next && mods == b.Hold {
				if m.ignore != nil && m.ignore() {
					return false, ev, false
				}
				m.end()
				m.active, m.shortcut = true, i
				return true, Event{Kind: Open, Shortcut: i, Reverse: shift}, true
			}
		}
		return false, ev, false
	}

	b := m.cfg.Shortcuts[m.shortcut]
	ev.Shortcut = m.shortcut
	switch typ {
	case FlagsChanged:
		if flags&b.Hold == 0 && !m.released {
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
		switch key {
		case KeyTab, b.Next:
			ev.Kind = Next
			if shift {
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
			am := ActionModifier(b.Hold)
			if mods&am != 0 && am != b.Hold {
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
