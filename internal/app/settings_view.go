package app

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
	"cmdtab/internal/switcher"
)

// The settings window: a sidebar of pages, each a column of grouped rows
// as in System Settings.

var (
	pageStyle    = s.Of(s.Width(s.Fill), s.PaddingX(28), s.PaddingTop(24), s.PaddingBottom(32), s.Gap(22))
	pageTitle    = s.Of(s.FontSize(20), s.FontWeight(s.Bold))
	pageSubtitle = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	groupCaption = s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.PaddingX(4))
	groupBox     = s.Of(s.Width(s.Fill), s.Radius(10), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface.Alpha(0.55)))
	rowStyle    = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Center), s.Gap(16), s.PaddingX(14), s.PaddingY(11))
	rowTitle    = s.Of(s.FontSize(13))
	rowDesc     = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	dividerLine = s.Of(s.Height(1), s.Width(s.Fill), s.Background(s.Palette.Border))
	hintText    = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	keycap      = s.Of(s.PaddingX(7), s.Height(22), s.MinWidth(22), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background), s.FontSize(12), s.FontWeight(s.Medium))
	controlW  = s.Width(210)
	statusDot = s.Of(s.Width(8), s.Height(8), s.Radius(4))
	styleTile = s.Of(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(6), s.Gap(8), s.Radius(10), s.Align(s.Center), s.BorderWidth(2),
		s.BorderColor(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	styleTileOn = s.Of(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.08)))
	sketchBox   = s.Of(s.Background(s.Palette.TextMuted.Alpha(0.35)), s.Radius(3))
)

