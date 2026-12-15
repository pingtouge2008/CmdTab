package windows

import (
	"strings"
	"sync"
	"unicode"

	"github.com/mozillazg/go-pinyin"
)

// pinyinForms are a text's pinyin: the first letters of its Chinese
// characters (终端 → "zd") and their whole syllables ("zhongduan"), with
// its other characters as they are, lowercased.
type pinyinForms struct {
	initials, full string
	han            bool // whether the text has Chinese characters
}

var pinyinCache = struct {
	sync.Mutex
	m map[string]pinyinForms
}{m: map[string]pinyinForms{}}

var pinyinArgs = pinyin.NewArgs()

// pinyinOf returns the pinyin of s, remembered as window titles repeat.
func pinyinOf(s string) pinyinForms {
	pinyinCache.Lock()
	p, ok := pinyinCache.m[s]
	pinyinCache.Unlock()
	if ok {
		return p
	}
	var ini, full strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.Is(unicode.Han, r) {
			if py := pinyin.SinglePinyin(r, pinyinArgs); len(py) > 0 && py[0] != "" {
				p.han = true
				ini.WriteByte(py[0][0])
				full.WriteString(py[0])
				continue
			}
		}
		ini.WriteRune(r)
		full.WriteRune(r)
	}
	p.initials, p.full = ini.String(), full.String()
	pinyinCache.Lock()
	if len(pinyinCache.m) > 4096 {
		clear(pinyinCache.m)
	}
	pinyinCache.m[s] = p
	pinyinCache.Unlock()
	return p
}

// fuzzyReplacer makes the sounds people mix up the same: zh, ch, sh as z,
// c, s; l as n; ang, eng, ing as an, en, in.
var fuzzyReplacer = strings.NewReplacer("zh", "z", "ch", "c", "sh", "s", "ang", "an", "eng", "en", "ing", "in", "l", "n")

func fuzzyPinyin(s string) string { return fuzzyReplacer.Replace(s) }

// pinyinScore rates how word matches the pinyin of the app name and the
// title, as matchScore does: 1 a prefix of their initials or syllables, 2
// inside them, 3 its letters in order in the initials; -1 no match. With
// fuzzy, similar sounds match.
func pinyinScore(app, title pinyinForms, word string, fuzzy bool) int {
	if !app.han && !title.han {
		return -1
	}
	ini := title.initials + " " + app.initials
	full := title.full + " " + app.full
	if fuzzy {
		ini, full, word = fuzzyPinyin(ini), fuzzyPinyin(full), fuzzyPinyin(word)
	}
	switch {
	case wordPrefix(ini, word) || wordPrefix(full, word):
		return 1
	case strings.Contains(ini, word) || strings.Contains(full, word):
		return 2
	case subsequence(title.initials, word) || subsequence(app.initials, word):
		return 3
	}
	return -1
}
