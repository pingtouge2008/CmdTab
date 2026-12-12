package switcher

import (
	"image"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"cmdtab/internal/windows"
)

// Preview shows the selected window at full size where it is on the
// screen, behind the panel, letting the mouse through.
type Preview struct {
	win *mygo.Window
	img *ui.Signal[*ui.Bitmap]
}

// NewPreview creates the hidden preview window.
func NewPreview() *Preview {
	p := &Preview{img: ui.NewSignal[*ui.Bitmap](nil)}
	p.win = mygo.NewWindow(mygo.WindowOptions{
		Title:             "CmdTab Preview",
		Panel:             true,
		Hidden:            true,
		Frameless:         true,
		Transparent:       true,
		DisableShadow:     true,
		DisableResize:     true,
		DisableFocus:      true,
		AlwaysOnTop:       true,
		IgnoreMouseEvents: true,
		Opacity:           0.92,
		Width:             100,
		Height:            100,
		Content: ui.View(func() {
			ui.Current().Root().Style(s.Background(s.Transparent))
			ui.Image(func() ui.ImageSource { return p.img.Get() }).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
		}),
	})
	return p
}

// Show shows img over the screen rectangle r.
func (p *Preview) Show(img *image.RGBA, r windows.Rect) {
	p.win.Update(func() { p.img.Set(ui.NewBitmap(img)) })
	p.win.SetSize(int(r.W), int(r.H))
	p.win.SetPosition(int(r.X), int(r.Y))
	p.win.ShowInactive()
}

// Hide hides the preview.
func (p *Preview) Hide() {
	p.win.Hide()
	p.win.Update(func() { p.img.Set(nil) })
}
