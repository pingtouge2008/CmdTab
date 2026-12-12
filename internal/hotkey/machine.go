// Package hotkey turns the keyboard into switcher commands: ⌘Tab for every
// window, ⌥Tab for the active app's windows, held until the modifier is
// released.
package hotkey

import "sync"

// Mode is what a switch goes through.
type Mode int

const (
	// ModeAll switches between all windows (⌘Tab).
	ModeAll Mode = iota
	// ModeApp switches between the active app's windows (⌥Tab).
	ModeApp
)

// Kind is a switcher command.
type Kind int

const (
	Open      Kind = iota // start switching; Reverse when Shift was held
	Next                  // select the next window
	Prev                  // select the previous window
	Up                    // select the window a row up
	Down                  // select the window a row down
	Commit                // focus the selection
	Cancel                // close without switching
	Type                  // add Char to the filter
	Backspace             // remove the filter's last character
)

func (k Kind) String() string {
	return [...]string{"Open", "Next", "Prev", "Up", "Down", "Commit", "Cancel", "Type", "Backspace"}[k]
}

// Event is a command for the switcher.
type Event struct {
	Kind    Kind
	Mode    Mode
	Reverse bool
	// Char is the character typed, for Type.
	Char rune
}

// Event types and modifier flags, as CoreGraphics numbers them.
const (
	KeyDown      = 10
	KeyUp        = 11
	FlagsChanged = 12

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

// Config turns the shortcuts on or off.
type Config struct {
	CmdTab bool
	OptTab bool
}

// Machine decides, for each keyboard event, whether to swallow it and which
// command it makes. It is safe for concurrent use.
type Machine struct {
	mu     sync.Mutex
	cfg    Config
	active bool
	mode   Mode
	// translate gives the character key code key types, without modifiers
	// but Shift, or 0; nil types nothing.
	translate func(key int, shift bool) rune
}

// NewMachine returns a machine with cfg; translate, which may be nil,
// maps key codes to the characters that filter the windows.
func NewMachine(cfg Config, translate func(key int, shift bool) rune) *Machine {
	return &Machine{cfg: cfg, translate: translate}
}

// SetConfig changes which shortcuts work.
func (m *Machine) SetConfig(cfg Config) {
	m.mu.Lock()
	m.cfg = cfg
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

func modifier(mode Mode) uint64 {
	if mode == ModeApp {
		return FlagOption
	}
	return FlagCommand
}

// Handle takes an event of type typ for key code key with modifier flags.
// It returns whether to swallow the event and the command it makes, if any.
func (m *Machine) Handle(typ int, key int, flags uint64) (swallow bool, ev Event, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	shift := flags&FlagShift != 0
	mods := flags & (FlagCommand | FlagOption | FlagControl)

	if !m.active {
		if typ != KeyDown || key != KeyTab {
			return false, ev, false
		}
		switch {
		case mods == FlagCommand && m.cfg.CmdTab:
			m.mode = ModeAll
		case mods == FlagOption && m.cfg.OptTab:
			m.mode = ModeApp
		default:
			return false, ev, false
		}
		m.active = true
		return true, Event{Kind: Open, Mode: m.mode, Reverse: shift}, true
	}

	ev.Mode = m.mode
	switch typ {
	case FlagsChanged:
		if flags&modifier(m.mode) == 0 {
			m.active = false
			ev.Kind = Commit
			return false, ev, true
		}
		return false, ev, false
	case KeyUp:
		return true, ev, false
	case KeyDown:
		switch key {
		case KeyTab:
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
			m.active = false
			ev.Kind = Cancel
		case KeyReturn, KeyKeypadEnter:
			m.active = false
			ev.Kind = Commit
		case KeyDelete, KeyForwardDelete:
			ev.Kind = Backspace
		default:
			// Any other key types into the filter; keys that type nothing
			// are swallowed all the same, as ⌘Q must not quit the app below.
			var r rune
			if m.translate != nil {
				r = m.translate(key, shift)
			}
			if r == 0 {
				return true, ev, false
			}
			ev.Kind, ev.Char = Type, r
		}
		return true, ev, true
	}
	return false, ev, false
}
