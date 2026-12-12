package switcher

import (
	"testing"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
)

func TestBindings(t *testing.T) {
	st := config.Defaults()
	st.Shortcuts[1].Hold = config.HoldCommand
	st.Shortcuts[1].Next = config.NextGrave
	st.Shortcuts[1].OnRelease = config.ReleaseKeepOpen
	cfg := Bindings(st)
	b := cfg.Shortcuts[1]
	if b.Hold != hotkey.FlagCommand || b.Next != hotkey.KeyGrave || !b.KeepOpen || !b.Enabled {
		t.Errorf("binding = %+v", b)
	}
	st.Shortcuts[1].Next = config.NextTab
	if Bindings(st).Shortcuts[1].Enabled {
		t.Error("a duplicate of ⌘Tab stays enabled")
	}
}

func TestShouldIgnore(t *testing.T) {
	st := config.Defaults()
	st.IgnoreApps = []string{"Games"}
	full := false
	fs := func() bool { return full }
	if !ShouldIgnore(st, "com.x.games", "games", fs) {
		t.Error("always-ignored app not ignored")
	}
	if ShouldIgnore(st, "com.microsoft.rdc.macos", "Windows App", fs) {
		t.Error("RDC ignored while windowed")
	}
	full = true
	if !ShouldIgnore(st, "com.microsoft.rdc.macos", "Windows App", fs) {
		t.Error("RDC not ignored in full screen")
	}
	if ShouldIgnore(st, "com.apple.Safari", "Safari", fs) {
		t.Error("Safari ignored")
	}
}
