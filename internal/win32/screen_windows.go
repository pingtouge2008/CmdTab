package win32

import (
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type monitorInfo struct {
	size          uint32
	monitor, work RECT
	flags         uint32
}

type display struct {
	px  RECT
	dpi int
}

// ScreenSpace maps physical pixels to DIPs as MyGo does: a display's DIPs
// start at its top-left pixel scaled by the smallest DPI of all the
// displays, and go on in its own DPI from there.
type ScreenSpace struct {
	displays []display
	minDPI   int
}

var monitorState struct {
	mu   sync.Mutex
	cb   uintptr
	list []display
}

func monitorCallback(mon, _, _, _ uintptr) uintptr {
	mi := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if boolCall(procGetMonitorInfoW, mon, uintptr(unsafe.Pointer(&mi))) {
		var dx, dy uint32
		dpi := 96
		if procGetDpiForMonitor.Find() == nil && call(procGetDpiForMonitor, mon, 0, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))) == 0 && dx > 0 {
			dpi = int(dx)
		}
		monitorState.list = append(monitorState.list, display{px: mi.monitor, dpi: dpi})
	}
	return 1
}

// Screen returns the displays' current layout.
func Screen() ScreenSpace {
	monitorState.mu.Lock()
	defer monitorState.mu.Unlock()
	if monitorState.cb == 0 {
		monitorState.cb = syscall.NewCallback(monitorCallback)
	}
	monitorState.list = nil
	call(procEnumDisplayMonitors, 0, 0, monitorState.cb, 0)
	s := ScreenSpace{displays: monitorState.list, minDPI: 96}
	for i, d := range s.displays {
		if i == 0 || d.dpi < s.minDPI {
			s.minDPI = d.dpi
		}
	}
	return s
}

// at returns the display that holds pixel x, y, or the nearest one.
func (s ScreenSpace) at(x, y int32) (display, bool) {
	best, bestD := -1, int64(-1)
	for i, d := range s.displays {
		dx := int64(max(d.px.Left-x, 0, x-d.px.Right+1))
		dy := int64(max(d.px.Top-y, 0, y-d.px.Bottom+1))
		if dist := dx*dx + dy*dy; best < 0 || dist < bestD {
			best, bestD = i, dist
		}
	}
	if best < 0 {
		return display{dpi: 96}, false
	}
	return s.displays[best], true
}

// ToDIP converts r, in pixels, through the scale of the display its center
// is on.
func (s ScreenSpace) ToDIP(r RECT) Rect {
	d, _ := s.at((r.Left+r.Right)/2, (r.Top+r.Bottom)/2)
	ox := float64(d.px.Left) * 96 / float64(s.minDPI)
	oy := float64(d.px.Top) * 96 / float64(s.minDPI)
	k := 96 / float64(d.dpi)
	return Rect{
		X: ox + float64(r.Left-d.px.Left)*k, Y: oy + float64(r.Top-d.px.Top)*k,
		W: float64(r.Right-r.Left) * k, H: float64(r.Bottom-r.Top) * k,
	}
}

// PointToDIP converts a point in pixels to DIPs.
func (s ScreenSpace) PointToDIP(x, y int32) (float64, float64) {
	r := s.ToDIP(RECT{x, y, x, y})
	return r.X, r.Y
}

// ToPixel converts a point in DIPs to pixels.
func (s ScreenSpace) ToPixel(x, y float64) (int32, int32) {
	for _, d := range s.displays {
		ox := float64(d.px.Left) * 96 / float64(s.minDPI)
		oy := float64(d.px.Top) * 96 / float64(s.minDPI)
		k := float64(d.dpi) / 96
		px, py := int32(float64(d.px.Left)+(x-ox)*k), int32(float64(d.px.Top)+(y-oy)*k)
		if px >= d.px.Left && px < d.px.Right && py >= d.px.Top && py < d.px.Bottom {
			return px, py
		}
	}
	return int32(x), int32(y)
}

// Process describes a running program.
type Process struct {
	PID uint32
	// Path is the program's file; Name what it calls itself (its version
	// resource's FileDescription), or the file's name.
	Path, Name string
}

var procCache = struct {
	sync.Mutex
	byPID map[uint32]Process
	names map[string]string
}{byPID: map[uint32]Process{}, names: map[string]string{}}

// ProcessOf describes process pid.
func ProcessOf(pid uint32) Process {
	procCache.Lock()
	p, ok := procCache.byPID[pid]
	procCache.Unlock()
	if ok {
		return p
	}
	p = Process{PID: pid, Path: exePath(pid)}
	if p.Path != "" {
		procCache.Lock()
		name, ok := procCache.names[p.Path]
		procCache.Unlock()
		if !ok {
			name = fileDescription(p.Path)
			if name == "" {
				name = strings.TrimSuffix(filepath.Base(p.Path), filepath.Ext(p.Path))
			}
			procCache.Lock()
			procCache.names[p.Path] = name
			procCache.Unlock()
		}
		p.Name = name
	}
	procCache.Lock()
	if len(procCache.byPID) > 512 {
		clear(procCache.byPID) // pids are reused; keep the cache small
	}
	procCache.byPID[pid] = p
	procCache.Unlock()
	return p
}

func exePath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func isFrameHost(pid uint32) bool {
	return strings.EqualFold(filepath.Base(ProcessOf(pid).Path), "ApplicationFrameHost.exe")
}

// fileDescription reads the FileDescription of a program's version
// resource, in its first language.
func fileDescription(path string) string {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	size := call(procGetFileVersionInfoSizeW, uintptr(unsafe.Pointer(p)), 0)
	if size == 0 {
		return ""
	}
	data := make([]byte, size)
	if !boolCall(procGetFileVersionInfoW, uintptr(unsafe.Pointer(p)), 0, size, uintptr(unsafe.Pointer(&data[0]))) {
		return ""
	}
	query := func(sub string) (unsafe.Pointer, uint32) {
		q, _ := windows.UTF16PtrFromString(sub)
		var ptr unsafe.Pointer
		var n uint32
		if !boolCall(procVerQueryValueW, uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(q)), uintptr(unsafe.Pointer(&ptr)), uintptr(unsafe.Pointer(&n))) {
			return nil, 0
		}
		return ptr, n
	}
	tr, n := query(`\VarFileInfo\Translation`)
	if tr == nil || n < 4 {
		return ""
	}
	lang := *(*[2]uint16)(tr)
	const hex = "0123456789abcdef"
	h4 := func(v uint16) string {
		return string([]byte{hex[v>>12&15], hex[v>>8&15], hex[v>>4&15], hex[v&15]})
	}
	s, n := query(`\StringFileInfo\` + h4(lang[0]) + h4(lang[1]) + `\FileDescription`)
	if s == nil || n == 0 {
		return ""
	}
	return strings.TrimSpace(windows.UTF16ToString(unsafe.Slice((*uint16)(s), n)))
}
