package switcher

import (
	"image"
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
	"cmdtab/internal/windows"
)

// card is one window in the panel.
type card struct {
	win     windows.Window
	key     uint64
	code    string // the quick jump code, "" for none
	icon    *ui.Bitmap
	thumb   *ui.Signal[*ui.Bitmap]
	hovered *ui.Signal[bool]
}

// cached keeps a bitmap with the image it was made from, so an unchanged
// picture isn't uploaded again.
type cached struct {
	img *image.RGBA
	bmp *ui.Bitmap
}

// Panel is the floating window showing the cards. Its methods may be
// called from any goroutine.
type Panel struct {
	win      *mygo.Window
	cards    *ui.Signal[[]*card]
	lay      *ui.Signal[layout]
	look     *ui.Signal[look]
	selected *ui.Signal[uint64]
	query    *ui.Signal[string]
	// big is a large picture of window bigKey, for the titles and preview
	// style.
	big    *ui.Signal[*ui.Bitmap]
	bigKey *ui.Signal[uint64]

	// Called on the main thread with the card's window key.
	onClick  func(key uint64)
	onHover  func(key uint64)
	onAction func(key uint64, act rune)

	// Main thread only.
	thumbs map[uint32]cached
	icons  map[int32]cached
}

var (
	cardBase = s.Of(s.Padding(cardPad), s.Gap(innerGap), s.Radius(10), s.Align(s.Center),
		s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.6))))
	rowBase      = s.Of(s.Direction(s.Horizontal), s.Padding(cardPad), s.Gap(8), s.Radius(8), s.Align(s.Center), s.Height(titleH+2*cardPad), s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.6))))
	cardSelected = s.Of(s.Background(s.Palette.Accent.Alpha(0.45)), s.Hover(s.Background(s.Palette.Accent.Alpha(0.55))))
	titleText    = s.Of(s.SingleLine(true), s.FontSize(12), s.Grow(1), s.Shrink(1))
	centerTitle  = s.Of(s.SingleLine(true), s.FontSize(12), s.Shrink(1), s.TextAlign(s.Center))
	smallIcon    = s.Of(s.Width(18), s.Height(18), s.NoShrink(true))
	// The theme's muted gray vanishes on the HUD material: dim the text color instead.
	badgeText = s.Of(s.FontSize(10), s.TextColor(s.Palette.Text), s.Opacity(0.6), s.NoShrink(true))
	filterBar = s.Of(s.Direction(s.Horizontal), s.Height(headerH), s.Width(s.Fill), s.Align(s.Center),
		s.Gap(8), s.PaddingX(outerPad+4), s.PaddingTop(10))
	filterText = s.Of(s.FontSize(15), s.FontWeight(s.Medium), s.SingleLine(true), s.Grow(1), s.Shrink(1))
	filterHint = s.Of(s.FontSize(11), s.TextColor(s.Palette.Text), s.Opacity(0.6), s.NoShrink(true))
	emptyText  = s.Of(s.TextColor(s.Palette.Text), s.Opacity(0.7), s.FontSize(13))
	footer     = s.Of(s.Height(footerH), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.PaddingBottom(6))
	footerText = s.Of(s.FontSize(10), s.TextColor(s.Palette.Text), s.Opacity(0.5), s.SingleLine(true))
	codeBase   = s.Of(s.PaddingX(5), s.Height(18), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
		s.FontSize(11), s.FontWeight(s.Bold), s.NoShrink(true),
		s.Background(s.Palette.Background.Alpha(0.85)), s.TextColor(s.Palette.Text))
	codeTyped = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	actionBtn = s.Of(s.Width(20), s.Height(20), s.Radius(10), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Palette.Background.Alpha(0.85)), s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

