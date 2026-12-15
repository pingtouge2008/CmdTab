//go:build darwin

package windows

import (
	"image"

	"cmdtab/internal/darwin"
)

// CaptureFull takes a picture of w at up to maxW x maxH pixels, nil when it
// can't or shows nothing.
func CaptureFull(w Window, maxW, maxH int) *image.RGBA {
	if w.Windowless || w.Minimized || !darwin.CanCaptureWindows() {
		return nil
	}
	img := darwin.CaptureWindow(w.ID, maxW, maxH, true)
	if img == nil || darwin.IsBlank(img) {
		return nil
	}
	return img
}

func canCapture() bool { return darwin.CanCaptureWindows() }

func appIcon(pid int32, size int) *image.RGBA { return darwin.AppIcon(pid, size) }

// captureThumb pictures w at its nominal resolution, nil if it shows nothing.
func captureThumb(w Window, maxW, maxH int) *image.RGBA {
	img := darwin.CaptureWindow(w.ID, maxW, maxH, false)
	if darwin.IsBlank(img) {
		return nil
	}
	return img
}

// ReleaseMemory gives the memory held free back to the system.
func ReleaseMemory() { darwin.ReleaseMemory() }

// Image is a picture the system took (a CGImage), to release with
// ReleaseImage.
type Image = uintptr

// CaptureImage takes a picture of w as the system has it, 0 when it can't.
func CaptureImage(w Window) Image {
	if w.Windowless || w.Minimized || !darwin.CanCaptureWindows() {
		return 0
	}
	return darwin.CaptureWindowImage(w.ID)
}

// ReleaseImage lets go of a picture CaptureImage took.
func ReleaseImage(img Image) {
	if img != 0 {
		darwin.CGImageRelease(img)
	}
}
