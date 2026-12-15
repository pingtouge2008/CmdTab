package hotkey

import "cmdtab/internal/win32"

// RefreshKeymap does nothing on Windows: Translate asks the active layout.
func RefreshKeymap() {}

// Translate gives the character key types in the active keyboard layout,
// without modifiers but Shift; 0 for none.
func Translate(key int, shift bool) rune {
	vk, ok := keyToVK[key]
	if !ok {
		return 0
	}
	return win32.KeyChar(vk, shift)
}