func svg(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	searchIcon   = svg(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`)
	closeIcon    = svg(`<path d="M18 6 6 18M6 6l12 12"/>`)
	minimizeIcon = svg(`<path d="M5 12h14"/>`)
	quitIcon     = svg(`<path d="M12 2v10"/><path d="M18.4 6.6a9 9 0 1 1-12.77.04"/>`)
)

func newPanel(onClick, onHover func(key uint64), onAction func(key uint64, act rune)) *Panel {
	return &Panel{
		cards:    ui.NewSignalFunc[[]*card](nil, func(a, b []*card) bool { return false }),
		lay:      ui.NewSignal(layout{}),
		look:     ui.NewSignal(look{Style: config.StyleThumbnails}),
		selected: ui.NewSignal(uint64(0)),
		query:    ui.NewSignal(""),
		big:      ui.NewSignal[*ui.Bitmap](nil),
		bigKey:   ui.NewSignal(uint64(0)),
		onClick:  onClick,
		onHover:  onHover,
		onAction: onAction,
		thumbs:   map[uint32]cached{},
		icons:    map[int32]cached{},
	}
}

// NewPanel makes the panel, whose window comes when it first shows; the
// callbacks run on the main thread with the key of the window the user
// clicked, pointed at or acted on.
func NewPanel(onClick, onHover func(key uint64), onAction func(key uint64, act rune)) *Panel {
	return newPanel(onClick, onHover, onAction)
}

// newWindow makes the panel's window, hidden, at x, y and w x h.
func (p *Panel) newWindow(x, y, w, h int) *mygo.Window {
	return mygo.NewWindow(mygo.WindowOptions{
		Title:         "CmdTab",
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Vibrancy:      panelMaterial(),
		CornerRadius:  18,
		Position:      &mygo.Point{X: x, Y: y},
		Width:         w,
		Height:        h,
		DisableResize: true,
		DisableFocus:  true,
		AlwaysOnTop:   true,
		Content:       ui.View(p.view),
	})
}

// filterHintText names the keys that edit the filter.
var filterHintText = func() string {
	if hotkey.OnWindows {
		return "Backspace 删除  Esc 清除"
	}
	return "⌫ 删除  Esc 清除"
}()

// panelMaterial is the dark HUD material in a dark appearance and the
// light popover one otherwise: the HUD stays dark in a light appearance.
func panelMaterial() mygo.Vibrancy {
	if mygo.Theme.IsDark() {
		return mygo.VibrancyHUD
	}
	return mygo.VibrancyPopover
}

func (p *Panel) view() {
	c := ui.Current()
	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(s.Palette.Background.Alpha(0.94))
	}))
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Show(func() bool { return p.query.Get() != "" }, func() {
			ui.Row().Style(filterBar).Children(func() {
				ui.Icon(searchIcon).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text), s.Opacity(0.8))
				ui.Text(p.query).Style(filterText)
				ui.Text(filterHintText).Style(filterHint)
			})
		})
		ui.Dynamic(func() {
			lay := p.lay.Get()
			lk := p.look.Get()
			cards := p.cards.Get()
			if len(cards) == 0 {
				ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("没有匹配的窗口").Style(emptyText)
				})
				return
			}
			if lk.Style == config.StyleTitlesPreview {
				p.listAndPreview(cards, lay, lk)
				ui.Box().Style(footer).Children(func() {
					ui.Text(lk.Hints).Style(footerText)
				})
				return
			}
			grid := func() {
				ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Wrap(true), s.Justify(s.Center),
					s.AlignContent(s.Center), s.Gap(cardGap), s.PaddingX(outerPad), s.PaddingY(outerPad/2)).Children(func() {
					for _, cd := range cards {
						p.card(cd, lay, lk)
					}
				})
			}
			if lay.Scroll {
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Shrink(1), s.MarginTop(outerPad/2)).Children(grid)
			} else {
				ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.PaddingTop(outerPad/2)).Children(grid)
			}
			ui.Box().Style(footer).Children(func() {
				ui.Text(lk.Hints).Style(footerText)
			})
		})
	})
}

// listAndPreview shows the title rows on the left and the selected window,
// large, on the right.
func (p *Panel) listAndPreview(cards []*card, lay layout, lk look) {
	ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Shrink(1), s.Align(s.Start), s.Gap(previewGap), s.PaddingX(outerPad), s.PaddingTop(outerPad)).Children(func() {
		list := func() {
			ui.Column().Style(s.Width(cardW(lay.ThumbW)), s.Gap(cardGap)).Children(func() {
				for _, cd := range cards {
					p.card(cd, lay, lk)
				}
			})
		}
		if lay.Scroll {
			ui.ScrollView().Style(s.Width(cardW(lay.ThumbW)), s.Height(s.Fill), s.NoShrink(true)).Children(list)
		} else {
			ui.Box().Style(s.NoShrink(true)).Children(list)
		}
		// The selected card, followed as the selection moves.
		selected := ui.NewMemo(func() *card {
			key := p.selected.Get()
			for _, cd := range p.cards.Get() {
				if cd.key == key {
					return cd
				}
			}
			return nil
		})
		ui.Column().Style(s.Width(lay.PreviewW), s.Gap(8), s.NoShrink(true)).Children(func() {
			ui.Box().Style(s.Width(lay.PreviewW), s.Height(lay.PreviewH), s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Palette.Text.Alpha(0.06))).Children(func() {
				// The large picture once it is taken, the thumbnail before.
				pic := func() *ui.Bitmap {
					cd := selected.Get()
					if cd == nil {
						return nil
					}
					if p.bigKey.Get() == cd.key {
						if b := p.big.Get(); b != nil {
							return b
						}
					}
					return cd.thumb.Get()
				}
				ui.Show(func() bool { return pic() != nil }, func() {
					ui.Image(func() ui.ImageSource { return pic() }).Fit(ui.Contain).
						Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(6))
				}, func() {
					ui.Dynamic(func() {
						if cd := selected.Get(); cd != nil && cd.icon != nil {
							side := min(lay.PreviewH*0.4, 128)
							ui.Image(cd.icon).Style(s.Width(side), s.Height(side))
						}
					})
				})
			})
			ui.Text(func() string {
				cd := selected.Get()
				if cd == nil {
					return ""
				}
				if b := badge(cd.win); b != "" {
					return cd.win.Caption(config.TitlesAppAndWindow) + "  ·  " + b
				}
				return cd.win.Caption(config.TitlesAppAndWindow)
			}).Style(s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true), s.Width(s.Fill), s.TextAlign(s.Center))
		})
	})
}

// SetBig shows img as the large picture of window key, when it is the one
// selected.
func (p *Panel) SetBig(key uint64, img *image.RGBA) {
	p.update(func() {
		var b *ui.Bitmap
		if img != nil {
			b = leanBitmap(img)
		}
		p.bigKey.Set(key)
		p.big.Set(b)
	})
}

func (p *Panel) actions(cd *card) {
	button := func(icon *ui.SVG, label string, act rune) {
		ui.Box().Style(actionBtn).Label(label).OnClick(func() { p.onAction(cd.key, act) }).Children(func() {
			ui.Icon(icon).Style(s.Width(11), s.Height(11))
		})
	}
	if !cd.win.Windowless {
		button(closeIcon, "关闭窗口", hotkey.ActClose)
		button(minimizeIcon, "最小化", hotkey.ActMinimize)
	}
	button(quitIcon, "退出应用", hotkey.ActQuit)
}

// codeBadge shows the card's quick jump code, lit while what is typed
// starts it.
func (p *Panel) codeBadge(code string) {
	if code == "" {
		return
	}
	ui.Box().Style(codeBase, s.Dynamic(func() s.Attr {
		if q := strings.ToLower(p.query.Get()); q != "" && strings.HasPrefix(code, q) {
			return codeTyped
		}
		return s.Attr{}
	})).Children(func() { ui.Text(code) })
}

func badge(w windows.Window) string {
	switch {
	case w.Windowless:
		return "无窗口"
	case w.Minimized:
		return "最小化"
	case w.AppHidden:
		return "已隐藏"
	case w.FullScreen:
		return "全屏"
	case !w.OnCurrentSpace:
		return "其他桌面"
	}
	return ""
}

func (p *Panel) card(cd *card, lay layout, lk look) {
	key := cd.key
	tag := badge(cd.win)
	caption := cd.win.Caption(lk.Titles)
	selectedStyle := s.Dynamic(func() s.Attr {
		if p.selected.Get() == key {
			return cardSelected
		}
		return s.Attr{}
	})
	hover := func(in bool) {
		cd.hovered.Set(in)
		if in && lk.MouseHover {
			p.onHover(key)
		}
	}
	label := cd.win.AppName + " — " + cd.win.Label()
	var el ui.Element
	// Keep the selection in view when the cards scroll; Watch also runs
	// now, for the card selected as the panel opens.
	if lay.Scroll {
		ui.Watch(p.selected.Get, func(v, _ uint64) {
			if v == key {
				el.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
			}
		})
	}

	if lk.Style == config.StyleTitles || lk.Style == config.StyleTitlesPreview {
		textW := lay.ThumbW - 18 - 8 - 2*cardPad
		if cd.code != "" {
			textW -= 30
		}
		if tag != "" {
			textW -= 50
		}
		ui.Row().Style(rowBase, s.Width(cardW(lay.ThumbW)), selectedStyle).OnClick(func() { p.onClick(key) }).
			OnHover(hover).Label(label).Ref(&el).Children(func() {
			p.codeBadge(cd.code)
			if cd.icon != nil {
				ui.Image(cd.icon).Style(smallIcon)
			} else {
				ui.Box().Style(smallIcon)
			}
			ui.Text(truncate(caption, textUnits(textW), lk.Truncation)).Style(titleText)
			ui.Show(func() bool { return cd.hovered.Get() }, func() {
				ui.Row().Style(s.Gap(4), s.NoShrink(true)).Children(func() { p.actions(cd) })
			}, func() {
				if tag != "" {
					ui.Text(tag).Style(badgeText)
				}
			})
		})
		return
	}

	icons := lk.Style == config.StyleAppIcons
	ui.Column().Style(cardBase, s.Width(cardW(lay.ThumbW)), selectedStyle).OnClick(func() { p.onClick(key) }).
		OnHover(hover).Label(label).Ref(&el).Children(func() {
		ui.Box().Style(s.Width(lay.ThumbW), s.Height(lay.ThumbH), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			bigIcon := func() {
				if cd.icon != nil {
					side := min(lay.ThumbH*0.6, 96)
					if icons {
						side = lay.ThumbH * 0.9
					}
					ui.Image(cd.icon).Style(s.Width(side), s.Height(side))
				}
			}
			if icons {
				bigIcon()
			} else {
				ui.Show(func() bool { return cd.thumb.Get() != nil }, func() {
					ui.Image(func() ui.ImageSource { return cd.thumb.Get() }).Fit(ui.Contain).
						Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(4))
				}, bigIcon)
			}
			if cd.code != "" {
				ui.Box().Style(s.Position(s.Absolute), s.Top(2), s.Left(2)).Children(func() { p.codeBadge(cd.code) })
			}
			ui.Show(func() bool { return cd.hovered.Get() }, func() {
				ui.Row().Style(s.Position(s.Absolute), s.Top(2), s.Right(2), s.Gap(4)).Children(func() { p.actions(cd) })
			})
		})
		if icons {
			ui.Text(truncate(caption, textUnits(lay.ThumbW), lk.Truncation)).Style(centerTitle)
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
			textW := lay.ThumbW - 24
			if cd.icon != nil {
				ui.Image(cd.icon).Style(smallIcon)
			}
			if tag != "" {
				textW -= 50
			}
			ui.Text(truncate(caption, textUnits(textW), lk.Truncation)).Style(titleText)
			if tag != "" {
				ui.Text(tag).Style(badgeText)
			}
		})
	})
}

func bitmap[K comparable](cache map[K]cached, key K, img *image.RGBA) *ui.Bitmap {
	if img == nil {
		return nil
	}
	if c, ok := cache[key]; ok && c.img == img {
		return c.bmp
	}
	b := leanBitmap(img)
	cache[key] = cached{img, b}
	return b
}

// leanBitmap converts img for the GPU without keeping a CPU copy of its
// pixels: the bitmap converts img again if it needs them, so img must stay
// as it is. One copy fewer of each picture; main thread only.
func leanBitmap(img *image.RGBA) *ui.Bitmap {
	b := ui.NewBitmap(img)
	b.ReleasePixels()
	return b
}

// Show fills the panel with ws, filtered by query, selects sel and shows it
// centered in area. It returns where the panel is.
func (p *Panel) Show(ws []windows.Window, sel uint64, lay layout, lk look, area windows.Rect,
	icons map[int32]*image.RGBA, thumbs map[uint32]*image.RGBA, codes map[uint64]string, query string) windows.Rect {
	x, y := int(area.X)+(int(area.W)-lay.W)/2, int(area.Y)+(int(area.H)-lay.H)/2
	if p.win == nil {
		// A new window, made in place and filled first, draws one frame
		// as it shows: each frame drawn back to back costs a buffer as
		// large as the panel.
		t0 := time.Now()
		mygo.RunOnMain(func() { p.fill(ws, sel, lay, lk, icons, thumbs, codes, query) })
		p.win = p.newWindow(x, y, lay.W, lay.H)
		p.win.ShowInactive()
		if debug {
			log.Printf("switcher: panel window made in %v", time.Since(t0))
		}
	} else {
		p.win.Update(func() { p.fill(ws, sel, lay, lk, icons, thumbs, codes, query) })
		p.win.SetSize(lay.W, lay.H)
		p.win.SetPosition(x, y)
		p.win.ShowInactive()
	}
	return windows.Rect{X: float64(x), Y: float64(y), W: float64(lay.W), H: float64(lay.H)}
}

// fill sets the panel's signals; main thread only.
func (p *Panel) fill(ws []windows.Window, sel uint64, lay layout, lk look,
	icons map[int32]*image.RGBA, thumbs map[uint32]*image.RGBA, codes map[uint64]string, query string) {
	cards := make([]*card, len(ws))
	alive := map[uint32]bool{}
	for i, w := range ws {
		alive[w.ID] = true
		var thumb *ui.Bitmap
		if !w.Windowless {
			thumb = bitmap(p.thumbs, w.ID, thumbs[w.ID])
		}
		cards[i] = &card{
			win:     w,
			key:     w.Key(),
			code:    codes[w.Key()],
			icon:    bitmap(p.icons, w.PID, icons[w.PID]),
			thumb:   ui.NewSignal(thumb),
			hovered: ui.NewSignal(false),
		}
	}
	for id := range p.thumbs {
		if !alive[id] {
			delete(p.thumbs, id)
		}
	}
	p.lay.Set(lay)
	p.look.Set(lk)
	p.cards.Set(cards)
	p.selected.Set(sel)
	p.query.Set(query)
}

// Raise puts the panel in front of the other CmdTab windows.
func (p *Panel) Raise() {
	if p.win != nil {
		p.win.ShowInactive()
	}
}

// update runs fn on the main thread when the window is there: without
// it, the next Show sets everything.
func (p *Panel) update(fn func()) {
	if p.win != nil {
		p.win.Update(fn)
	}
}

// Select highlights window key.
func (p *Panel) Select(key uint64) { p.update(func() { p.selected.Set(key) }) }

// SetThumbs shows new pictures of windows, by ID, in one frame.
func (p *Panel) SetThumbs(imgs map[uint32]*image.RGBA) {
	p.update(func() {
		for _, cd := range p.cards.Peek() {
			if img, ok := imgs[cd.win.ID]; ok && !cd.win.Windowless {
				cd.thumb.Set(bitmap(p.thumbs, cd.win.ID, img))
			}
		}
	})
}

// Hide closes the panel's window, letting go of all it holds for drawing:
// its frames, each as large as the panel (some 20 MB for a large one on a
// Retina display), and the GPU's copies of the pictures. The next Show
// makes a new window, in some 20 ms.
func (p *Panel) Hide() {
	if p.win == nil {
		return
	}
	win := p.win
	p.win = nil
	win.Hide()
	win.Update(func() {
		p.cards.Set(nil)
		p.big.Set(nil)
		p.bigKey.Set(0)
		clear(p.thumbs)
		clear(p.icons)
	})
	win.Destroy()
}
