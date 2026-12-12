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

func defaults() Config {
	return Config{Shortcuts: []Binding{
		{Enabled: true, Hold: FlagCommand, Next: KeyTab},
		{Enabled: true, Hold: FlagOption, Next: KeyTab},
	}}
}

// ANSI A, B, W, Q and 1.
var keys = map[int]rune{0: 'a', 11: 'b', 13: 'w', 12: 'q', 18: '1'}

func translate(key int, shift bool) rune {
	r := keys[key]
	if shift && r >= 'a' && r <= 'z' {
		r -= 'a' - 'A'
	}
	return r
}

func TestCmdTabCycle(t *testing.T) {
	m := NewMachine(defaults(), nil)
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
	m := NewMachine(defaults(), nil)
	_, ev, _ := m.Handle(KeyDown, KeyTab, FlagOption)
	if ev.Shortcut != 1 {
		t.Fatalf("shortcut = %v, want 1", ev.Shortcut)
	}
	run(t, m, []step{
		// Pressing ⌘ too doesn't end an ⌥ switch; releasing ⌥ does.
		{FlagsChanged, 0, FlagOption | FlagCommand, false, -1},
		{KeyDown, KeyEscape, FlagOption, true, Cancel},
		{FlagsChanged, 0, 0, false, -1},
	})
}

func TestDisabledAndOtherModifiers(t *testing.T) {
	cfg := defaults()
	cfg.Shortcuts[0].Enabled = false
	m := NewMachine(cfg, nil)
	run(t, m, []step{
		{KeyDown, KeyTab, FlagCommand, false, -1},
		{KeyDown, KeyTab, FlagCommand | FlagControl, false, -1},
		{KeyDown, KeyTab, FlagOption | FlagCommand, false, -1},
		{KeyDown, KeyTab, 0, false, -1},
	})
	m.SetConfig(defaults())
	run(t, m, []step{
		{KeyDown, KeyTab, FlagCommand | FlagShift, true, Open},
		{KeyDown, KeyReturn, FlagCommand, true, Commit},
		{KeyUp, KeyReturn, FlagCommand, false, -1},
	})
}

func TestReverseOpen(t *testing.T) {
	m := NewMachine(defaults(), nil)
	_, ev, _ := m.Handle(KeyDown, KeyTab, FlagCommand|FlagShift)
	if !ev.Reverse {
		t.Error("⇧⌘Tab should open in reverse")
	}
}

func TestTypingFiltersAndEscapeClears(t *testing.T) {
	m := NewMachine(defaults(), translate)
	run(t, m, []step{
		{KeyDown, 0, FlagCommand, false, -1}, // not switching: ⌘A goes to the app
		{KeyDown, KeyTab, FlagCommand, true, Open},
		{KeyUp, KeyTab, FlagCommand, true, -1},
		{KeyDown, 0, FlagCommand, true, Type},
		{KeyDown, 99, FlagCommand, true, -1}, // a key that types nothing
		{KeyDown, KeyDelete, FlagCommand, true, Backspace},
		{KeyDown, 0, FlagCommand, true, Type},
		{KeyDown, KeyEscape, FlagCommand, true, ClearFilter},
		{KeyDown, KeyEscape, FlagCommand, true, Cancel},
	})
	m.Handle(KeyDown, KeyTab, FlagCommand)
	_, ev, _ := m.Handle(KeyDown, 11, FlagCommand|FlagShift)
	if ev.Kind != Type || ev.Char != 'B' {
		t.Errorf("⇧B = %v %q, want Type 'B'", ev.Kind, ev.Char)
	}
}

func TestActions(t *testing.T) {
	m := NewMachine(defaults(), translate)
	m.Handle(KeyDown, KeyTab, FlagCommand)
	_, ev, ok := m.Handle(KeyDown, 13, FlagCommand|FlagControl)
	if !ok || ev.Kind != Action || ev.Char != ActClose {
		t.Errorf("⌃W = %v %q, want Action 'w'", ev.Kind, ev.Char)
	}
	run(t, m, []step{
		{KeyDown, 18, FlagCommand | FlagControl, true, -1}, // ⌃1 is no action
		{KeyDown, 13, FlagCommand, true, Type},             // plain W filters
	})
	// With ⌃ as the hold key, actions take ⌥.
	m = NewMachine(Config{Shortcuts: []Binding{{Enabled: true, Hold: FlagControl, Next: KeyTab}}}, translate)
	m.Handle(KeyDown, KeyTab, FlagControl)
	_, ev, _ = m.Handle(KeyDown, 12, FlagControl|FlagOption)
	if ev.Kind != Action || ev.Char != ActQuit {
		t.Errorf("⌃⌥Q = %v %q, want Action 'q'", ev.Kind, ev.Char)
	}
}

func TestGraveAndKeepOpen(t *testing.T) {
	m := NewMachine(Config{Shortcuts: []Binding{
		{Enabled: true, Hold: FlagCommand, Next: KeyGrave, KeepOpen: true},
	}}, translate)
	run(t, m, []step{
		{KeyDown, KeyTab, FlagCommand, false, -1},
		{KeyDown, KeyGrave, FlagCommand, true, Open},
		{KeyDown, KeyGrave, FlagCommand, true, Next},
		{KeyDown, KeyGrave, FlagCommand | FlagShift, true, Prev},
		{FlagsChanged, 0, 0, false, -1}, // released: still open
		{KeyDown, 0, 0, true, Type},
		{KeyDown, KeyTab, 0, true, Next},
		{KeyDown, KeyReturn, 0, true, Commit},
	})
	if m.Active() {
		t.Error("still active after Return")
	}
}

func TestIgnore(t *testing.T) {
	m := NewMachine(defaults(), nil)
	ignored := true
	m.SetIgnore(func() bool { return ignored })
	run(t, m, []step{{KeyDown, KeyTab, FlagCommand, false, -1}})
	ignored = false
	run(t, m, []step{{KeyDown, KeyTab, FlagCommand, true, Open}})
}

func TestMouse(t *testing.T) {
	m := NewMachine(defaults(), nil)
	if _, ok := m.HandleMouse(1, 2); ok {
		t.Error("mouse makes a command while not switching")
	}
	m.Handle(KeyDown, KeyTab, FlagCommand)
	if ev, ok := m.HandleMouse(1, 2); !ok || ev.Kind != MouseDown || ev.X != 1 || ev.Y != 2 {
		t.Errorf("mouse = %+v %v", ev, ok)
	}
}
