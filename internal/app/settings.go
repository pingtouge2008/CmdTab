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
	preview, mouseHover, login                               *ui.Signal[bool]
	order, style, titles, truncation, screen, cursor         *ui.Signal[string]
	delay, thumbW                                            *ui.Signal[float64]
	excluded, ignore, ignoreFullscreen                       *ui.Signal[string]

	onChange func(config.Settings)
	onLogin  func(bool)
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

var (
	settingsPage = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20, 24), s.Gap(16))
	sectionTitle = s.Of(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
	hintText     = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
)

// choice is a select over named options.
func choice(sig *ui.Signal[string], options ...[2]string) {
	values := make([]string, len(options))
	names := map[string]string{}
	for i, o := range options {
		values[i], names[o[0]] = o[0], o[1]
	}
	ui.SelectNamed(sig, values, func(v string) string { return names[v] })
}

func opt[T ~string](v T, name string) [2]string { return [2]string{string(v), name} }

func slider(v *ui.Signal[float64], lo, hi, step float64, unit string) {
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.StepSlider(v, lo, hi, step).Style(s.Width(200))
		ui.Text(func() string { return fmt.Sprintf("%.0f %s", v.Get(), unit) }).Style(hintText)
	})
}

func (m *settingsModel) shortcutSection(i int, title string) {
	sm := m.shortcuts[i]
	ui.Text(title).Style(sectionTitle)
	ui.Form(func() {
		ui.Field("启用", func() { ui.Switch(sm.enabled, fmt.Sprintf("启用快捷键 %d", i+1)) })
		ui.Field("按住", func() {
			choice(sm.hold, opt(config.HoldCommand, "⌘ Command"), opt(config.HoldOption, "⌥ Option"), opt(config.HoldControl, "⌃ Control"))
		})
		ui.Field("再按", func() {
			choice(sm.next, opt(config.NextTab, "Tab ⇥"), opt(config.NextGrave, "` （Tab 上方的键）"))
		})
		ui.Field("显示", func() {
			choice(sm.apps, opt(config.AppsAll, "所有应用的窗口"), opt(config.AppsActive, "当前应用的窗口"))
		})
		ui.Field("其他桌面", func() { ui.Switch(sm.allSpaces, fmt.Sprintf("快捷键 %d 包含其他桌面上的窗口", i+1)) })
		ui.Field("松开按键时", func() {
			choice(sm.onRelease, opt(config.ReleaseFocus, "切换到选中的窗口"), opt(config.ReleaseKeepOpen, "保持面板打开"))
		}).Description("保持打开时，用回车或单击切换，Esc 或点击面板外关闭")
	})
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
			m.shortcutSection(0, "快捷键 1（默认 ⌘Tab：所有窗口）")
			m.shortcutSection(1, "快捷键 2（默认 ⌥Tab：当前应用的窗口）")

			ui.Text("显示哪些窗口").Style(sectionTitle)
			ui.Form(func() {
				ui.Field("最小化", func() { ui.Switch(m.minimized, "显示已最小化的窗口") })
				ui.Field("隐藏的应用", func() { ui.Switch(m.hidden, "显示已隐藏（⌘H）应用的窗口") })
				ui.Field("全屏", func() { ui.Switch(m.fullscreen, "显示全屏的窗口") })
				ui.Field("无窗口的应用", func() { ui.Switch(m.windowless, "在末尾列出没有窗口的应用") }).
					Description("只用于显示所有应用的快捷键；选中后激活该应用")
				ui.Field("显示器", func() { ui.Switch(m.activeDisplay, "只显示面板所在显示器上的窗口") })
				ui.Field("排序", func() {
					choice(m.order, opt(config.OrderRecentlyUsed, "最近使用"), opt(config.OrderRecentlyCreated, "最近创建"), opt(config.OrderAlphabetical, "按应用名"))
				})
				ui.Field("排除的应用", func() {
					ui.TextInput(m.excluded).Placeholder("应用名或 Bundle ID，用逗号分隔").Style(s.Width(280))
				}).Description("例如：访达, com.apple.Terminal；以点结尾表示前缀，如 com.parallels.")
			})

			ui.Text("外观").Style(sectionTitle)
			ui.Form(func() {
				ui.Field("样式", func() {
					choice(m.style, opt(config.StyleThumbnails, "窗口缩略图"), opt(config.StyleAppIcons, "应用图标"), opt(config.StyleTitles, "标题列表"))
				})
				ui.Field("标题", func() {
					choice(m.titles, opt(config.TitlesWindow, "窗口标题"), opt(config.TitlesApp, "应用名"), opt(config.TitlesAppAndWindow, "应用名 — 窗口标题"))
				})
				ui.Field("标题过长时", func() {
					choice(m.truncation, opt(config.TruncateEnd, "截掉末尾"), opt(config.TruncateMiddle, "截掉中间"), opt(config.TruncateStart, "截掉开头"))
				})
				ui.Field("面板位置", func() {
					choice(m.screen, opt(config.ScreenMouse, "鼠标所在的显示器"), opt(config.ScreenActive, "当前窗口所在的显示器"), opt(config.ScreenMain, "主显示器"))
				})
				ui.Field("缩略图宽度", func() { slider(m.thumbW, 120, 400, 10, "pt") })
				ui.Field("出现延迟", func() { slider(m.delay, 0, 500, 10, "ms") }).
					Description("快速按下并松开快捷键时直接切到上一个窗口，不弹出面板")
				ui.Field("预览", func() { ui.Switch(m.preview, "在原位置预览选中的窗口") })
			})

			ui.Text("鼠标").Style(sectionTitle)
			ui.Form(func() {
				ui.Field("悬停选中", func() { ui.Switch(m.mouseHover, "鼠标悬停在窗口上时选中它") })
				ui.Field("光标跟随", func() {
					choice(m.cursor, opt(config.CursorNever, "不移动光标"), opt(config.CursorOtherScreen, "窗口在其他显示器时移过去"), opt(config.CursorAlways, "总是移到窗口中央"))
				})
			})

			ui.Text("例外").Style(sectionTitle)
			ui.Form(func() {
				ui.Field("不拦截快捷键", func() {
					ui.TextInput(m.ignore).Placeholder("应用名或 Bundle ID，用逗号分隔").Style(s.Width(280))
				}).Description("这些应用在前台时，快捷键留给应用自己")
				ui.Field("全屏时不拦截", func() {
					ui.TextInput(m.ignoreFullscreen).Placeholder("应用名或 Bundle ID，用逗号分隔").Style(s.Width(280))
				}).Description("远程桌面、虚拟机全屏时，快捷键交给远端系统")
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
		Height:    760,
		MinWidth:  480,
		MinHeight: 400,
		StateKey:  "settings",
		Content:   ui.View(m.view),
	})
	a.settingsWin.OnClosed(func() { a.settingsWin = nil })
	a.settingsWin.Focus()
	mygo.App.Focus()
}
