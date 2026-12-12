package switcher

import (
	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
)

// HoldFlag is the event flag of a hold modifier.
func HoldFlag(h config.Hold) uint64 {
	switch h {
	case config.HoldOption:
		return hotkey.FlagOption
	case config.HoldControl:
		return hotkey.FlagControl
	}
	return hotkey.FlagCommand
}

// Bindings turns the settings' shortcuts into the key machine's.
func Bindings(st config.Settings) hotkey.Config {
	var cfg hotkey.Config
	for _, sc := range st.Shortcuts {
		next := hotkey.KeyTab
		if sc.Next == config.NextGrave {
			next = hotkey.KeyGrave
		}
		cfg.Shortcuts = append(cfg.Shortcuts, hotkey.Binding{
			Enabled:  sc.Enabled,
			Hold:     HoldFlag(sc.Hold),
			Next:     next,
			KeepOpen: sc.OnRelease == config.ReleaseKeepOpen,
		})
	}
	// Two shortcuts on the same keys: the first wins.
	for i := range cfg.Shortcuts {
		for j := range i {
			a, b := cfg.Shortcuts[j], &cfg.Shortcuts[i]
			if a.Enabled && b.Enabled && a.Hold == b.Hold && a.Next == b.Next {
				b.Enabled = false
			}
		}
	}
	return cfg
}

// ShouldIgnore reports whether the shortcuts belong to the frontmost app
// with this bundle ID and name, full screen or not.
func ShouldIgnore(st config.Settings, bundleID, name string, fullScreen func() bool) bool {
	if bundleID == "" && name == "" {
		return false
	}
	if config.AppMatches(st.IgnoreApps, bundleID, name) {
		return true
	}
	return config.AppMatches(st.IgnoreAppsFullscreen, bundleID, name) && fullScreen()
}
