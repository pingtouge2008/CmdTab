package app

import (
	"log"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/egoist/mygo/plugins/permissionflow"

	"cmdtab/internal/config"
	"cmdtab/internal/darwin"
)

// shortcutModel holds one shortcut's settings in signals.
type shortcutModel struct {
	enabled, allSpaces          *ui.Signal[bool]
	hold, next, apps, onRelease *ui.Signal[string]
}

func newShortcutModel(sc config.Shortcut) shortcutModel {
	return shortcutModel{
		enabled:   ui.NewSignal(sc.Enabled),
		allSpaces: ui.NewSignal(sc.AllSpaces),
		hold:      ui.NewSignal(string(sc.Hold)),
		next:      ui.NewSignal(string(sc.Next)),
		apps:      ui.NewSignal(string(sc.Apps)),
		onRelease: ui.NewSignal(string(sc.OnRelease)),
	}
}

func (m shortcutModel) read() config.Shortcut {
	return config.Shortcut{
		Enabled:   m.enabled.Get(),
		Hold:      config.Hold(m.hold.Get()),
		Next:      config.NextKey(m.next.Get()),
		Apps:      config.Apps(m.apps.Get()),
		AllSpaces: m.allSpaces.Get(),
		OnRelease: config.Release(m.onRelease.Get()),
	}
}

// settingsModel holds the settings window's state in signals.
type settingsModel struct {
	shortcuts [2]shortcutModel

	minimized, hidden, fullscreen, windowless, activeDisplay *ui.Signal[bool]
	preview, mouseHover, login, quickJump, quickJumpSwitch   *ui.Signal[bool]
	order, style, titles, truncation, screen, cursor         *ui.Signal[string]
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
		shortcuts:        [2]shortcutModel{newShortcutModel(st.Shortcuts[0]), newShortcutModel(st.Shortcuts[1])},
		minimized:        ui.NewSignal(st.IncludeMinimized),
		hidden:           ui.NewSignal(st.IncludeHidden),
		fullscreen:       ui.NewSignal(st.IncludeFullscreen),
		windowless:       ui.NewSignal(st.WindowlessApps),
		activeDisplay:    ui.NewSignal(st.ActiveDisplayOnly),
		preview:          ui.NewSignal(st.PreviewSelected),
		mouseHover:       ui.NewSignal(st.MouseHover),
		login:            ui.NewSignal(login),
		quickJump:        ui.NewSignal(st.QuickJump),
		quickJumpSwitch:  ui.NewSignal(st.QuickJumpSwitch),
		quickKeys:        ui.NewSignal(st.QuickKeys),
		listColumns:      ui.NewSignal(strconv.Itoa(st.ListColumns)),
		order:            ui.NewSignal(string(st.Order)),
		style:            ui.NewSignal(string(st.Style)),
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
		Shortcuts:            []config.Shortcut{m.shortcuts[0].read(), m.shortcuts[1].read()},
		IncludeMinimized:     m.minimized.Get(),
		IncludeHidden:        m.hidden.Get(),
		IncludeFullscreen:    m.fullscreen.Get(),
		WindowlessApps:       m.windowless.Get(),
		ActiveDisplayOnly:    m.activeDisplay.Get(),
		Order:                config.Order(m.order.Get()),
		Style:                config.Style(m.style.Get()),
		ListColumns:          atoi(m.listColumns.Get()),
		QuickJump:            m.quickJump.Get(),
		QuickKeys:            m.quickKeys.Get(),
		QuickJumpSwitch:      m.quickJumpSwitch.Get(),
		Titles:               config.Titles(m.titles.Get()),
		Truncation:           config.Truncation(m.truncation.Get()),
		Screen:               config.Screen(m.screen.Get()),
		ShowDelayMs:          int(m.delay.Get()),
		ThumbnailWidth:       int(m.thumbW.Get()),
		MouseHover:           m.mouseHover.Get(),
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
		permissions: func() (bool, bool) { return darwin.AccessibilityTrusted(), darwin.ScreenCaptureAllowed() },
		openPermission: func(screen bool) {
			p := permissionflow.Accessibility
			if screen {
				p = permissionflow.ScreenRecording
			}
			go permissionflow.OpenSettings(p)
		},
		openURL: func(url string) { mygo.Shell.OpenExternal(url) },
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
	a.settingsWin.OnClosed(func() { a.settingsWin = nil })
	a.settingsWin.Focus()
	mygo.App.Focus()
}
