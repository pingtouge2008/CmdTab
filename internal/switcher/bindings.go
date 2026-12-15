package switcher

import (
	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
)

// ModFlags turns a shortcut's modifiers into event flags.
func ModFlags(mods []config.Mod) uint64 {
	var f uint64
	for _, m := range mods {
		switch m {
		case config.ModCommand:
			f |= hotkey.FlagCommand
		case config.ModOption:
			f |= hotkey.FlagOption
		case config.ModControl:
			f |= hotkey.FlagControl
		case config.ModShift:
			f |= hotkey.FlagShift
		}
	}
	return f
}

// FlagMods turns event flags into a shortcut's modifiers, in ⌃⌥⇧⌘ order.
func FlagMods(flags uint64) []config.Mod {
	var mods []config.Mod
	for _, m := range config.ModOrder {
		if flags&ModFlags([]config.Mod{m}) != 0 {
			mods = append(mods, m)
		}
	}
	return mods
}

// ShortcutText writes a shortcut as key caps would: "⌘ Tab".
func ShortcutText(sc config.Shortcut) string {
	if !sc.Ready() {
		return "未设置"
	}
	return hotkey.ModSymbols(ModFlags(sc.Mods)) + " " + sc.KeyName
}

// Bindings turns the settings' shortcuts into the key machine's. One not
// recorded yet, or the same keys as one before it, is off.
func Bindings(st config.Settings) hotkey.Config {
	var cfg hotkey.Config
	for i, sc := range st.Shortcuts {
		b := hotkey.Binding{
			Enabled:  sc.Enabled && sc.Ready(),
			Hold:     ModFlags(sc.Mods),
			Next:     sc.Key,
			KeepOpen: sc.OnRelease == config.ReleaseKeepOpen,
		}
		for _, a := range cfg.Shortcuts[:i] {
			if a.Enabled && a.Hold == b.Hold && a.Next == b.Next {
				b.Enabled = false
			}
		}
		cfg.Shortcuts = append(cfg.Shortcuts, b)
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
