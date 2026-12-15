package switcher

import (
	"testing"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
)

func TestBindings(t *testing.T) {
	st := config.Defaults()
	st.Shortcuts[1].Mods = []config.Mod{config.ModCommand, config.ModShift}
	st.Shortcuts[1].Key = config.KeyCodeGrave
	st.Shortcuts[1].OnRelease = config.ReleaseKeepOpen
	st.Shortcuts = append(st.Shortcuts, config.NewShortcut(), st.Shortcuts[0])
	cfg := Bindings(st)
	b := cfg.Shortcuts[1]
	if b.Hold != hotkey.FlagCommand|hotkey.FlagShift || b.Next != hotkey.KeyGrave || !b.KeepOpen || !b.Enabled {
		t.Errorf("binding = %+v", b)
	}
	if cfg.Shortcuts[2].Enabled {
		t.Error("a shortcut not recorded is enabled")
	}
	if cfg.Shortcuts[3].Enabled {
		t.Error("a duplicate of ⌘Tab stays enabled")
	}
	if got := ShortcutText(st.Shortcuts[1]); got != "⇧⌘ `" && got != "⇧⌘ Tab" {
		t.Errorf("text = %q", got)
	}
	if mods := FlagMods(hotkey.FlagCommand | hotkey.FlagControl); len(mods) != 2 || mods[0] != config.ModControl {
		t.Errorf("FlagMods = %v", mods)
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
