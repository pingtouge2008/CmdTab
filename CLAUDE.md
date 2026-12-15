# CLAUDE.md

CmdTab is a window switcher for macOS and Windows in pure Go (no cgo). ⌘Tab (Alt+Tab on Windows) previews and switches between all windows; ⌥Tab (Ctrl+Alt+Tab) between the front app's windows. The UI is [MyGo](https://github.com/egoist/mygo) native UI (`ui`/`style` packages, GPU drawn); system APIs are called through purego.

## Commands

MyGo needs Go ≥ 1.27.3. `go.mod` pins it and `GOTOOLCHAIN=auto` downloads it. This machine sets `GOSUMDB=off`, which blocks that download: prefix commands with `GOSUMDB=sum.golang.org`, or call the downloaded toolchain directly (`~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.5.darwin-arm64/bin/go`).

```bash
CGO_ENABLED=0 go test ./...          # unit + headless UI tests (ui.NewTester)
CGO_ENABLED=0 go vet ./...
go tool mygo vet ./internal/switcher # MyGo's checks (signals read outside bindings…); one package at a time
go tool mygo build                   # build/darwin-arm64/CmdTab.app + .dmg (ad-hoc signed)
go tool mygo skills get maintenance  # MyGo's own guidance for agents, matching the pinned version
GOOS=windows go vet ./...             # the Windows side; no Windows machine here to run it
go run ./cmd/probe                   # prints permissions + window list, saves a thumbnail to /tmp
CMDTAB_MEMTEST=1 CMDTAB_DEBUG=1 build/darwin-arm64/CmdTab.app/Contents/MacOS/CmdTab  # opens/cancels the switcher 3 times, logs the footprint of each step (quit the installed CmdTab first; =titles-preview or =preview tries those)
CMDTAB_DEBUG=1 build/darwin-arm64/CmdTab.app/Contents/MacOS/CmdTab  # logs every key event and switcher command
```

The MyGo source is at `go list -m -f '{{.Dir}}' github.com/egoist/mygo`; check APIs there (`go doc`), not from memory.

## Layout

- `internal/darwin`: thin purego bindings. CoreFoundation helpers (`cf.go`), CGWindowList/capture/event tap (`cg.go`), Accessibility (`ax.go`), SkyLight private API for Spaces and focusing (`skylight.go`), AppKit via `purego/objc` (`appkit.go`), keyboard layout via TIS/UCKeyTranslate (`keyboard.go`).
- `internal/win32` (Windows only): EnumWindows with Alt+Tab's rules (cloaked windows, i.e. other virtual desktops, are left out), PrintWindow thumbnails, icons, pixel↔DIP mapping that copies MyGo's (`screen_windows.go`), and the WH_KEYBOARD_LL/WH_MOUSE_LL hooks. The platform seams are `internal/windows/list_*.go` (+ shared `pictures.go`), `hotkey/tap_*.go`/`keymap_*.go` (`vk.go` maps Windows VKs to Mac key codes, so the Machine and settings stay the same; Alt is ⌥, Win is ⌘), `switcher/preview_*.go` (full-size preview: macOS only), `app/platform_*.go`. Check both with `GOOS=windows go vet ./...`.
- `internal/hotkey`: `machine.go` is the pure, unit-tested key state machine (which events to swallow, which commands to emit). Shortcuts are `Binding`s (a set of modifier flags + a key code + keep-open; releasing any held modifier commits; ⇧ reverses unless it is part of the shortcut). Window actions are F1–F5 (`ActionKeys`), with ⌃+letter as a fallback, since plain letters filter. `Record` takes the next modifier+key from the event tap for the settings' shortcut recorder: MyGo's ShortcutRecorder can't see ⌘Tab, which macOS keeps from apps. `tap_darwin.go` runs the CGEventTap on its own locked OS thread.
- `internal/windows`: enumeration and filtering (`list_darwin.go`), `Options.Keep`, MRU ordering, the typed-filter matcher (`filter.go`, `FilterWith` adds pinyin via `pinyin.go` and github.com/mozillazg/go-pinyin), thumbnail/icon cache.
- `internal/switcher`: `Controller` (one goroutine owns the switch state; other goroutines `post` closures to it), `Panel` (MyGo view; cards are keyed by `Window.Key()` because windowless-app entries have ID 0), `Preview` (full-size preview window), `layout.go` (pure grid math), `look.go` (styles, truncation, hints), `bindings.go` (settings → key machine, ignore rules), `codes.go` (two-key quick jump codes, code-aware filter), `memory.go` (search memory: the window picked for a query comes first next time, saved to `searches.json`; minimized-last ordering). `gridStep` moves Up/Down to the nearest card by visual position, since the panel centers a short last row.
- `internal/app`: wiring, menu bar icon, permissions; the settings window is `settings.go` (signals model, `read()`) plus `settings_view.go` (sidebar pages of grouped rows; tests switch pages with `m.showPage`). `internal/config`: JSON settings; `Normalize` migrates the 0.1 fields (`cmdTabEnabled`…) into `Shortcuts` and clamps enums.

