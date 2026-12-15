//go:build darwin

package windows

import (
	"os"
	"slices"
	"sync"

	"cmdtab/internal/config"

	"cmdtab/internal/darwin"
)

var selfPID = int32(os.Getpid())

// Enumerate returns the user's real windows, unfiltered by Options, in
// CoreGraphics' front-to-back order.
func Enumerate() []Window {
	all := darwin.WindowList(darwin.WindowListOptionAll | darwin.WindowListExcludeDesktopElements)
	onscreen := map[uint32]bool{}
	for _, w := range darwin.WindowList(darwin.WindowListOptionOnScreenOnly | darwin.WindowListExcludeDesktopElements) {
		onscreen[w.ID] = true
	}

	apps := map[int32]darwin.AppInfo{}
	var cands []darwin.WindowInfo
	for _, w := range all {
		if w.Layer != 0 || w.Alpha <= 0 || w.Bounds.W < 60 || w.Bounds.H < 40 || w.PID == selfPID {
			continue
		}
		app, ok := apps[w.PID]
		if !ok {
			app = darwin.App(w.PID)
			apps[w.PID] = app
		}
		// Background-only processes have no windows to switch to; accessory
		// (menu bar) apps only count while their windows show.
		if !app.Exists || app.Policy == 2 || (app.Policy == 1 && !onscreen[w.ID]) {
			continue
		}
		cands = append(cands, w)
	}

	// What Accessibility says of each app's windows, asked concurrently as a
	// slow app answers in up to a quarter second.
	axTrusted := darwin.AccessibilityTrusted()
	type axResult struct {
		byID map[uint32]darwin.AXWindow
		ok   bool
	}
	axByPID := map[int32]axResult{}
	if axTrusted {
		var mu sync.Mutex
		var wg sync.WaitGroup
		for pid := range apps {
			wg.Go(func() {
				list := darwin.AppWindows(pid)
				r := axResult{byID: make(map[uint32]darwin.AXWindow, len(list)), ok: list != nil}
				for _, w := range list {
					if w.ID != 0 {
						r.byID[w.ID] = w
					}
				}
				mu.Lock()
				axByPID[pid] = r
				mu.Unlock()
			})
		}
		wg.Wait()
	}

	ids := make([]uint32, len(cands))
	for i, w := range cands {
		ids[i] = w.ID
	}
	onSpace, spacesKnown := darwin.WindowsOnSpaces(ids)

	out := make([]Window, 0, len(cands))
	for i, w := range cands {
		app := apps[w.PID]
		axr := axByPID[w.PID]
		axw, inAX := axr.byID[w.ID]
		if inAX && axw.Subrole != "" && axw.Subrole != "AXStandardWindow" && axw.Subrole != "AXDialog" {
			continue // palettes, sheets, popovers
		}
		win := Window{
			ID:             w.ID,
			PID:            w.PID,
			AppName:        app.Name,
			BundleID:       app.BundleID,
			Title:          w.Name,
			Bounds:         Rect{w.Bounds.X, w.Bounds.Y, w.Bounds.W, w.Bounds.H},
			Minimized:      inAX && axw.Minimized,
			FullScreen:     inAX && axw.FullScreen,
			OnCurrentSpace: onscreen[w.ID],
			AppHidden:      app.Hidden,
			Order:          i,
		}
		if win.AppName == "" {
			win.AppName = w.Owner
		}
		if inAX && axw.Title != "" {
			win.Title = axw.Title
		}
		switch {
		case win.Minimized:
		case win.OnCurrentSpace:
			// Windows on screen the app doesn't report are overlays and the like.
			if axr.ok && !inAX {
				continue
			}
		case app.Hidden:
			if spacesKnown && !onSpace[w.ID] && !inAX {
				continue
			}
		default:
			// Off screen and not minimized: on another Space, or a helper
			// window that belongs to none.
			if spacesKnown && !onSpace[w.ID] {
				continue
			}
			if !spacesKnown && w.Name == "" {
				continue
			}
		}
		out = append(out, win)
	}
	return out
}

