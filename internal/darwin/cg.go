//go:build darwin

package darwin

import (
	"image"
	"math"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// CGRect matches CoreGraphics' CGRect (origin, size) on 64-bit.
type CGRect struct{ X, Y, W, H float64 }

// inf with null's other fields makes CGRectNull, for "the window's bounds".
var inf = math.Inf(1)

// CGPoint is a point in global display coordinates (origin top left).
type CGPoint struct{ X, Y float64 }

// CursorLocation returns where the mouse pointer is.
func CursorLocation() CGPoint {
	ev := cgEventCreate(0)
	if ev == 0 {
		return CGPoint{}
	}
	defer CFRelease(ev)
	return CGEventGetLocation(ev)
}

// WarpCursor moves the mouse pointer to p without making a mouse event.
func WarpCursor(p CGPoint) { cgWarpMouseCursorPosition(p) }

// CGWindowList options.
const (
	WindowListOptionAll                     = 0
	WindowListOptionOnScreenOnly            = 1 << 0
	WindowListOptionIncludingWindow         = 1 << 3
	WindowListExcludeDesktopElements        = 1 << 4
	windowImageBoundsIgnoreFraming          = 1 << 0
	windowImageBestResolution               = 1 << 3
	windowImageNominalResolution            = 1 << 4
	kCGImageAlphaPremultipliedLast          = 1
	kCGBitmapByteOrder32Big                 = 4 << 12
	kCGInterpolationHigh                    = 3
	kCGEventSourceStateCombinedSessionState = 0
)

// Event tap constants.
const (
	EventKeyDown              = 10
	EventKeyUp                = 11
	EventFlagsChanged         = 12
	EventTapDisabledByTimeout = 0xFFFFFFFE
	EventTapDisabledByUser    = 0xFFFFFFFF

	FlagShift   = 1 << 17
	FlagControl = 1 << 18
	FlagOption  = 1 << 19
	FlagCommand = 1 << 20

	kCGSessionEventTap    = 1
	kCGHeadInsertEventTap = 0
	kCGEventTapDefault    = 0
	kCGKeyboardKeycode    = 9
	kCGKeyboardAutorepeat = 8
)

var (
	cgWindowListCopyWindowInfo             func(option uint32, relativeTo uint32) CFRef
	cgRectMakeWithDictionaryRepresentation func(dict CFRef, rect *CGRect) bool
	cgWindowListCreateImage                func(rect CGRect, listOption uint32, wid uint32, imageOption uint32) CFRef
	cgImageGetWidth                        func(CFRef) int
	cgImageGetHeight                       func(CFRef) int
	CGImageRelease                         func(CFRef)
	cgColorSpaceCreateDeviceRGB            func() CFRef
	cgColorSpaceRelease                    func(CFRef)
	cgBitmapContextCreate                  func(data unsafe.Pointer, w, h, bpc, bpr int, cs CFRef, info uint32) CFRef
	cgBitmapContextGetData                 func(CFRef) unsafe.Pointer
	cgContextSetInterpolationQuality       func(CFRef, int32)
	cgContextDrawImage                     func(ctx CFRef, r CGRect, img CFRef)
	cgContextRelease                       func(CFRef)

	cgEventTapCreate            func(tap, place, options uint32, mask uint64, cb uintptr, info uintptr) CFRef
	CGEventTapEnable            func(port CFRef, enable bool)
	CGEventGetIntegerValueField func(ev CFRef, field uint32) int64
	CGEventGetFlags             func(ev CFRef) uint64
	cgEventSourceFlagsState     func(state int32) uint64

	cgWarpMouseCursorPosition      func(p CGPoint) int32
	CGEventGetLocation             func(ev CFRef) CGPoint
	cgEventCreate                  func(src uintptr) CFRef
	cgPreflightScreenCaptureAccess func() bool
	cgRequestScreenCaptureAccess   func() bool

	deviceRGB CFRef
	mainCID   int32
)

func initCG() {
	reg := func(fptr any, name string) { purego.RegisterLibFunc(fptr, libCG, name) }
	reg(&cgWindowListCopyWindowInfo, "CGWindowListCopyWindowInfo")
	reg(&cgRectMakeWithDictionaryRepresentation, "CGRectMakeWithDictionaryRepresentation")
	optional(&cgWindowListCreateImage, libCG, "CGWindowListCreateImage")
	reg(&cgImageGetWidth, "CGImageGetWidth")
	reg(&cgImageGetHeight, "CGImageGetHeight")
	reg(&CGImageRelease, "CGImageRelease")
	reg(&cgColorSpaceCreateDeviceRGB, "CGColorSpaceCreateDeviceRGB")
	reg(&cgColorSpaceRelease, "CGColorSpaceRelease")
	reg(&cgBitmapContextCreate, "CGBitmapContextCreate")
	reg(&cgBitmapContextGetData, "CGBitmapContextGetData")
	reg(&cgContextSetInterpolationQuality, "CGContextSetInterpolationQuality")
	reg(&cgContextDrawImage, "CGContextDrawImage")
	reg(&cgContextRelease, "CGContextRelease")
	reg(&cgEventTapCreate, "CGEventTapCreate")
	reg(&CGEventTapEnable, "CGEventTapEnable")
	reg(&CGEventGetIntegerValueField, "CGEventGetIntegerValueField")
	reg(&CGEventGetFlags, "CGEventGetFlags")
	reg(&cgEventSourceFlagsState, "CGEventSourceFlagsState")
	reg(&cgWarpMouseCursorPosition, "CGWarpMouseCursorPosition")
	reg(&CGEventGetLocation, "CGEventGetLocation")
	reg(&cgEventCreate, "CGEventCreate")
	optional(&cgPreflightScreenCaptureAccess, libCG, "CGPreflightScreenCaptureAccess")
	optional(&cgRequestScreenCaptureAccess, libCG, "CGRequestScreenCaptureAccess")
	deviceRGB = cgColorSpaceCreateDeviceRGB()
}

// WindowInfo is one entry of CGWindowListCopyWindowInfo.
type WindowInfo struct {
	ID       uint32
	PID      int32
	Owner    string
	Name     string
	Layer    int
	Alpha    float64
	OnScreen bool
	Bounds   CGRect
}

var windowKeys struct {
	once                                                sync.Once
	number, pid, owner, name, layer, alpha, onscreen, b CFRef
}

func keys() { windowKeys.once.Do(makeKeys) }

func makeKeys() {
	k := &windowKeys
	k.number = CFStr("kCGWindowNumber")
	k.pid = CFStr("kCGWindowOwnerPID")
	k.owner = CFStr("kCGWindowOwnerName")
	k.name = CFStr("kCGWindowName")
	k.layer = CFStr("kCGWindowLayer")
	k.alpha = CFStr("kCGWindowAlpha")
	k.onscreen = CFStr("kCGWindowIsOnscreen")
	k.b = CFStr("kCGWindowBounds")
}

// WindowList returns the windows CoreGraphics knows of, front to back.
func WindowList(option uint32) []WindowInfo {
	keys()
	k := &windowKeys
	arr := cgWindowListCopyWindowInfo(option, 0)
	if arr == 0 {
		return nil
	}
	defer CFRelease(arr)
	n := CFArrayGetCount(arr)
	out := make([]WindowInfo, 0, n)
	for i := range n {
		d := CFArrayGetValueAtIndex(arr, i)
		var w WindowInfo
		id, _ := Int64(CFDictionaryGetValue(d, k.number))
		pid, _ := Int64(CFDictionaryGetValue(d, k.pid))
		layer, _ := Int64(CFDictionaryGetValue(d, k.layer))
		w.ID, w.PID, w.Layer = uint32(id), int32(pid), int(layer)
		w.Alpha, _ = Float64(CFDictionaryGetValue(d, k.alpha))
		w.Owner = GoString(CFDictionaryGetValue(d, k.owner))
		w.Name = GoString(CFDictionaryGetValue(d, k.name))
		w.OnScreen = Bool(CFDictionaryGetValue(d, k.onscreen))
		if b := CFDictionaryGetValue(d, k.b); b != 0 {
			cgRectMakeWithDictionaryRepresentation(b, &w.Bounds)
		}
		out = append(out, w)
	}
	return out
}

// CanCaptureWindows reports whether CGWindowListCreateImage is available.
func CanCaptureWindows() bool { return cgWindowListCreateImage != nil }

// CaptureWindow grabs a window's picture, scaled to fit in maxW x maxH
// pixels. It returns nil when the window can't be captured. The system
// pictures it at its nominal (1x) resolution, enough for a thumbnail;
// sharp, at the resolution of its display, for a large picture.
func CaptureWindow(id uint32, maxW, maxH int, sharp bool) *image.RGBA {
	if cgWindowListCreateImage == nil {
		return nil
	}
	null := CGRect{X: inf, Y: inf}
	res := uint32(windowImageNominalResolution)
	if sharp {
		res = windowImageBestResolution
	}
	img := cgWindowListCreateImage(null, WindowListOptionIncludingWindow, id,
		windowImageBoundsIgnoreFraming|res)
	if img == 0 {
		return nil
	}
	defer CGImageRelease(img)
	if sharp {
		// A window on a 1x display has only its 1x pixels: scale them up
		// here, with Core Graphics' high-quality filter, rather than leave
		// it to the GPU's bilinear one on a Retina panel.
		return scaleToRGBA(img, maxW, maxH, 2)
	}
	return ImageToRGBA(img, maxW, maxH)
}

// ImageToRGBA draws a CGImage into a Go RGBA image (premultiplied, as Go's
// is), scaled down to fit in maxW x maxH while keeping its aspect ratio.
func ImageToRGBA(img CFRef, maxW, maxH int) *image.RGBA {
	return scaleToRGBA(img, maxW, maxH, 1)
}

// scaleToRGBA is ImageToRGBA scaling up to maxUp times as well.
func scaleToRGBA(img CFRef, maxW, maxH int, maxUp float64) *image.RGBA {
	w, h := cgImageGetWidth(img), cgImageGetHeight(img)
	if w <= 1 || h <= 1 {
		return nil
	}
	scale := 1.0
	if maxW > 0 && maxH > 0 {
		scale = min(maxUp, float64(maxW)/float64(w), float64(maxH)/float64(h))
	}
	tw, th := max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))
	// The context draws straight into the Go image: no buffer of its own
	// to copy from. Go's heap doesn't move, and the context is gone before
	// this returns.
	out := image.NewRGBA(image.Rect(0, 0, tw, th))
	ctx := cgBitmapContextCreate(unsafe.Pointer(&out.Pix[0]), tw, th, 8, tw*4, deviceRGB,
		kCGImageAlphaPremultipliedLast|kCGBitmapByteOrder32Big)
	if ctx == 0 {
		return nil
	}
	cgContextSetInterpolationQuality(ctx, kCGInterpolationHigh)
	cgContextDrawImage(ctx, CGRect{W: float64(tw), H: float64(th)}, img)
	cgContextRelease(ctx)
	runtime.KeepAlive(out)
	return out
}

