package hotkey

import (
	"log"
	"os"
	"sync"

	"cmdtab/internal/win32"
)

// debug logs every keyboard event the hook sees (CMDTAB_DEBUG=1).
var debug = os.Getenv("CMDTAB_DEBUG") != ""

// Tap is the low-level keyboard hook feeding a Machine.
type Tap struct {
	Machine *Machine
	// Events carries the commands, in order.
	Events chan Event

	mu sync.Mutex
	// mods holds the modifier keys down, by virtual key code.
	mods map[uint32]bool
}

// Windows' modifier keys and the flags they stand for: Alt is ⌥, the
// Windows key ⌘.
var modVK = map[uint32]uint64{
	0x10: FlagShift, 0xA0: FlagShift, 0xA1: FlagShift,
	0x11: FlagControl, 0xA2: FlagControl, 0xA3: FlagControl,
	0x12: FlagOption, 0xA4: FlagOption, 0xA5: FlagOption,
	0x5B: FlagCommand, 0x5C: FlagCommand,
}

// Start installs the keyboard hook and starts listening.
func Start(m *Machine) (*Tap, error) {
	t := &Tap{Machine: m, Events: make(chan Event, 64), mods: map[uint32]bool{}}
	if err := win32.StartHooks(t.key, t.mouse); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Tap) flags() uint64 {
	var f uint64
	for vk, down := range t.mods {
		if down {
			f |= modVK[vk]
		}
	}
	return f
}

func (t *Tap) key(msg, vk uint32) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	down := msg == win32.WMKeyDown || msg == win32.WMSysKeyDown
	if _, ok := modVK[vk]; ok {
		if t.mods[vk] == down {
			return false // auto-repeat of a held modifier
		}
		t.mods[vk] = down
		_, ev, ok := t.Machine.Handle(FlagsChanged, 0, t.flags())
		if ok {
			t.send(ev)
		}
		return false // modifiers always pass, as on the Mac
	}
	key, ok := vkToKey[vk]
	if !ok {
		return false
	}
	typ := KeyUp
	if down {
		typ = KeyDown
	}
	wasActive := t.Machine.Active()
	swallow, ev, ok := t.Machine.Handle(typ, key, t.flags())
	if debug {
		log.Printf("hook: msg=%#x vk=%#x key=%d flags=%#x swallow=%v cmd=%v/%v", msg, vk, key, t.flags(), swallow, ok, ev.Kind)
	}
	if ok {
		t.send(ev)
	}
	if swallow && !wasActive && t.flags()&(FlagOption|FlagCommand) != 0 {
		// The app saw Alt (or the Windows key) go down; without a key in
		// between, its release would open the menu bar (or Start).
		go win32.TapDummyKey()
	}
	return swallow
}

func (t *Tap) mouse(msg uint32, x, y, wheel float64) bool {
	if msg == win32.WMMouseWheel {
		if !t.Machine.Active() {
			return false
		}
		ev, swallow := t.Machine.HandleScroll(wheel)
		if swallow {
			t.send(ev)
		}
		return swallow
	}
	if ev, ok := t.Machine.HandleMouse(x, y); ok {
		t.send(ev)
	}
	return false
}

func (t *Tap) send(ev Event) {
	select {
	case t.Events <- ev:
	default: // the switcher is stuck; drop rather than stall the keyboard
	}
}
