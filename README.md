# CmdTab

一个 macOS 和 Windows 窗口切换器，用纯 Go 写成：基于 [MyGo](https://github.com/egoist/mygo)，macOS 上用 purego、Windows 上用 golang.org/x/sys 调系统 API，不用 cgo。

Windows 上对应的默认快捷键是 **Alt+Tab**（所有窗口，相当于 ⌘Tab）和 **Ctrl+Alt+Tab**（当前应用的窗口，相当于 ⌥Tab），⌘ 对应 Win 键。

- **⌘Tab**：浮层里列出所有窗口，每个窗口带缩略图、应用图标和标题。按住 ⌘ 连按 Tab 向后选，松开 ⌘ 切到选中的窗口。
- **⌥Tab**：只在当前前台应用的窗口之间切换。
- 快捷键可以在设置里改：默认带 ⌘Tab 和 ⌥Tab 两组，点"录制"后直接按下想要的组合键（任意 ⌘ ⌥ ⌃ ⇧ 组合 + 任意按键），也可以添加更多快捷键。每组各自设置显示所有应用还是当前应用、是否包含其他桌面、松开修饰键时切换还是保持面板打开。
- 浮层打开时：
  - `Tab` / `→` 下一个，`⇧Tab` / `←` 上一个，`↑` / `↓` 移到上下行中位置最近的窗口（最后一行居中显示，按实际看到的位置对齐）
  - **快速跳转**：每个窗口左上角有两位编号（11、12……19、21……，9 个键最多 81 个窗口）。输入编号即选中该窗口，松开修饰键切过去；标题里含同样数字的窗口也会一起列出。编号用的键可以在设置里换（比如 `asdfghjkl`），也可以设成输入完整编号后立即切换
  - **直接输入字符来过滤窗口**：匹配窗口标题、应用名和 Bundle ID（比如输入 `finder` 能找到"访达"），支持字母按顺序的模糊匹配（`gld` → GoLand）；用空格分隔多个词；`⌫` 删除
  - **拼音搜索**：中文标题和应用名可以用拼音首字母或全拼过滤（`zd` / `zhongduan` → 终端）；可选模糊音（z/zh、c/ch、s/sh、n/l、an/ang、en/eng、in/ing）
  - **记住搜索选择**：输入某个词后切换到的窗口，下次输入同样的词会排在最前
  - **滚动切换**：面板显示时滚动鼠标滚轮或双指在触控板上滑动来移动选中
  - **窗口操作**：`F1` 关闭窗口、`F2` 最小化/还原、`F3` 隐藏/显示应用、`F4` 全屏/退出全屏、`F5` 退出应用（笔记本上 F 键默认是亮度、音量等功能时，按住 `fn` 再按）。鼠标移到卡片上也会出现关闭、最小化、退出按钮
  - `Esc` 先清空过滤，再按一次取消；`Return` 或鼠标单击直接切换；点击浮层以外的地方关闭浮层
- 快速按一下 ⌘Tab（比"出现延迟"短）会直接切回上一个窗口，不弹浮层。
- 菜单栏图标（Windows 上是任务栏通知区域的图标，右键）→ **暂时停用**：不再拦截快捷键，交给系统自带的切换器，再点一次恢复；重启 CmdTab 后自动恢复启用。
- 菜单栏图标 → **设置…**（左侧按类别分页：快捷键、窗口、外观、快速跳转、鼠标、例外、通用）：
  - 显示哪些窗口：最小化、隐藏应用、全屏窗口、没有窗口的应用（列在末尾，选中即激活）、只显示所在显示器的窗口、排除的应用
  - 排序：最近使用 / 最近创建 / 按应用名
  - 外观：主题（跟随系统 / 浅色 / 深色）；窗口缩略图 / 应用图标 / 标题列表 / 列表 + 预览四种样式（标题列表默认 1 列，可选 2/3/4 列或自适应，窗口多时可以滚动；列表 + 预览在左侧列标题、右侧显示选中窗口的大图）；标题显示窗口标题、应用名或两者；标题过长时截掉末尾、中间或开头；浮层显示在鼠标所在、当前窗口所在或主显示器；缩略图大小、出现延迟；在原位置预览选中的窗口
  - 鼠标：悬停选中；切换后光标跟随到窗口（总是 / 仅当窗口在其他显示器）
  - 例外：某些应用在前台时不拦截快捷键；远程桌面、虚拟机全屏时不拦截（默认包含 Windows App、屏幕共享、TeamViewer、VirtualBox、Parallels、VMware Fusion）
  - 通用：登录时启动；查看辅助功能和屏幕录制权限是否已授权

旧版本的设置文件会自动迁移。

## 需要的权限（macOS）

- **辅助功能**：拦截 ⌘Tab / ⌥Tab，以及聚焦窗口。必须开启。
- **屏幕录制**：生成窗口缩略图。不开的话浮层只显示应用图标。

macOS 会把权限绑定在应用的签名上。本地构建用钥匙串里的自签名证书"CmdTab Local Signing"签名（`mygo.json` 的 `macos.signingIdentity`），签名身份不随重新构建改变，授权一次即可。没有这个证书的机器上用 `go tool mygo build -sign -` 改为 ad-hoc 签名，但每次重新构建后都要重新授权（可以运行 `tccutil reset Accessibility dev.cmdtab.app` 后再授权）。

生成这个证书：

```bash
openssl req -x509 -newkey rsa:2048 -keyout key.pem -out cert.pem -days 3650 -nodes -subj "/CN=CmdTab Local Signing" -addext "keyUsage=critical,digitalSignature" -addext "extendedKeyUsage=critical,codeSigning" -addext "basicConstraints=critical,CA:false"
openssl pkcs12 -export -legacy -out id.p12 -inkey key.pem -in cert.pem -name "CmdTab Local Signing" -passout pass:temp
security import id.p12 -k ~/Library/Keychains/login.keychain-db -P temp -T /usr/bin/codesign
rm key.pem cert.pem id.p12
```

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

### Windows

```bash
go tool mygo build -platform windows/amd64 -skip-installer   # build/windows-amd64/CmdTab.exe
```

发布时 GitHub Actions（`.github/workflows/release.yml`）在 Linux 上交叉编译 x64 和 Arm64 两个版本，用 `packaging/windows/installer.nsi` 生成安装包，默认安装到 `C:\Program Files\CmdTab`（需要管理员权限），支持 Windows 10 和 11。Windows 上没有"在原位置预览"这一项（只有 macOS 支持），其他虚拟桌面上的窗口不会列出。

## 结构

| 路径 | 作用 |
|---|---|
| `internal/darwin` | 用 purego 绑定 CoreFoundation / CoreGraphics / Accessibility / SkyLight / AppKit |
| `internal/win32` | Windows：窗口枚举、PrintWindow 截图、图标、DPI 坐标换算、低级键盘/鼠标钩子 |
| `internal/hotkey` | CGEventTap / Windows 键盘钩子和按键状态机（`machine.go` 是纯逻辑，有单元测试） |
| `internal/windows` | 窗口枚举与过滤、MRU 排序、跨桌面聚焦、缩略图和图标缓存 |
| `internal/switcher` | 切换控制器和 MyGo 浮层 UI |
| `internal/app` | 菜单栏、设置窗口、权限引导 |
| `internal/config` | 设置的读写（`~/Library/Application Support/<app>/settings.json`） |
