package switcher

import (
	"testing"

	"cmdtab/internal/windows"
)

func TestLayoutSingleRow(t *testing.T) {
	l := computeLayout(3, 200, thumbAR, windows.Rect{W: 1920, H: 1080}, false, 0)
	if l.Cols != 3 || l.Rows != 1 || l.ThumbW != 200 {
		t.Fatalf("layout = %+v", l)
	}
	want := 3*int(cardW(200)) + 2*cardGap + 2*outerPad
	if l.W != want {
		t.Errorf("W = %d, want %d", l.W, want)
	}
}

func TestLayoutWrapsAndShrinks(t *testing.T) {
	area := windows.Rect{W: 1440, H: 900}
	l := computeLayout(60, 220, thumbAR, area, true, 0)
	if l.Rows < 2 {
		t.Errorf("60 windows on one row: %+v", l)
	}
	if l.ThumbW >= 220 {
		t.Errorf("thumbnails did not shrink: %+v", l)
	}
	if float64(l.W) > area.W || float64(l.H) > area.H {
		t.Errorf("panel %dx%d larger than %vx%v", l.W, l.H, area.W, area.H)
	}
}

func TestStep(t *testing.T) {
	cases := []struct{ sel, n, by, want int }{
		{0, 3, 1, 1}, {2, 3, 1, 0}, {0, 3, -1, 2}, {1, 1, 1, 0}, {0, 0, 1, 0},
	}
	for _, c := range cases {
		if got := step(c.sel, c.n, c.by); got != c.want {
			t.Errorf("step(%d,%d,%d) = %d, want %d", c.sel, c.n, c.by, got, c.want)
		}
	}
}

func TestLayoutHeaderAndEmpty(t *testing.T) {
	area := windows.Rect{W: 1920, H: 1080}
	plain := computeLayout(2, 200, thumbAR, area, false, 0)
	withBar := computeLayout(2, 200, thumbAR, area, true, 0)
	if withBar.H != plain.H+headerH {
		t.Errorf("filter bar adds %d, want %d", withBar.H-plain.H, headerH)
	}
	if e := computeLayout(0, 200, thumbAR, area, true, 0); e.W != emptyW || e.H <= headerH {
		t.Errorf("empty layout = %+v", e)
	}
}

func TestGridStep(t *testing.T) {
	// 7 cards in 3 columns, the short last row centered:
	//   0 1 2
	//   3 4 5
	//     6
	cases := []struct{ sel, dir, want int }{
		{1, 1, 4}, {4, 1, 6}, {3, 1, 6}, {5, 1, 6},
		{6, 1, 1}, {6, -1, 4}, {0, -1, 6}, {5, -1, 2},
	}
	for _, c := range cases {
		if got := gridStep(c.sel, 7, 3, c.dir); got != c.want {
			t.Errorf("gridStep(%d, 7, 3, %d) = %d, want %d", c.sel, c.dir, got, c.want)
		}
	}
	// 12 cards in 8 columns: the last row's 4 cards sit under columns 2-5.
	cases = []struct{ sel, dir, want int }{
		{1, 1, 8}, {0, 1, 8}, {2, 1, 8}, {3, 1, 9}, {5, 1, 11}, {7, 1, 11},
		{8, -1, 2}, {9, -1, 3}, {11, -1, 5}, {9, 1, 3},
	}
	for _, c := range cases {
		if got := gridStep(c.sel, 12, 8, c.dir); got != c.want {
			t.Errorf("gridStep(%d, 12, 8, %d) = %d, want %d", c.sel, c.dir, got, c.want)
		}
	}
	// A half-column offset (3 cards under 8): ties go to the left card.
	if got := gridStep(4, 11, 8, 1); got != 9 {
		t.Errorf("gridStep(4, 11, 8, 1) = %d, want 9", got)
	}
	// One row: up and down act as previous and next.
	if got := gridStep(0, 3, 5, 1); got != 1 {
		t.Errorf("one row down = %d, want 1", got)
	}
	if got := gridStep(0, 3, 5, -1); got != 2 {
		t.Errorf("one row up = %d, want 2", got)
	}
	// One column: up and down go through the list.
	if got := gridStep(2, 5, 1, 1); got != 3 {
		t.Errorf("one column down = %d, want 3", got)
	}
}

func TestLayoutFixedColumnsScroll(t *testing.T) {
	area := windows.Rect{W: 1920, H: 1000}
	l := computeLayout(60, 300, 0, area, false, 1)
	if l.Cols != 1 || l.Rows != 60 || !l.Scroll || l.H != 850 {
		t.Errorf("one column of 60 = %+v", l)
	}
	if l := computeLayout(5, 300, 0, area, false, 3); l.Cols != 3 || l.Rows != 2 || l.Scroll {
		t.Errorf("three columns of 5 = %+v", l)
	}
	if l := computeLayout(60, 300, 0, area, false, 0); l.Cols < 2 {
		t.Errorf("adaptive titles use %d columns", l.Cols)
	}
}

func TestPreviewLayout(t *testing.T) {
	area := windows.Rect{W: 1920, H: 1000}
	l := computePreviewLayout(5, area, false)
	if l.Cols != 1 || l.PreviewW != maxPreviewW || l.PreviewH != maxPreviewW*thumbAR || l.Scroll {
		t.Errorf("5 rows = %+v", l)
	}
	if l.W > int(area.W) || l.H > int(area.H*0.85) {
		t.Errorf("too big: %dx%d", l.W, l.H)
	}
	l = computePreviewLayout(60, area, true)
	if !l.Scroll || l.H != 850 {
		t.Errorf("60 rows = %+v", l)
	}
	// Beside a long list the preview grows as tall: no empty space under it.
	top := float32(footerH + headerH)
	if got, want := l.PreviewH+previewCaption, float32(850)-top-2*outerPad; got < want-1 {
		t.Errorf("60 rows: preview and caption %v tall, beside %v of list", got, want)
	}
	if l.W > int(area.W) {
		t.Errorf("60 rows: too wide, %d", l.W)
	}
	small := computePreviewLayout(5, windows.Rect{W: 1280, H: 700}, false)
	if small.PreviewH > 700*0.85 || small.W > 1280 {
		t.Errorf("small screen = %+v", small)
	}
}
