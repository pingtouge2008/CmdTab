package app

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"cmdtab/internal/config"
	"cmdtab/internal/darwin"
	"cmdtab/internal/hotkey"
)

// memTest measures memory when CMDTAB_MEMTEST is set: it opens the
// switcher on all windows, steps through them and cancels, three times,
// logging the footprint (what Activity Monitor shows) now and at most for
// each step. It sends no keys to other apps and never switches.
//
// CMDTAB_MEMTEST=titles-preview (or another style) tries that style, and
// =preview the full-size preview, for this run only. CMDTAB_MEMTEST_DUMP=1
// also saves footprint's breakdown of each step to /tmp/fp-<step>.txt.
func (a *App) memTest() {
	mode := os.Getenv("CMDTAB_MEMTEST")
	if mode == "" {
		return
	}
	st := a.settings
	switch mode {
	case "1":
	case "preview":
		st.PreviewSelected = true
	default:
		st.Style = config.Style(mode)
	}
	// As many windows as there are, whatever the desktop shows now.
	st.Shortcuts = append([]config.Shortcut(nil), st.Shortcuts...)
	st.Shortcuts[0].AllSpaces = true
	st.Shortcuts[0].Apps = config.AppsAll
	st.IncludeMinimized, st.IncludeHidden, st.IncludeFullscreen = true, true, true
	a.ctrl.SetSettings(st)

	var peak atomic.Uint64
	go func() {
		for {
			if f := darwin.Footprint(); f > peak.Load() {
				peak.Store(f)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
	mb := func(b uint64) string { return fmt.Sprintf("%.1f MB", float64(b)/(1<<20)) }
	step := func(name string) {
		now, most := darwin.Footprint(), peak.Load()
		if os.Getenv("CMDTAB_MEMTEST_DUMP") != "" {
			if out, err := exec.Command("footprint", strconv.Itoa(os.Getpid())).Output(); err == nil {
				os.WriteFile("/tmp/fp-"+strings.ReplaceAll(name, " ", "-")+".txt", out, 0o644)
			}
		}
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		log.Printf("memtest: %-12s now %s, at most %s (Go: heap %s live, %s kept; stacks %s; runtime %s)", name, mb(now), mb(most),
			mb(m.HeapAlloc), mb(m.HeapSys-m.HeapReleased-m.HeapAlloc), mb(m.StackSys), mb(m.MSpanSys+m.GCSys+m.OtherSys+m.MCacheSys+m.BuckHashSys))
		peak.Store(0)
	}
	time.Sleep(2 * time.Second)
	step("idle")
	for i := range 3 {
		a.ctrl.Simulate(hotkey.Event{Kind: hotkey.Open})
		time.Sleep(time.Second)
		step(fmt.Sprintf("open %d", i+1))
		for range 4 {
			a.ctrl.Simulate(hotkey.Event{Kind: hotkey.Next})
			time.Sleep(300 * time.Millisecond)
		}
		step("moved")
		a.ctrl.Simulate(hotkey.Event{Kind: hotkey.Cancel})
		time.Sleep(time.Second)
		step("closed")
	}
	time.Sleep(10 * time.Second)
	step("idle again")
	log.Print("memtest: done")
}
