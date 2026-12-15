//go:build darwin

// Package darwin holds thin purego bindings to the macOS frameworks CmdTab
// needs: CoreFoundation, CoreGraphics, Accessibility (HIServices), SkyLight
// and a few AppKit classes through the Objective-C runtime. No cgo.
package darwin

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	pathCoreFoundation = "/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"
	pathCoreGraphics   = "/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics"
	pathHIServices     = "/System/Library/Frameworks/ApplicationServices.framework/Frameworks/HIServices.framework/HIServices"
	pathSkyLight       = "/System/Library/PrivateFrameworks/SkyLight.framework/SkyLight"
	pathAppKit         = "/System/Library/Frameworks/AppKit.framework/AppKit"
	pathObjC           = "/usr/lib/libobjc.A.dylib"
)

var (
	libCF, libCG, libHI, libSL, libAppKit, libObjC uintptr
)

func open(path string) uintptr {
	h, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic(fmt.Sprintf("darwin: dlopen %s: %v", path, err))
	}
	return h
}

// optional registers fn from lib when the symbol exists and reports whether it did.
func optional(fptr any, lib uintptr, name string) bool {
	sym, err := purego.Dlsym(lib, name)
	if err != nil || sym == 0 {
		return false
	}
	purego.RegisterFunc(fptr, sym)
	return true
}

// global reads a pointer-sized exported variable, such as kCFBooleanTrue.
func global(lib uintptr, name string) uintptr {
	sym, err := purego.Dlsym(lib, name)
	if err != nil || sym == 0 {
		panic(fmt.Sprintf("darwin: missing symbol %s", name))
	}
	return **(**uintptr)(unsafe.Pointer(&sym))
}

// symbol returns the address of an exported symbol itself.
func symbol(lib uintptr, name string) uintptr {
	sym, err := purego.Dlsym(lib, name)
	if err != nil || sym == 0 {
		panic(fmt.Sprintf("darwin: missing symbol %s", name))
	}
	return sym
}

func init() {
	libCF = open(pathCoreFoundation)
	libCG = open(pathCoreGraphics)
	libHI = open(pathHIServices)
	libSL = open(pathSkyLight)
	libAppKit = open(pathAppKit)
	libObjC = open(pathObjC)
	initCF()
	initCG()
	initAX()
	initSkyLight()
	initAppKit()
	initKeyboard()
	initOverlay()
}
