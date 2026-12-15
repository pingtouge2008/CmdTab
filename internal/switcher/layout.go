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
	// Scroll is set when the cards are taller than the panel can be: they
	// scroll, following the selection.
	Scroll bool
	// PreviewW and PreviewH size the preview beside the list, in the
	// titles and preview style; 0 in the others.
	PreviewW, PreviewH float32
}

// Geometry of the titles and preview style.
const (
	previewListW   = 300 // a title row's text area
	previewGap     = 14  // between the list and the preview
	previewCaption = 40  // the title under the preview
	minPreviewW    = 320
	maxPreviewW    = 960
)

// computePreviewLayout lays out n title rows on the left and a preview of
// the selected window on the right, in the work area area, below the
// filter bar when header is set. The rows scroll when they don't fit.
func computePreviewLayout(n int, area windows.Rect, header bool) layout {
	maxW, maxH := float32(area.W)*0.92, float32(area.H)*0.85
	top := float32(footerH)
	if header {
		top += headerH
	}
	l := layout{Header: header, ThumbW: previewListW, Cols: 1, Rows: max(n, 1)}
	listW := cardW(previewListW)
	room := maxH - top - 2*outerPad // for the list, or the preview and its caption
	wide := max(maxW-listW-previewGap-2*outerPad, minPreviewW)
	listH := float32(max(n, 1))*cardH(0) + float32(max(n, 1)-1)*cardGap
	// The preview at 16:10, maxPreviewW wide, or larger to stand as tall
	// as a long list beside it, leaving no empty space under it.
	l.PreviewW = min(wide, maxPreviewW)
	l.PreviewH = l.PreviewW * thumbAR
	if tall := min(listH, room) - previewCaption; tall > l.PreviewH {
		l.PreviewH = tall
		l.PreviewW = min(wide, tall/thumbAR)
	}
	if l.PreviewH > room-previewCaption {
		l.PreviewH = max(room-previewCaption, 120)
		l.PreviewW = min(l.PreviewW, l.PreviewH/thumbAR)
	}
	l.PreviewW = float32(math.Round(float64(l.PreviewW)))
	l.PreviewH = float32(math.Round(float64(l.PreviewH)))
	content := max(min(listH, room), l.PreviewH+previewCaption)
	l.Scroll = listH > content
	l.W = int(math.Ceil(float64(2*outerPad + listW + previewGap + l.PreviewW)))
	l.H = int(math.Ceil(float64(top + content + 2*outerPad)))
	return l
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
// when header is set and above the key hints. With cols 0 it fills as
// many columns as fit, shrinking the pictures while the cards are too
// tall; with cols set it keeps that many columns (fewer when they are not
// as wide or there are fewer cards), and cards too tall to fit scroll.
func computeLayout(n int, thumbW, ar float32, area windows.Rect, header bool, cols int) layout {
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
	var h float32
	for {
		l.ThumbW = thumbW
		l.ThumbH = float32(math.Round(float64(thumbW * ar)))
		cw, ch := cardW(l.ThumbW), cardH(l.ThumbH)
		perRow := max(1, int((maxW-2*outerPad+cardGap)/(cw+cardGap)))
		if cols > 0 {
			perRow = min(perRow, cols)
		}
		l.Cols = max(1, min(n, perRow))
		l.Rows = max(1, (n+l.Cols-1)/l.Cols)
		h = top + float32(l.Rows)*ch + float32(l.Rows-1)*cardGap + 2*outerPad
		w := float32(l.Cols)*cw + float32(l.Cols-1)*cardGap + 2*outerPad
		if header {
			w = max(w, emptyW) // room for the filter text
		}
		l.W, l.H = int(math.Ceil(float64(w))), int(math.Ceil(float64(h)))
		if h <= maxH || thumbW <= minThumbW || cols > 0 {
			break
		}
		thumbW = max(minThumbW, thumbW*0.85)
	}
	if h > maxH {
		l.Scroll = true
		l.H = int(maxH)
	}
	return l
}

// gridStep moves index sel of n cards laid out in cols columns a row up
// (dir -1) or down (dir 1), wrapping around, to the card of that row
// nearest under or over it as the panel shows them: a short last row is
// centered, so going down from the left of a full row lands on its first
// card and from the right on its last. On a single row it moves to the
// previous or next card instead.
func gridStep(sel, n, cols, dir int) int {
	if n == 0 {
		return 0
	}
	cols = max(cols, 1)
	rows := (n + cols - 1) / cols
	if rows == 1 {
		return step(sel, n, dir)
	}
	rowLen := func(r int) int { return min(cols, n-r*cols) }
	// x is the card's center, in columns from the panel's left.
	x := func(i int) float64 {
		r := i / cols
		return float64(cols-rowLen(r))/2 + float64(i%cols)
	}
	cur := x(sel)
	r := ((sel/cols+dir)%rows + rows) % rows
	best, bestD := r*cols, math.Inf(1)
	for i := r * cols; i < r*cols+rowLen(r); i++ {
		if d := math.Abs(x(i) - cur); d < bestD-1e-9 {
			best, bestD = i, d
		}
	}
	return best
}

// step moves index sel of n by by, wrapping around.
func step(sel, n, by int) int {
	if n == 0 {
		return 0
	}
	return ((sel+by)%n + n) % n
}
