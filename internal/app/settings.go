package app

import (
	"fmt"
	"log"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"cmdtab/internal/config"
)

// settingsModel holds the settings window's state in signals.
type settingsModel struct {
	cmdTab, optTab, optAllSpaces, minimized, hidden, activeDisplay *ui.Signal[bool]
	login                                                          *ui.Signal[bool]
	scope                                                          *ui.Signal[string]
	delay, thumbW                                                  *ui.Signal[float64]
	excluded                                                       *ui.Signal[string]

	onChange func(config.Settings)
	onLogin  func(bool)
}

func newSettingsModel(st config.Settings, login bool, onChange func(config.Settings), onLogin func(bool)) *settingsModel {
	return &settingsModel{
		cmdTab:        ui.NewSignal(st.CmdTabEnabled),
		optTab:        ui.NewSignal(st.OptTabEnabled),
		optAllSpaces:  ui.NewSignal(st.OptTabAllSpaces),
		minimized:     ui.NewSignal(st.IncludeMinimized),
		hidden:        ui.NewSignal(st.IncludeHidden),
		activeDisplay: ui.NewSignal(st.ActiveDisplayOnly),
		login:         ui.NewSignal(login),
		scope:         ui.NewSignal(string(st.CmdTabScope)),
		delay:         ui.NewSignal(float64(st.ShowDelayMs)),
		thumbW:        ui.NewSignal(float64(st.ThumbnailWidth)),
		excluded:      ui.NewSignal(strings.Join(st.ExcludedApps, ", ")),
		onChange:      onChange,
		onLogin:       onLogin,
	}
}

// read returns the settings the signals hold, following them when called
// in a binding.
func (m *settingsModel) read() config.Settings {
	st := config.Settings{
		CmdTabEnabled:     m.cmdTab.Get(),
		CmdTabScope:       config.Scope(m.scope.Get()),
		OptTabEnabled:     m.optTab.Get(),
		OptTabAllSpaces:   m.optAllSpaces.Get(),
		IncludeMinimized:  m.minimized.Get(),
		IncludeHidden:     m.hidden.Get(),
		ActiveDisplayOnly: m.activeDisplay.Get(),
		ShowDelayMs:       int(m.delay.Get()),
		ThumbnailWidth:    int(m.thumbW.Get()),
		ExcludedApps: strings.FieldsFunc(m.excluded.Get(), func(r rune) bool {
			return r == ',' || r == '，' || r == '\n'
		}),
	}
	st.Normalize()
	return st
}

var (
	settingsPage = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20, 24), s.Gap(16))
	sectionTitle = s.Of(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
	hintText     = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
)

var scopeNames = map[string]string{
	string(config.ScopeAllSpaces):    "所有桌面",
	string(config.ScopeCurrentSpace): "仅当前桌面",
}

func (m *settingsModel) view() {
	first := true
	ui.Effect(func() {
		st := m.read()
		if first { // the settings the window opened with
			first = false
			return
		}
		m.onChange(st)
	})
	loginSet := false
	ui.Watch(m.login.Get, func(v, _ bool) {
		if loginSet { // not the value the window opened with
			m.onLogin(v)
		}
		loginSet = true
	})

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(settingsPage).Children(func() {
			ui.Text("⌘Tab：所有窗口").Style(sectionTitle)
			ui.Form(func() {
				ui.Field("启用", func() { ui.Switch(m.cmdTab, "按 ⌘Tab 预览并切换窗口") })
				ui.Field("窗口范围", func() {
					ui.SelectNamed(m.scope, []string{string(config.ScopeAllSpaces), string(config.ScopeCurrentSpace)},
						func(v string) string { return scopeNames[v] })
				})
			})

			ui.Text("⌥Tab：当前应用的窗口").Style(sectionTitle)
			ui.Form(func() {
				ui.Field("启用", func() { ui.Switch(m.optTab, "按 ⌥Tab 在同一应用的窗口间切换") })
				ui.Field("其他桌面", func() { ui.Switch(m.optAllSpaces, "包含其他桌面上的窗口") })
			})

			ui.Text("显示哪些窗口").Style(sectionTitle)
			ui.Form(func() {
				ui.Field("最小化", func() { ui.Switch(m.minimized, "显示已最小化的窗口") })
				ui.Field("隐藏的应用", func() { ui.Switch(m.hidden, "显示已隐藏（⌘H）应用的窗口") })
				ui.Field("显示器", func() { ui.Switch(m.activeDisplay, "只显示鼠标所在显示器上的窗口") })
				ui.Field("排除的应用", func() {
					ui.TextInput(m.excluded).Placeholder("应用名或 Bundle ID，用逗号分隔").Style(s.Width(280))
				}).Description("例如：访达, com.apple.Terminal")
			})

			ui.Text("外观").Style(sectionTitle)
			ui.Form(func() {
				ui.Field("缩略图宽度", func() {
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.StepSlider(m.thumbW, 120, 400, 10).Style(s.Width(200))
						ui.Text(func() string { return fmt.Sprintf("%.0f pt", m.thumbW.Get()) }).Style(hintText)
					})
				})
				ui.Field("出现延迟", func() {
					ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.StepSlider(m.delay, 0, 500, 10).Style(s.Width(200))
						ui.Text(func() string { return fmt.Sprintf("%.0f ms", m.delay.Get()) }).Style(hintText)
					})
				}).Description("快速按下并松开 ⌘Tab 时直接切到上一个窗口，不弹出面板")
			})

			ui.Text("通用").Style(sectionTitle)
			ui.Form(func() {
				ui.Field("登录时启动", func() { ui.Switch(m.login, "登录 macOS 时自动打开 CmdTab") })
			})
		})
	})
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
	a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
		Title:     "CmdTab 设置",
		Width:     560,
		Height:    640,
		MinWidth:  480,
		MinHeight: 400,
		StateKey:  "settings",
		Content:   ui.View(m.view),
	})
	a.settingsWin.OnClosed(func() { a.settingsWin = nil })
	a.settingsWin.Focus()
	mygo.App.Focus()
}
