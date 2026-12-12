package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"cmdtab/internal/config"
)

func TestSettingsViewSavesChanges(t *testing.T) {
	var saved []config.Settings
	var login []bool
	m := newSettingsModel(config.Defaults(), false,
		func(s config.Settings) { saved = append(saved, s) },
		func(on bool) { login = append(login, on) })
	tt := ui.NewTester(m.view, 560, 2400)
	if len(saved) != 0 {
		t.Fatalf("saved %d times before any change", len(saved))
	}
	if err := tt.Click("显示已最小化的窗口"); err != nil {
		t.Fatal(err)
	}
	if len(saved) == 0 || saved[len(saved)-1].IncludeMinimized {
		t.Fatalf("toggling minimized did not save it off: %+v", saved)
	}
	if err := tt.Click("登录 macOS 时自动打开 CmdTab"); err != nil {
		t.Fatal(err)
	}
	if len(login) != 1 || !login[0] {
		t.Errorf("login changes = %v, want [true]", login)
	}
	m.shortcuts[1].hold.Set(string(config.HoldControl))
	m.style.Set(string(config.StyleTitles))
	m.excluded.Set("访达， com.apple.Terminal")
	tt.Advance(1)
	last := saved[len(saved)-1]
	if len(last.ExcludedApps) != 2 || last.ExcludedApps[1] != "com.apple.Terminal" {
		t.Errorf("ExcludedApps = %q", last.ExcludedApps)
	}
	if last.Shortcuts[1].Hold != config.HoldControl || last.Style != config.StyleTitles {
		t.Errorf("shortcut or style not saved: %+v", last)
	}
	if err := tt.Click("快捷键 2 包含其他桌面上的窗口"); err != nil {
		t.Fatal(err)
	}
	if saved[len(saved)-1].Shortcuts[1].AllSpaces {
		t.Error("toggling shortcut 2's Spaces did not save")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read outside bindings at %v", u)
	}
}
