// Command cmdtab is a window switcher for macOS: ⌘Tab previews and switches
// between all windows, ⌥Tab between the windows of the active app.
package main

import (
	"log"

	"github.com/egoist/mygo"

	"cmdtab/internal/app"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return // the running CmdTab keeps going
	}
	mygo.App.WhenReady(func() { app.Start() })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
