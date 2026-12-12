//go:build darwin

package darwin

import (
	"encoding/binary"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	axUIElementCreateApplication   func(pid int32) CFRef
	axUIElementCopyAttributeValue  func(el, attr CFRef, out *CFRef) int32
	axUIElementSetAttributeValue   func(el, attr, value CFRef) int32
	axUIElementPerformAction       func(el, action CFRef) int32
	axUIElementSetMessagingTimeout func(el CFRef, seconds float32) int32
	axUIElementGetWindow           func(el CFRef, out *uint32) int32
	axUIElementCreateWithToken     func(data CFRef) CFRef
	axIsProcessTrusted             func() bool
	cfDataCreate                   func(alloc uintptr, b unsafe.Pointer, n int) CFRef
)

var ax struct {
	windows, title, minimized, subrole, main, raise, focusedWindow,
	fullScreen, closeButton, press CFRef
}

func initAX() {
	reg := func(fptr any, name string) { purego.RegisterLibFunc(fptr, libHI, name) }
	reg(&axUIElementCreateApplication, "AXUIElementCreateApplication")
	reg(&axUIElementCopyAttributeValue, "AXUIElementCopyAttributeValue")
	reg(&axUIElementSetAttributeValue, "AXUIElementSetAttributeValue")
	reg(&axUIElementPerformAction, "AXUIElementPerformAction")
	reg(&axUIElementSetMessagingTimeout, "AXUIElementSetMessagingTimeout")
	reg(&axIsProcessTrusted, "AXIsProcessTrusted")
	optional(&axUIElementGetWindow, libHI, "_AXUIElementGetWindow")
	optional(&axUIElementCreateWithToken, libHI, "_AXUIElementCreateWithRemoteToken")
	purego.RegisterLibFunc(&cfDataCreate, libCF, "CFDataCreate")

	ax.windows = CFStr("AXWindows")
	ax.title = CFStr("AXTitle")
	ax.minimized = CFStr("AXMinimized")
	ax.subrole = CFStr("AXSubrole")
	ax.main = CFStr("AXMain")
	ax.raise = CFStr("AXRaise")
	ax.focusedWindow = CFStr("AXFocusedWindow")
	ax.fullScreen = CFStr("AXFullScreen")
	ax.closeButton = CFStr("AXCloseButton")
	ax.press = CFStr("AXPress")
}

// AccessibilityTrusted reports the Accessibility permission.
func AccessibilityTrusted() bool { return axIsProcessTrusted() }

// AXWindow describes a window as the Accessibility API sees it.
type AXWindow struct {
	ID         uint32
	Title      string
	Minimized  bool
	FullScreen bool
	Subrole    string
}

func copyAttr(el, attr CFRef) CFRef {
	var v CFRef
	if axUIElementCopyAttributeValue(el, attr, &v) != 0 {
		return 0
	}
	return v
}

func windowID(el CFRef) uint32 {
	if axUIElementGetWindow == nil {
		return 0
	}
	var id uint32
	if axUIElementGetWindow(el, &id) != 0 {
		return 0
	}
	return id
}

func appElement(pid int32) CFRef {
	app := axUIElementCreateApplication(pid)
	if app != 0 {
		// A hung app must not stall the switcher.
		axUIElementSetMessagingTimeout(app, 0.25)
	}
	return app
}

func describe(el CFRef) AXWindow {
	w := AXWindow{ID: windowID(el)}
	if t := copyAttr(el, ax.title); t != 0 {
		w.Title = GoString(t)
		CFRelease(t)
	}
	if m := copyAttr(el, ax.minimized); m != 0 {
		w.Minimized = Bool(m)
		CFRelease(m)
	}
	if f := copyAttr(el, ax.fullScreen); f != 0 {
		w.FullScreen = Bool(f)
		CFRelease(f)
	}
	if s := copyAttr(el, ax.subrole); s != 0 {
		w.Subrole = GoString(s)
		CFRelease(s)
	}
	return w
}

// AppWindows lists the windows an app reports through Accessibility: those
// on the current Space and the minimized ones.
func AppWindows(pid int32) []AXWindow {
	app := appElement(pid)
	if app == 0 {
		return nil
	}
	defer CFRelease(app)
	arr := copyAttr(app, ax.windows)
	if arr == 0 {
		return nil
	}
	defer CFRelease(arr)
	if CFGetTypeID(arr) != CFArrayGetTypeID() {
		return nil
	}
	n := CFArrayGetCount(arr)
	out := make([]AXWindow, 0, n)
	for i := range n {
		out = append(out, describe(CFArrayGetValueAtIndex(arr, i)))
	}
	return out
}

