package switcher

import (
	"strings"
	"testing"

	"cmdtab/internal/config"
	"cmdtab/internal/hotkey"
)

func TestTruncate(t *testing.T) {
	cases := []struct {
		s     string
		width int
		where config.Truncation
		want  string
	}{
		{"short", 10, config.TruncateEnd, "short"},
		{"abcdefghij", 6, config.TruncateEnd, "abcde…"},
		{"abcdefghij", 6, config.TruncateStart, "…fghij"},
		{"abcdefghij", 6, config.TruncateMiddle, "abc…ij"},
		{"中文标题很长", 7, config.TruncateEnd, "中文标…"},
		{"/Users/me/project/main.go", 15, config.TruncateMiddle, "/Users/…main.go"},
	}
	for _, c := range cases {
		if got := truncate(c.s, c.width, c.where); got != c.want {
			t.Errorf("truncate(%q, %d, %s) = %q, want %q", c.s, c.width, c.where, got, c.want)
		}
	}
}

func TestActionHintsAndPictureSize(t *testing.T) {
	if h := actionHints(hotkey.FlagCommand); !strings.Contains(h, "⌃W 关闭") {
		t.Errorf("hints for ⌘ = %q", h)
	}
	if h := actionHints(hotkey.FlagControl); !strings.Contains(h, "⌥Q 退出") {
		t.Errorf("hints for ⌃ = %q", h)
	}
	if _, ar := pictureSize(config.StyleTitles, 220); ar != 0 {
		t.Error("titles have no picture")
	}
	if w, _ := pictureSize(config.StyleAppIcons, 220); w != 110 {
		t.Errorf("app icon box = %v", w)
	}
}
