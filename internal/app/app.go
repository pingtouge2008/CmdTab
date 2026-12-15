// Package app wires CmdTab together: settings, permissions, the keyboard
// tap, the switcher, the menu bar icon and the settings window.
package app

import (
	"context"
	"log"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
	"cmdtab/internal/switcher"
)

// App is the running application.
type App struct {
	settingsPath string
	settings     config.Settings
	machine      *hotkey.Machine
	ctrl         *switcher.Controller
	tray         *mygo.Tray
	settingsWin  *mygo.Window
	tapStarted   bool
}

// Start sets the app up; call it from App.WhenReady.
func Start() *App {
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	// CmdTab lives in the menu bar: it keeps running with no window, as
	// when the idle switcher closes its panel or the settings close.
	mygo.App.OnWindowAllClosed(func() {})

	a := &App{}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Print("settings dir: ", err)
	}
	a.settingsPath = filepath.Join(dir, "settings.json")
	a.settings, err = config.Load(a.settingsPath)
	if err != nil {
		log.Print("settings: ", err)
	}
	mygo.Theme.SetSource(mygo.ThemeSource(a.settings.Theme))
	hotkey.RefreshKeymap() // on the main thread, as WhenReady runs
	a.machine = hotkey.NewMachine(switcher.Bindings(a.settings), hotkey.Translate)
	a.ctrl = switcher.New(a.machine, a.settings)
	a.ctrl.SetSearchMemory(filepath.Join(dir, "searches.json"))
	a.setUpTray()
	go a.startTap()
	return a
}

// startTap waits for the Accessibility permission, guiding the user to it,
// then starts listening to the keyboard.
func (a *App) startTap() {
	if !accessibilityTrusted() {
		if _, err := permissionflow.Guide(context.Background(), permissionflow.Accessibility, permissionflow.GuideOptions{Name: "CmdTab"}); err != nil {
			log.Print("accessibility guide: ", err)
		}
	}
	for {
		tap, err := hotkey.Start(a.machine)
		if err == nil {
			a.tapStarted = true
			log.Print("cmdtab: listening for the shortcuts")
			go a.askScreenRecording()
			go a.memTest()
			a.ctrl.Run(tap.Events)
			return
		}
		log.Print(err)
		time.Sleep(2 * time.Second)
	}
}

// askScreenRecording asks once for the permission thumbnails need; without
// it the panel shows app icons.
func (a *App) askScreenRecording() {
	if screenCaptureAllowed() {
		return
	}
	requestScreenCapture()
}

// apply saves and applies new settings.
func (a *App) apply(s config.Settings) {
	s.Normalize()
	if s.Theme != a.settings.Theme {
		mygo.Theme.SetSource(mygo.ThemeSource(s.Theme))
	}
	a.settings = s
	a.ctrl.SetSettings(s)
	if err := config.Save(a.settingsPath, s); err != nil {
		log.Print("saving settings: ", err)
	}
}
