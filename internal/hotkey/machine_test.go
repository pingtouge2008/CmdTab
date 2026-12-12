package hotkey

import "testing"

type step struct {
	typ, key int
	flags    uint64
	swallow  bool
	kind     Kind // -1 for no command
}

func run(t *testing.T, m *Machine, steps []step) {
	t.Helper()
	for i, s := range steps {
		sw, ev, ok := m.Handle(s.typ, s.key, s.flags)
		if sw != s.swallow {
			t.Errorf("step %d: swallow = %v, want %v", i, sw, s.swallow)
		}
		if s.kind < 0 {
			if ok {
				t.Errorf("step %d: got command %v, want none", i, ev.Kind)
			}
			continue
		}
		if !ok || ev.Kind != s.kind {
			t.Errorf("step %d: got %v (ok %v), want %v", i, ev.Kind, ok, s.kind)
		}
	}
}

func TestCmdTabCycle(t *testing.T) {
	m := NewMachine(Config{CmdTab: true, OptTab: true}, nil)
	run(t, m, []step{
		{FlagsChanged, 0, FlagCommand, false, -1},
		{KeyDown, KeyTab, FlagCommand, true, Open},
		{KeyUp, KeyTab, FlagCommand, true, -1},
		{KeyDown, KeyTab, FlagCommand, true, Next},
		{KeyDown, KeyTab, FlagCommand | FlagShift, true, Prev},
		{KeyDown, KeyLeft, FlagCommand, true, Prev},
		{KeyDown, KeyDown_, FlagCommand, true, Down},
		{KeyDown, KeyUp_, FlagCommand, true, Up},
		{KeyDown, KeyRight, FlagCommand, true, Next},
		{KeyDown, 12, FlagCommand, true, -1}, // ⌘Q goes nowhere while switching
		{FlagsChanged, 0, 0, false, Commit},
		{KeyDown, KeyTab, 0, false, -1},
	})
	if m.Active() {
		t.Error("still active after commit")
	}
}

func TestOptTabAndEscape(t *testing.T) {
	m := NewMachine(Config{CmdTab: true, OptTab: true}, nil)
	_, ev, _ := m.Handle(KeyDown, KeyTab, FlagOption)
	if ev.Mode != ModeApp {
		t.Fatalf("mode = %v, want ModeApp", ev.Mode)
	}
	run(t, m, []step{
		// Pressing ⌘ too doesn't end an ⌥ switch; releasing ⌥ does.
		{FlagsChanged, 0, FlagOption | FlagCommand, false, -1},
		{KeyDown, KeyEscape, FlagOption, true, Cancel},
		{FlagsChanged, 0, 0, false, -1},
	})
}

func TestDisabledAndOtherModifiers(t *testing.T) {
	m := NewMachine(Config{CmdTab: false, OptTab: true}, nil)
	run(t, m, []step{
		{KeyDown, KeyTab, FlagCommand, false, -1},
		{KeyDown, KeyTab, FlagCommand | FlagControl, false, -1},
		{KeyDown, KeyTab, FlagOption | FlagCommand, false, -1},
		{KeyDown, KeyTab, 0, false, -1},
	})
	m.SetConfig(Config{CmdTab: true})
	run(t, m, []step{
		{KeyDown, KeyTab, FlagCommand | FlagShift, true, Open},
		{KeyDown, KeyReturn, FlagCommand, true, Commit},
		{KeyUp, KeyReturn, FlagCommand, false, -1},
	})
}

func TestReverseOpen(t *testing.T) {
	m := NewMachine(Config{CmdTab: true}, nil)
	_, ev, _ := m.Handle(KeyDown, KeyTab, FlagCommand|FlagShift)
	if !ev.Reverse {
		t.Error("⇧⌘Tab should open in reverse")
	}
}

func TestTypingFilters(t *testing.T) {
	keys := map[int]rune{0: 'a', 11: 'b'} // ANSI A and B
	m := NewMachine(Config{CmdTab: true, OptTab: true}, func(key int, shift bool) rune {
		r := keys[key]
		if shift && r != 0 {
			r -= 'a' - 'A'
		}
		return r
	})
	run(t, m, []step{
		{KeyDown, 0, FlagCommand, false, -1}, // not switching: ⌘A goes to the app
		{KeyDown, KeyTab, FlagCommand, true, Open},
		{KeyUp, KeyTab, FlagCommand, true, -1},
		{KeyDown, 0, FlagCommand, true, Type},
		{KeyDown, 12, FlagCommand, true, -1}, // a key that types nothing
		{KeyDown, KeyDelete, FlagCommand, true, Backspace},
	})
	_, ev, _ := m.Handle(KeyDown, 11, FlagCommand|FlagShift)
	if ev.Kind != Type || ev.Char != 'B' {
		t.Errorf("⇧B = %v %q, want Type 'B'", ev.Kind, ev.Char)
	}
}
