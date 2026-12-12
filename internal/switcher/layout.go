package switcher

import (
	"math"

	"cmdtab/internal/windows"
)

// Panel geometry, in DIPs.
const (
	outerPad  = 14
	cardPad   = 8
	cardGap   = 8
	titleH    = 22
	innerGap  = 6
	thumbAR   = 0.625 // thumbnails are 16:10 boxes
	minThumbW = 100
	headerH   = 36  // the filter bar, while there is a filter
	footerH   = 22  // the hints of the window action keys
	emptyW    = 420 // the panel with no window matching the filter
	emptyH    = 70
)

// layout is how the panel lays out its cards.
type layout struct {
	ThumbW, ThumbH float32
	Cols, Rows     int
	W, H           int
	Header         bool
}

func cardW(thumbW float32) float32 { return thumbW + 2*cardPad }
func cardH(thumbH float32) float32 {
	if thumbH == 0 { // the titles style: a row
		return titleH + 2*cardPad
	}
	return thumbH + innerGap + titleH + 2*cardPad
}

// computeLayout fits n cards of pictures thumbW wide and ar times as high
// (0 for cards without one) in the work area area, below the filter bar
// when header is set and above the key hints, shrinking the pictures
// while the cards don't fit.
func computeLayout(n int, thumbW, ar float32, area windows.Rect, header bool) layout {
	maxW, maxH := float32(area.W)*0.92, float32(area.H)*0.85
	l := layout{Header: header}
	top := float32(footerH)
	if header {
		top += headerH
	}
	if n == 0 {
		l.ThumbW, l.ThumbH = thumbW, float32(math.Round(float64(thumbW*ar)))
		l.Cols, l.Rows = 1, 1
		l.W, l.H = emptyW, int(top)+emptyH+2*outerPad
		return l
	}
	for {
		l.ThumbW = thumbW
		l.ThumbH = float32(math.Round(float64(thumbW * ar)))
		cw, ch := cardW(l.ThumbW), cardH(l.ThumbH)
		perRow := max(1, int((maxW-2*outerPad+cardGap)/(cw+cardGap)))
		l.Cols = max(1, min(n, perRow))
		l.Rows = max(1, (n+l.Cols-1)/l.Cols)
		h := top + float32(l.Rows)*ch + float32(l.Rows-1)*cardGap + 2*outerPad
		w := float32(l.Cols)*cw + float32(l.Cols-1)*cardGap + 2*outerPad
		if header {
			w = max(w, emptyW) // room for the filter text
		}
		l.W, l.H = int(math.Ceil(float64(w))), int(math.Ceil(float64(h)))
		if h <= maxH || thumbW <= minThumbW {
			break
		}
		thumbW = max(minThumbW, thumbW*0.85)
	}
	l.H = min(l.H, int(maxH))
	return l
}

// gridStep moves index sel of n cards laid out in cols columns a row up
// (dir -1) or down (dir 1), wrapping around; on a single row it moves to
// the previous or next card instead.
func gridStep(sel, n, cols, dir int) int {
	if n == 0 {
		return 0
	}
	cols = max(cols, 1)
	rows := (n + cols - 1) / cols
	if rows == 1 {
		return step(sel, n, dir)
	}
	r, c := sel/cols, sel%cols
	r = ((r+dir)%rows + rows) % rows
	return min(r*cols+c, n-1)
}

// step moves index sel of n by by, wrapping around.
func step(sel, n, by int) int {
	if n == 0 {
		return 0
	}
	return ((sel+by)%n + n) % n
}
