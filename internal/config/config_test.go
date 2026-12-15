package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoadMissingGivesDefaults(t *testing.T) {
	s, err := Load(filepath.Join(t.TempDir(), "none.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Shortcuts) != 2 || !slices.Equal(s.Shortcuts[0].Mods, []Mod{ModCommand}) || s.Shortcuts[0].Key != KeyCodeTab || s.Shortcuts[1].Apps != AppsActive {
		t.Errorf("default shortcuts = %+v", s.Shortcuts)
	}
	if s.Style != StyleThumbnails || s.Order != OrderRecentlyUsed {
		t.Errorf("defaults = %+v", s)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dir", "settings.json")
	in := Defaults()
	in.Shortcuts[1].Mods = []Mod{ModCommand, ModShift, ModControl, ModShift}
	in.Shortcuts[1].Key, in.Shortcuts[1].KeyName = 40, "K"
	in.Shortcuts = append(in.Shortcuts, NewShortcut())
	in.Shortcuts[0].OnRelease = ReleaseKeepOpen
	in.IncludeMinimized = false
	in.Style = StyleTitles
	in.ThumbnailWidth = 9999
	in.ExcludedApps = []string{" com.apple.finder ", "", "Slack", "Slack"}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Shortcuts) != 3 || !slices.Equal(out.Shortcuts[1].Mods, []Mod{ModControl, ModShift, ModCommand}) ||
		out.Shortcuts[1].Key != 40 || out.Shortcuts[0].OnRelease != ReleaseKeepOpen ||
		out.Shortcuts[2].Key != KeyNone || out.Shortcuts[2].Ready() {
		t.Errorf("shortcuts lost: %+v", out.Shortcuts)
	}
	if out.IncludeMinimized || out.Style != StyleTitles {
		t.Errorf("round trip lost fields: %+v", out)
	}
	if out.ThumbnailWidth != 400 {
		t.Errorf("ThumbnailWidth = %d, want clamped 400", out.ThumbnailWidth)
	}
	if len(out.ExcludedApps) != 2 || out.ExcludedApps[0] != "com.apple.finder" {
		t.Errorf("ExcludedApps = %q", out.ExcludedApps)
	}
}

func TestLegacySettingsMigrate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	legacy := `{"cmdTabEnabled": false, "cmdTabScope": "current-space", "optTabEnabled": true,
		"optTabAllSpaces": false, "includeMinimized": false, "showDelayMs": 50}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Shortcuts[0].Enabled || s.Shortcuts[0].AllSpaces {
		t.Errorf("⌘Tab = %+v, want disabled, current Space", s.Shortcuts[0])
	}
	if !s.Shortcuts[1].Enabled || s.Shortcuts[1].AllSpaces || s.Shortcuts[1].Apps != AppsActive {
		t.Errorf("⌥Tab = %+v", s.Shortcuts[1])
	}
	if s.IncludeMinimized || s.ShowDelayMs != 50 {
		t.Errorf("other fields lost: %+v", s)
	}
	if s.LegacyCmdTabEnabled != nil {
		t.Error("legacy field kept after migration")
	}
}

func TestAppMatches(t *testing.T) {
	list := []string{"com.parallels.", "Slack", "com.apple.Terminal"}
	cases := []struct {
		bundle, name string
		want         bool
	}{
		{"com.parallels.desktop.console", "Parallels Desktop", true},
		{"com.tinyspeck.slackmacgap", "slack", true},
		{"com.apple.terminal", "终端", true},
		{"com.apple.finder", "访达", false},
		{"", "", false},
	}
	for _, c := range cases {
		if got := AppMatches(list, c.bundle, c.name); got != c.want {
			t.Errorf("AppMatches(%q, %q) = %v", c.bundle, c.name, got)
		}
	}
}

func TestQuickKeysAndColumns(t *testing.T) {
	s := Defaults()
	s.QuickKeys = " A s d a "
	s.ListColumns = 9
	s.Normalize()
	if s.QuickKeys != "asd" || s.ListColumns != 4 {
		t.Errorf("keys %q, columns %d", s.QuickKeys, s.ListColumns)
	}
	s.QuickKeys = "x"
	s.Normalize()
	if s.QuickKeys != DefaultQuickKeys {
		t.Errorf("one key kept: %q", s.QuickKeys)
	}
}

func TestShortcutsOfVersion02Migrate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	v02 := `{"shortcuts": [
		{"enabled": true, "hold": "cmd", "next": "tab", "apps": "all", "allSpaces": true, "onRelease": "focus"},
		{"enabled": false, "hold": "ctrl", "next": "grave", "apps": "active", "allSpaces": false, "onRelease": "keep-open"}]}`
	if err := os.WriteFile(path, []byte(v02), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	a, b := s.Shortcuts[0], s.Shortcuts[1]
	if !slices.Equal(a.Mods, []Mod{ModCommand}) || a.Key != KeyCodeTab || !a.Ready() {
		t.Errorf("⌘Tab = %+v", a)
	}
	if !slices.Equal(b.Mods, []Mod{ModControl}) || b.Key != KeyCodeGrave || b.KeyName != "`" || b.Enabled || b.OnRelease != ReleaseKeepOpen {
		t.Errorf("⌃` = %+v", b)
	}
	if a.LegacyHold != "" || b.LegacyNext != "" {
		t.Error("legacy fields kept")
	}
}
