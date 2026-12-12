// Package windows lists, orders, focuses and pictures the windows CmdTab
// switches between.
package windows

import (
	"cmp"
	"slices"
	"strings"

	"cmdtab/internal/config"
)

// Rect is a rectangle in global screen coordinates (top-left origin).
type Rect struct{ X, Y, W, H float64 }

// Contains reports whether the point x, y lies in r.
func (r Rect) Contains(x, y float64) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// Center returns the center of r.
func (r Rect) Center() (x, y float64) { return r.X + r.W/2, r.Y + r.H/2 }

// Window is a window the switcher can show.
type Window struct {
	ID       uint32
	PID      int32
	AppName  string
	BundleID string
	Title    string
	Bounds   Rect

	Minimized      bool
	FullScreen     bool
	OnCurrentSpace bool
	AppHidden      bool
	// Windowless stands for a running app with no window: ID is 0, and
	// switching to it activates the app.
	Windowless bool
	// Order is the window's place in CoreGraphics' front-to-back order.
	Order int
}

// Label is what the switcher shows under the window.
func (w Window) Label() string {
	if w.Title != "" {
		return w.Title
	}
	return w.AppName
}

// Caption is the text under the window, as titles chooses.
func (w Window) Caption(titles config.Titles) string {
	switch {
	case w.Windowless || titles == config.TitlesApp:
		return w.AppName
	case titles == config.TitlesAppAndWindow && w.Title != "" && w.Title != w.AppName:
		return w.AppName + " — " + w.Title
	}
	return w.Label()
}

// Key identifies the window, or the app of a windowless entry.
func (w Window) Key() uint64 {
	if w.Windowless {
		return 1<<32 | uint64(uint32(w.PID))
	}
	return uint64(w.ID)
}

// Options selects the windows List returns.
type Options struct {
	AllSpaces        bool
	IncludeMinimized bool
	IncludeHidden    bool
	// IncludeFullscreen keeps full screen windows.
	IncludeFullscreen bool
	// OnlyPID keeps the windows of one app; 0 keeps all.
	OnlyPID int32
	// Display, when set, keeps the windows whose center is on it.
	Display *Rect
	// Excluded holds bundle IDs, bundle ID prefixes ending in a dot and app
	// names to leave out.
	Excluded []string
}

// Keep reports whether w passes the options' filters.
func (o Options) Keep(w Window) bool {
	if o.OnlyPID != 0 && w.PID != o.OnlyPID {
		return false
	}
	if w.Minimized && !o.IncludeMinimized {
		return false
	}
	if w.AppHidden && !o.IncludeHidden {
		return false
	}
	if w.FullScreen && !o.IncludeFullscreen {
		return false
	}
	if w.Windowless {
		return !config.AppMatches(o.Excluded, w.BundleID, w.AppName)
	}
	if !o.AllSpaces && !w.OnCurrentSpace && !w.Minimized && !w.AppHidden {
		return false
	}
	if o.Display != nil && !w.Minimized && !w.AppHidden {
		if !o.Display.Contains(w.Bounds.Center()) {
			return false
		}
	}
	return !config.AppMatches(o.Excluded, w.BundleID, w.AppName)
}

// Sort orders windows as a switcher should, by order:
//   - recently used: by recent use (rank from the MRU, lower first), windows
//     never seen focused after them in the order of the screen, then those
//     on other Spaces, hidden ones, minimized ones;
//   - recently created: newest first (CoreGraphics numbers windows in the
//     order they are made);
//   - alphabetical: by app name, then title.
//
// Windowless apps come last, by name.
func Sort(ws []Window, order config.Order, rank func(id uint32) int) {
	group := func(w Window) int {
		switch {
		case w.Windowless:
			return 4
		case w.Minimized:
			return 3
		case w.AppHidden:
			return 2
		case !w.OnCurrentSpace:
			return 1
		}
		return 0
	}
	slices.SortStableFunc(ws, func(a, b Window) int {
		if a.Windowless || b.Windowless {
			if a.Windowless && b.Windowless {
				return strings.Compare(strings.ToLower(a.AppName), strings.ToLower(b.AppName))
			}
			if a.Windowless {
				return 1
			}
			return -1
		}
		switch order {
		case config.OrderRecentlyCreated:
			return cmp.Compare(b.ID, a.ID)
		case config.OrderAlphabetical:
			if c := strings.Compare(strings.ToLower(a.AppName), strings.ToLower(b.AppName)); c != 0 {
				return c
			}
			if c := strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)); c != 0 {
				return c
			}
			return cmp.Compare(a.ID, b.ID)
		}
		ra, rb := rank(a.ID), rank(b.ID)
		switch {
		case ra >= 0 && rb >= 0:
			return ra - rb
		case ra >= 0:
			return -1
		case rb >= 0:
			return 1
		}
		if ga, gb := group(a), group(b); ga != gb {
			return ga - gb
		}
		return a.Order - b.Order
	})
}

// AddWindowless appends an entry for each app in apps that has no window
// in all, but Finder, which always runs.
func AddWindowless(ws, all []Window, apps []App) []Window {
	has := map[int32]bool{}
	for _, w := range all {
		has[w.PID] = true
	}
	for _, a := range apps {
		if has[a.PID] || a.BundleID == "com.apple.finder" {
			continue
		}
		ws = append(ws, Window{PID: a.PID, AppName: a.Name, BundleID: a.BundleID, AppHidden: a.Hidden, Windowless: true, OnCurrentSpace: true})
	}
	return ws
}

// App is a running app.
type App struct {
	PID      int32
	Name     string
	BundleID string
	Hidden   bool
}
