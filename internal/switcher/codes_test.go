package switcher

import (
	"slices"
	"testing"

	"cmdtab/internal/config"
	"cmdtab/internal/windows"
)

func TestCodes(t *testing.T) {
	keys := config.QuickKeyRunes(config.DefaultQuickKeys)
	var ws []windows.Window
	for i := range 12 {
		ws = append(ws, windows.Window{ID: uint32(i + 1), AppName: "App", Title: "w"})
	}
	ws[11].Title = "Report 11"
	codes := assignCodes(ws, keys)
	if codes[1] != "11" || codes[5] != "15" || codes[9] != "19" || codes[10] != "21" || codes[12] != "23" {
		t.Errorf("codes = %v", codes)
	}
	ids := func(ws []windows.Window) []uint32 {
		var out []uint32
		for _, w := range ws {
			out = append(out, w.ID)
		}
		return out
	}
	// "11" finds the window coded 11 first, then the one titled "Report 11".
	if got := ids(filterWithCodes(ws, codes, keys, "11", windows.FilterOptions{})); !slices.Equal(got, []uint32{1, 12}) {
		t.Errorf(`"11" = %v`, got)
	}
	// "2" starts the codes 21-23, of windows 10-12.
	if got := ids(filterWithCodes(ws, codes, keys, "2", windows.FilterOptions{})); !slices.Equal(got, []uint32{10, 11, 12}) {
		t.Errorf(`"2" = %v`, got)
	}
	if w, ok := exactCode(ws, codes, "15"); !ok || w.ID != 5 {
		t.Errorf("exact 15 = %v %v", w.ID, ok)
	}
	if _, ok := exactCode(ws, codes, "1"); ok {
		t.Error("a single key is a whole code")
	}
	// Letters as keys; text that is not a code filters as before.
	keys = config.QuickKeyRunes("asdf")
	codes = assignCodes(ws, keys)
	if codes[1] != "aa" || codes[5] != "sa" {
		t.Errorf("letter codes = %v", codes)
	}
	if got := filterWithCodes(ws, codes, keys, "report", windows.FilterOptions{}); len(got) != 1 || got[0].ID != 12 {
		t.Errorf(`"report" = %v`, ids(got))
	}
	// 81 codes at most for 9 keys.
	many := make([]windows.Window, 100)
	for i := range many {
		many[i].ID = uint32(i + 1)
	}
	if n := len(assignCodes(many, config.QuickKeyRunes("123456789"))); n != 81 {
		t.Errorf("%d codes for 9 keys", n)
	}
}
