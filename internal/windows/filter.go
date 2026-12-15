package windows

import (
	"slices"
	"strings"
	"unicode"
)

// FilterOptions turn on pinyin matching of Chinese titles and names.
type FilterOptions struct {
	Pinyin bool
	// PinyinFuzzy also takes z for zh, n for l, an for ang, and the like.
	PinyinFuzzy bool
}

// Filter returns the windows of ws that match query, best matches first and
// otherwise in their order. Each space-separated word of query must match
// the window's title, app name or bundle ID, ignoring case: as a prefix of
// a word, anywhere, or as letters in order ("gld" matches "GoLand").
func Filter(ws []Window, query string) []Window { return FilterWith(ws, query, FilterOptions{}) }

// FilterWith filters as Filter does, also matching Chinese characters by
// their pinyin when o says so: "zd" or "zhongduan" finds 终端.
func FilterWith(ws []Window, query string, o FilterOptions) []Window {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return ws
	}
	type scored struct {
		w     Window
		score int
	}
	var found []scored
	for _, w := range ws {
		app := strings.ToLower(w.AppName)
		title := strings.ToLower(w.Title)
		hay := title + " " + app + " " + strings.ToLower(w.BundleID)
		total := 0
		for _, word := range words {
			s := matchScore(app, title, hay, word)
			if s < 0 && o.Pinyin {
				s = pinyinScore(pinyinOf(w.AppName), pinyinOf(w.Title), word, o.PinyinFuzzy)
			}
			if s < 0 {
				total = -1
				break
			}
			total += s
		}
		if total >= 0 {
			found = append(found, scored{w, total})
		}
	}
	slices.SortStableFunc(found, func(a, b scored) int { return a.score - b.score })
	out := make([]Window, len(found))
	for i, f := range found {
		out[i] = f.w
	}
	return out
}

// matchScore rates how word matches: 0 a prefix of the app name, 1 a prefix
// of a word of hay, 2 inside it, 3 its letters in order in the app name or
// the title (not across them, which matches nearly anything); -1 no match.
func matchScore(app, title, hay, word string) int {
	switch {
	case strings.HasPrefix(app, word):
		return 0
	case wordPrefix(hay, word):
		return 1
	case strings.Contains(hay, word):
		return 2
	case subsequence(app, word) || subsequence(title, word):
		return 3
	}
	return -1
}

func wordPrefix(hay, word string) bool {
	for i := 0; i < len(hay); {
		j := strings.Index(hay[i:], word)
		if j < 0 {
			return false
		}
		at := i + j
		if at == 0 {
			return true
		}
		prev := []rune(hay[:at])
		if r := prev[len(prev)-1]; !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return true
		}
		i = at + 1
	}
	return false
}

func subsequence(hay, word string) bool {
	rest := hay
	for _, r := range word {
		i := strings.IndexRune(rest, r)
		if i < 0 {
			return false
		}
		rest = rest[i+len(string(r)):]
	}
	return true
}
