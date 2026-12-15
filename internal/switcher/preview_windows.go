package switcher

import "cmdtab/internal/windows"

// Preview is the full-size preview, which only macOS has: Windows draws
// a window's live picture only into a window of the system's own.
type Preview struct{}

// NewPreview makes the preview.
func NewPreview() *Preview { return &Preview{} }

// Show releases img and shows nothing.
func (p *Preview) Show(img windows.Image, _ windows.Rect) { windows.ReleaseImage(img) }

// Hide does nothing.
func (p *Preview) Hide() {}
