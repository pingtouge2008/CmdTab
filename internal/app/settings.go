package app

import (
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/egoist/mygo/plugins/permissionflow"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
	"cmdtab/internal/switcher"
)

// shortcutModel holds one shortcut's settings in signals.
type shortcutModel struct {
	enabled, allSpaces *ui.Signal[bool]
	mods               *ui.Signal[[]config.Mod]
	key                *ui.Signal[int]
	keyName            *ui.Signal[string]
	apps, onRelease    *ui.Signal[string]
	// recording is set while the next key pressed records the shortcut.
	recording *ui.Signal[bool]
}

func newShortcutModel(sc config.Shortcut) *shortcutModel {
	return &shortcutModel{
		enabled:   ui.NewSignal(sc.Enabled),
		allSpaces: ui.NewSignal(sc.AllSpaces),
		mods:      ui.NewSignalFunc(sc.Mods, slices.Equal[[]config.Mod]),
		key:       ui.NewSignal(sc.Key),
		keyName:   ui.NewSignal(sc.KeyName),
		apps:      ui.NewSignal(string(sc.Apps)),
		onRelease: ui.NewSignal(string(sc.OnRelease)),
		recording: ui.NewSignal(false),
	}
}

func (m *shortcutModel) read() config.Shortcut {
	return config.Shortcut{
		Enabled:   m.enabled.Get(),
		Mods:      m.mods.Get(),
		Key:       m.key.Get(),
		KeyName:   m.keyName.Get(),
		Apps:      config.Apps(m.apps.Get()),
		AllSpaces: m.allSpaces.Get(),
		OnRelease: config.Release(m.onRelease.Get()),
	}
}

// settingsModel holds the settings window's state in signals.
type settingsModel struct {
	shortcuts *ui.Signal[[]*shortcutModel]

	minimized, hidden, fullscreen, windowless, activeDisplay *ui.Signal[bool]
	preview, mouseHover, login, quickJump, quickJumpSwitch   *ui.Signal[bool]
	pinyin, pinyinFuzzy                                      *ui.Signal[bool]
	mouseScroll, rememberSearches, minimizedLast             *ui.Signal[bool]
	order, theme, style, titles, truncation, screen, cursor  *ui.Signal[string]
	listColumns, quickKeys                                   *ui.Signal[string]
	delay, thumbW                                            *ui.Signal[float64]
	excluded, ignore, ignoreFullscreen                       *ui.Signal[string]

	onChange func(config.Settings)
	onLogin  func(bool)
	env      settingsEnv
	// showPage turns the window to a page; set by view.
	showPage func(id string)
}

// settingsEnv is what the settings window asks of the system; nil
// functions, as in tests, do nothing.
type settingsEnv struct {
	// permissions reports the Accessibility and Screen Recording permissions.
	permissions func() (accessibility, screenRecording bool)
	// openPermission opens System Settings at a permission.
	openPermission func(screenRecording bool)
	openURL        func(url string)
	// record calls done, on the main thread, with the next shortcut
	// pressed, or key -1 when cancelled; stopRecord stops waiting.
	record     func(done func(mods []config.Mod, key int, name string))
	stopRecord func()
}

func shortcutModels(scs []config.Shortcut) []*shortcutModel {
	out := make([]*shortcutModel, len(scs))
	for i, sc := range scs {
		out[i] = newShortcutModel(sc)
	}
	return out
}

func (m *settingsModel) readShortcuts() []config.Shortcut {
	var out []config.Shortcut
	for _, sm := range m.shortcuts.Get() {
		out = append(out, sm.read())
	}
	return out
}

// startRecording waits for the next shortcut pressed, for sm.
func (m *settingsModel) startRecording(sm *shortcutModel) {
	for _, o := range m.shortcuts.Peek() {
		o.recording.Set(false)
	}
	if m.env.record == nil {
		return
	}
	sm.recording.Set(true)
	m.env.record(func(mods []config.Mod, key int, name string) {
		if !sm.recording.Peek() {
			return
		}
		sm.recording.Set(false)
		if key < 0 {
			return // cancelled
		}
		sm.mods.Set(mods)
		sm.key.Set(key)
		sm.keyName.Set(name)
		sm.enabled.Set(true)
	})
}

func (m *settingsModel) stopRecording() {
	for _, o := range m.shortcuts.Peek() {
		o.recording.Set(false)
	}
	if m.env.stopRecord != nil {
		m.env.stopRecord()
	}
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func joinList(l []string) string { return strings.Join(l, ", ") }

func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '，' || r == '\n' })
}