// List returns the windows o selects, and the windowless apps when
// windowless is set, sorted by order; and every window there is.
func List(o Options, order config.Order, windowless bool, mru *MRU) (selected, all []Window) {
	all = Enumerate()
	alive := make(map[uint32]bool, len(all))
	cands := all
	if windowless {
		var apps []App
		for _, a := range darwin.RunningApps() {
			if a.PID != selfPID {
				apps = append(apps, App{PID: a.PID, Name: a.Name, BundleID: a.BundleID, Hidden: a.Hidden})
			}
		}
		cands = AddWindowless(slices.Clone(all), all, apps)
	}
	var out []Window
	for _, w := range cands {
		alive[w.ID] = true
		if o.Keep(w) {
			out = append(out, w)
		}
	}
	mru.Retain(alive)
	Sort(out, order, mru.Ranker())
	return out, all
}

// FrontmostApp describes the active app.
func FrontmostApp() App {
	a := darwin.App(darwin.FrontmostPID())
	return App{PID: a.PID, Name: a.Name, BundleID: a.BundleID, Hidden: a.Hidden}
}

// FrontmostFullScreen reports whether the active app's focused window is
// full screen.
func FrontmostFullScreen(pid int32) bool {
	id := darwin.FocusedWindowID(pid)
	if id == 0 {
		return false
	}
	for _, w := range darwin.AppWindows(pid) {
		if w.ID == id {
			return w.FullScreen
		}
	}
	return false
}

// Close closes w. Windowless entries do nothing.
func Close(w Window) {
	if !w.Windowless {
		darwin.CloseWindow(w.PID, w.ID)
	}
}

// ToggleMinimized minimizes or restores w.
func ToggleMinimized(w Window) {
	if !w.Windowless {
		darwin.ToggleMinimized(w.PID, w.ID)
	}
}

// ToggleFullScreen makes w full screen or takes it out.
func ToggleFullScreen(w Window) {
	if !w.Windowless {
		darwin.ToggleFullScreen(w.PID, w.ID)
	}
}

// Quit asks w's app to quit.
func Quit(w Window) { darwin.QuitApp(w.PID) }

// ToggleHidden hides or shows w's app.
func ToggleHidden(w Window) { darwin.ToggleHidden(w.PID) }

// WarpCursor moves the mouse pointer to x, y.
func WarpCursor(x, y float64) { darwin.WarpCursor(darwin.CGPoint{X: x, Y: y}) }

// FrontmostPID returns the process ID of the active app.
func FrontmostPID() int32 { return darwin.FrontmostPID() }

// FocusedWindow returns the active app's focused window, 0 if unknown.
func FocusedWindow() uint32 {
	pid := darwin.FrontmostPID()
	if pid == 0 || pid == selfPID {
		return 0
	}
	return darwin.FocusedWindowID(pid)
}

// Focus brings w to the front: unhides its app, switches to its Space,
// un-minimizes it, makes it key and raises it.
func Focus(w Window) {
	if w.Windowless {
		darwin.ActivateApp(w.PID)
		return
	}
	if w.AppHidden {
		darwin.UnhideApp(w.PID)
	}
	if w.Minimized {
		darwin.RaiseWindow(w.PID, w.ID)
	}
	ok := darwin.FocusWindow(w.PID, w.ID)
	darwin.RaiseWindow(w.PID, w.ID)
	if !ok {
		darwin.ActivateApp(w.PID)
	}
}

// Bounds returns where window id is on the screen, if it is on screen.
func Bounds(id uint32) (Rect, bool) {
	if id == 0 {
		return Rect{}, false
	}
	for _, w := range darwin.WindowList(darwin.WindowListOptionOnScreenOnly | darwin.WindowListExcludeDesktopElements) {
		if w.ID == id {
			return Rect{w.Bounds.X, w.Bounds.Y, w.Bounds.W, w.Bounds.H}, true
		}
	}
	return Rect{}, false
}
