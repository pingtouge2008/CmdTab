package hotkey

// vkToKey maps Windows virtual key codes to the Mac key codes the Machine
// and the settings use, by the key's place on the keyboard.
var vkToKey = map[uint32]int{
	'A': 0, 'S': 1, 'D': 2, 'F': 3, 'H': 4, 'G': 5, 'Z': 6, 'X': 7, 'C': 8, 'V': 9,
	'B': 11, 'Q': 12, 'W': 13, 'E': 14, 'R': 15, 'Y': 16, 'T': 17,
	'1': 18, '2': 19, '3': 20, '4': 21, '6': 22, '5': 23, 0xBB: 24, '9': 25, '7': 26,
	0xBD: 27, '8': 28, '0': 29, 0xDD: 30, 'O': 31, 'U': 32, 0xDB: 33, 'I': 34, 'P': 35,
	0x0D: KeyReturn, 'L': 37, 'J': 38, 0xDE: 39, 'K': 40, 0xBA: 41, 0xDC: 42,
	0xBC: 43, 0xBF: 44, 'N': 45, 'M': 46, 0xBE: 47,
	0x09: KeyTab, 0x20: 49, 0xC0: KeyGrave, 0x08: KeyDelete, 0x1B: KeyEscape,
	0x2E: KeyForwardDelete, 0x24: 115, 0x23: 119, 0x21: 116, 0x22: 121,
	0x25: KeyLeft, 0x27: KeyRight, 0x28: KeyDown_, 0x26: KeyUp_,
	0x70: KeyF1, 0x71: KeyF2, 0x72: KeyF3, 0x73: KeyF4, 0x74: KeyF5,
	0x75: 97, 0x76: 98, 0x77: 100, 0x78: 101, 0x79: 109, 0x7A: 103, 0x7B: 111,
}

// keyToVK is vkToKey the other way.
var keyToVK = func() map[int]uint32 {
	m := make(map[int]uint32, len(vkToKey))
	for vk, k := range vkToKey {
		m[k] = vk
	}
	return m
}()
