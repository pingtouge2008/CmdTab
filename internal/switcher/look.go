package switcher

import (
	"strings"
	"unicode"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
)

// look is how the panel shows the windows, from the settings.
type look struct {
	Style      config.Style
	Titles     config.Titles
	Truncation config.Truncation
	MouseHover bool
	// Hints lists the window action keys at the bottom.
	Hints string
}

func lookOf(st config.Settings, hold uint64) look {
	return look{
		Style:      st.Style,
		Titles:     st.Titles,
		Truncation: st.Truncation,
		MouseHover: st.MouseHover,
		Hints:      actionHints(hold),
	}
}

// pictureSize gives the width and aspect ratio of a card's picture in the
// style: thumbnails as set, app icons in smaller squares, titles in rows
// without a picture.
func pictureSize(style config.Style, thumbW int) (w, ar float32) {
	tw := float32(thumbW)
	switch style {
	case config.StyleAppIcons:
		return min(max(tw*0.5, 80), 160), 0.8
	case config.StyleTitles:
		return min(max(tw*1.5, 280), 480), 0
	}
	return tw, thumbAR
}

func modSymbol(flag uint64) string {
	switch flag {
	case hotkey.FlagCommand:
		return "⌘"
	case hotkey.FlagOption:
		return "⌥"
	case hotkey.FlagControl:
		return "⌃"
	}
	return ""
}

// actionHints describes the window action keys for a switch held with hold.
func actionHints(hold uint64) string {
	m := modSymbol(hotkey.ActionModifier(hold))
	return strings.Join([]string{
		m + "W 关闭", m + "M 最小化", m + "H 隐藏", m + "F 全屏", m + "Q 退出", "Esc 取消",
	}, "   ")
}

// runeWidth is the width of r in halves of a CJK character.
func runeWidth(r rune) int {
	if r >= 0x1100 && (unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) ||
		(r >= 0xFF00 && r <= 0xFF60) || (r >= 0x3000 && r <= 0x303F) || r >= 0x1F300) {
		return 2
	}
	return 1
}

// truncate shortens s to about width half-CJK-character units, cutting
// its end, middle or start, which it replaces with "…". The renderer ends
// what still doesn't fit as well.
func truncate(s string, width int, where config.Truncation) string {
	rs := []rune(s)
	total := 0
	for _, r := range rs {
		total += runeWidth(r)
	}
	if total <= width || width < 2 {
		return s
	}
	budget := width - 1 // the ellipsis
	take := func(rs []rune, budget int) int {
		n, w := 0, 0
		for _, r := range rs {
			if w+runeWidth(r) > budget {
				break
			}
			w += runeWidth(r)
			n++
		}
		return n
	}
	rev := func(rs []rune) []rune {
		out := make([]rune, len(rs))
		for i, r := range rs {
			out[len(rs)-1-i] = r
		}
		return out
	}
	switch where {
	case config.TruncateStart:
		n := take(rev(rs), budget)
		return "…" + string(rs[len(rs)-n:])
	case config.TruncateMiddle:
		head := take(rs, (budget+1)/2)
		tail := take(rev(rs[head:]), budget-(budget+1)/2)
		return string(rs[:head]) + "…" + string(rs[len(rs)-tail:])
	}
	return string(rs[:take(rs, budget)]) + "…"
}

// textUnits is how many half-CJK-character units fit in w points of 12pt text.
func textUnits(w float32) int { return int(w / 6.6) }
