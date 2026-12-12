//go:build darwin

package darwin

import (
	"unicode"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	pathHIToolbox  = "/System/Library/Frameworks/Carbon.framework/Frameworks/HIToolbox.framework/HIToolbox"
	pathCarbonCore = "/System/Library/Frameworks/CoreServices.framework/Frameworks/CarbonCore.framework/CarbonCore"
)

var (
	tisCopyCurrentKeyboardLayoutInputSource func() CFRef
	tisGetInputSourceProperty               func(src, key CFRef) CFRef
	lmGetKbdType                            func() uint8
	ucKeyTranslate                          func(layout unsafe.Pointer, key uint16, action uint16, mods uint32,
		kbdType uint32, options uint32, deadKeyState *uint32, maxLen uintptr, actualLen *uintptr, buf *uint16) int32
	kTISPropertyUnicodeKeyLayoutData CFRef
	haveKeyboard                     bool
)

func initKeyboard() {
	hi, err := purego.Dlopen(pathHIToolbox, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	cc, err := purego.Dlopen(pathCarbonCore, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	haveKeyboard = optional(&tisCopyCurrentKeyboardLayoutInputSource, hi, "TISCopyCurrentKeyboardLayoutInputSource") &&
		optional(&tisGetInputSourceProperty, hi, "TISGetInputSourceProperty") &&
		optional(&ucKeyTranslate, cc, "UCKeyTranslate")
	optional(&lmGetKbdType, hi, "LMGetKbdType")
	if sym, err := purego.Dlsym(hi, "kTISPropertyUnicodeKeyLayoutData"); err == nil && sym != 0 {
		kTISPropertyUnicodeKeyLayoutData = **(**uintptr)(unsafe.Pointer(&sym))
	} else {
		haveKeyboard = false
	}
}

// KeyTable maps the virtual key codes 0-127 to the characters they type in
// the current keyboard layout, without and with Shift; 0 where they type
// nothing printable. With an input method on (Pinyin, say), it is the
// layout that method types letters with. Call it on the main thread.
func KeyTable() (t [128][2]rune, ok bool) {
	if !haveKeyboard {
		return t, false
	}
	src := tisCopyCurrentKeyboardLayoutInputSource()
	if src == 0 {
		return t, false
	}
	defer CFRelease(src)
	data := tisGetInputSourceProperty(src, kTISPropertyUnicodeKeyLayoutData)
	if data == 0 {
		return t, false
	}
	layout := CFDataGetBytePtr(data)
	var kbd uint32
	if lmGetKbdType != nil {
		kbd = uint32(lmGetKbdType())
	}
	const (
		keyActionDown  = 0
		noDeadKeys     = 1 << 0 // kUCKeyTranslateNoDeadKeysMask
		shiftModifiers = 0x02   // (shiftKey >> 8) & 0xFF
	)
	for key := range 128 {
		for shift := range 2 {
			var dead uint32
			var n uintptr
			var buf [4]uint16
			mods := uint32(0)
			if shift == 1 {
				mods = shiftModifiers
			}
			if ucKeyTranslate(layout, uint16(key), keyActionDown, mods, kbd, noDeadKeys, &dead, uintptr(len(buf)), &n, &buf[0]) != 0 || n != 1 {
				continue
			}
			if r := rune(buf[0]); unicode.IsPrint(r) {
				t[key][shift] = r
			}
		}
	}
	return t, true
}