func newSettingsModel(st config.Settings, login bool, onChange func(config.Settings), onLogin func(bool)) *settingsModel {
	st.Normalize()
	return &settingsModel{
		shortcuts:        ui.NewSignalFunc(shortcutModels(st.Shortcuts), func(a, b []*shortcutModel) bool { return false }),
		minimized:        ui.NewSignal(st.IncludeMinimized),
		hidden:           ui.NewSignal(st.IncludeHidden),
		fullscreen:       ui.NewSignal(st.IncludeFullscreen),
		windowless:       ui.NewSignal(st.WindowlessApps),
		activeDisplay:    ui.NewSignal(st.ActiveDisplayOnly),
		preview:          ui.NewSignal(st.PreviewSelected),
		mouseHover:       ui.NewSignal(st.MouseHover),
		mouseScroll:      ui.NewSignal(st.MouseScroll),
		rememberSearches: ui.NewSignal(st.RememberSearches),
		minimizedLast:    ui.NewSignal(st.MinimizedLast),
		login:            ui.NewSignal(login),
		quickJump:        ui.NewSignal(st.QuickJump),
		pinyin:           ui.NewSignal(st.PinyinSearch),
		pinyinFuzzy:      ui.NewSignal(st.PinyinFuzzy),
		quickJumpSwitch:  ui.NewSignal(st.QuickJumpSwitch),
		quickKeys:        ui.NewSignal(st.QuickKeys),
		listColumns:      ui.NewSignal(strconv.Itoa(st.ListColumns)),
		order:            ui.NewSignal(string(st.Order)),
		style:            ui.NewSignal(string(st.Style)),
		theme:            ui.NewSignal(string(st.Theme)),
		titles:           ui.NewSignal(string(st.Titles)),
		truncation:       ui.NewSignal(string(st.Truncation)),
		screen:           ui.NewSignal(string(st.Screen)),
		cursor:           ui.NewSignal(string(st.CursorFollow)),
		delay:            ui.NewSignal(float64(st.ShowDelayMs)),
		thumbW:           ui.NewSignal(float64(st.ThumbnailWidth)),
		excluded:         ui.NewSignal(joinList(st.ExcludedApps)),
		ignore:           ui.NewSignal(joinList(st.IgnoreApps)),
		ignoreFullscreen: ui.NewSignal(joinList(st.IgnoreAppsFullscreen)),
		onChange:         onChange,
		onLogin:          onLogin,
	}
}

// read returns the settings the signals hold, following them when called
// in a binding.
func (m *settingsModel) read() config.Settings {
	st := config.Settings{
		Shortcuts:            m.readShortcuts(),
		IncludeMinimized:     m.minimized.Get(),
		IncludeHidden:        m.hidden.Get(),
		IncludeFullscreen:    m.fullscreen.Get(),
		WindowlessApps:       m.windowless.Get(),
		ActiveDisplayOnly:    m.activeDisplay.Get(),
		Order:                config.Order(m.order.Get()),
		Theme:                config.Theme(m.theme.Get()),
		Style:                config.Style(m.style.Get()),
		ListColumns:          atoi(m.listColumns.Get()),
		QuickJump:            m.quickJump.Get(),
		PinyinSearch:         m.pinyin.Get(),
		PinyinFuzzy:          m.pinyinFuzzy.Get(),
		QuickKeys:            m.quickKeys.Get(),
		QuickJumpSwitch:      m.quickJumpSwitch.Get(),
		Titles:               config.Titles(m.titles.Get()),
		Truncation:           config.Truncation(m.truncation.Get()),
		Screen:               config.Screen(m.screen.Get()),
		ShowDelayMs:          int(m.delay.Get()),
		ThumbnailWidth:       int(m.thumbW.Get()),
		MouseHover:           m.mouseHover.Get(),
		MouseScroll:          m.mouseScroll.Get(),
		RememberSearches:     m.rememberSearches.Get(),
		MinimizedLast:        m.minimizedLast.Get(),
		CursorFollow:         config.CursorFollow(m.cursor.Get()),
		PreviewSelected:      m.preview.Get(),
		ExcludedApps:         splitList(m.excluded.Get()),
		IgnoreApps:           splitList(m.ignore.Get()),
		IgnoreAppsFullscreen: splitList(m.ignoreFullscreen.Get()),
	}
	st.Normalize()
	return st
}

func (a *App) showSettings() {
	if a.settingsWin != nil && !a.settingsWin.IsDestroyed() {
		a.settingsWin.Show()
		a.settingsWin.Focus()
		mygo.App.Focus()
		return
	}
	m := newSettingsModel(a.settings, mygo.App.OpenAtLogin(), a.apply, func(on bool) {
		if err := mygo.App.SetOpenAtLogin(on); err != nil {
			log.Print("open at login: ", err)
		}
	})
	m.env = settingsEnv{
		permissions: func() (bool, bool) { return accessibilityTrusted(), screenCaptureAllowed() },
		openPermission: func(screen bool) {
			p := permissionflow.Accessibility
			if screen {
				p = permissionflow.ScreenRecording
			}
			go permissionflow.OpenSettings(p)
		},
		openURL: func(url string) { mygo.Shell.OpenExternal(url) },
		record: func(done func([]config.Mod, int, string)) {
			w := a.settingsWin
			// The event tap takes the key, as ⌘Tab never reaches the window.
			a.machine.Record(func(flags uint64, key int) {
				name := ""
				if key >= 0 {
					name = hotkey.KeyName(key, hotkey.Translate)
				}
				if w != nil {
					go w.Update(func() { done(switcher.FlagMods(flags), key, name) })
				}
			})
		},
		stopRecord: func() { a.machine.Record(nil) },
	}
	a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
		Title:     "CmdTab 设置",
		Width:     780,
		Height:    580,
		MinWidth:  660,
		MinHeight: 420,
		StateKey:  "settings-v2", // v2: the sidebar layout wants a wider window
		Content:   ui.View(m.view),
	})
	a.settingsWin.OnClosed(func() {
		a.machine.Record(nil)
		a.settingsWin = nil
	})
	a.settingsWin.Focus()
	mygo.App.Focus()
}
