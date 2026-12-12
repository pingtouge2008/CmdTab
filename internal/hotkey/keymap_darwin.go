//go:build darwin

package hotkey

import (
	"sync/atomic"

	"cmdtab/internal/darwin"
)

var keyTable atomic.Pointer[[128][2]rune]

// RefreshKeymap reads the current keyboard layout. Call it on the main
// thread, as the Text Input Sources API wants, when the layout may have
// changed (before each switch).
func RefreshKeymap() {
	if t, ok := darwin.KeyTable(); ok {
		keyTable.Store(&t)
	}
}

// Translate gives the character key types in the keyboard layout last read
// by RefreshKeymap, without modifiers but Shift; 0 for none.
func Translate(key int, shift bool) rune {
	t := keyTable.Load()
	if t == nil || key < 0 || key >= len(t) {
		return 0
	}
	if shift {
		return t[key][1]
	}
	return t[key][0]
}
