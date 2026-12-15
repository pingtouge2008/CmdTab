package switcher

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
	"cmdtab/internal/windows"
)

type panelLog struct {
	clicked, hovered, acted uint64
	act                     rune
}

func testPanel(l *panelLog) *Panel {
	return newPanel(
		func(k uint64) { l.clicked = k },
		func(k uint64) { l.hovered = k },
		func(k uint64, a rune) { l.acted, l.act = k, a },
	)
}

var testWindows = []windows.Window{
	{ID: 1, PID: 10, AppName: "终端", Title: "zsh", OnCurrentSpace: true},
	{ID: 2, PID: 20, AppName: "访达", Minimized: true},
	{PID: 30, AppName: "音乐", Windowless: true},
}

func fillPanel(p *Panel, style config.Style, hover bool, n int) {
	icon := image.NewRGBA(image.Rect(0, 0, 8, 8))
	w, ar := pictureSize(style, 160)
	lk := look{Style: style, Titles: config.TitlesWindow, Truncation: config.TruncateEnd, MouseHover: hover, Hints: actionHints()}
	p.fill(testWindows[:n], testWindows[1].Key(), computeLayout(n, w, ar, windows.Rect{W: 1200, H: 800}, false, 0), lk,
		map[int32]*image.RGBA{10: icon, 30: icon}, map[uint32]*image.RGBA{2: icon},
		assignCodes(testWindows[:n], []rune("123456789")), "")
}

