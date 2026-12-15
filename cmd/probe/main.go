//go:build darwin

// Command probe checks the macOS bindings: permissions, window lists,
// Accessibility, capture and icons.
package main

import (
	"fmt"
	"image/png"
	"os"

	"cmdtab/internal/darwin"
)

func main() {
	fmt.Println("accessibility:", darwin.AccessibilityTrusted())
	fmt.Println("screen capture:", darwin.ScreenCaptureAllowed(), "capture API:", darwin.CanCaptureWindows())
	front := darwin.FrontmostPID()
	fmt.Println("frontmost:", front, darwin.App(front))

	on := darwin.WindowList(darwin.WindowListOptionOnScreenOnly | darwin.WindowListExcludeDesktopElements)
	all := darwin.WindowList(darwin.WindowListOptionAll | darwin.WindowListExcludeDesktopElements)
	fmt.Println("onscreen:", len(on), "all:", len(all))
	var ids []uint32
	for _, w := range all {
		if w.Layer == 0 && w.Bounds.W >= 100 && w.Bounds.H >= 50 {
			ids = append(ids, w.ID)
		}
	}
	spaces, ok := darwin.WindowsOnSpaces(ids)
	fmt.Println("spaces ok:", ok)
	var first uint32
	for _, w := range all {
		if w.Layer != 0 || w.Bounds.W < 100 || w.Bounds.H < 50 {
			continue
		}
		fmt.Printf("  %6d pid=%-6d onscreen=%-5v space=%-5v alpha=%.1f %q %q %v\n", w.ID, w.PID, w.OnScreen, spaces[w.ID], w.Alpha, w.Owner, w.Name, w.Bounds)
		if first == 0 && w.OnScreen {
			first = w.ID
		}
	}
	for _, w := range darwin.AppWindows(front) {
		fmt.Printf("  AX front: %+v\n", w)
	}
	if first != 0 {
		img := darwin.CaptureWindow(first, 400, 300, false)
		fmt.Println("capture", first, "nil:", img == nil, "blank:", darwin.IsBlank(img))
		if img != nil {
			f, _ := os.Create("/tmp/cmdtab-probe.png")
			png.Encode(f, img)
			f.Close()
		}
	}
	if icon := darwin.AppIcon(front, 64); icon != nil {
		f, _ := os.Create("/tmp/cmdtab-icon.png")
		png.Encode(f, icon)
		f.Close()
		fmt.Println("icon ok", icon.Bounds())
	}
}
