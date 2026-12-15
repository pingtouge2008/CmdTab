package switcher

import (
	"github.com/egoist/mygo"

	"cmdtab/internal/darwin"
	"cmdtab/internal/windows"
)

// Preview shows the selected window at full size where it is on the
// screen, behind the panel, letting the mouse through. It is a native
// window showing the window's picture as the system took it: drawing it
// with MyGo would hold frames as large as the window.
type Preview struct {
	overlay darwin.Overlay // main thread only
}

// NewPreview makes the preview, whose window comes when it first shows.
func NewPreview() *Preview { return &Preview{} }

// Show shows img, a picture windows.CaptureImage took, over the screen
// rectangle r, and releases img.
func (p *Preview) Show(img windows.Image, r windows.Rect) {
	mygo.RunOnMain(func() {
		p.overlay.Show(img, darwin.CGRect{X: r.X, Y: r.Y, W: r.W, H: r.H}, 0.92)
	})
	windows.ReleaseImage(img)
}

// Hide hides the preview, letting go of its picture.
func (p *Preview) Hide() { mygo.RunOnMain(p.overlay.Hide) }
