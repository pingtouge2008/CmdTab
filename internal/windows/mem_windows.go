package windows

import (
	"runtime"
	"runtime/debug"
)

func debugFreeOSMemory() {
	runtime.GC()
	debug.FreeOSMemory()
}
