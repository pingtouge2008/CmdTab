package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
)

func (a *App) setUpTray() {
	var err error
	a.tray, err = mygo.NewTray(mygo.TrayOptions{ID: "cmdtab", Icon: trayIcon(), IconIsTemplate: true, ToolTip: "CmdTab"})
	if err != nil {
		log.Print("no tray icon: ", err)
		return
	}
	a.tray.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "设置…", Accelerator: "Cmd+,", Click: func(*mygo.MenuItem, *mygo.Window) { a.showSettings() }},
		mygo.Separator(),
		{Label: "辅助功能权限…", Click: func(*mygo.MenuItem, *mygo.Window) {
			go permissionflow.OpenSettings(permissionflow.Accessibility)
		}},
		{Label: "屏幕录制权限…", Click: func(*mygo.MenuItem, *mygo.Window) {
			go permissionflow.OpenSettings(permissionflow.ScreenRecording)
		}},
		mygo.Separator(),
		{Label: "退出 CmdTab", Accelerator: "Cmd+Q", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	}))
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.tray.Destroy() })
}

// trayIcon draws two overlapping window outlines, black on transparent, for
// macOS to tint as a template image.
func trayIcon() []byte {
	const n = 36
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	ink := color.NRGBA{A: 255}
	frame := func(x0, y0, x1, y1, t int, fill bool) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				edge := x < x0+t || x >= x1-t || y < y0+t || y >= y1-t
				// Round the corners a little.
				corner := (x == x0 || x == x1-1) && (y == y0 || y == y1-1)
				switch {
				case corner:
				case edge:
					img.SetNRGBA(x, y, ink)
				case fill:
					img.SetNRGBA(x, y, color.NRGBA{})
				}
			}
		}
	}
	frame(3, 6, 25, 24, 3, false)
	// The front window covers the back one where they overlap.
	for y := 12; y < 31; y++ {
		for x := 11; x < 33; x++ {
			img.SetNRGBA(x, y, color.NRGBA{})
		}
	}
	frame(11, 12, 33, 31, 3, true)
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}
