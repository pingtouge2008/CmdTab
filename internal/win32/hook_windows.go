package win32

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Low-level hook messages.
const (
	WMKeyDown     = 0x0100
	WMKeyUp       = 0x0101
	WMSysKeyDown  = 0x0104
	WMSysKeyUp    = 0x0105
	WMLButtonDown = 0x0201
	WMRButtonDown = 0x0204
	WMMouseWheel  = 0x020A

	llkhfInjected = 0x10
)

type kbdllHook struct {
	vk, scan, flags, time uint32
	extra                 uintptr
}

type msllHook struct {
	pt                     POINT
	mouseData, flags, time uint32
	extra                  uintptr
}

// KeyHook sees a key event: msg is WMKeyDown…WMSysKeyUp; it returns true to
// swallow the key.
type KeyHook func(msg uint32, vk uint32) bool

// MouseHook sees a click or wheel turn at x, y (DIPs); wheel is the turn in
// notches, up positive. It returns true to swallow the event.
type MouseHook func(msg uint32, x, y float64, wheel float64) bool

var hooks struct {
	key   KeyHook
	mouse MouseHook
}

func keyProc(code int32, wParam uintptr, k *kbdllHook) uintptr {
	if code >= 0 && hooks.key != nil {
		// Keys CmdTab sends itself (and other programs') pass.
		if k.flags&llkhfInjected == 0 && hooks.key(uint32(wParam), k.vk) {
			return 1
		}
	}
	return call(procCallNextHookEx, 0, uintptr(code), wParam, uintptr(unsafe.Pointer(k)))
}

func mouseProc(code int32, wParam uintptr, m *msllHook) uintptr {
	if code >= 0 && hooks.mouse != nil {
		switch msg := uint32(wParam); msg {
		case WMLButtonDown, WMRButtonDown, WMMouseWheel:
			x, y := Screen().PointToDIP(m.pt.X, m.pt.Y)
			wheel := 0.0
			if msg == WMMouseWheel {
				wheel = float64(int16(m.mouseData>>16)) / 120
			}
			if hooks.mouse(msg, x, y, wheel) {
				return 1
			}
		}
	}
	return call(procCallNextHookEx, 0, uintptr(code), wParam, uintptr(unsafe.Pointer(m)))
}

// StartHooks installs the low-level keyboard and mouse hooks on a thread
// of their own, which then runs its message loop for good. The hooks must
// return fast: Windows drops a hook that keeps input waiting.
func StartHooks(key KeyHook, mouse MouseHook) error {
	hooks.key, hooks.mouse = key, mouse
	errc := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		var mod windows.Handle
		windows.GetModuleHandleEx(0, nil, &mod) // nil: this program
		const whKeyboardLL, whMouseLL = 13, 14
		kh := call(procSetWindowsHookExW, whKeyboardLL, syscall.NewCallback(keyProc), uintptr(mod), 0)
		if kh == 0 {
			errc <- errors.New("win32: SetWindowsHookEx(WH_KEYBOARD_LL) failed")
			return
		}
		call(procSetWindowsHookExW, whMouseLL, syscall.NewCallback(mouseProc), uintptr(mod), 0)
		errc <- nil
		var msg [48]byte // MSG
		for int32(call(procGetMessageW, uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)) > 0 {
		}
	}()
	return <-errc
}

// KeyChar gives the character virtual key vk types in the active keyboard
// layout, with Shift or without, and no other modifier; 0 for none.
func KeyChar(vk uint32, shift bool) rune {
	var state [256]byte
	if shift {
		state[0x10] = 0x80
	}
	fg := ForegroundWindow()
	var tid uintptr
	if fg != 0 {
		tid = call(procGetWindowThreadProcessId, fg, 0)
	}
	layout := call(procGetKeyboardLayout, tid)
	var buf [4]uint16
	// Flag 4 leaves the keyboard's dead-key state alone (Windows 10 1607+).
	n := int32(call(procToUnicodeEx, uintptr(vk), 0, uintptr(unsafe.Pointer(&state[0])),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 4, layout))
	if n != 1 || buf[0] < 0x20 {
		return 0
	}
	return rune(buf[0])
}
