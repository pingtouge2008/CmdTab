// Package config loads and saves CmdTab's settings.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode"
)

// Mod is a modifier key of a shortcut.
type Mod string

const (
	ModControl Mod = "ctrl"
	ModOption  Mod = "opt"
	ModShift   Mod = "shift"
	ModCommand Mod = "cmd"
)

// ModOrder is the order a Mac writes modifiers in: ⌃⌥⇧⌘.
var ModOrder = []Mod{ModControl, ModOption, ModShift, ModCommand}

// Hold and NextKey are the shortcut fields of version 0.2, read once and
// moved into Mods and Key.
type (
	Hold    string
	NextKey string
)

// Virtual key codes the default shortcuts use.
const (
	KeyCodeTab   = 48
	KeyCodeGrave = 50 // the key above Tab
	// KeyNone is the key of a shortcut not recorded yet.
	KeyNone = -1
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

// Shortcut is one way to start a switch, with its own filters: hold Mods
// and press Key.
type Shortcut struct {
	Enabled bool  `json:"enabled"`
	Mods    []Mod `json:"mods"`
	// Key is the virtual key code, KeyNone until recorded; KeyName how the
	// keyboard layout named it then, for display.
	Key       int     `json:"key"`
	KeyName   string  `json:"keyName"`
	Apps      Apps    `json:"apps"`
	AllSpaces bool    `json:"allSpaces"`
	OnRelease Release `json:"onRelease"`

	LegacyHold Hold    `json:"hold,omitempty"`
	LegacyNext NextKey `json:"next,omitempty"`
}

// Ready reports whether the shortcut has a key and a modifier other than ⇧.
func (sc Shortcut) Ready() bool {
	if sc.Key < 0 {
		return false
	}
	for _, m := range sc.Mods {
		if m != ModShift {
			return true
		}
	}
	return false
}

// NewShortcut returns a shortcut to record, for every window.
func NewShortcut() Shortcut {
	return Shortcut{Enabled: true, Key: KeyNone, Apps: AppsAll, AllSpaces: true, OnRelease: ReleaseFocus}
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
	// StyleTitlesPreview lists the titles on the left and previews the
	// selected window on the right.
	StyleTitlesPreview Style = "titles-preview"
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

// Theme is the appearance of the panel and the settings.
type Theme string

const (
	ThemeSystem Theme = "system" // follow the system
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"
)

// Settings are the user's choices.
type Settings struct {
	// Shortcuts holds the shortcuts: by default ⌘Tab for every window and
	// ⌥Tab for the active app's; the user changes them and adds more.
	Shortcuts []Shortcut `json:"shortcuts"`

	IncludeMinimized  bool `json:"includeMinimized"`
	IncludeHidden     bool `json:"includeHidden"`
	IncludeFullscreen bool `json:"includeFullscreen"`
	// WindowlessApps lists running apps without windows after the windows.
	WindowlessApps bool `json:"windowlessApps"`
	// ActiveDisplayOnly keeps the windows on the display the switcher shows on.
	ActiveDisplayOnly bool  `json:"activeDisplayOnly"`
	Order             Order `json:"order"`

	Theme Theme `json:"theme"`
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

	// PinyinSearch lets the filter match Chinese titles by pinyin: "zd" or
	// "zhongduan" finds 终端; PinyinFuzzy also takes z for zh, c for ch, s
	// for sh, n for l, and an, en, in for ang, eng, ing.
	PinyinSearch bool `json:"pinyinSearch"`
	PinyinFuzzy  bool `json:"pinyinFuzzy"`

	// QuickJump labels the windows with two-key codes (11, 12, … with
	// QuickKeys "123456789"); typing one selects its window, and with
	// QuickJumpSwitch switches to it at once.
	QuickJump       bool   `json:"quickJump"`
	QuickKeys       string `json:"quickKeys"`
	QuickJumpSwitch bool   `json:"quickJumpSwitch"`

	MouseHover bool `json:"mouseHover"`
	// MouseScroll has scrolling (a mouse wheel, two fingers on a
	// trackpad) move the selection while the panel shows.
	MouseScroll bool `json:"mouseScroll"`
	// RememberSearches puts first the window the user switched to after
	// typing the same query before.
	RememberSearches bool `json:"rememberSearches"`
	// MinimizedLast lists minimized windows and those of hidden apps after
	// the others.
	MinimizedLast   bool         `json:"minimizedLast"`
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
// app's windows; on Windows Alt+Tab and Ctrl+Alt+Tab, Alt being ⌥.
func DefaultShortcuts() []Shortcut {
	if runtime.GOOS == "windows" {
		return []Shortcut{
			{Enabled: true, Mods: []Mod{ModOption}, Key: KeyCodeTab, KeyName: "Tab", Apps: AppsAll, AllSpaces: true, OnRelease: ReleaseFocus},
			{Enabled: true, Mods: []Mod{ModControl, ModOption}, Key: KeyCodeTab, KeyName: "Tab", Apps: AppsActive, AllSpaces: true, OnRelease: ReleaseFocus},
		}
	}
	return []Shortcut{
		{Enabled: true, Mods: []Mod{ModCommand}, Key: KeyCodeTab, KeyName: "Tab", Apps: AppsAll, AllSpaces: true, OnRelease: ReleaseFocus},
		{Enabled: true, Mods: []Mod{ModOption}, Key: KeyCodeTab, KeyName: "Tab", Apps: AppsActive, AllSpaces: true, OnRelease: ReleaseFocus},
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
		Theme:             ThemeSystem,
		Style:             StyleThumbnails,
		ListColumns:       1,
		QuickJump:         true,
		PinyinSearch:      true,
		MouseScroll:       true,
		RememberSearches:  true,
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
	for i := range s.Shortcuts {
		sc := &s.Shortcuts[i]
		if len(sc.Mods) == 0 && sc.LegacyHold != "" { // version 0.2
			sc.Mods = []Mod{Mod(sc.LegacyHold)}
			sc.Key, sc.KeyName = KeyCodeTab, "Tab"
			if sc.LegacyNext == "grave" {
				sc.Key, sc.KeyName = KeyCodeGrave, "`"
			}
		}
		sc.LegacyHold, sc.LegacyNext = "", ""
		var mods []Mod
		for _, m := range ModOrder {
			if slices.Contains(sc.Mods, m) {
				mods = append(mods, m)
			}
		}
		sc.Mods = mods
		if sc.Key < 0 || sc.Key > 127 {
			sc.Key = KeyNone
		}
		if sc.Key == KeyNone {
			sc.KeyName = ""
		}
		sc.Apps = oneOf(sc.Apps, AppsAll, AppsAll, AppsActive)
		sc.OnRelease = oneOf(sc.OnRelease, ReleaseFocus, ReleaseFocus, ReleaseKeepOpen)
	}
	s.Order = oneOf(s.Order, d.Order, OrderRecentlyUsed, OrderRecentlyCreated, OrderAlphabetical)
	s.Theme = oneOf(s.Theme, d.Theme, ThemeSystem, ThemeLight, ThemeDark)
	s.Style = oneOf(s.Style, d.Style, StyleThumbnails, StyleAppIcons, StyleTitles, StyleTitlesPreview)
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
