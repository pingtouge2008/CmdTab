package config

import (
	"path/filepath"
	"testing"
)

func TestLoadMissingGivesDefaults(t *testing.T) {
	s, err := Load(filepath.Join(t.TempDir(), "none.json"))
	if err != nil {
		t.Fatal(err)
	}
	if s.CmdTabScope != ScopeAllSpaces || !s.CmdTabEnabled || !s.OptTabEnabled {
		t.Errorf("defaults = %+v", s)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dir", "settings.json")
	in := Defaults()
	in.CmdTabScope = ScopeCurrentSpace
	in.IncludeMinimized = false
	in.ThumbnailWidth = 9999
	in.ExcludedApps = []string{" com.apple.finder ", "", "Slack"}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if out.CmdTabScope != ScopeCurrentSpace || out.IncludeMinimized {
		t.Errorf("round trip lost fields: %+v", out)
	}
	if out.ThumbnailWidth != 400 {
		t.Errorf("ThumbnailWidth = %d, want clamped 400", out.ThumbnailWidth)
	}
	if len(out.ExcludedApps) != 2 || out.ExcludedApps[0] != "com.apple.finder" {
		t.Errorf("ExcludedApps = %q", out.ExcludedApps)
	}
}