## Rules learned the hard way

- AppKit calls off the main thread need an autorelease pool, and push/pop must happen on the same OS thread: `withPool` locks the thread. Don't call AppKit without it.
- TIS (keyboard layout) APIs must run on the main thread: use `mygo.RunOnMain`.
- The event tap callback must return fast and never block: it only runs the `Machine` and sends to a buffered channel.
- MyGo: signals are set only on the main thread (`Window.Update`, `Context.Post`), elements are made only in views/`Show`/`For`/`Dynamic`. Keep `tt.Untracked()` empty in tests.
- The theme's `TextMuted` color is nearly invisible on the HUD panel material: use `Palette.Text` with opacity.
- Keep platform-free logic (machine, filter, layout, options, config) in files without build tags so it stays unit-testable.
- Don't simulate keystrokes (CGEventPost) on the user's live desktop to test: they may be using it, and a stray click or key lands in their apps. Prefer unit tests and `ui.Tester` (`tt.Image()` renders a view to PNG).
- MyGo and CoreGraphics share screen coordinates (points, top left of the main display), so CG mouse locations compare directly with panel positions.
- Some symbols (⎋) are missing from the UI font and render as other glyphs: write "Esc".
- AltTab may be installed and also bound to ⌘Tab; it competes for the shortcut.
- Local builds sign with the self-signed "CmdTab Local Signing" identity in the login keychain (`mygo.json`), so the TCC grants survive rebuilds; CI and machines without it pass `-sign -` (ad hoc), whose grants break on every rebuild (`tccutil reset Accessibility dev.cmdtab.app`, then grant again).
- Memory: windows are what costs. Each MyGo window keeps up to three frame buffers as large as itself (a big panel on a Retina display: ~19 MB each), and a hidden one keeps its last frame. So the panel's window is made on each Show (~20 ms, in place and already filled, so its first frame is the only one) and destroyed on Hide, and the full-size preview is a native NSPanel showing the CGImage as its layer contents (`darwin.Overlay`), not a MyGo window. `App.OnWindowAllClosed` must keep a listener, or closing the last window quits the app.
- Pictures: bitmaps are made with `leanBitmap` (ReleasePixels: the GPU copy plus our image, no third copy); thumbnails and icons are dropped a second after the switch ends, then `ReleaseMemory` returns the free Go heap and malloc pages. `main` sets GOGC 30 and a 16 MB Go memory limit. Thumbnails are captured at the window's nominal (1x) resolution, enough for their size; the large pictures (list + preview, full-size preview) at the display's, or they look blurry on Retina.
- Commits use the repo-local identity `pingtouge2008 <pingtouge2008@users.noreply.github.com>`; don't commit with the global one.

## Conventions

Comments and identifiers in English; user-facing UI text in Chinese. Commit messages end with the co-author line.
