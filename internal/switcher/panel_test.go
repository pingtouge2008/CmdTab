package switcher

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"cmdtab/internal/windows"
)

func TestPanelViewShowsCardsAndClicks(t *testing.T) {
	var clicked uint32
	p := &Panel{
		cards:    ui.NewSignalFunc[[]*card](nil, func(a, b []*card) bool { return false }),
		lay:      ui.NewSignal(computeLayout(2, 160, windows.Rect{W: 1200, H: 800}, false)),
		selected: ui.NewSignal(uint32(2)),
		query:    ui.NewSignal(""),
		onClick:  func(id uint32) { clicked = id },
		thumbs:   map[uint32]cached{},
		icons:    map[int32]cached{},
	}
	tt := ui.NewTester(p.view, 800, 300)
	icon := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 8, 8)))
	p.cards.Set([]*card{
		{win: windows.Window{ID: 1, AppName: "终端", Title: "zsh", OnCurrentSpace: true}, icon: icon, thumb: ui.NewSignal[*ui.Bitmap](nil)},
		{win: windows.Window{ID: 2, AppName: "访达", Minimized: true}, thumb: ui.NewSignal(icon)},
	})
	tt.Advance(1)
	for _, want := range []string{"zsh", "访达", "最小化"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if err := tt.Click("zsh"); err != nil {
		t.Fatal(err)
	}
	if clicked != 1 {
		t.Errorf("clicked = %d, want 1", clicked)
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
