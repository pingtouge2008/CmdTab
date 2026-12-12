package switcher

import (
	"testing"

	"cmdtab/internal/windows"
)

func TestLayoutSingleRow(t *testing.T) {
	l := computeLayout(3, 200, thumbAR, windows.Rect{W: 1920, H: 1080}, false)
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
	l := computeLayout(60, 220, thumbAR, area, true)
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
	plain := computeLayout(2, 200, thumbAR, area, false)
	withBar := computeLayout(2, 200, thumbAR, area, true)
	if withBar.H != plain.H+headerH {
		t.Errorf("filter bar adds %d, want %d", withBar.H-plain.H, headerH)
	}
	if e := computeLayout(0, 200, thumbAR, area, true); e.W != emptyW || e.H <= headerH {
		t.Errorf("empty layout = %+v", e)
	}
}

func TestGridStep(t *testing.T) {
	// 7 cards in 3 columns:
	//   0 1 2
	//   3 4 5
	//   6
	cases := []struct{ sel, dir, want int }{
		{1, 1, 4}, {4, 1, 6}, // into the short last row: its last card
		{6, 1, 0}, {0, -1, 6}, {2, -1, 6}, {5, -1, 2},
	}
	for _, c := range cases {
		if got := gridStep(c.sel, 7, 3, c.dir); got != c.want {
			t.Errorf("gridStep(%d, 7, 3, %d) = %d, want %d", c.sel, c.dir, got, c.want)
		}
	}
	// One row: up and down act as previous and next.
	if got := gridStep(0, 3, 5, 1); got != 1 {
		t.Errorf("one row down = %d, want 1", got)
	}
	if got := gridStep(0, 3, 5, -1); got != 2 {
		t.Errorf("one row up = %d, want 2", got)
	}
}
