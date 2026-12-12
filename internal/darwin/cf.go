//go:build darwin

package darwin

import (
	"unsafe"

	"github.com/ebitengine/purego"
)

// CFTypeRef and friends are opaque pointers.
type CFRef = uintptr

const (
	kCFStringEncodingUTF8 = 0x08000100
	kCFNumberSInt32Type   = 3
	kCFNumberSInt64Type   = 4
	kCFNumberFloat64Type  = 6
)

var (
	CFRelease                         func(CFRef)
	CFRetain                          func(CFRef) CFRef
	CFGetTypeID                       func(CFRef) uintptr
	CFArrayGetCount                   func(CFRef) int
	CFArrayGetValueAtIndex            func(CFRef, int) CFRef
	cfArrayCreate                     func(alloc uintptr, values unsafe.Pointer, n int, callbacks uintptr) CFRef
	CFDictionaryGetValue              func(dict, key CFRef) CFRef
	cfNumberGetValue                  func(n CFRef, typ int, out unsafe.Pointer) bool
	cfNumberCreate                    func(alloc uintptr, typ int, v unsafe.Pointer) CFRef
	cfStringCreateWithBytes           func(alloc uintptr, b unsafe.Pointer, n int, enc uint32, external bool) CFRef
	cfStringGetLength                 func(CFRef) int
	cfStringGetMaximumSizeForEncoding func(n int, enc uint32) int
	cfStringGetCString                func(s CFRef, buf unsafe.Pointer, size int, enc uint32) bool
	CFStringGetTypeID                 func() uintptr
	CFBooleanGetValue                 func(CFRef) bool
	CFBooleanGetTypeID                func() uintptr
	CFNumberGetTypeID                 func() uintptr
	CFArrayGetTypeID                  func() uintptr
	CFDataGetBytePtr                  func(CFRef) unsafe.Pointer
	CFDataGetLength                   func(CFRef) int

	CFRunLoopGetCurrent           func() CFRef
	CFRunLoopRun                  func()
	CFRunLoopAddSource            func(rl, src, mode CFRef)
	CFMachPortCreateRunLoopSource func(alloc uintptr, port CFRef, order int) CFRef

	KCFBooleanTrue        CFRef
	KCFBooleanFalse       CFRef
	KCFRunLoopCommonModes CFRef
	kCFTypeArrayCallBacks uintptr
)

func initCF() {
	reg := func(fptr any, name string) { purego.RegisterLibFunc(fptr, libCF, name) }
	reg(&CFRelease, "CFRelease")
	reg(&CFRetain, "CFRetain")
	reg(&CFGetTypeID, "CFGetTypeID")
	reg(&CFArrayGetCount, "CFArrayGetCount")
	reg(&CFArrayGetValueAtIndex, "CFArrayGetValueAtIndex")
	reg(&cfArrayCreate, "CFArrayCreate")
	reg(&CFDictionaryGetValue, "CFDictionaryGetValue")
	reg(&cfNumberGetValue, "CFNumberGetValue")
	reg(&cfNumberCreate, "CFNumberCreate")
	reg(&cfStringCreateWithBytes, "CFStringCreateWithBytes")
	reg(&cfStringGetLength, "CFStringGetLength")
	reg(&cfStringGetMaximumSizeForEncoding, "CFStringGetMaximumSizeForEncoding")
	reg(&cfStringGetCString, "CFStringGetCString")
	reg(&CFStringGetTypeID, "CFStringGetTypeID")
	reg(&CFBooleanGetValue, "CFBooleanGetValue")
	reg(&CFBooleanGetTypeID, "CFBooleanGetTypeID")
	reg(&CFNumberGetTypeID, "CFNumberGetTypeID")
	reg(&CFArrayGetTypeID, "CFArrayGetTypeID")
	reg(&CFDataGetBytePtr, "CFDataGetBytePtr")
	reg(&CFDataGetLength, "CFDataGetLength")
	reg(&CFRunLoopGetCurrent, "CFRunLoopGetCurrent")
	reg(&CFRunLoopRun, "CFRunLoopRun")
	reg(&CFRunLoopAddSource, "CFRunLoopAddSource")
	reg(&CFMachPortCreateRunLoopSource, "CFMachPortCreateRunLoopSource")

	KCFBooleanTrue = global(libCF, "kCFBooleanTrue")
	KCFBooleanFalse = global(libCF, "kCFBooleanFalse")
	KCFRunLoopCommonModes = global(libCF, "kCFRunLoopCommonModes")
	kCFTypeArrayCallBacks = symbol(libCF, "kCFTypeArrayCallBacks")
}

// CFStr makes a CFString the caller must CFRelease.
func CFStr(s string) CFRef {
	if s == "" {
		return cfStringCreateWithBytes(0, nil, 0, kCFStringEncodingUTF8, false)
	}
	b := []byte(s)
	return cfStringCreateWithBytes(0, unsafe.Pointer(&b[0]), len(b), kCFStringEncodingUTF8, false)
}

// GoString converts a CFString to a Go string; non-strings give "".
func GoString(s CFRef) string {
	if s == 0 || CFGetTypeID(s) != CFStringGetTypeID() {
		return ""
	}
	n := cfStringGetLength(s)
	if n == 0 {
		return ""
	}
	size := cfStringGetMaximumSizeForEncoding(n, kCFStringEncodingUTF8) + 1
	buf := make([]byte, size)
	if !cfStringGetCString(s, unsafe.Pointer(&buf[0]), size, kCFStringEncodingUTF8) {
		return ""
	}
	for i, c := range buf {
		if c == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}

// Int64 reads a CFNumber.
func Int64(n CFRef) (int64, bool) {
	if n == 0 || CFGetTypeID(n) != CFNumberGetTypeID() {
		return 0, false
	}
	var v int64
	ok := cfNumberGetValue(n, kCFNumberSInt64Type, unsafe.Pointer(&v))
	return v, ok
}

// Float64 reads a CFNumber.
func Float64(n CFRef) (float64, bool) {
	if n == 0 || CFGetTypeID(n) != CFNumberGetTypeID() {
		return 0, false
	}
	var v float64
	ok := cfNumberGetValue(n, kCFNumberFloat64Type, unsafe.Pointer(&v))
	return v, ok
}

// Bool reads a CFBoolean.
func Bool(b CFRef) bool {
	if b == 0 || CFGetTypeID(b) != CFBooleanGetTypeID() {
		return false
	}
	return CFBooleanGetValue(b)
}

// Int32Array makes a CFArray of CFNumbers the caller must CFRelease.
func Int32Array(vals []uint32) CFRef {
	nums := make([]CFRef, len(vals))
	for i, v := range vals {
		v := int32(v)
		nums[i] = cfNumberCreate(0, kCFNumberSInt32Type, unsafe.Pointer(&v))
	}
	var p unsafe.Pointer
	if len(nums) > 0 {
		p = unsafe.Pointer(&nums[0])
	}
	arr := cfArrayCreate(0, p, len(nums), kCFTypeArrayCallBacks)
	for _, n := range nums {
		CFRelease(n)
	}
	return arr
}
