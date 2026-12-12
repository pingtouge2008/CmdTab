# CmdTab

一个 macOS 窗口切换器，用纯 Go 写成：基于 [MyGo](https://github.com/egoist/mygo) 和 purego，不用 cgo。

- **⌘Tab**：浮层里列出所有窗口，每个窗口带缩略图、应用图标和标题。按住 ⌘ 连按 Tab 向后选，松开 ⌘ 切到选中的窗口。
- **⌥Tab**：只在当前前台应用的窗口之间切换。
- 浮层打开时（保持按住 ⌘ 或 ⌥）：
  - `Tab` / `→` 下一个，`⇧Tab` / `←` 上一个，`↑` / `↓` 按行上下移动
  - **直接输入字符来过滤窗口**：匹配窗口标题、应用名和 Bundle ID（比如输入 `finder` 能找到"访达"），支持字母按顺序的模糊匹配（`gld` → GoLand）；用空格分隔多个词；`⌫` 删除
  - `Esc` 取消，`Return` 或鼠标单击直接切换
- 快速按一下 ⌘Tab（比"出现延迟"短）会直接切回上一个窗口，不弹浮层。
- 菜单栏图标 → **设置…**：
  - ⌘Tab 的窗口范围（所有桌面 / 仅当前桌面）
  - 是否显示最小化窗口、隐藏应用的窗口
  - 是否只显示鼠标所在显示器上的窗口
  - 排除的应用、缩略图大小、浮层出现延迟、登录时启动

## 需要的权限

- **辅助功能**：拦截 ⌘Tab / ⌥Tab，以及聚焦窗口。必须开启。
- **屏幕录制**：生成窗口缩略图。不开的话浮层只显示应用图标。

macOS 会把权限绑定在应用的签名上。用 ad-hoc 签名重新构建后，可能需要先在"系统设置 → 隐私与安全性"里把 CmdTab 删掉，再重新授权。

## 构建与运行

需要 Go ≥ 1.27.3（MyGo 的要求）。如果 `GOTOOLCHAIN=auto`，Go 会自动下载对应工具链；但要确保没有设置 `GOSUMDB=off`，或者只在这条命令里临时设成 `GOSUMDB=sum.golang.org`。

```bash
go tool mygo build          # 生成 build/darwin-arm64/CmdTab.app 和 .dmg
open build/darwin-arm64/CmdTab.app
```

开发时：

```bash
go tool mygo dev            # 实时重载；这时权限授给启动它的终端
CGO_ENABLED=0 go test ./...
go run ./cmd/probe          # 诊断：打印权限、窗口列表，并抓一张缩略图到 /tmp
CMDTAB_DEBUG=1 build/darwin-arm64/CmdTab.app/Contents/MacOS/CmdTab   # 打印每个按键事件和切换动作
```

如果同时运行着 AltTab 之类也会拦截 ⌘Tab 的工具，请先退出它们。

## 结构

| 路径 | 作用 |
|---|---|
| `internal/darwin` | 用 purego 绑定 CoreFoundation / CoreGraphics / Accessibility / SkyLight / AppKit |
| `internal/hotkey` | CGEventTap 和按键状态机（`machine.go` 是纯逻辑，有单元测试） |
| `internal/windows` | 窗口枚举与过滤、MRU 排序、跨桌面聚焦、缩略图和图标缓存 |
| `internal/switcher` | 切换控制器和 MyGo 浮层 UI |
| `internal/app` | 菜单栏、设置窗口、权限引导 |
| `internal/config` | 设置的读写（`~/Library/Application Support/<app>/settings.json`） |