// IsBlank reports whether an image is (almost) fully transparent, which is
// what capturing a minimized or off-Space window can give.
func IsBlank(img *image.RGBA) bool {
	if img == nil {
		return true
	}
	step := max(4, len(img.Pix)/4/512*4)
	for i := 3; i < len(img.Pix); i += step {
		if img.Pix[i] > 8 {
			return false
		}
	}
	return true
}

// NewEventTap creates a session keyboard event tap calling cb, a purego
// callback. It returns 0 without the Accessibility permission.
func NewEventTap(mask uint64, cb uintptr) CFRef {
	return cgEventTapCreate(kCGSessionEventTap, kCGHeadInsertEventTap, kCGEventTapDefault, mask, cb, 0)
}

// EventKeycode returns the virtual key code of a keyboard event.
func EventKeycode(ev CFRef) int { return int(CGEventGetIntegerValueField(ev, kCGKeyboardKeycode)) }

// EventIsRepeat reports whether a key down is an auto-repeat.
func EventIsRepeat(ev CFRef) bool { return CGEventGetIntegerValueField(ev, kCGKeyboardAutorepeat) != 0 }

// ModifierFlags returns the modifiers held right now.
func ModifierFlags() uint64 { return cgEventSourceFlagsState(kCGEventSourceStateCombinedSessionState) }

// ScreenCaptureAllowed reports the Screen Recording permission.
func ScreenCaptureAllowed() bool {
	return cgPreflightScreenCaptureAccess != nil && cgPreflightScreenCaptureAccess()
}

// RequestScreenCapture shows the system's prompt once.
func RequestScreenCapture() bool {
	return cgRequestScreenCaptureAccess != nil && cgRequestScreenCaptureAccess()
}
