// Package config loads and saves CmdTab's settings.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Scope is which Spaces ⌘Tab shows windows of.
type Scope string

const (
	ScopeAllSpaces    Scope = "all-spaces"
	ScopeCurrentSpace Scope = "current-space"
)

// Settings are the user's choices.
type Settings struct {
	CmdTabEnabled bool  `json:"cmdTabEnabled"`
	CmdTabScope   Scope `json:"cmdTabScope"`
	OptTabEnabled bool  `json:"optTabEnabled"`
	// OptTabAllSpaces makes ⌥Tab show the app's windows on every Space.
	OptTabAllSpaces   bool `json:"optTabAllSpaces"`
	IncludeMinimized  bool `json:"includeMinimized"`
	IncludeHidden     bool `json:"includeHidden"`
	ActiveDisplayOnly bool `json:"activeDisplayOnly"`
	// ShowDelayMs is how long ⌘ must be held after Tab before the panel
	// shows; a quicker ⌘Tab switches straight to the previous window.
	ShowDelayMs int `json:"showDelayMs"`
	// ThumbnailWidth is a thumbnail's width in points.
	ThumbnailWidth int `json:"thumbnailWidth"`
	// ExcludedApps holds bundle IDs or app names to leave out.
	ExcludedApps []string `json:"excludedApps"`
}

// Defaults returns the settings of a first launch.
func Defaults() Settings {
	return Settings{
		CmdTabEnabled:    true,
		CmdTabScope:      ScopeAllSpaces,
		OptTabEnabled:    true,
		OptTabAllSpaces:  true,
		IncludeMinimized: true,
		IncludeHidden:    true,
		ShowDelayMs:      120,
		ThumbnailWidth:   220,
	}
}

// Normalize clamps out-of-range values.
func (s *Settings) Normalize() {
	if s.CmdTabScope != ScopeCurrentSpace {
		s.CmdTabScope = ScopeAllSpaces
	}
	s.ShowDelayMs = min(max(s.ShowDelayMs, 0), 1000)
	if s.ThumbnailWidth == 0 {
		s.ThumbnailWidth = Defaults().ThumbnailWidth
	}
	s.ThumbnailWidth = min(max(s.ThumbnailWidth, 120), 400)
	var ex []string
	for _, a := range s.ExcludedApps {
		if a = strings.TrimSpace(a); a != "" {
			ex = append(ex, a)
		}
	}
	s.ExcludedApps = ex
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
