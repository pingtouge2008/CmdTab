//go:build darwin

package darwin

import (
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Overlay is a borderless, click-through window showing a CGImage, for the
// full-size preview of the selected window. Core Animation shows the image
// as it is: no copy of it, and no frames to draw, which a window as large
// as the one previewed would hold several of, some 20 MB each on a Retina
// display. Its methods run on the main thread.
type Overlay struct {
	win objc.ID // an NSPanel, 0 until it first shows
}

var (
	cgMainDisplayID func() uint32
	cgDisplayBounds func(display uint32) CGRect

	// objc_msgSend typed for the messages taking an NSRect.
	msgInitWindow func(id objc.ID, sel objc.SEL, rect CGRect, style, backing uint64, deferred bool) objc.ID
	msgSetFrame   func(id objc.ID, sel objc.SEL, rect CGRect, display bool)
)

func initOverlay() {
	purego.RegisterLibFunc(&cgMainDisplayID, libCG, "CGMainDisplayID")
	purego.RegisterLibFunc(&cgDisplayBounds, libCG, "CGDisplayBounds")
	send := symbol(libObjC, "objc_msgSend")
	purego.RegisterFunc(&msgInitWindow, send)
	purego.RegisterFunc(&msgSetFrame, send)
}

func sel(name string) objc.SEL { return objc.RegisterName(name) }

func nsStr(s string) objc.ID {
	b := append([]byte(s), 0)
	return objc.ID(objc.GetClass("NSString")).Send(sel("stringWithUTF8String:"), unsafe.Pointer(&b[0]))
}

// cocoaRect converts r, in CG's coordinates (top left of the main display,
// y down) into Cocoa's (bottom left, y up).
func cocoaRect(r CGRect) CGRect {
	h := cgDisplayBounds(cgMainDisplayID()).H
	return CGRect{X: r.X, Y: h - r.Y - r.H, W: r.W, H: r.H}
}

// Show shows img, a CGImage the overlay retains, scaled to fit r (in CG's
// coordinates) with opacity alpha, above other apps' windows.
func (o *Overlay) Show(img CFRef, r CGRect, alpha float64) {
	withPool(func() {
		if o.win == 0 {
			const (
				borderless        = 0
				nonactivating     = 1 << 7
				backingBuffered   = 2
				floatingLevel     = 3
				allSpaces         = 1 << 0
				stationary        = 1 << 4
				fullScreenAuxilia = 1 << 8
			)
			w := objc.ID(objc.GetClass("NSPanel")).Send(sel("alloc"))
			w = msgInitWindow(w, sel("initWithContentRect:styleMask:backing:defer:"), cocoaRect(r),
				borderless|nonactivating, backingBuffered, true)
			if w == 0 {
				return
			}
			w.Send(sel("setReleasedWhenClosed:"), false)
			w.Send(sel("setOpaque:"), false)
			w.Send(sel("setBackgroundColor:"), objc.ID(objc.GetClass("NSColor")).Send(sel("clearColor")))
			w.Send(sel("setHasShadow:"), false)
			w.Send(sel("setIgnoresMouseEvents:"), true)
			w.Send(sel("setLevel:"), int64(floatingLevel))
			w.Send(sel("setCollectionBehavior:"), uint64(allSpaces|stationary|fullScreenAuxilia))
			view := w.Send(sel("contentView"))
			view.Send(sel("setWantsLayer:"), true)
			view.Send(sel("layer")).Send(sel("setContentsGravity:"), nsStr("resizeAspect"))
			o.win = w
		}
		o.win.Send(sel("setAlphaValue:"), alpha)
		msgSetFrame(o.win, sel("setFrame:display:"), cocoaRect(r), false)
		o.win.Send(sel("contentView")).Send(sel("layer")).Send(sel("setContents:"), objc.ID(img))
		o.win.Send(sel("orderFrontRegardless"))
	})
}

// Hide hides the overlay and lets go of its image.
func (o *Overlay) Hide() {
	if o.win == 0 {
		return
	}
	withPool(func() {
		o.win.Send(sel("orderOut:"), objc.ID(0))
		o.win.Send(sel("contentView")).Send(sel("layer")).Send(sel("setContents:"), objc.ID(0))
	})
}

// CaptureWindowImage takes a picture of window id at the resolution of its
// display, a CGImage to release, or 0.
func CaptureWindowImage(id uint32) CFRef {
	if cgWindowListCreateImage == nil {
		return 0
	}
	null := CGRect{X: inf, Y: inf}
	img := cgWindowListCreateImage(null, WindowListOptionIncludingWindow, id,
		windowImageBoundsIgnoreFraming|windowImageBestResolution)
	if img != 0 && (cgImageGetWidth(img) <= 1 || cgImageGetHeight(img) <= 1) {
		CGImageRelease(img)
		return 0
	}
	return img
}