// FocusedWindowID returns the CG window ID of an app's focused window.
func FocusedWindowID(pid int32) uint32 {
	app := appElement(pid)
	if app == 0 {
		return 0
	}
	defer CFRelease(app)
	w := copyAttr(app, ax.focusedWindow)
	if w == 0 {
		return 0
	}
	defer CFRelease(w)
	return windowID(w)
}

// findWindow returns a retained AX element of window wid of app pid. It
// first looks at AXWindows, then, as windows on other Spaces aren't
// listed there, asks for elements by remote token.
func findWindow(pid int32, wid uint32) CFRef {
	app := appElement(pid)
	if app == 0 {
		return 0
	}
	defer CFRelease(app)
	if arr := copyAttr(app, ax.windows); arr != 0 {
		defer CFRelease(arr)
		if CFGetTypeID(arr) == CFArrayGetTypeID() {
			for i := range CFArrayGetCount(arr) {
				el := CFArrayGetValueAtIndex(arr, i)
				if windowID(el) == wid {
					return CFRetain(el)
				}
			}
		}
	}
	return findByToken(pid, wid)
}

var tokenMu sync.Mutex

func findByToken(pid int32, wid uint32) CFRef {
	if axUIElementCreateWithToken == nil {
		return 0
	}
	tokenMu.Lock()
	defer tokenMu.Unlock()
	var tok [20]byte
	binary.LittleEndian.PutUint32(tok[0:], uint32(pid))
	binary.LittleEndian.PutUint32(tok[4:], 0)
	binary.LittleEndian.PutUint32(tok[8:], 0x636f636f) // 'coco'
	for id := uint64(0); id < 1000; id++ {
		binary.LittleEndian.PutUint64(tok[12:], id)
		data := cfDataCreate(0, unsafe.Pointer(&tok[0]), len(tok))
		el := axUIElementCreateWithToken(data)
		CFRelease(data)
		if el == 0 {
			continue
		}
		if windowID(el) == wid {
			return el
		}
		CFRelease(el)
	}
	return 0
}

// RaiseWindow un-minimizes window wid of app pid, makes it its app's main
// window and raises it. It reports whether it found the window.
func RaiseWindow(pid int32, wid uint32) bool {
	el := findWindow(pid, wid)
	if el == 0 {
		return false
	}
	defer CFRelease(el)
	axUIElementSetMessagingTimeout(el, 0.5)
	if m := copyAttr(el, ax.minimized); m != 0 {
		if Bool(m) {
			axUIElementSetAttributeValue(el, ax.minimized, KCFBooleanFalse)
		}
		CFRelease(m)
	}
	axUIElementSetAttributeValue(el, ax.main, KCFBooleanTrue)
	axUIElementPerformAction(el, ax.raise)
	return true
}

func withWindow(pid int32, wid uint32, fn func(el CFRef)) bool {
	el := findWindow(pid, wid)
	if el == 0 {
		return false
	}
	defer CFRelease(el)
	axUIElementSetMessagingTimeout(el, 0.5)
	fn(el)
	return true
}

func toggle(el, attr CFRef) {
	on := false
	if v := copyAttr(el, attr); v != 0 {
		on = Bool(v)
		CFRelease(v)
	}
	val := KCFBooleanTrue
	if on {
		val = KCFBooleanFalse
	}
	axUIElementSetAttributeValue(el, attr, val)
}

// CloseWindow presses the close button of window wid of app pid.
func CloseWindow(pid int32, wid uint32) bool {
	ok := false
	withWindow(pid, wid, func(el CFRef) {
		if b := copyAttr(el, ax.closeButton); b != 0 {
			ok = axUIElementPerformAction(b, ax.press) == 0
			CFRelease(b)
		}
	})
	return ok
}

// ToggleMinimized minimizes window wid of app pid, or un-minimizes it.
func ToggleMinimized(pid int32, wid uint32) bool {
	return withWindow(pid, wid, func(el CFRef) { toggle(el, ax.minimized) })
}

// ToggleFullScreen makes window wid of app pid full screen, or not.
func ToggleFullScreen(pid int32, wid uint32) bool {
	return withWindow(pid, wid, func(el CFRef) { toggle(el, ax.fullScreen) })
}
