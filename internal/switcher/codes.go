package switcher

import (
	"slices"
	"strings"

	"cmdtab/internal/windows"
)

// assignCodes gives the windows of ws, in order, two-key codes made of
// keys: with keys 1-9 the first gets 11, the second 12, the tenth 21. Past
// len(keys)² windows there are no more codes.
func assignCodes(ws []windows.Window, keys []rune) map[uint64]string {
	codes := map[uint64]string{}
	n := len(keys)
	if n == 0 {
		return codes
	}
	for i, w := range ws {
		if i >= n*n {
			break
		}
		codes[w.Key()] = string(keys[i/n]) + string(keys[i%n])
	}
	return codes
}

// isCodePrefix reports whether q could start a code: one or two of keys.
func isCodePrefix(q string, keys []rune) bool {
	rs := []rune(q)
	if len(rs) == 0 || len(rs) > 2 {
		return false
	}
	for _, r := range rs {
		if !slices.Contains(keys, r) {
			return false
		}
	}
	return true
}

// filterWithCodes filters full by q as windows.Filter does, putting first
// the windows whose code starts with q: typing 11 selects the window coded
// 11 and still lists those whose title holds "11".
func filterWithCodes(full []windows.Window, codes map[uint64]string, keys []rune, q string, o windows.FilterOptions) []windows.Window {
	lq := strings.ToLower(q)
	if !isCodePrefix(lq, keys) {
		return windows.FilterWith(full, q, o)
	}
	var out []windows.Window
	coded := map[uint64]bool{}
	for _, w := range full {
		if c := codes[w.Key()]; c != "" && strings.HasPrefix(c, lq) {
			out = append(out, w)
			coded[w.Key()] = true
		}
	}
	for _, w := range windows.FilterWith(full, q, o) {
		if !coded[w.Key()] {
			out = append(out, w)
		}
	}
	return out
}

// exactCode returns the window coded q, if any.
func exactCode(list []windows.Window, codes map[uint64]string, q string) (windows.Window, bool) {
	lq := strings.ToLower(q)
	for _, w := range list {
		if codes[w.Key()] == lq {
			return w, true
		}
	}
	return windows.Window{}, false
}
