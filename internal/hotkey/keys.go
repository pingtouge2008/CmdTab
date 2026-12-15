package hotkey

import "strings"

// keyNames names the keys that type no character.
var keyNames = map[int]string{
	KeyTab: "Tab", KeyReturn: "Return", KeyKeypadEnter: "Enter", KeyEscape: "Esc",
	KeyDelete: "⌫", KeyForwardDelete: "⌦", KeyLeft: "←", KeyRight: "→", KeyDown_: "↓", KeyUp_: "↑",
	49: "Space", 115: "Home", 119: "End", 116: "PgUp", 121: "PgDn",
	KeyF1: "F1", KeyF2: "F2", KeyF3: "F3", KeyF4: "F4", KeyF5: "F5", 97: "F6", 98: "F7", 100: "F8",
	101: "F9", 109: "F10", 103: "F11", 111: "F12",
}

// KeyName names key code key for display: "Tab", "F3", or the character it
// types, as translate gives it, in upper case.
func KeyName(key int, translate func(key int, shift bool) rune) string {
	if n, ok := keyNames[key]; ok {
		return n
	}
	if translate != nil {
		if r := translate(key, false); r != 0 {
			return strings.ToUpper(string(r))
		}
	}
	return "#" + itoa(key)
}

func itoa(n int) string {
	if n < 0 {
		return "-" + itoa(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

// ModSymbols writes modifier flags as a Mac menu does: ⌃⌥⇧⌘.
func ModSymbols(flags uint64) string {
	var b strings.Builder
	for _, m := range []struct {
		flag uint64
		sym  string
	}{{FlagControl, "⌃"}, {FlagOption, "⌥"}, {FlagShift, "⇧"}, {FlagCommand, "⌘"}} {
		if flags&m.flag != 0 {
			b.WriteString(m.sym)
		}
	}
	return b.String()
}
