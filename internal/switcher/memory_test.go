package switcher

import (
	"path/filepath"
	"testing"
	"time"

	"cmdtab/internal/windows"
)

func TestSearchMemory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "searches.json")
	m := loadSearchMemory(path)
	ws := []windows.Window{
		{ID: 1, BundleID: "com.jetbrains.goland", Title: "a"},
		{ID: 2, BundleID: "com.jetbrains.goland", Title: "b"},
		{ID: 3, BundleID: "com.apple.Terminal", Title: "zsh"},
	}
	if got := m.promote("go", ws); got[0].ID != 1 {
		t.Errorf("nothing remembered: %v first", got[0].ID)
	}
	m.remember(" Go ", ws[1])
	if got := m.promote("go", ws); got[0].ID != 2 || got[1].ID != 1 || got[2].ID != 3 {
		t.Errorf("promote = %v", got)
	}
	// The same app when the window is gone.
	if got := m.promote("GO", []windows.Window{ws[2], {ID: 4, BundleID: "com.jetbrains.goland", Title: "c"}}); got[0].ID != 4 {
		t.Errorf("same app = %v", got)
	}
	m.remember("go", ws[2])
	if got := m.promote("go", ws); got[0].ID != 3 {
		t.Errorf("the latest pick wins: %v", got)
	}
	for i := range maxPicks + 5 {
		m.remember(string(rune('a'+i%26))+string(rune('A'+i/26)), ws[0])
	}
	if len(m.Picks) != maxPicks || len(m.Order) != maxPicks {
		t.Errorf("kept %d/%d", len(m.Picks), len(m.Order))
	}
	m.remember("zz", ws[1])
	waitSaved(t, path)
	again := loadSearchMemory(path)
	if got := again.promote("zz", ws); got[0].ID != 2 {
		t.Errorf("not saved: %v", got)
	}
}

func TestMinimizedLast(t *testing.T) {
	ws := []windows.Window{{ID: 1}, {ID: 2, Minimized: true}, {ID: 3}, {ID: 4, AppHidden: true}, {ID: 5}}
	got := minimizedLast(ws)
	want := []uint32{1, 3, 5, 2, 4}
	for i, w := range got {
		if w.ID != want[i] {
			t.Fatalf("minimizedLast = %v, want %v", got, want)
		}
	}
}

// waitSaved waits for the save goroutine to have written path.
func waitSaved(t *testing.T, path string) {
	t.Helper()
	for range 200 {
		if m := loadSearchMemory(path); m.Picks["zz"].Title != "" {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("never saved")
}
