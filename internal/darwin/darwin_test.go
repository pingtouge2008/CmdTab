//go:build darwin

package darwin

import (
	"os"
	"sync"
	"testing"
	"unicode"
)

// AppKit calls run in autorelease pools, which must be pushed and popped on
// one thread even as goroutines move between threads.
func TestAppKitFromManyGoroutines(t *testing.T) {
	pid := int32(os.Getpid())
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 300 {
				FrontmostPID()
				App(pid)
			}
		})
	}
	wg.Wait()
}

func TestWindowListAndStrings(t *testing.T) {
	s := CFStr("窗口 window")
	defer CFRelease(s)
	if got := GoString(s); got != "窗口 window" {
		t.Errorf("GoString = %q", got)
	}
	// Any logged-in Mac has windows (the menu bar, the Dock...).
	if len(WindowList(WindowListOptionAll)) == 0 {
		t.Error("no windows listed")
	}
}

func TestKeyTable(t *testing.T) {
	tbl, ok := KeyTable()
	if !ok {
		t.Skip("no keyboard layout")
	}
	// Every Latin layout types a letter with ANSI A (key code 0) and a digit
	// or symbol with the 1 key (18); the space bar types a space.
	if !unicode.IsLetter(tbl[0][0]) || tbl[18][0] == 0 || tbl[49][0] != ' ' {
		t.Errorf("A=%q 1=%q space=%q", tbl[0][0], tbl[18][0], tbl[49][0])
	}
	if tbl[0][1] != unicode.ToUpper(tbl[0][0]) {
		t.Errorf("⇧A = %q, want %q", tbl[0][1], unicode.ToUpper(tbl[0][0]))
	}
	if tbl[48][0] != 0 || tbl[53][0] != 0 {
		t.Errorf("Tab/Escape should type nothing printable: %q %q", tbl[48][0], tbl[53][0])
	}
}

func TestCursorLocation(t *testing.T) {
	p := CursorLocation()
	t.Logf("cursor at %+v", p)
	if p.X != p.X || p.Y != p.Y { // NaN: the struct return came back garbled
		t.Fatal("bad cursor location")
	}
}
