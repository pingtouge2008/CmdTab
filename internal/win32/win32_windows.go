// Package win32 holds the thin Windows bindings CmdTab needs: listing,
// focusing and picturing top-level windows, app icons, the screen's DPI
// layout, and low-level keyboard and mouse hooks. It calls the system DLLs
// through golang.org/x/sys/windows, without cgo.
package win32

import (
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	shcore   = windows.NewLazySystemDLL("shcore.dll")
	versionD = windows.NewLazySystemDLL("version.dll")

	procEnumWindows              = user32.NewProc("EnumWindows")
	procEnumChildWindows         = user32.NewProc("EnumChildWindows")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procIsWindow                 = user32.NewProc("IsWindow")
	procIsIconic                 = user32.NewProc("IsIconic")
	procIsZoomed                 = user32.NewProc("IsZoomed")
	procGetWindowTextW           = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW     = user32.NewProc("GetWindowTextLengthW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procGetWindowLongPtrW        = user32.NewProc("GetWindowLongPtrW")
	procGetClassLongPtrW         = user32.NewProc("GetClassLongPtrW")
	procGetAncestor              = user32.NewProc("GetAncestor")
	procGetLastActivePopup       = user32.NewProc("GetLastActivePopup")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procGetWindowPlacement       = user32.NewProc("GetWindowPlacement")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = user32.NewProc("BringWindowToTop")
	procShowWindowAsync          = user32.NewProc("ShowWindowAsync")
	procPostMessageW             = user32.NewProc("PostMessageW")
	procSendMessageTimeoutW      = user32.NewProc("SendMessageTimeoutW")
	procSendInput                = user32.NewProc("SendInput")
	procSetCursorPos             = user32.NewProc("SetCursorPos")
	procMonitorFromWindow        = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW          = user32.NewProc("GetMonitorInfoW")
	procEnumDisplayMonitors      = user32.NewProc("EnumDisplayMonitors")
	procGetDC                    = user32.NewProc("GetDC")
	procReleaseDC                = user32.NewProc("ReleaseDC")
	procPrintWindow              = user32.NewProc("PrintWindow")
	procDrawIconEx               = user32.NewProc("DrawIconEx")
	procDestroyIcon              = user32.NewProc("DestroyIcon")
	procPrivateExtractIconsW     = user32.NewProc("PrivateExtractIconsW")
	procSetWindowsHookExW        = user32.NewProc("SetWindowsHookExW")
	procCallNextHookEx           = user32.NewProc("CallNextHookEx")
	procGetMessageW              = user32.NewProc("GetMessageW")
	procToUnicodeEx              = user32.NewProc("ToUnicodeEx")
	procGetKeyboardLayout        = user32.NewProc("GetKeyboardLayout")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procStretchBlt         = gdi32.NewProc("StretchBlt")
	procSetStretchBltMode  = gdi32.NewProc("SetStretchBltMode")
	procSetBrushOrgEx      = gdi32.NewProc("SetBrushOrgEx")

	procDwmGetWindowAttribute = dwmapi.NewProc("DwmGetWindowAttribute")
	procGetDpiForMonitor      = shcore.NewProc("GetDpiForMonitor")

	procGetFileVersionInfoSizeW = versionD.NewProc("GetFileVersionInfoSizeW")
	procGetFileVersionInfoW     = versionD.NewProc("GetFileVersionInfoW")
	procVerQueryValueW          = versionD.NewProc("VerQueryValueW")
)

// RECT is a Win32 rectangle, in physical pixels.
type RECT struct{ Left, Top, Right, Bottom int32 }

// POINT is a Win32 point.
type POINT struct{ X, Y int32 }

// Rect is a rectangle in DIPs, the coordinates MyGo's windows and displays
// use.
type Rect struct{ X, Y, W, H float64 }

func call(p *windows.LazyProc, args ...uintptr) uintptr {
	r, _, _ := p.Call(args...)
	return r
}

func boolCall(p *windows.LazyProc, args ...uintptr) bool { return call(p, args...) != 0 }

// Window styles and the like.
const (
	gwlStyle   = ^uintptr(16 - 1) // -16
	gwlExStyle = ^uintptr(20 - 1) // -20

	wsExToolWindow = 0x00000080
	wsExAppWindow  = 0x00040000
	wsExNoActivate = 0x08000000
	wsDisabled     = 0x08000000

	gaRootOwner = 3

	dwmwaExtendedFrameBounds = 9
	dwmwaCloaked             = 14

	swRestore  = 9
	swMinimize = 6
	swMaximize = 3

	wmClose   = 0x0010
	wmGetIcon = 0x007F

	monitorDefaultToNearest = 2
)

// IsWindow reports whether hwnd is still a window.
func IsWindow(hwnd uintptr) bool { return boolCall(procIsWindow, hwnd) }

// IsIconic reports whether hwnd is minimized.
func IsIconic(hwnd uintptr) bool { return boolCall(procIsIconic, hwnd) }

// IsZoomed reports whether hwnd is maximized.
func IsZoomed(hwnd uintptr) bool { return boolCall(procIsZoomed, hwnd) }

// WindowPID returns the process that owns hwnd.
func WindowPID(hwnd uintptr) uint32 {
	var pid uint32
	call(procGetWindowThreadProcessId, hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

// WindowTitle returns hwnd's title.
func WindowTitle(hwnd uintptr) string {
	n := call(procGetWindowTextLengthW, hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	call(procGetWindowTextW, hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf)
}

func exStyle(hwnd uintptr) uintptr { return call(procGetWindowLongPtrW, hwnd, gwlExStyle) }

// Cloaked reports whether DWM hides hwnd: on another virtual desktop, or a
// suspended Store app's frame.
func Cloaked(hwnd uintptr) bool {
	var v uint32
	r := call(procDwmGetWindowAttribute, hwnd, dwmwaCloaked, uintptr(unsafe.Pointer(&v)), 4)
	return r == 0 && v != 0
}

// frameRect is hwnd's visible frame, without the invisible resize borders,
// in physical pixels.
func frameRect(hwnd uintptr) RECT {
	var r RECT
	if call(procDwmGetWindowAttribute, hwnd, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&r)), unsafe.Sizeof(r)) != 0 {
		call(procGetWindowRect, hwnd, uintptr(unsafe.Pointer(&r)))
	}
	return r
}

type windowPlacement struct {
	length, flags, showCmd uint32
	minPos, maxPos         POINT
	normal                 RECT
	device                 RECT
}

// altTabWindow reports whether hwnd is one Windows' own Alt+Tab lists: a
// visible, uncloaked window that is its own last active popup owner, not a
// tool window.
func altTabWindow(hwnd uintptr) bool {
	if !boolCall(procIsWindowVisible, hwnd) || Cloaked(hwnd) {
		return false
	}
	ex := exStyle(hwnd)
	if ex&wsExAppWindow == 0 && (ex&wsExToolWindow != 0 || ex&wsExNoActivate != 0) {
		return false
	}
	// Raymond Chen's rule: walk from the root owner through its last
	// active popups to the first visible one; it is hwnd for a window
	// Alt+Tab shows.
	walk := call(procGetAncestor, hwnd, gaRootOwner)
	for {
		try := call(procGetLastActivePopup, walk)
		if try == walk || boolCall(procIsWindowVisible, try) {
			if try != walk {
				walk = try
			}
			break
		}
		walk = try
	}
	return walk == hwnd || ex&wsExAppWindow != 0
}

// WindowInfo describes a top-level window.
type WindowInfo struct {
	HWND uintptr
	// PID owns the window's content: for a Store app, the app's process
	// rather than ApplicationFrameHost's.
	PID        uint32
	Title      string
	Bounds     Rect // in DIPs
	Minimized  bool
	FullScreen bool
}

var enumState struct {
	mu   sync.Mutex
	cb   uintptr
	sink func(hwnd uintptr) bool
}

func enumCallback(hwnd, _ uintptr) uintptr {
	if enumState.sink(hwnd) {
		return 1
	}
	return 0
}

func enumWindows(parent uintptr, fn func(hwnd uintptr) bool) {
	enumState.mu.Lock()
	defer enumState.mu.Unlock()
	if enumState.cb == 0 {
		enumState.cb = syscall.NewCallback(enumCallback)
	}
	prev := enumState.sink
	enumState.sink = fn
	if parent == 0 {
		call(procEnumWindows, enumState.cb, 0)
	} else {
		call(procEnumChildWindows, parent, enumState.cb, 0)
	}
	enumState.sink = prev
}

// TopWindows returns the windows Alt+Tab would show, front to back,
// leaving out those of process self.
func TopWindows(self uint32) []WindowInfo {
	var hwnds []uintptr
	enumWindows(0, func(h uintptr) bool {
		hwnds = append(hwnds, h)
		return true
	})
	scr := Screen()
	var out []WindowInfo
	for _, h := range hwnds {
		if !altTabWindow(h) {
			continue
		}
		title := WindowTitle(h)
		pid := WindowPID(h)
		if title == "" || pid == self {
			continue
		}
		if pid != 0 && isFrameHost(pid) {
			// A Store app's window: its content is a child of another process.
			var inner uint32
			var kids []uintptr
			enumWindowsChildren(h, &kids)
			for _, k := range kids {
				if p := WindowPID(k); p != pid {
					inner = p
					break
				}
			}
			if inner == 0 {
				continue // a suspended app's empty frame
			}
			pid = inner
		}
		w := WindowInfo{HWND: h, PID: pid, Title: title, Minimized: IsIconic(h)}
		r := frameRect(h)
		if w.Minimized {
			var wp windowPlacement
			wp.length = uint32(unsafe.Sizeof(wp))
			call(procGetWindowPlacement, h, uintptr(unsafe.Pointer(&wp)))
			r = wp.normal
		} else if m, ok := monitorOf(h); ok {
			w.FullScreen = r == m
		}
		w.Bounds = scr.ToDIP(r)
		out = append(out, w)
	}
	return out
}

func enumWindowsChildren(h uintptr, kids *[]uintptr) {
	enumWindows(h, func(k uintptr) bool {
		*kids = append(*kids, k)
		return true
	})
}

func monitorOf(hwnd uintptr) (RECT, bool) {
	mon := call(procMonitorFromWindow, hwnd, monitorDefaultToNearest)
	if mon == 0 {
		return RECT{}, false
	}
	mi := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if !boolCall(procGetMonitorInfoW, mon, uintptr(unsafe.Pointer(&mi))) {
		return RECT{}, false
	}
	return mi.monitor, true
}

// ForegroundWindow returns the active window.
func ForegroundWindow() uintptr { return call(procGetForegroundWindow) }

// WindowBounds returns hwnd's frame in DIPs.
func WindowBounds(hwnd uintptr) (Rect, bool) {
	if !IsWindow(hwnd) || IsIconic(hwnd) {
		return Rect{}, false
	}
	return Screen().ToDIP(frameRect(hwnd)), true
}

// IsFullScreen reports whether hwnd covers its whole display.
func IsFullScreen(hwnd uintptr) bool {
	if hwnd == 0 || IsIconic(hwnd) {
		return false
	}
	m, ok := monitorOf(hwnd)
	return ok && frameRect(hwnd) == m
}

type mouseInput struct {
	dx, dy                   int32
	mouseData, dwFlags, time uint32
	extraInfo                uintptr
}

type input struct {
	typ uint32
	mi  mouseInput
}

type keybdInput struct {
	vk, scan    uint16
	flags, time uint32
	extraInfo   uintptr
}

type keyInput struct {
	typ uint32
	ki  keybdInput
	_   [8]byte // the union is as large as MOUSEINPUT
}

// Focus restores hwnd if minimized and brings it to the front.
func Focus(hwnd uintptr) {
	if IsIconic(hwnd) {
		call(procShowWindowAsync, hwnd, swRestore)
	}
	// Windows lets the process that sent the last input set the
	// foreground window: send an input that does nothing first.
	in := input{}
	call(procSendInput, 1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
	if !boolCall(procSetForegroundWindow, hwnd) {
		call(procBringWindowToTop, hwnd)
	}
}

// TapDummyKey presses and releases a key no layout maps, so that releasing
// Alt after a swallowed Alt+Tab doesn't open the active app's menu bar.
func TapDummyKey() {
	const vkNone, keyUp = 0xE8, 0x0002
	ins := [2]keyInput{{typ: 1, ki: keybdInput{vk: vkNone}}, {typ: 1, ki: keybdInput{vk: vkNone, flags: keyUp}}}
	call(procSendInput, 2, uintptr(unsafe.Pointer(&ins[0])), unsafe.Sizeof(ins[0]))
}

// Close asks hwnd to close.
func Close(hwnd uintptr) { call(procPostMessageW, hwnd, wmClose, 0, 0) }

// ToggleMinimized minimizes or restores hwnd.
func ToggleMinimized(hwnd uintptr) {
	if IsIconic(hwnd) {
		call(procShowWindowAsync, hwnd, swRestore)
	} else {
		call(procShowWindowAsync, hwnd, swMinimize)
	}
}

// ToggleMaximized maximizes or restores hwnd.
func ToggleMaximized(hwnd uintptr) {
	if IsZoomed(hwnd) {
		call(procShowWindowAsync, hwnd, swRestore)
	} else {
		call(procShowWindowAsync, hwnd, swMaximize)
	}
}

// Minimize minimizes hwnd.
func Minimize(hwnd uintptr) { call(procShowWindowAsync, hwnd, swMinimize) }

// SetCursor moves the mouse pointer to x, y in DIPs.
func SetCursor(x, y float64) {
	px, py := Screen().ToPixel(x, y)
	call(procSetCursorPos, uintptr(px), uintptr(py))
}
