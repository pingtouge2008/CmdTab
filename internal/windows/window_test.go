package windows

import "testing"

func ids(ws []Window) []uint32 {
	out := make([]uint32, len(ws))
	for i, w := range ws {
		out[i] = w.ID
	}
	return out
}

func TestSortMRUThenGroups(t *testing.T) {
	ws := []Window{
		{ID: 1, OnCurrentSpace: true, Order: 0},
		{ID: 2, OnCurrentSpace: true, Order: 1},
		{ID: 3, Minimized: true, Order: 2},
		{ID: 4, Order: 3}, // other Space
		{ID: 5, OnCurrentSpace: true, AppHidden: true, Order: 4},
		{ID: 6, Order: 5}, // other Space, recently used
	}
	var m MRU
	m.Touch(1)
	m.Touch(6) // 6 is now the most recent, then 1
	Sort(ws, m.Ranker())
	got := ids(ws)
	want := []uint32{6, 1, 2, 4, 5, 3}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

func TestMRUTouchAndRetain(t *testing.T) {
	var m MRU
	m.Touch(1)
	m.Touch(2)
	m.Touch(1)
	r := m.Ranker()
	if r(1) != 0 || r(2) != 1 || r(3) != -1 {
		t.Errorf("ranks 1:%d 2:%d 3:%d", r(1), r(2), r(3))
	}
	m.Retain(map[uint32]bool{2: true})
	if r := m.Ranker(); r(1) != -1 || r(2) != 0 {
		t.Errorf("after retain ranks 1:%d 2:%d", r(1), r(2))
	}
}

func TestOptionsKeep(t *testing.T) {
	display := Rect{0, 0, 100, 100}
	o := Options{AllSpaces: false, IncludeMinimized: false, IncludeHidden: true, Display: &display, Excluded: []string{"com.x"}}
	cases := []struct {
		w    Window
		keep bool
	}{
		{Window{OnCurrentSpace: true, Bounds: Rect{10, 10, 20, 20}}, true},
		{Window{OnCurrentSpace: true, Bounds: Rect{200, 10, 20, 20}}, false}, // other display
		{Window{Bounds: Rect{10, 10, 20, 20}}, false},                        // other Space
		{Window{Minimized: true}, false},
		{Window{AppHidden: true, Bounds: Rect{500, 500, 1, 1}}, true},
		{Window{OnCurrentSpace: true, BundleID: "COM.X", Bounds: Rect{10, 10, 20, 20}}, false},
	}
	for i, c := range cases {
		if got := o.Keep(c.w); got != c.keep {
			t.Errorf("case %d: Keep = %v, want %v", i, got, c.keep)
		}
	}
	if (Options{OnlyPID: 7}).Keep(Window{PID: 8}) {
		t.Error("OnlyPID should drop other apps")
	}
}