func TestPanelViewShowsCardsAndClicks(t *testing.T) {
	var l panelLog
	p := testPanel(&l)
	tt := ui.NewTester(p.view, 900, 320)
	fillPanel(p, config.StyleThumbnails, false, 3)
	tt.Advance(1)
	for _, want := range []string{"zsh", "访达", "最小化", "音乐", "无窗口", "F1 关闭", "11", "12", "13"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if err := tt.Click("zsh"); err != nil {
		t.Fatal(err)
	}
	if l.clicked != 1 {
		t.Errorf("clicked = %d, want 1", l.clicked)
	}
	if l.hovered != 0 {
		t.Error("hover selects with MouseHover off")
	}
	p.query.Set("zzz")
	p.cards.Set(nil)
	tt.Advance(1)
	if !tt.HasText("zzz") || !tt.HasText("没有匹配的窗口") {
		t.Errorf("filter bar or empty state missing: %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read outside bindings at %v", u)
	}
}

func TestPanelHoverButtons(t *testing.T) {
	var l panelLog
	p := testPanel(&l)
	tt := ui.NewTester(p.view, 900, 320)
	fillPanel(p, config.StyleThumbnails, true, 3)
	tt.Advance(1)
	if _, ok := tt.AccessNamed("关闭窗口"); ok {
		t.Error("action buttons show before hovering")
	}
	if err := tt.Hover("zsh"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(1)
	if l.hovered != 1 {
		t.Errorf("hovered = %d, want 1", l.hovered)
	}
	if err := tt.Click("关闭窗口"); err != nil {
		t.Fatalf("%v; texts %q", err, tt.Texts())
	}
	if l.acted != 1 || l.act != hotkey.ActClose {
		t.Errorf("acted %d %q, want 1 'w'", l.acted, l.act)
	}
	if l.clicked != 0 {
		t.Error("the button's click reached the card")
	}
	if os.Getenv("CMDTAB_SHOT") != "" {
		savePNG(t, "/tmp/cmdtab-panel-hover.png", tt.Image())
	}
}

func TestPanelStyles(t *testing.T) {
	for _, style := range []config.Style{config.StyleAppIcons, config.StyleTitles} {
		var l panelLog
		p := testPanel(&l)
		tt := ui.NewTester(p.view, 900, 320)
		fillPanel(p, style, false, 3)
		tt.Advance(1)
		if !tt.HasText("zsh") || !tt.HasText("访达") {
			t.Errorf("%s: texts %q", style, tt.Texts())
		}
		if err := tt.Click("访达"); err != nil {
			t.Fatal(err)
		}
		if l.clicked != 2 {
			t.Errorf("%s: clicked = %d", style, l.clicked)
		}
		if u := tt.Untracked(); len(u) > 0 {
			t.Errorf("%s: signals read outside bindings at %v", style, u)
		}
		if os.Getenv("CMDTAB_SHOT") != "" {
			savePNG(t, "/tmp/cmdtab-panel-"+string(style)+".png", tt.Image())
		}
	}
}

func savePNG(t *testing.T, path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, img)
}

func TestPanelOneColumnScrollsToSelection(t *testing.T) {
	var l panelLog
	p := testPanel(&l)
	var ws []windows.Window
	for i := range 30 {
		ws = append(ws, windows.Window{ID: uint32(i + 1), PID: 10, AppName: "App", Title: "窗口 " + string(rune('A'+i)), OnCurrentSpace: true})
	}
	w, ar := pictureSize(config.StyleTitles, 220)
	lay := computeLayout(len(ws), w, ar, windows.Rect{W: 1200, H: 500}, false, 1)
	if !lay.Scroll || lay.Cols != 1 {
		t.Fatalf("layout = %+v", lay)
	}
	tt := ui.NewTester(p.view, float32(lay.W), float32(lay.H))
	lk := look{Style: config.StyleTitles, Titles: config.TitlesWindow, Truncation: config.TruncateEnd, Hints: actionHints()}
	p.fill(ws, ws[29].Key(), lay, lk, nil, nil, assignCodes(ws, []rune("123456789")), "")
	tt.Advance(1)
	tt.Frame()
	r, ok := tt.Find("窗口 " + string(rune('A'+29)))
	if !ok || r.Y < 0 || r.Y+r.H > float32(lay.H) {
		t.Errorf("the selected last row is at %+v (shown %v), panel %d high", r, ok, lay.H)
	}
	p.selected.Set(ws[0].Key())
	tt.Frame()
	if r, ok := tt.Find("窗口 A"); !ok || r.Y < 0 {
		t.Errorf("the first row is at %+v after selecting it", r)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read outside bindings at %v", u)
	}
	if os.Getenv("CMDTAB_SHOT") != "" {
		savePNG(t, "/tmp/cmdtab-panel-scroll.png", tt.Image())
	}
}

func TestPanelListAndPreview(t *testing.T) {
	var l panelLog
	p := testPanel(&l)
	var ws []windows.Window
	for i := range 6 {
		ws = append(ws, windows.Window{ID: uint32(i + 1), PID: 10, AppName: "终端", Title: "窗口 " + string(rune('A'+i)), OnCurrentSpace: true})
	}
	lay := computePreviewLayout(len(ws), windows.Rect{W: 1400, H: 800}, false)
	tt := ui.NewTester(p.view, float32(lay.W), float32(lay.H))
	shot := image.NewRGBA(image.Rect(0, 0, 160, 100))
	for i := 0; i < len(shot.Pix); i += 4 {
		shot.Pix[i], shot.Pix[i+1], shot.Pix[i+2], shot.Pix[i+3] = 0x30, 0x60, 0xa0, 0xff
	}
	lk := look{Style: config.StyleTitlesPreview, Titles: config.TitlesWindow, Truncation: config.TruncateEnd, Hints: actionHints()}
	p.fill(ws, ws[1].Key(), lay, lk, nil, map[uint32]*image.RGBA{2: shot}, assignCodes(ws, []rune("123456789")), "")
	tt.Advance(1)
	if !tt.HasText("终端 — 窗口 B") || !tt.HasText("窗口 F") {
		t.Errorf("list or caption missing: %q", tt.Texts())
	}
	p.selected.Set(ws[3].Key())
	tt.Frame()
	if !tt.HasText("终端 — 窗口 D") {
		t.Errorf("the caption did not follow the selection: %q", tt.Texts())
	}
	p.bigKey.Set(ws[3].Key())
	p.big.Set(ui.NewBitmap(shot))
	tt.Frame()
	if err := tt.Click("窗口 E"); err != nil {
		t.Fatal(err)
	}
	if l.clicked != 5 {
		t.Errorf("clicked %d, want 5", l.clicked)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read outside bindings at %v", u)
	}
	if os.Getenv("CMDTAB_SHOT") != "" {
		savePNG(t, "/tmp/cmdtab-panel-preview.png", tt.Image())
	}
}

// A long list: the preview stands as tall as it, no empty space under it.
func TestPanelListAndPreviewTall(t *testing.T) {
	var l panelLog
	p := testPanel(&l)
	var ws []windows.Window
	for i := range 30 {
		ws = append(ws, windows.Window{ID: uint32(i + 1), PID: 10, AppName: "终端", Title: fmt.Sprintf("窗口 %d", i+1), OnCurrentSpace: true})
	}
	lay := computePreviewLayout(len(ws), windows.Rect{W: 1728, H: 1080}, false)
	tt := ui.NewTester(p.view, float32(lay.W), float32(lay.H))
	shot := image.NewRGBA(image.Rect(0, 0, 1600, 1000))
	for i := 0; i < len(shot.Pix); i += 4 {
		shot.Pix[i], shot.Pix[i+1], shot.Pix[i+2], shot.Pix[i+3] = 0x30, 0x60, 0xa0, 0xff
	}
	lk := look{Style: config.StyleTitlesPreview, Titles: config.TitlesWindow, Truncation: config.TruncateEnd, Hints: actionHints()}
	p.fill(ws, ws[1].Key(), lay, lk, nil, map[uint32]*image.RGBA{2: shot}, nil, "")
	tt.Advance(1)
	if !tt.HasText("终端 — 窗口 2") {
		t.Errorf("caption missing: %q", tt.Texts())
	}
	if os.Getenv("CMDTAB_SHOT") != "" {
		savePNG(t, "/tmp/cmdtab-panel-preview-tall.png", tt.Image())
	}
}
