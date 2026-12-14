// Package config loads and saves CmdTab's settings.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// Hold is the modifier held through a switch.
type Hold string

const (
	HoldCommand Hold = "cmd"
	HoldOption  Hold = "opt"
	HoldControl Hold = "ctrl"
)

// NextKey is the key pressed with Hold to start a switch and go to the next window.
type NextKey string

const (
	NextTab   NextKey = "tab"
	NextGrave NextKey = "grave" // the key above Tab
)

// Apps is which apps' windows a shortcut shows.
type Apps string

const (
	AppsAll    Apps = "all"
	AppsActive Apps = "active"
)

// Release is what releasing Hold does.
type Release string

const (
	ReleaseFocus    Release = "focus"     // switch to the selection
	ReleaseKeepOpen Release = "keep-open" // stay open: Return or a click switches, Escape closes
)

// Shortcut is one way to start a switch, with its own filters.
type Shortcut struct {
	Enabled   bool    `json:"enabled"`
	Hold      Hold    `json:"hold"`
	Next      NextKey `json:"next"`
	Apps      Apps    `json:"apps"`
	AllSpaces bool    `json:"allSpaces"`
	OnRelease Release `json:"onRelease"`
}

// Order is how the switcher sorts windows.
type Order string

const (
	OrderRecentlyUsed    Order = "recently-used"
	OrderRecentlyCreated Order = "recently-created"
	OrderAlphabetical    Order = "alphabetical"
)

// Style is how the switcher shows windows.
type Style string

const (
	StyleThumbnails Style = "thumbnails"
	StyleAppIcons   Style = "app-icons"
	StyleTitles     Style = "titles"
)

// Titles is the text under each window.
type Titles string

const (
	TitlesWindow       Titles = "window"
	TitlesApp          Titles = "app"
	TitlesAppAndWindow Titles = "app-and-window"
)

// Truncation is where a title too long to show is cut.
type Truncation string

const (
	TruncateEnd    Truncation = "end"
	TruncateMiddle Truncation = "middle"
	TruncateStart  Truncation = "start"
)

// Screen is the display the switcher shows on.
type Screen string

const (
	ScreenMouse  Screen = "mouse"  // the display with the mouse
	ScreenActive Screen = "active" // the display with the focused window
	ScreenMain   Screen = "main"   // the display with the menu bar
)

// CursorFollow moves the mouse to the window switched to.
type CursorFollow string

const (
	CursorNever       CursorFollow = "never"
	CursorAlways      CursorFollow = "always"
	CursorOtherScreen CursorFollow = "other-screen" // only when it is on another display
)

// Settings are the user's choices.
type Settings struct {
	// Shortcuts holds the two shortcuts: by default ⌘Tab for every window
	// and ⌥Tab for the active app's.
	Shortcuts []Shortcut `json:"shortcuts"`

	IncludeMinimized  bool `json:"includeMinimized"`
	IncludeHidden     bool `json:"includeHidden"`
	IncludeFullscreen bool `json:"includeFullscreen"`
	// WindowlessApps lists running apps without windows after the windows.
	WindowlessApps bool `json:"windowlessApps"`
	// ActiveDisplayOnly keeps the windows on the display the switcher shows on.
	ActiveDisplayOnly bool  `json:"activeDisplayOnly"`
	Order             Order `json:"order"`

	Style Style `json:"style"`
	// ListColumns is the number of columns of the titles style, 1 to 4,
	// or 0 for as many as fit.
	ListColumns int        `json:"listColumns"`
	Titles      Titles     `json:"titles"`
	Truncation  Truncation `json:"truncation"`
	Screen      Screen     `json:"screen"`
	// ShowDelayMs is how long the hold key must be held after the next key
	// before the panel shows; a quicker switch goes straight to the
	// previous window.
	ShowDelayMs int `json:"showDelayMs"`
	// ThumbnailWidth is a thumbnail's width in points.
	ThumbnailWidth int `json:"thumbnailWidth"`

	// QuickJump labels the windows with two-key codes (11, 12, … with
	// QuickKeys "123456789"); typing one selects its window, and with
	// QuickJumpSwitch switches to it at once.
	QuickJump       bool   `json:"quickJump"`
	QuickKeys       string `json:"quickKeys"`
	QuickJumpSwitch bool   `json:"quickJumpSwitch"`

	MouseHover      bool         `json:"mouseHover"`
	CursorFollow    CursorFollow `json:"cursorFollow"`
	PreviewSelected bool         `json:"previewSelected"`

	// ExcludedApps holds bundle IDs or app names to leave out.
	ExcludedApps []string `json:"excludedApps"`
	// IgnoreApps holds the apps in which the shortcuts go to the app
	// rather than to CmdTab; IgnoreAppsFullscreen those in which they do
	// while the app's window is full screen (remote desktops, VMs).
	IgnoreApps           []string `json:"ignoreApps"`
	IgnoreAppsFullscreen []string `json:"ignoreAppsFullscreen"`

	// Settings of version 0.1, read once and moved into Shortcuts.
	LegacyCmdTabEnabled   *bool  `json:"cmdTabEnabled,omitempty"`
	LegacyCmdTabScope     string `json:"cmdTabScope,omitempty"`
	LegacyOptTabEnabled   *bool  `json:"optTabEnabled,omitempty"`
	LegacyOptTabAllSpaces *bool  `json:"optTabAllSpaces,omitempty"`
}

