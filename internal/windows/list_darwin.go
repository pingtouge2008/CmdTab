//go:build darwin

package windows

import (
	"os"
	"sync"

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

// List returns the windows o selects, ordered for switching, and every
// window there is.
func List(o Options, mru *MRU) (selected, all []Window) {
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
	Sort(out, mru.Ranker())
	return out, all
}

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
