//go:build darwin

package darwin

import (
	"encoding/binary"
)

// psn is a Carbon ProcessSerialNumber.
type psn struct{ hi, lo uint32 }

var (
	slsMainConnectionID      func() int32
	slsCopySpacesForWindows  func(cid int32, mask int32, windows CFRef) CFRef
	slpsSetFrontProcess      func(p *psn, wid uint32, mode uint32) int32
	slpsPostEventRecordTo    func(p *psn, bytes *byte) int32
	getProcessForPID         func(pid int32, p *psn) int32
	haveSpaces, haveFrontWin bool
)

func initSkyLight() {
	haveSpaces = optional(&slsMainConnectionID, libSL, "SLSMainConnectionID") &&
		optional(&slsCopySpacesForWindows, libSL, "SLSCopySpacesForWindows")
	haveFrontWin = optional(&slpsSetFrontProcess, libSL, "_SLPSSetFrontProcessWithOptions") &&
		optional(&slpsPostEventRecordTo, libSL, "SLPSPostEventRecordTo")
	if !optional(&getProcessForPID, libHI, "GetProcessForPID") {
		haveFrontWin = false
	}
	if haveSpaces {
		mainCID = slsMainConnectionID()
	}
}

// WindowsOnSpaces returns, of ids, the windows that belong to a Space:
// real windows, as opposed to the hidden or off-screen helpers that
// CGWindowListCopyWindowInfo also lists. ok is false when SkyLight can't tell.
func WindowsOnSpaces(ids []uint32) (on map[uint32]bool, ok bool) {
	if !haveSpaces || len(ids) == 0 {
		return nil, false
	}
	on = make(map[uint32]bool, len(ids))
	for _, id := range ids {
		arr := Int32Array([]uint32{id})
		spaces := slsCopySpacesForWindows(mainCID, 0x7, arr)
		CFRelease(arr)
		if spaces != 0 {
			on[id] = CFArrayGetCount(spaces) > 0
			CFRelease(spaces)
		}
	}
	return on, true
}

// FocusWindow brings app pid to the front with window wid as its key
// window, switching to that window's Space. It reports whether it could.
func FocusWindow(pid int32, wid uint32) bool {
	if !haveFrontWin {
		return false
	}
	var p psn
	if getProcessForPID(pid, &p) != 0 {
		return false
	}
	const kCPSUserGenerated = 0x200
	if slpsSetFrontProcess(&p, wid, kCPSUserGenerated) != 0 {
		return false
	}
	// Make it the key window, as a click on it would (after yabai).
	var b [0xf8]byte
	b[0x04] = 0xf8
	b[0x3a] = 0x10
	binary.LittleEndian.PutUint32(b[0x3c:], wid)
	for i := 0x20; i < 0x30; i++ {
		b[i] = 0xff
	}
	b[0x08] = 0x01
	slpsPostEventRecordTo(&p, &b[0])
	b[0x08] = 0x02
	slpsPostEventRecordTo(&p, &b[0])
	return true
}
