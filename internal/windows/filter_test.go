package windows

import (
	"slices"
	"testing"
)

func TestFilter(t *testing.T) {
	ws := []Window{
		{ID: 1, AppName: "终端", BundleID: "com.apple.Terminal", Title: "zsh — ~/code"},
		{ID: 2, AppName: "GoLand", BundleID: "com.jetbrains.goland", Title: "cmdtab – main.go"},
		{ID: 3, AppName: "Google Chrome", BundleID: "com.google.Chrome", Title: "Go Packages"},
		{ID: 4, AppName: "访达", BundleID: "com.apple.finder", Title: "下载"},
	}
	cases := []struct {
		q    string
		want []uint32
	}{
		{"", []uint32{1, 2, 3, 4}},
		{"go", []uint32{2, 3}},   // app prefix both; MRU order kept
		{"term", []uint32{1}},    // bundle ID
		{"finder", []uint32{4}},  // a Chinese-named app by its bundle ID
		{"下载", []uint32{4}},      // title
		{"gld", []uint32{2}},     // letters in order
		{"main", []uint32{2}},    // word in the title
		{"go pack", []uint32{3}}, // every word must match
		{"xyz", nil},
		{"CHROME", []uint32{3}},
	}
	for _, c := range cases {
		got := ids(Filter(ws, c.q))
		if len(got) != len(c.want) {
			t.Errorf("Filter(%q) = %v, want %v", c.q, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("Filter(%q) = %v, want %v", c.q, got, c.want)
				break
			}
		}
	}
}

func TestFilterRanksAppPrefixFirst(t *testing.T) {
	ws := []Window{
		{ID: 1, AppName: "Safari", Title: "terminal tips"},
		{ID: 2, AppName: "Terminal"},
	}
	if got := ids(Filter(ws, "term")); got[0] != 2 {
		t.Errorf("order = %v, want the Terminal app first", got)
	}
}

func TestFilterPinyin(t *testing.T) {
	ws := []Window{
		{ID: 1, AppName: "终端", Title: "zsh"},
		{ID: 2, AppName: "访达", Title: "下载"},
		{ID: 3, AppName: "Safari", Title: "苹果中国 - 官网"},
		{ID: 4, AppName: "微信", Title: "聊天"},
	}
	py := FilterOptions{Pinyin: true}
	got := func(q string, o FilterOptions) []uint32 {
		var out []uint32
		for _, w := range FilterWith(ws, q, o) {
			out = append(out, w.ID)
		}
		return out
	}
	for q, want := range map[string][]uint32{
		"z":         {1, 2, 3}, // zsh and zhongduan first; xiazai, pingguozhongguo contain z
		"zd":        {1},
		"zhongduan": {1},
		"fd":        {2},
		"xz":        {2},
		"pgzg":      {3},
		"gw":        {3},
	} {
		if g := got(q, py); !slices.Equal(g, want) {
			t.Errorf("%q = %v, want %v", q, g, want)
		}
	}
	if g := got("zd", FilterOptions{}); len(g) != 0 {
		t.Errorf("pinyin off still matches: %v", g)
	}
	// Fuzzy: "nt" finds 聊天 (liao tian) only with fuzzy sounds.
	if g := got("niaotian", py); len(g) != 0 {
		t.Errorf("niaotian without fuzzy = %v", g)
	}
	if g := got("niaotian", FilterOptions{Pinyin: true, PinyinFuzzy: true}); !slices.Equal(g, []uint32{4}) {
		t.Errorf("niaotian fuzzy = %v", g)
	}
	if g := got("zongduan", FilterOptions{Pinyin: true, PinyinFuzzy: true}); !slices.Equal(g, []uint32{1}) {
		t.Errorf("zongduan fuzzy = %v", g)
	}
}
