// Command cmdtab is a window switcher for macOS and Windows: ⌘Tab (Alt+Tab)
// previews and switches between all windows, ⌥Tab (Ctrl+Alt+Tab) between
// the windows of the active app.
package main

import (
	"log"
	"runtime/debug"

	"github.com/egoist/mygo"

	"cmdtab/internal/app"
)

func main() {
	// A small heap: collect once it grows by a third, not double, and
	// give memory back to the system as it nears 16 MB. The switcher's
	// pictures come and go in bursts; the heap between them is a few MB,
	// cheap to collect.
	debug.SetGCPercent(30)
	debug.SetMemoryLimit(16 << 20)
	if !mygo.App.RequestSingleInstanceLock() {
		return // the running CmdTab keeps going
	}
	mygo.App.WhenReady(func() { app.Start() })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
