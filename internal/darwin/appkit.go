//go:build darwin

package darwin

import (
	"image"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var (
	autoreleasePoolPush func() uintptr
	autoreleasePoolPop  func(uintptr)

	clsWorkspace, clsRunningApp objc.Class

	selSharedWorkspace, selFrontmostApplication, selProcessIdentifier,
	selRunningAppWithPID, selBundleIdentifier, selLocalizedName, selIsHidden,
	selActivationPolicy, selIcon, selCGImageForRect, selUTF8String,
	selActivateWithOptions, selUnhide, selIsTerminated, selHide, selTerminate,
	selRunningApplications, selCount, selObjectAtIndex objc.SEL
)

func initAppKit() {
	purego.RegisterLibFunc(&autoreleasePoolPush, libObjC, "objc_autoreleasePoolPush")
	purego.RegisterLibFunc(&autoreleasePoolPop, libObjC, "objc_autoreleasePoolPop")
	clsWorkspace = objc.GetClass("NSWorkspace")
	clsRunningApp = objc.GetClass("NSRunningApplication")
	selSharedWorkspace = objc.RegisterName("sharedWorkspace")
	selFrontmostApplication = objc.RegisterName("frontmostApplication")
	selProcessIdentifier = objc.RegisterName("processIdentifier")
	selRunningAppWithPID = objc.RegisterName("runningApplicationWithProcessIdentifier:")
	selBundleIdentifier = objc.RegisterName("bundleIdentifier")
	selLocalizedName = objc.RegisterName("localizedName")
	selIsHidden = objc.RegisterName("isHidden")
	selActivationPolicy = objc.RegisterName("activationPolicy")
	selIcon = objc.RegisterName("icon")
	selCGImageForRect = objc.RegisterName("CGImageForProposedRect:context:hints:")
	selUTF8String = objc.RegisterName("UTF8String")
	selActivateWithOptions = objc.RegisterName("activateWithOptions:")
	selUnhide = objc.RegisterName("unhide")
	selIsTerminated = objc.RegisterName("isTerminated")
	selHide = objc.RegisterName("hide")
	selTerminate = objc.RegisterName("terminate")
	selRunningApplications = objc.RegisterName("runningApplications")
	selCount = objc.RegisterName("count")
	selObjectAtIndex = objc.RegisterName("objectAtIndex:")
}

// withPool runs fn inside an autorelease pool, as AppKit calls made off the
// main thread need.
func withPool(fn func()) {
	// A pool belongs to its thread: push and pop must happen on the same one.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p := autoreleasePoolPush()
	defer autoreleasePoolPop(p)
	fn()
}

func nsString(id objc.ID) string {
	if id == 0 {
		return ""
	}
	p := objc.Send[*byte](id, selUTF8String)
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func runningApp(pid int32) objc.ID {
	return objc.ID(clsRunningApp).Send(selRunningAppWithPID, pid)
}

// FrontmostPID returns the process ID of the active app.
func FrontmostPID() int32 {
	var pid int32
	withPool(func() {
		ws := objc.ID(clsWorkspace).Send(selSharedWorkspace)
		app := ws.Send(selFrontmostApplication)
		if app != 0 {
			pid = objc.Send[int32](app, selProcessIdentifier)
		}
	})
	return pid
}

// AppInfo describes a running app.
type AppInfo struct {
	PID      int32
	BundleID string
	Name     string
	Hidden   bool
	// Policy is the NSApplicationActivationPolicy: 0 regular (in the
	// Dock), 1 accessory, 2 prohibited.
	Policy int
	Exists bool
}

func appInfo(app objc.ID, info *AppInfo) {
	info.Exists = true
	info.BundleID = nsString(app.Send(selBundleIdentifier))
	info.Name = nsString(app.Send(selLocalizedName))
	info.Hidden = objc.Send[bool](app, selIsHidden)
	info.Policy = int(objc.Send[int64](app, selActivationPolicy))
}

// App describes the running app with process ID pid.
func App(pid int32) AppInfo {
	info := AppInfo{PID: pid}
	withPool(func() {
		if app := runningApp(pid); app != 0 {
			appInfo(app, &info)
		}
	})
	return info
}

// RunningApps lists the running apps that show in the Dock.
func RunningApps() []AppInfo {
	var out []AppInfo
	withPool(func() {
		ws := objc.ID(clsWorkspace).Send(selSharedWorkspace)
		arr := ws.Send(selRunningApplications)
		if arr == 0 {
			return
		}
		n := objc.Send[uint64](arr, selCount)
		for i := range n {
			app := arr.Send(selObjectAtIndex, i)
			if app == 0 || objc.Send[int64](app, selActivationPolicy) != 0 || objc.Send[bool](app, selIsTerminated) {
				continue
			}
			info := AppInfo{PID: objc.Send[int32](app, selProcessIdentifier)}
			appInfo(app, &info)
			out = append(out, info)
		}
	})
	return out
}

// QuitApp asks app pid to quit.
func QuitApp(pid int32) {
	withPool(func() {
		if app := runningApp(pid); app != 0 {
			app.Send(selTerminate)
		}
	})
}

// ToggleHidden hides app pid, or unhides it.
func ToggleHidden(pid int32) {
	withPool(func() {
		app := runningApp(pid)
		if app == 0 {
			return
		}
		if objc.Send[bool](app, selIsHidden) {
			app.Send(selUnhide)
		} else {
			app.Send(selHide)
		}
	})
}

// AppIcon renders the icon of app pid at size x size pixels.
func AppIcon(pid int32, size int) *image.RGBA {
	var out *image.RGBA
	withPool(func() {
		app := runningApp(pid)
		if app == 0 {
			return
		}
		icon := app.Send(selIcon)
		if icon == 0 {
			return
		}
		rect := CGRect{W: float64(size), H: float64(size)}
		cg := objc.Send[uintptr](icon, selCGImageForRect, uintptr(unsafe.Pointer(&rect)), uintptr(0), uintptr(0))
		if cg != 0 {
			out = ImageToRGBA(cg, size, size)
		}
	})
	return out
}

// ActivateApp brings app pid to the front, unhiding it.
func ActivateApp(pid int32) {
	withPool(func() {
		app := runningApp(pid)
		if app == 0 {
			return
		}
		if objc.Send[bool](app, selIsHidden) {
			app.Send(selUnhide)
		}
		const ignoringOtherApps = 1 << 1
		app.Send(selActivateWithOptions, uint64(ignoringOtherApps))
	})
}

// UnhideApp unhides app pid when it's hidden.
func UnhideApp(pid int32) {
	withPool(func() {
		if app := runningApp(pid); app != 0 && objc.Send[bool](app, selIsHidden) {
			app.Send(selUnhide)
		}
	})
}