func icon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	icKeyboard   = icon(`<rect x="2" y="5" width="20" height="14" rx="2"/><path d="M6 9h.01M10 9h.01M14 9h.01M18 9h.01M6 13h.01M18 13h.01M8 16h8"/>`)
	icWindows    = icon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/>`)
	icAppearance = icon(`<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>`)
	icHash       = icon(`<path d="M4 9h16M4 15h16M10 3 8 21M16 3l-2 18"/>`)
	icMouse      = icon(`<rect x="6" y="3" width="12" height="18" rx="6"/><path d="M12 7v4"/>`)
	icShield     = icon(`<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>`)
	icGear       = icon(`<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/>`)
)

// settingsPages are the sidebar's pages, in order.
var settingsPages = []struct {
	id, title string
	icon      *ui.SVG
}{
	{"shortcuts", "快捷键", icKeyboard},
	{"windows", "窗口", icWindows},
	{"appearance", "外观", icAppearance},
	{"jump", "快速跳转", icHash},
	{"mouse", "鼠标", icMouse},
	{"exceptions", "例外", icShield},
	{"general", "通用", icGear},
}

// choice is a select over named options.
func choice(sig *ui.Signal[string], options ...[2]string) {
	values := make([]string, len(options))
	names := map[string]string{}
	for i, o := range options {
		values[i], names[o[0]] = o[0], o[1]
	}
	ui.SelectNamed(sig, values, func(v string) string { return names[v] }).Style(controlW)
}

func opt[T ~string](v T, name string) [2]string { return [2]string{string(v), name} }

func slider(v *ui.Signal[float64], lo, hi, step float64, unit string) {
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.StepSlider(v, lo, hi, step).Style(s.Width(160))
		ui.Text(func() string { return fmt.Sprintf("%.0f %s", v.Get(), unit) }).Style(hintText, s.Width(48))
	})
}

// divider is the line between two rows, indented as their text.
func divider() {
	ui.Box().Style(s.Width(s.Fill), s.PaddingLeft(14)).Children(func() { ui.Box().Style(dividerLine) })
}

// group is a captioned box of rows, divided by lines.
type group struct{ rows int }

func section(caption string, fn func(g *group)) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if caption != "" {
			ui.Text(caption).Style(groupCaption)
		}
		ui.Column().Style(groupBox).Children(func() { fn(&group{}) })
	})
}

// row adds a row titled title, described by desc, with control at its end.
func (g *group) row(title, desc string, control func()) {
	if g.rows > 0 {
		divider()
	}
	g.rows++
	ui.Row().Style(rowStyle).Children(func() {
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(3)).Children(func() {
			ui.Text(title).Style(rowTitle)
			if desc != "" {
				ui.Text(desc).Style(rowDesc)
			}
		})
		if control != nil {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(8)).Children(control)
		}
	})
}

// toggle adds a row with a switch, which assistive technology (and the
// tests) know by the row's title.
func (g *group) toggle(title, desc string, on *ui.Signal[bool]) {
	g.row(title, desc, func() { ui.Switch(on, "").Label(title) })
}

func keys(caps ...string) {
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		for _, c := range caps {
			if c == "+" || c == "/" {
				ui.Text(c).Style(hintText)
				continue
			}
			ui.Box().Style(keycap).Children(func() { ui.Text(c) })
		}
	})
}

func page(title, subtitle string, fn func()) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(pageStyle).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text(title).Style(pageTitle)
				if subtitle != "" {
					ui.Text(subtitle).Style(pageSubtitle)
				}
			})
			fn()
		})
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

	current := ui.NewSignal("shortcuts")
	m.showPage = func(id string) { current.Set(id) }
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Sidebar(current, func() {
			for _, p := range settingsPages {
				ui.SidebarItem(p.id, p.icon, p.title)
			}
		}).Style(s.Width(180), s.Height(s.Fill), s.PaddingTop(12))
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))
		ui.Box().Style(s.Grow(1), s.Shrink(1), s.Height(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				switch current.Get() {
				case "shortcuts":
					m.shortcutsPage()
				case "windows":
					m.windowsPage()
				case "appearance":
					m.appearancePage()
				case "jump":
					m.jumpPage()
				case "mouse":
					m.mousePage()
				case "exceptions":
					m.exceptionsPage()
				default:
					m.generalPage()
				}
			})
		})
	})
}

func (m *settingsModel) shortcutsPage() {
	page("快捷键", "每个快捷键决定显示哪些窗口：按住修饰键，再按一次按键打开面板，继续按选下一个。", func() {
		ui.Dynamic(func() {
			list := m.shortcuts.Get()
			for i, sm := range list {
				section(fmt.Sprintf("快捷键 %d", i+1), func(g *group) {
					m.shortcutHeader(i, sm, len(list) > 1)
					g.rows = 1 // the rows below draw their dividers
					g.row("显示", "", func() {
						choice(sm.apps, opt(config.AppsAll, "所有应用的窗口"), opt(config.AppsActive, "当前应用的窗口"))
					})
					g.toggle(fmt.Sprintf("快捷键 %d 包含其他桌面", i+1), "列出其他桌面（Space）上的窗口", sm.allSpaces)
					g.row("松开修饰键时", "保持打开时，用回车或单击切换，Esc 或点击面板外关闭", func() {
						choice(sm.onRelease, opt(config.ReleaseFocus, "切换到选中的窗口"), opt(config.ReleaseKeepOpen, "保持面板打开"))
					})
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
			ui.Button("＋ 添加快捷键").OnClick(func() {
				sm := newShortcutModel(config.NewShortcut())
				m.shortcuts.Set(append(m.shortcuts.Peek(), sm))
				m.startRecording(sm)
			})
		})
		section("面板中的按键", func(g *group) {
			g.row("下一个 / 上一个", "", func() { keys("Tab", "/", "→"); ui.Text("  ").Style(hintText); keys("⇧", "+", "Tab", "/", "←") })
			g.row("上一行 / 下一行", "移到上下行中位置最近的窗口", func() { keys("↑", "/", "↓") })
			g.row("过滤窗口", "直接输入文字，匹配标题、应用名、Bundle ID 和拼音", func() { keys("A", "…", "Z") })
			g.row("快速跳转", "输入窗口上的两位编号", func() { keys("1", "1") })
			g.row("关闭 / 最小化 / 隐藏 / 全屏 / 退出", "笔记本上如果 F 键是亮度、音量等功能，按住 fn 再按", func() { keys("F1", "F2", "F3", "F4", "F5") })
			g.row("切换 / 取消", "Esc 先清空过滤文字", func() { keys("Return", "/", "Esc") })
		})
	})
}

// shortcutHeader shows the shortcut as key caps, with buttons to record
// it again and delete it, beside its switch.
func (m *settingsModel) shortcutHeader(i int, sm *shortcutModel, deletable bool) {
	ui.Row().Style(rowStyle, s.PaddingY(14)).Children(func() {
		ui.Row().Style(s.Grow(1), s.Shrink(1), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Dynamic(func() {
				switch {
				case sm.recording.Get():
					ui.Text(recordPrompt).Style(rowTitle, s.TextColor(s.Palette.Accent))
				case sm.key.Get() < 0:
					ui.Text("未设置").Style(rowTitle, s.TextColor(s.Palette.TextMuted))
				default:
					caps := hotkey.ModNames(switcher.ModFlags(sm.mods.Get()))
					keys(append(append(caps, "+"), sm.keyName.Get())...)
				}
			})
		})
		ui.Show(sm.recording, func() {
			ui.Button("取消").OnClick(func() { m.stopRecording() })
		}, func() {
			ui.Button("录制").Label(fmt.Sprintf("录制快捷键 %d", i+1)).OnClick(func() { m.startRecording(sm) })
		})
		if deletable {
			ui.Button("删除").Label(fmt.Sprintf("删除快捷键 %d", i+1)).OnClick(func() {
				if sm.recording.Peek() {
					m.stopRecording()
				}
				m.shortcuts.Set(slices.DeleteFunc(slices.Clone(m.shortcuts.Peek()), func(o *shortcutModel) bool { return o == sm }))
			})
		}
		ui.Switch(sm.enabled, "").Label(fmt.Sprintf("启用快捷键 %d", i+1))
	})
}

// recordPrompt asks for a shortcut to record.
var recordPrompt = func() string {
	if onMac {
		return "请按下组合键…（至少含 ⌘ ⌥ ⌃ 之一，Esc 取消）"
	}
	return "请按下组合键…（至少含 Ctrl、Alt、Win 之一，Esc 取消）"
}()

func (m *settingsModel) windowsPage() {
	page("窗口", "面板里列出哪些窗口，以及它们的顺序。", func() {
		section("包含", func(g *group) {
			g.toggle("最小化的窗口", "", m.minimized)
			g.toggle("隐藏应用的窗口", "按 ⌘H 隐藏的应用", m.hidden)
			g.toggle("全屏的窗口", "", m.fullscreen)
			g.toggle("没有窗口的应用", "列在末尾，选中后激活该应用；只用于显示所有应用的快捷键", m.windowless)
			g.toggle("只显示面板所在显示器的窗口", "多显示器时有用", m.activeDisplay)
		})
		section("搜索", func(g *group) {
			g.toggle("拼音搜索", "中文标题和应用名可以用拼音过滤：输入 zd 或 zhongduan 找到“终端”", m.pinyin)
			ui.Show(m.pinyin, func() {
				divider()
				g.rows = 1
				g.toggle("模糊音", "z/zh、c/ch、s/sh、n/l、an/ang、en/eng、in/ing 视为相同", m.pinyinFuzzy)
			})
			g.toggle("记住搜索选择", "输入同样的内容时，把上次切换到的窗口排在最前", m.rememberSearches)
		})
		section("排序", func(g *group) {
			g.row("顺序", "", func() {
				choice(m.order, opt(config.OrderRecentlyUsed, "最近使用"), opt(config.OrderRecentlyCreated, "最近创建"), opt(config.OrderAlphabetical, "按应用名"))
			})
			g.toggle("最小化和隐藏的窗口排在最后", "", m.minimizedLast)
		})
		section("排除", func(g *group) {
			g.row("排除的应用", "应用名或 Bundle ID，用逗号分隔；以点结尾表示前缀，如 com.parallels.", nil)
			ui.Box().Style(s.PaddingX(14), s.PaddingBottom(12), s.Width(s.Fill)).Children(func() {
				ui.TextInput(m.excluded).Placeholder("例如：访达, com.apple.Terminal").Style(s.Width(s.Fill))
			})
		})
	})
}

// styleTiles picks the panel's style from sketches of it.
func (m *settingsModel) styleTiles() {
	sketch := func(st config.Style) {
		ui.Box().Style(s.Width(s.Fill), s.MaxWidth(100), s.Height(60), s.Radius(6), s.Background(s.Palette.Background),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(6), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			switch st {
			case config.StyleThumbnails:
				ui.Row().Style(s.Gap(4), s.Justify(s.Center)).Children(func() {
					for range 3 {
						ui.Column().Style(s.Gap(3)).Children(func() {
							ui.Box().Style(sketchBox, s.Width(17), s.Height(14))
							ui.Box().Style(sketchBox, s.Width(12), s.Height(3))
						})
					}
				})
			case config.StyleAppIcons:
				ui.Row().Style(s.Gap(4), s.Justify(s.Center)).Children(func() {
					for range 4 {
						ui.Box().Style(sketchBox, s.Width(11), s.Height(11), s.Radius(3))
					}
				})
			case config.StyleTitlesPreview:
				ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						for i := range 4 {
							ui.Box().Style(sketchBox, s.Width(float32(20-i*3)), s.Height(4))
						}
					})
					ui.Box().Style(sketchBox, s.Width(30), s.Height(24))
				})
			default:
				ui.Column().Style(s.Gap(4)).Children(func() {
					for i := range 4 {
						ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
							ui.Box().Style(sketchBox, s.Width(7), s.Height(7), s.Radius(2))
							ui.Box().Style(sketchBox, s.Width(float32(44-i*7)), s.Height(4))
						})
					}
				})
			}
		})
	}
	ui.Row().Style(s.Gap(6), s.Padding(10), s.Width(s.Fill)).Children(func() {
		for _, o := range [][2]string{
			opt(config.StyleThumbnails, "窗口缩略图"), opt(config.StyleAppIcons, "应用图标"), opt(config.StyleTitles, "标题列表"),
			opt(config.StyleTitlesPreview, "列表 + 预览"),
		} {
			v := o[0]
			ui.Column().Style(styleTile, s.Dynamic(func() s.Attr {
				if m.style.Get() == v {
					return styleTileOn
				}
				return s.Attr{}
			})).Label(o[1]).OnClick(func() { m.style.Set(v) }).Children(func() {
				sketch(config.Style(v))
				ui.Text(o[1]).Style(s.FontSize(12))
			})
		}
	})
}

func (m *settingsModel) appearancePage() {
	page("外观", "面板的样式、标题和出现的位置。", func() {
		section("主题", func(g *group) {
			g.row("外观", "面板和设置窗口的颜色", func() {
				choice(m.theme, opt(config.ThemeSystem, "跟随系统"), opt(config.ThemeLight, "浅色"), opt(config.ThemeDark, "深色"))
			})
		})
		section("样式", func(g *group) {
			m.styleTiles()
			ui.Show(func() bool { return config.Style(m.style.Get()) == config.StyleTitles }, func() {
				divider()
				g.rows = 1
				g.row("列数", "窗口太多时列表可以滚动", func() {
					choice(m.listColumns, [2]string{"1", "1 列"}, [2]string{"2", "2 列"}, [2]string{"3", "3 列"},
						[2]string{"4", "4 列"}, [2]string{"0", "自适应"})
				})
			})
		})
		section("标题", func(g *group) {
			g.row("显示", "", func() {
				choice(m.titles, opt(config.TitlesWindow, "窗口标题"), opt(config.TitlesApp, "应用名"), opt(config.TitlesAppAndWindow, "应用名 — 窗口标题"))
			})
			g.row("过长时", "", func() {
				choice(m.truncation, opt(config.TruncateEnd, "截掉末尾"), opt(config.TruncateMiddle, "截掉中间"), opt(config.TruncateStart, "截掉开头"))
			})
		})
		section("面板", func(g *group) {
			g.row("位置", "", func() {
				choice(m.screen, opt(config.ScreenMouse, "鼠标所在的显示器"), opt(config.ScreenActive, "当前窗口所在的显示器"), opt(config.ScreenMain, "主显示器"))
			})
			g.row("大小", "缩略图的宽度；图标和列表按比例缩放", func() { slider(m.thumbW, 120, 400, 10, "pt") })
			g.row("出现延迟", "快速按下松开时直接切到上一个窗口，不弹出面板", func() { slider(m.delay, 0, 500, 10, "ms") })
			if onMac { // Windows has no full-size preview
				g.toggle("预览选中的窗口", "在窗口原来的位置显示它的大图", m.preview)
			}
		})
	})
}

// codeExamples shows the first codes the keys make: "11 12 … 19 21 …".
func codeExamples(keys string) string {
	rs := config.QuickKeyRunes(keys)
	if len(rs) < 2 {
		rs = config.QuickKeyRunes(config.DefaultQuickKeys)
	}
	n := len(rs)
	code := func(i int) string { return string(rs[i/n]) + string(rs[i%n]) }
	return fmt.Sprintf("%s %s %s … %s %s …", code(0), code(1), code(2), code(n-1), code(n))
}

func (m *settingsModel) jumpPage() {
	page("快速跳转", "每个窗口显示一个两位编号；面板打开时输入编号就能选中它。", func() {
		section("", func(g *group) {
			g.toggle("显示窗口编号", "编号和标题过滤可以同时使用：输入 11 时，标题里含 11 的窗口也会列出", m.quickJump)
		})
		ui.Show(m.quickJump, func() {
			section("编号", func(g *group) {
				g.row("编号用的键", "两位编号由这些键组合而成，默认 123456789", func() {
					ui.TextInput(m.quickKeys).Placeholder(config.DefaultQuickKeys).Style(controlW)
				})
				g.row("窗口编号", "从第 1 个窗口起依次编号", func() {
					ui.Text(func() string { return codeExamples(m.quickKeys.Get()) }).Style(rowTitle, s.FontWeight(s.Medium))
				})
				g.row("最多", "N 个键组成 N² 个编号", func() {
					ui.Text(func() string {
						n := max(len(config.QuickKeyRunes(m.quickKeys.Get())), 2)
						if len(config.QuickKeyRunes(m.quickKeys.Get())) < 2 {
							n = len(config.DefaultQuickKeys)
						}
						return fmt.Sprintf("%d 个窗口", n*n)
					}).Style(rowTitle)
				})
				g.toggle("输入完整编号后立即切换", "关闭时只选中窗口，松开修饰键或按回车再切换", m.quickJumpSwitch)
			})
		})
	})
}

func (m *settingsModel) mousePage() {
	page("鼠标", "", func() {
		section("", func(g *group) {
			g.toggle("悬停时选中", "鼠标停在窗口上时选中它", m.mouseHover)
			g.toggle("滚动切换选中", "面板显示时，滚动鼠标滚轮或在触控板上双指滑动来移动选中", m.mouseScroll)
			g.row("切换后移动光标", "", func() {
				choice(m.cursor, opt(config.CursorNever, "不移动"), opt(config.CursorOtherScreen, "窗口在其他显示器时"), opt(config.CursorAlways, "总是移到窗口中央"))
			})
		})
		section("卡片按钮", func(g *group) {
			g.row("关闭、最小化、退出", "鼠标移到卡片上时出现在右上角", nil)
		})
	})
}

func (m *settingsModel) exceptionsPage() {
	page("例外", "在这些应用里，快捷键留给应用自己，CmdTab 不拦截。", func() {
		input := func(g *group, title, desc string, v *ui.Signal[string]) {
			g.row(title, desc, nil)
			ui.Box().Style(s.PaddingX(14), s.PaddingBottom(12), s.Width(s.Fill)).Children(func() {
				ui.TextInput(v).Placeholder("应用名或 Bundle ID，用逗号分隔").Style(s.Width(s.Fill))
			})
		}
		section("", func(g *group) {
			input(g, "始终不拦截", "这些应用在前台时", m.ignore)
		})
		section("", func(g *group) {
			input(g, "全屏时不拦截", "远程桌面、虚拟机全屏时，快捷键交给远端系统", m.ignoreFullscreen)
		})
	})
}

func (m *settingsModel) generalPage() {
	page("通用", "", func() {
		section("", func(g *group) {
			g.toggle("登录时启动", "登录系统时自动打开 CmdTab", m.login)
		})
		if onMac {
			m.permissionsSection()
		}
		section("关于", func(g *group) {
			g.row("CmdTab", "用纯 Go 和 MyGo 写成的窗口切换器", func() {
				ui.Button("GitHub").OnClick(func() {
					if m.env.openURL != nil {
						m.env.openURL("https://github.com/pingtouge2008/CmdTab")
					}
				})
			})
		})
	})
}

// permissionsSection shows whether macOS granted the permissions.
func (m *settingsModel) permissionsSection() {
	section("权限", func(g *group) {
		ax, screen := false, false
		if m.env.permissions != nil {
			ax, screen = m.env.permissions()
		}
		perm := func(title, desc string, granted, isScreen bool) {
			g.row(title, desc, func() {
				color, text := s.Palette.Danger, "未授权"
				if granted {
					color, text = s.Palette.Success, "已授权"
				}
				ui.Box().Style(statusDot, s.Background(color))
				ui.Text(text).Style(hintText)
				ui.Button("打开设置").OnClick(func() {
					if m.env.openPermission != nil {
						m.env.openPermission(isScreen)
					}
				})
			})
		}
		perm("辅助功能", "拦截快捷键、聚焦窗口，必需", ax, false)
		perm("屏幕录制", "生成窗口缩略图和预览", screen, true)
	})
}
