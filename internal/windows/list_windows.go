package windows

import (
	"image"
	"os"
	"path/filepath"
	"sync"

	"cmdtab/internal/config"
	"cmdtab/internal/win32"
)

var selfPID = uint32(os.Getpid())

// handles remembers which window of each process Enumerate saw last, for
// its icon.
var handles = struct {
	sync.Mutex
	byPID map[int32]uintptr
}{byPID: map[int32]uintptr{}}

// Enumerate returns the windows Windows' own Alt+Tab shows, front to back.
// Windows on other virtual desktops are cloaked and left out.
func Enumerate() []Window {
	infos := win32.TopWindows(selfPID)
	out := make([]Window, 0, len(infos))
	byPID := map[int32]uintptr{}
	for i, w := range infos {
		p := win32.ProcessOf(w.PID)
		win := Window{
			ID:             uint32(w.HWND), // window handles fit in 32 bits
			PID:            int32(w.PID),
			AppName:        p.Name,
			BundleID:       filepath.Base(p.Path), // "chrome.exe", as the exceptions name apps
			Title:          w.Title,
			Bounds:         Rect{w.Bounds.X, w.Bounds.Y, w.Bounds.W, w.Bounds.H},
			Minimized:      w.Minimized,
			FullScreen:     w.FullScreen,
			OnCurrentSpace: true,
			Order:          i,
		}
		if win.AppName == "" {
			win.AppName = w.Title
		}
		if _, ok := byPID[win.PID]; !ok {
			byPID[win.PID] = w.HWND
		}
		out = append(out, win)
	}
	handles.Lock()
	handles.byPID = byPID
	handles.Unlock()
	return out
}

// List returns the windows o selects, sorted by order, and every window
// there is. Windows has no windowless apps to add.
func List(o Options, order config.Order, _ bool, mru *MRU) (selected, all []Window) {
	all = Enumerate()
	alive := make(map[uint32]bool, len(all))
	var out []Window
	for _, w := range all {
		alive[w.ID] = true
		if o.Keep(w) {
			out = append(out, w)
		}
	}
	mru.Retain(alive)
	Sort(out, order, mru.Ranker())
	return out, all
}

func hwnd(id uint32) uintptr { return uintptr(id) }

// FrontmostApp describes the active window's app.
func FrontmostApp() App {
	fg := win32.ForegroundWindow()
	if fg == 0 {
		return App{}
	}
	p := win32.ProcessOf(win32.WindowPID(fg))
	return App{PID: int32(p.PID), Name: p.Name, BundleID: filepath.Base(p.Path)}
}

// FrontmostFullScreen reports whether the active window fills its display.
func FrontmostFullScreen(int32) bool { return win32.IsFullScreen(win32.ForegroundWindow()) }

// Close closes w.
func Close(w Window) { win32.Close(hwnd(w.ID)) }

// ToggleMinimized minimizes or restores w.
func ToggleMinimized(w Window) { win32.ToggleMinimized(hwnd(w.ID)) }

// ToggleFullScreen maximizes or restores w: Windows has no full screen
// every app shares.
func ToggleFullScreen(w Window) { win32.ToggleMaximized(hwnd(w.ID)) }

// Quit closes every window of w's app.
func Quit(w Window) {
	for _, o := range Enumerate() {
		if o.PID == w.PID {
			win32.Close(hwnd(o.ID))
		}
	}
}

// ToggleHidden minimizes every window of w's app: Windows doesn't hide apps.
func ToggleHidden(w Window) {
	for _, o := range Enumerate() {
		if o.PID == w.PID && !o.Minimized {
			win32.Minimize(hwnd(o.ID))
		}
	}
}

// WarpCursor moves the mouse pointer to x, y.
func WarpCursor(x, y float64) { win32.SetCursor(x, y) }

// FrontmostPID returns the process of the active window.
func FrontmostPID() int32 { return int32(win32.WindowPID(win32.ForegroundWindow())) }

// FocusedWindow returns the active window, 0 if it isn't one to switch to.
func FocusedWindow() uint32 {
	fg := win32.ForegroundWindow()
	if fg == 0 || win32.WindowPID(fg) == selfPID {
		return 0
	}
	return uint32(fg)
}

// Focus restores w if minimized and brings it to the front.
func Focus(w Window) { win32.Focus(hwnd(w.ID)) }

// Bounds returns where window id is on the screen, if it is on screen.
func Bounds(id uint32) (Rect, bool) {
	if id == 0 {
		return Rect{}, false
	}
	r, ok := win32.WindowBounds(hwnd(id))
	return Rect{r.X, r.Y, r.W, r.H}, ok
}

func canCapture() bool { return true }

func appIcon(pid int32, size int) *image.RGBA {
	handles.Lock()
	h := handles.byPID[pid]
	handles.Unlock()
	return win32.AppIcon(win32.ProcessOf(uint32(pid)).Path, h, size)
}

func captureThumb(w Window, maxW, maxH int) *image.RGBA {
	return win32.CaptureWindow(hwnd(w.ID), maxW, maxH, 1)
}

// CaptureFull takes a picture of w at up to maxW x maxH pixels, nil when it
// can't or shows nothing.
func CaptureFull(w Window, maxW, maxH int) *image.RGBA {
	if w.Minimized {
		return nil
	}
	return win32.CaptureWindow(hwnd(w.ID), maxW, maxH, 2)
}

// ReleaseMemory gives the memory held free back to the system.
func ReleaseMemory() { debugFreeOSMemory() }

// Image is a picture the system took; Windows has none to show full size.
type Image = uintptr

// CaptureImage takes no picture on Windows: the full-size preview is
// macOS only.
func CaptureImage(Window) Image { return 0 }

// ReleaseImage does nothing on Windows.
func ReleaseImage(Image) {}
