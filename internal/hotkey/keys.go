package hotkey

import (
	"runtime"
	"strings"
)

// OnWindows is set when the keys are a PC's: Ctrl, Alt, Shift and Win.
const OnWindows = runtime.GOOS == "windows"

// keyNames names the keys that type no character.
var keyNames = map[int]string{
	KeyTab: "Tab", KeyReturn: "Return", KeyKeypadEnter: "Enter", KeyEscape: "Esc",
	KeyDelete: "⌫", KeyForwardDelete: "⌦", KeyLeft: "←", KeyRight: "→", KeyDown_: "↓", KeyUp_: "↑",
	49: "Space", 115: "Home", 119: "End", 116: "PgUp", 121: "PgDn",
	KeyF1: "F1", KeyF2: "F2", KeyF3: "F3", KeyF4: "F4", KeyF5: "F5", 97: "F6", 98: "F7", 100: "F8",
	101: "F9", 109: "F10", 103: "F11", 111: "F12",
}

func init() {
	if OnWindows {
		keyNames[KeyDelete], keyNames[KeyForwardDelete], keyNames[KeyReturn] = "Backspace", "Del", "Enter"
	}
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

// ModNames names modifier flags as the system does, in its order: ⌃ ⌥ ⇧ ⌘
// on a Mac, Ctrl Alt Shift Win on Windows.
func ModNames(flags uint64) []string {
	var out []string
	for _, m := range []struct {
		flag     uint64
		mac, win string
	}{{FlagControl, "⌃", "Ctrl"}, {FlagOption, "⌥", "Alt"}, {FlagShift, "⇧", "Shift"}, {FlagCommand, "⌘", "Win"}} {
		if flags&m.flag != 0 {
			if OnWindows {
				out = append(out, m.win)
			} else {
				out = append(out, m.mac)
			}
		}
	}
	return out
}

// ModSymbols writes modifier flags as a Mac menu does, ⌃⌥⇧⌘, or as
// Windows does, Ctrl+Alt+.
func ModSymbols(flags uint64) string {
	if OnWindows {
		var b strings.Builder
		for _, n := range ModNames(flags) {
			b.WriteString(n + "+")
		}
		return b.String()
	}
	return strings.Join(ModNames(flags), "")
}

// ShortcutString writes modifier flags and a key name: "⌘ Tab", "Alt+Tab".
func ShortcutString(flags uint64, key string) string {
	if OnWindows {
		return ModSymbols(flags) + key
	}
	return ModSymbols(flags) + " " + key
}
