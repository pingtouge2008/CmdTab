package app

import (
	"image/png"
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"cmdtab/internal/config"
)

func TestSettingsViewSavesChanges(t *testing.T) {
	var saved []config.Settings
	var login []bool
	var opened []bool
	m := newSettingsModel(config.Defaults(), false,
		func(s config.Settings) { saved = append(saved, s) },
		func(on bool) { login = append(login, on) })
	m.env.permissions = func() (bool, bool) { return true, false }
	m.env.openPermission = func(screen bool) { opened = append(opened, screen) }
	tt := ui.NewTester(m.view, 780, 1400)
	last := func() config.Settings {
		t.Helper()
		if len(saved) == 0 {
			t.Fatal("nothing saved")
		}
		return saved[len(saved)-1]
	}
	if len(saved) != 0 {
		t.Fatalf("saved %d times before any change", len(saved))
	}

	// Shortcuts, the first page.
	if !tt.HasText("面板中的按键") {
		t.Fatalf("shortcuts page missing: %q", tt.Texts())
	}
	if err := tt.Click("快捷键 2 包含其他桌面"); err != nil {
		t.Fatal(err)
	}
	if last().Shortcuts[1].AllSpaces {
		t.Error("toggling shortcut 2's Spaces did not save")
	}
	// Record shortcut 2 again: ⌃⇧J.
	var pending func([]config.Mod, int, string)
	m.env.record = func(done func([]config.Mod, int, string)) { pending = done }
	if err := tt.Click("录制快捷键 2"); err != nil {
		t.Fatal(err)
	}
	if pending == nil || !tt.HasText("请按下组合键…（至少含 ⌘ ⌥ ⌃ 之一，Esc 取消）") {
		t.Fatalf("recording did not start: %q", tt.Texts())
	}
	pending([]config.Mod{config.ModControl, config.ModShift}, 38, "J")
	tt.Advance(1)
	sc := last().Shortcuts[1]
	if !slices.Equal(sc.Mods, []config.Mod{config.ModControl, config.ModShift}) || sc.Key != 38 || sc.KeyName != "J" || !tt.HasText("J") {
		t.Errorf("recorded shortcut = %+v", sc)
	}

	// Add a third, which starts recording; cancel it, then delete it.
	if err := tt.Click("＋ 添加快捷键"); err != nil {
		t.Fatal(err)
	}
	if n := len(last().Shortcuts); n != 3 || last().Shortcuts[2].Ready() {
		t.Fatalf("after adding: %d shortcuts, third %+v", n, last().Shortcuts[2])
	}
	pending(nil, -1, "")
	tt.Advance(1)
	if !tt.HasText("未设置") {
		t.Errorf("an unrecorded shortcut shows no 未设置: %q", tt.Texts())
	}
	if err := tt.Click("删除快捷键 3"); err != nil {
		t.Fatal(err)
	}
	if n := len(last().Shortcuts); n != 2 {
		t.Errorf("after deleting: %d shortcuts", n)
	}

	// Windows.
	m.showPage("windows")
	tt.Advance(1)
	if err := tt.Click("最小化的窗口"); err != nil {
		t.Fatal(err)
	}
	if last().IncludeMinimized {
		t.Error("toggling minimized did not save it off")
	}
	m.excluded.Set("访达， com.apple.Terminal")
	tt.Advance(1)
	if ex := last().ExcludedApps; len(ex) != 2 || ex[1] != "com.apple.Terminal" {
		t.Errorf("ExcludedApps = %q", ex)
	}

	if err := tt.Click("模糊音"); err != nil {
		t.Fatal(err)
	}
	if !last().PinyinSearch || !last().PinyinFuzzy {
		t.Errorf("pinyin = %v, fuzzy = %v", last().PinyinSearch, last().PinyinFuzzy)
	}
	if err := tt.Click("拼音搜索"); err != nil {
		t.Fatal(err)
	}
	if last().PinyinSearch || tt.HasText("模糊音") {
		t.Error("turning pinyin off kept it or its fuzzy row")
	}

	// Appearance: the columns show with the titles style only.
	m.showPage("appearance")
	tt.Advance(1)
	if tt.HasText("列数") {
		t.Error("columns shown for thumbnails")
	}
	if err := tt.Click("标题列表"); err != nil {
		t.Fatal(err)
	}
	if last().Style != config.StyleTitles || !tt.HasText("列数") {
		t.Errorf("style tile: %s, columns shown %v", last().Style, tt.HasText("列数"))
	}
	m.listColumns.Set("2")
	tt.Advance(1)
	if last().ListColumns != 2 {
		t.Errorf("ListColumns = %d", last().ListColumns)
	}

	// Quick jump.
	m.showPage("jump")
	tt.Advance(1)
	if !tt.HasText("11 12 13 … 19 21 …") || !tt.HasText("81 个窗口") {
		t.Errorf("code examples missing: %q", tt.Texts())
	}
	m.quickKeys.Set("asdf")
	tt.Advance(1)
	if last().QuickKeys != "asdf" || !tt.HasText("aa as ad … af sa …") || !tt.HasText("16 个窗口") {
		t.Errorf("QuickKeys = %q", last().QuickKeys)
	}
	if err := tt.Click("输入完整编号后立即切换"); err != nil {
		t.Fatal(err)
	}
	if !last().QuickJumpSwitch {
		t.Error("QuickJumpSwitch not saved")
	}

	// General: login and permissions.
	m.showPage("general")
	tt.Advance(1)
	if err := tt.Click("登录时启动"); err != nil {
		t.Fatal(err)
	}
	if len(login) != 1 || !login[0] {
		t.Errorf("login changes = %v, want [true]", login)
	}
	if !tt.HasText("已授权") || !tt.HasText("未授权") {
		t.Errorf("permission states missing: %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read outside bindings at %v", u)
	}
}

// TestSettingsPagesRender renders every page; with CMDTAB_SHOT set it
// saves them to /tmp to look at.
func TestSettingsPagesRender(t *testing.T) {
	m := newSettingsModel(config.Defaults(), false, func(config.Settings) {}, func(bool) {})
	tt := ui.NewTester(m.view, 780, 580)
	for _, p := range settingsPages {
		m.showPage(p.id)
		tt.Advance(1)
		if !tt.HasText(p.title) {
			t.Errorf("page %s: title missing", p.id)
		}
		if os.Getenv("CMDTAB_SHOT") != "" {
			f, err := os.Create("/tmp/cmdtab-settings-" + p.id + ".png")
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, tt.Image())
			f.Close()
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read outside bindings at %v", u)
	}
}
