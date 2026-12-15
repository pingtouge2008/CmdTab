//go:build darwin

package darwin

import (
	"os"
	"runtime"
	"runtime/debug"
	"unsafe"

	"github.com/ebitengine/purego"
)

var mallocZonePressureRelief func(zone uintptr, goal uintptr) uintptr

func init() {
	if lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
		optional(&mallocZonePressureRelief, lib, "malloc_zone_pressure_relief")
	}
}

// ReleaseMemory gives back to the system the memory the Go heap and the
// malloc zones hold free, after the switcher let its pictures go.
func ReleaseMemory() {
	runtime.GC()
	debug.FreeOSMemory()
	if mallocZonePressureRelief != nil {
		mallocZonePressureRelief(0, 0) // all zones, all they can
	}
}

var procPidRusage func(pid int32, flavor int32, buf unsafe.Pointer) int32

func init() {
	if lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
		optional(&procPidRusage, lib, "proc_pid_rusage")
	}
}

// Footprint returns the process's physical footprint in bytes, what
// Activity Monitor shows as its memory, or 0 when unknown.
func Footprint() uint64 {
	if procPidRusage == nil {
		return 0
	}
	// rusage_info_v0: a 16-byte UUID, then nine uint64s; phys_footprint is
	// the eighth.
	var buf [16 + 9*8]byte
	if procPidRusage(int32(os.Getpid()), 0, unsafe.Pointer(&buf[0])) != 0 {
		return 0
	}
	return *(*uint64)(unsafe.Pointer(&buf[16+7*8]))
}
