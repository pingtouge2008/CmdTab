package win32

import (
	"image"
	"unsafe"
)

type bitmapInfoHeader struct {
	size                   uint32
	width, height          int32
	planes, bitCount       uint16
	compression, sizeImage uint32
	xPPM, yPPM             int32
	clrUsed, clrImportant  uint32
}

const (
	pwRenderFullContent = 2
	halftone            = 4
	srcCopy             = 0x00CC0020
	diNormal            = 0x0003
)

// dib is a 32-bit top-down bitmap selected into a memory DC.
type dib struct {
	dc, bmp, old uintptr
	bits         unsafe.Pointer
	w, h         int
}

func newDIB(w, h int) *dib {
	if w <= 0 || h <= 0 {
		return nil
	}
	dc := call(procCreateCompatibleDC, 0)
	if dc == 0 {
		return nil
	}
	bi := bitmapInfoHeader{width: int32(w), height: -int32(h), planes: 1, bitCount: 32}
	bi.size = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	bmp := call(procCreateDIBSection, dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		call(procDeleteDC, dc)
		return nil
	}
	return &dib{dc: dc, bmp: bmp, old: call(procSelectObject, dc, bmp), bits: bits, w: w, h: h}
}

func (d *dib) free() {
	call(procSelectObject, d.dc, d.old)
	call(procDeleteObject, d.bmp)
	call(procDeleteDC, d.dc)
}

// rgba copies the bitmap's BGRA pixels into a Go image; with opaque set
// alpha is 255, as GDI leaves it undefined.
func (d *dib) rgba(opaque bool) *image.RGBA {
	src := unsafe.Slice((*byte)(d.bits), d.w*d.h*4)
	out := image.NewRGBA(image.Rect(0, 0, d.w, d.h))
	for i := 0; i < len(src); i += 4 {
		out.Pix[i], out.Pix[i+1], out.Pix[i+2] = src[i+2], src[i+1], src[i]
		if opaque {
			out.Pix[i+3] = 255
		} else {
			out.Pix[i+3] = src[i+3]
		}
	}
	return out
}

// CaptureWindow pictures hwnd, even behind other windows, scaled to fit in
// maxW x maxH pixels (up to maxUp times larger), nil if it can't.
func CaptureWindow(hwnd uintptr, maxW, maxH int, maxUp float64) *image.RGBA {
	if IsIconic(hwnd) {
		return nil
	}
	var wr RECT
	call(procGetWindowRect, hwnd, uintptr(unsafe.Pointer(&wr)))
	full := newDIB(int(wr.Right-wr.Left), int(wr.Bottom-wr.Top))
	if full == nil {
		return nil
	}
	defer full.free()
	if !boolCall(procPrintWindow, hwnd, full.dc, pwRenderFullContent) {
		return nil
	}
	// Leave out the invisible resize borders around the frame.
	fr := frameRect(hwnd)
	ox, oy := max(fr.Left-wr.Left, 0), max(fr.Top-wr.Top, 0)
	cw, ch := min(fr.Right, wr.Right)-wr.Left-ox, min(fr.Bottom, wr.Bottom)-wr.Top-oy
	if cw <= 1 || ch <= 1 {
		ox, oy, cw, ch = 0, 0, int32(full.w), int32(full.h)
	}
	scale := min(maxUp, float64(maxW)/float64(cw), float64(maxH)/float64(ch))
	tw, th := max(1, int(float64(cw)*scale)), max(1, int(float64(ch)*scale))
	dst := newDIB(tw, th)
	if dst == nil {
		return nil
	}
	defer dst.free()
	call(procSetStretchBltMode, dst.dc, halftone)
	call(procSetBrushOrgEx, dst.dc, 0, 0, 0)
	call(procStretchBlt, dst.dc, 0, 0, uintptr(tw), uintptr(th), full.dc, uintptr(ox), uintptr(oy), uintptr(cw), uintptr(ch), srcCopy)
	img := dst.rgba(true)
	if allBlack(img) {
		return nil // what a window that draws with the GPU can give
	}
	return img
}

func allBlack(img *image.RGBA) bool {
	step := max(4, len(img.Pix)/4/512*4)
	for i := 0; i < len(img.Pix); i += step {
		if img.Pix[i]|img.Pix[i+1]|img.Pix[i+2] > 8 {
			return false
		}
	}
	return true
}

// AppIcon draws the icon of program path, or else of window hwnd, at size
// x size pixels; nil if there is none.
func AppIcon(path string, hwnd uintptr, size int) *image.RGBA {
	var icon uintptr
	owned := false
	if path != "" {
		p := utf16(path)
		var id uint32
		if call(procPrivateExtractIconsW, uintptr(unsafe.Pointer(&p[0])), 0, uintptr(size), uintptr(size),
			uintptr(unsafe.Pointer(&icon)), uintptr(unsafe.Pointer(&id)), 1, 0) == 1 && icon != 0 {
			owned = true
		}
	}
	if icon == 0 && hwnd != 0 {
		const iconBig, smtoAbortIfHung = 1, 0x0002
		call(procSendMessageTimeoutW, hwnd, wmGetIcon, iconBig, 0, smtoAbortIfHung, 100, uintptr(unsafe.Pointer(&icon)))
		if icon == 0 {
			const gclpHIcon = ^uintptr(14 - 1) // -14
			icon = call(procGetClassLongPtrW, hwnd, gclpHIcon)
		}
	}
	if icon == 0 {
		return nil
	}
	if owned {
		defer call(procDestroyIcon, icon)
	}
	d := newDIB(size, size)
	if d == nil {
		return nil
	}
	defer d.free()
	call(procDrawIconEx, d.dc, 0, 0, icon, uintptr(size), uintptr(size), 0, 0, diNormal)
	img := d.rgba(false)
	// DrawIconEx gives premultiplied alpha for 32-bit icons; older icons
	// without alpha come out fully transparent: make those opaque.
	transparent := true
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			transparent = false
			break
		}
	}
	if transparent {
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i-3]|img.Pix[i-2]|img.Pix[i-1] != 0 {
				img.Pix[i] = 255
			}
		}
	}
	return img
}

func utf16(s string) []uint16 {
	out := make([]uint16, 0, len(s)+1)
	for _, r := range s {
		if r >= 0x10000 {
			r -= 0x10000
			out = append(out, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		} else {
			out = append(out, uint16(r))
		}
	}
	return append(out, 0)
}