// DefaultShortcuts returns ⌘Tab for every window and ⌥Tab for the active
// app's windows.
func DefaultShortcuts() []Shortcut {
	return []Shortcut{
		{Enabled: true, Hold: HoldCommand, Next: NextTab, Apps: AppsAll, AllSpaces: true, OnRelease: ReleaseFocus},
		{Enabled: true, Hold: HoldOption, Next: NextTab, Apps: AppsActive, AllSpaces: true, OnRelease: ReleaseFocus},
	}
}

// DefaultQuickKeys are the keys of the window codes: 11 to 99.
const DefaultQuickKeys = "123456789"

// QuickKeyRunes returns the distinct keys of keys, lowercased, without
// spaces: those that make the window codes.
func QuickKeyRunes(keys string) []rune {
	var out []rune
	for _, r := range strings.ToLower(keys) {
		if !unicode.IsSpace(r) && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}

// Defaults returns the settings of a first launch.
func Defaults() Settings {
	return Settings{
		Shortcuts:         DefaultShortcuts(),
		IncludeMinimized:  true,
		IncludeHidden:     true,
		IncludeFullscreen: true,
		WindowlessApps:    false,
		Order:             OrderRecentlyUsed,
		Style:             StyleThumbnails,
		ListColumns:       1,
		QuickJump:         true,
		QuickKeys:         DefaultQuickKeys,
		Titles:            TitlesWindow,
		Truncation:        TruncateEnd,
		Screen:            ScreenMouse,
		ShowDelayMs:       120,
		ThumbnailWidth:    220,
		CursorFollow:      CursorNever,
		IgnoreAppsFullscreen: []string{
			"com.microsoft.rdc.macos", // Windows App (Remote Desktop)
			"com.apple.ScreenSharing",
			"com.teamviewer.TeamViewer",
			"org.virtualbox.app.VirtualBoxVM",
			"com.parallels.", // a prefix: every Parallels app
			"com.vmware.fusion",
		},
	}
}

func oneOf[T ~string](v T, def T, all ...T) T {
	if slices.Contains(all, v) {
		return v
	}
	return def
}

func cleanList(list []string) []string {
	var out []string
	for _, a := range list {
		if a = strings.TrimSpace(a); a != "" && !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out
}

// Normalize moves legacy settings over and replaces out-of-range values.
func (s *Settings) Normalize() {
	d := Defaults()
	if len(s.Shortcuts) == 0 {
		s.Shortcuts = DefaultShortcuts()
		if s.LegacyCmdTabEnabled != nil {
			s.Shortcuts[0].Enabled = *s.LegacyCmdTabEnabled
		}
		if s.LegacyCmdTabScope == "current-space" {
			s.Shortcuts[0].AllSpaces = false
		}
		if s.LegacyOptTabEnabled != nil {
			s.Shortcuts[1].Enabled = *s.LegacyOptTabEnabled
		}
		if s.LegacyOptTabAllSpaces != nil {
			s.Shortcuts[1].AllSpaces = *s.LegacyOptTabAllSpaces
		}
	}
	s.LegacyCmdTabEnabled, s.LegacyCmdTabScope, s.LegacyOptTabEnabled, s.LegacyOptTabAllSpaces = nil, "", nil, nil
	for len(s.Shortcuts) < 2 {
		s.Shortcuts = append(s.Shortcuts, DefaultShortcuts()[len(s.Shortcuts)])
	}
	s.Shortcuts = s.Shortcuts[:2]
	for i := range s.Shortcuts {
		sc, def := &s.Shortcuts[i], DefaultShortcuts()[i]
		sc.Hold = oneOf(sc.Hold, def.Hold, HoldCommand, HoldOption, HoldControl)
		sc.Next = oneOf(sc.Next, def.Next, NextTab, NextGrave)
		sc.Apps = oneOf(sc.Apps, def.Apps, AppsAll, AppsActive)
		sc.OnRelease = oneOf(sc.OnRelease, def.OnRelease, ReleaseFocus, ReleaseKeepOpen)
	}
	s.Order = oneOf(s.Order, d.Order, OrderRecentlyUsed, OrderRecentlyCreated, OrderAlphabetical)
	s.Style = oneOf(s.Style, d.Style, StyleThumbnails, StyleAppIcons, StyleTitles)
	s.Titles = oneOf(s.Titles, d.Titles, TitlesWindow, TitlesApp, TitlesAppAndWindow)
	s.Truncation = oneOf(s.Truncation, d.Truncation, TruncateEnd, TruncateMiddle, TruncateStart)
	s.Screen = oneOf(s.Screen, d.Screen, ScreenMouse, ScreenActive, ScreenMain)
	s.CursorFollow = oneOf(s.CursorFollow, d.CursorFollow, CursorNever, CursorAlways, CursorOtherScreen)
	s.ShowDelayMs = min(max(s.ShowDelayMs, 0), 1000)
	s.ListColumns = min(max(s.ListColumns, 0), 4)
	if keys := QuickKeyRunes(s.QuickKeys); len(keys) < 2 {
		s.QuickKeys = DefaultQuickKeys // one key makes a single code
	} else {
		s.QuickKeys = string(keys)
	}
	if s.ThumbnailWidth == 0 {
		s.ThumbnailWidth = d.ThumbnailWidth
	}
	s.ThumbnailWidth = min(max(s.ThumbnailWidth, 120), 400)
	s.ExcludedApps = cleanList(s.ExcludedApps)
	s.IgnoreApps = cleanList(s.IgnoreApps)
	s.IgnoreAppsFullscreen = cleanList(s.IgnoreAppsFullscreen)
}

// AppMatches reports whether an app with this bundle ID and name is in
// list, by bundle ID, by name (ignoring case), or by a bundle ID prefix
// ending in a dot ("com.parallels.").
func AppMatches(list []string, bundleID, name string) bool {
	for _, e := range list {
		switch {
		case e == "":
		case strings.EqualFold(e, bundleID), strings.EqualFold(e, name):
			return true
		case strings.HasSuffix(e, ".") && bundleID != "" && strings.HasPrefix(strings.ToLower(bundleID), strings.ToLower(e)):
			return true
		}
	}
	return false
}

// Load reads the settings at path; a missing file gives the defaults.
func Load(path string) (Settings, error) {
	s := Defaults()
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	s.Shortcuts = nil // a file of version 0.1 has none: Normalize migrates it
	if err := json.Unmarshal(b, &s); err != nil {
		return Defaults(), err
	}
	s.Normalize()
	return s, nil
}

// Save writes the settings to path atomically.
func Save(path string, s Settings) error {
	s.Normalize()
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
