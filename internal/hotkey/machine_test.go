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
		{KeyDown, 105, FlagCommand, true, -1}, // a key that types nothing (F13)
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

func TestFunctionKeyActions(t *testing.T) {
	m := NewMachine(defaults(), translate)
	m.Handle(KeyDown, KeyTab, FlagCommand)
	for key, want := range map[int]rune{KeyF1: ActClose, KeyF2: ActMinimize, KeyF3: ActHide, KeyF4: ActFullscreen, KeyF5: ActQuit} {
		sw, ev, ok := m.Handle(KeyDown, key, FlagCommand|1<<23) // fn held, as F keys report
		if !sw || !ok || ev.Kind != Action || ev.Char != want {
			t.Errorf("key %d = %v %q, want Action %q", key, ev.Kind, ev.Char, want)
		}
	}
	// Not switching: F1 goes to the app.
	m.Reset()
	if sw, _, ok := m.Handle(KeyDown, KeyF1, 0); sw || ok {
		t.Error("F1 taken while not switching")
	}
}

func TestModifierSets(t *testing.T) {
	m := NewMachine(Config{Shortcuts: []Binding{
		{Enabled: true, Hold: FlagCommand | FlagOption, Next: 40}, // ⌘⌥K
		{Enabled: true, Hold: FlagControl | FlagShift, Next: KeyTab},
		{Enabled: true, Hold: FlagCommand, Next: -1}, // not recorded yet
	}}, translate)
	run(t, m, []step{
		{KeyDown, 40, FlagCommand, false, -1},
		{KeyDown, 40, FlagCommand | FlagOption, true, Open},
		{KeyDown, 40, FlagCommand | FlagOption, true, Next},
		{FlagsChanged, 0, FlagCommand | FlagOption, false, -1},
		{FlagsChanged, 0, FlagCommand, false, Commit}, // ⌥ up: either one ends it
	})
	// ⇧ in the shortcut: it opens forward and doesn't reverse.
	_, ev, ok := m.Handle(KeyDown, KeyTab, FlagControl|FlagShift)
	if !ok || ev.Kind != Open || ev.Shortcut != 1 || ev.Reverse {
		t.Errorf("⌃⇧Tab = %+v %v", ev, ok)
	}
	run(t, m, []step{
		{KeyDown, KeyTab, FlagControl | FlagShift, true, Next},
		{FlagsChanged, 0, FlagControl, false, Commit},
	})
	// ⌃Tab alone matches neither.
	run(t, m, []step{{KeyDown, KeyTab, FlagControl, false, -1}})
}

func TestRecord(t *testing.T) {
	m := NewMachine(defaults(), translate)
	var gotFlags uint64
	gotKey := -2
	m.Record(func(flags uint64, key int) { gotFlags, gotKey = flags, key })
	run(t, m, []step{
		{KeyDown, 0, 0, true, -1},                // a bare key: swallowed, not recorded
		{KeyDown, KeyTab, FlagCommand, true, -1}, // ⌘Tab records rather than opens
	})
	if gotFlags != FlagCommand || gotKey != KeyTab || m.Recording() || m.Active() {
		t.Errorf("recorded %#x %d, recording %v, active %v", gotFlags, gotKey, m.Recording(), m.Active())
	}
	m.Record(func(flags uint64, key int) { gotKey = key })
	run(t, m, []step{{KeyDown, KeyEscape, 0, true, -1}})
	if gotKey != -1 || m.Recording() {
		t.Errorf("Escape: key %d, recording %v", gotKey, m.Recording())
	}
}

func TestKeyNames(t *testing.T) {
	if n := KeyName(KeyTab, translate); n != "Tab" {
		t.Errorf("Tab = %q", n)
	}
	if n := KeyName(11, translate); n != "B" {
		t.Errorf("B = %q", n)
	}
	if s := ModSymbols(FlagCommand | FlagShift | FlagControl); s != "⌃⇧⌘" {
		t.Errorf("symbols = %q", s)
	}
}

func TestScroll(t *testing.T) {
	m := NewMachine(Config{Shortcuts: []Binding{{Enabled: true, Hold: FlagCommand, Next: 48}}}, nil)
	if _, swallow := m.HandleScroll(-1); swallow {
		t.Error("scrolling while not switching was swallowed")
	}
	m.SetScroll(true)
	m.Handle(FlagsChanged, 0, FlagCommand)
	m.Handle(KeyDown, 48, FlagCommand)
	ev, swallow := m.HandleScroll(-2.5)
	if !swallow || ev.Kind != Scroll || ev.Delta != -2.5 {
		t.Errorf("scroll while switching = %+v, %v", ev, swallow)
	}
	m.SetScroll(false)
	if _, swallow := m.HandleScroll(1); swallow {
		t.Error("scrolling, turned off, was swallowed")
	}
}

func TestPaused(t *testing.T) {
	m := NewMachine(Config{Shortcuts: []Binding{{Enabled: true, Hold: FlagCommand, Next: 48}}}, nil)
	m.SetPaused(true)
	if swallow, _, ok := m.Handle(KeyDown, 48, FlagCommand); swallow || ok {
		t.Fatal("paused machine took the shortcut")
	}
	m.SetPaused(false)
	if swallow, ev, ok := m.Handle(KeyDown, 48, FlagCommand); !swallow || !ok || ev.Kind != Open {
		t.Fatal("resumed machine missed the shortcut")
	}
}
