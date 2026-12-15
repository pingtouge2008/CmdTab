//go:build darwin

package hotkey

import (
	"errors"
	"log"
	"os"
	"runtime"

	"github.com/ebitengine/purego"

	"cmdtab/internal/darwin"
)

// debug logs every keyboard event the tap sees (CMDTAB_DEBUG=1).
var debug = os.Getenv("CMDTAB_DEBUG") != ""

// ErrNoPermission is returned when the event tap can't be created, as
// without the Accessibility permission.
var ErrNoPermission = errors.New("hotkey: cannot create the event tap (Accessibility permission?)")

// Tap is a keyboard event tap feeding a Machine.
type Tap struct {
	Machine *Machine
	// Events carries the commands, in order.
	Events chan Event
	port   darwin.CFRef
}

// Start creates the event tap on a thread of its own and starts listening.
func Start(m *Machine) (*Tap, error) {
	t := &Tap{Machine: m, Events: make(chan Event, 64)}
	errc := make(chan error, 1)
	go func() {
		runtime.LockOSThread() // the run loop and the callback live on this thread
		cb := purego.NewCallback(t.callback)
		mask := uint64(1<<darwin.EventKeyDown | 1<<darwin.EventKeyUp | 1<<darwin.EventFlagsChanged |
			1<<LeftMouseDown | 1<<RightMouseDown | 1<<ScrollWheel)
		t.port = darwin.NewEventTap(mask, cb)
		if t.port == 0 {
			errc <- ErrNoPermission
			return
		}
		src := darwin.CFMachPortCreateRunLoopSource(0, t.port, 0)
		darwin.CFRunLoopAddSource(darwin.CFRunLoopGetCurrent(), src, darwin.KCFRunLoopCommonModes)
		darwin.CGEventTapEnable(t.port, true)
		errc <- nil
		darwin.CFRunLoopRun()
	}()
	if err := <-errc; err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Tap) callback(proxy uintptr, typ uint32, event uintptr, info uintptr) uintptr {
	if typ == darwin.EventTapDisabledByTimeout || typ == darwin.EventTapDisabledByUser {
		log.Printf("hotkey: the event tap was disabled (%#x); enabling it again", typ)
		darwin.CGEventTapEnable(t.port, true)
		return event
	}
	if typ == LeftMouseDown || typ == RightMouseDown {
		p := darwin.CGEventGetLocation(event)
		if ev, ok := t.Machine.HandleMouse(p.X, p.Y); ok {
			t.send(ev)
		}
		return event
	}
	if typ == ScrollWheel {
		if !t.Machine.Active() {
			return event
		}
		// A trackpad scrolls smoothly, by points: some 40 make a step.
		// A mouse wheel scrolls by lines.
		var delta float64
		if darwin.CGEventGetIntegerValueField(event, scrollIsContinuous) != 0 {
			delta = float64(darwin.CGEventGetIntegerValueField(event, scrollPointDeltaY)) / 40
		} else {
			delta = float64(darwin.CGEventGetIntegerValueField(event, scrollDeltaY))
		}
		if ev, swallow := t.Machine.HandleScroll(delta); swallow {
			t.send(ev)
			return 0
		}
		return event
	}
	key := 0
	if typ == darwin.EventKeyDown || typ == darwin.EventKeyUp {
		key = darwin.EventKeycode(event)
	}
	flags := darwin.CGEventGetFlags(event)
	swallow, ev, ok := t.Machine.Handle(int(typ), key, flags)
	if debug {
		log.Printf("tap: type=%d key=%d flags=%#x swallow=%v cmd=%v/%v", typ, key, flags, swallow, ok, ev.Kind)
	}
	if ok {
		t.send(ev)
	}
	if swallow {
		return 0
	}
	return event
}

// CGEventField numbers of scroll wheel events.
const (
	scrollDeltaY       = 11 // kCGScrollWheelEventDeltaAxis1, lines
	scrollIsContinuous = 88 // kCGScrollWheelEventIsContinuous
	scrollPointDeltaY  = 96 // kCGScrollWheelEventPointDeltaAxis1
)

func (t *Tap) send(ev Event) {
	select {
	case t.Events <- ev:
	default: // the switcher is stuck; drop rather than stall the keyboard
	}
}
