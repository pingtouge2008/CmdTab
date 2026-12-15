package windows

import (
	"image"
	"sync"
)

// Pictures caches window thumbnails and app icons.
type Pictures struct {
	mu     sync.Mutex
	thumbs map[uint32]*image.RGBA
	icons  map[int32]*image.RGBA
	// MaxW and MaxH bound a thumbnail, in pixels.
	MaxW, MaxH int
	IconSize   int
}

// NewPictures makes an empty cache.
func NewPictures(maxW, maxH, iconSize int) *Pictures {
	return &Pictures{thumbs: map[uint32]*image.RGBA{}, icons: map[int32]*image.RGBA{}, MaxW: maxW, MaxH: maxH, IconSize: iconSize}
}

// Thumb returns the cached thumbnail of window id, or nil.
func (p *Pictures) Thumb(id uint32) *image.RGBA {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.thumbs[id]
}

// Icon returns app pid's icon, rendering it the first time.
func (p *Pictures) Icon(pid int32) *image.RGBA {
	p.mu.Lock()
	img, ok := p.icons[pid]
	p.mu.Unlock()
	if ok {
		return img
	}
	img = appIcon(pid, p.IconSize)
	p.mu.Lock()
	p.icons[pid] = img
	p.mu.Unlock()
	return img
}

// SetSize changes the bound of new thumbnails.
func (p *Pictures) SetSize(maxW, maxH int) {
	p.mu.Lock()
	p.MaxW, p.MaxH = maxW, maxH
	p.mu.Unlock()
}

// Capture takes new pictures of ws, a few at a time, calling done with each
// one that shows something. Windows that can't be pictured (minimized, on
// another Space, no permission) keep their last picture.
func (p *Pictures) Capture(ws []Window, done func(id uint32, img *image.RGBA)) {
	if !canCapture() {
		return
	}
	p.mu.Lock()
	mw, mh := p.MaxW, p.MaxH
	p.mu.Unlock()
	jobs := make(chan Window)
	var wg sync.WaitGroup
	// Each capture holds a whole window's image while it scales it down:
	// two at a time keep the peak low and are about as fast.
	for range 2 {
		wg.Go(func() {
			for w := range jobs {
				if w.Minimized || w.Windowless {
					continue
				}
				img := captureThumb(w, mw, mh)
				if img == nil {
					continue
				}
				p.mu.Lock()
				p.thumbs[w.ID] = img
				p.mu.Unlock()
				done(w.ID, img)
			}
		})
	}
	for _, w := range ws {
		jobs <- w
	}
	close(jobs)
	wg.Wait()
}

// Drop forgets the thumbnails and icons, once the switcher is idle: the
// next switch takes new pictures anyway.
func (p *Pictures) Drop() {
	p.mu.Lock()
	clear(p.thumbs)
	clear(p.icons)
	p.mu.Unlock()
}

// Retain drops the pictures of windows and apps not in ws.
func (p *Pictures) Retain(ws []Window) {
	ids := map[uint32]bool{}
	pids := map[int32]bool{}
	for _, w := range ws {
		ids[w.ID] = true
		pids[w.PID] = true
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for id := range p.thumbs {
		if !ids[id] {
			delete(p.thumbs, id)
		}
	}
	for pid := range p.icons {
		if !pids[pid] {
			delete(p.icons, pid)
		}
	}
}
