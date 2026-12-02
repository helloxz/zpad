# Linux 窗口外观：图标与自绘标题栏

## 背景

0.8.2 的 deb 在 Debian 上安装后有两个外观问题：

1. 任务栏和标题栏显示的是桌面的通用应用图标（`application-x-executable`），
   不是 ZPad 自己的图标。
2. 顶部仍是系统的原生标题栏加原生 GTK 菜单栏，工具栏没有像 macOS / Windows
   那样与窗口边框融合。

打包本身没有问题：deb 里有 `Icon=zpad`、`StartupWMClass=zpad`，图标安装在
`/usr/share/icons/hicolor/256x256` 与 `512x512`。缺的是运行时的窗口图标。

## 改动

### 窗口图标

- `resources/icon-window.png`：由 `resources/icon.png` 生成的 256×256 副本。
  GTK 会把传给 `gtk_window_set_icon` 的整张图写进 `_NET_WM_ICON`，1024×1024
  约 4 MB，256 足够任务栏和标题栏使用；About 与更新器继续用 1024 的
  `appIconPNG`。
- `assets.go`：新增 `appIconWindowPNG` 内嵌。
- `mygo.json`：`resourcesExclude` 加入 `icon-window.png`，该文件只存在于二进制，
  不复制到 `/opt/zpad/`。
- `main.go`：窗口创建后、`Attach` 前，只在 Linux 调用
  `win.SetIcon(appIconWindowPNG)`。Windows 的任务栏图标继续来自 exe 资源，
  macOS 的 `SetIcon` 本来就是 no-op，两者都不受影响。
- `release_test.go`：校验 `resources/icon-window.png` 是 256×256 的合法 PNG。

### 自绘标题栏

MyGo 0.11.0 的 `mygo.TitleBarHidden` 在 Linux 上由 GTK 做客户端装饰：没有原生
标题栏，右上角浮着 GTK 的系统窗口按钮，`ui.Context.TitleBar()` 返回按钮占用的
空间，Wayland 下自带阴影和边缘缩放。

- `internal/app/menubar.go`：新增 `DrawsOwnMenuBar(goos)`，Windows 和 Linux 为
  真，macOS 为假；`MenuBarHeight`、`menuBar`、`chromeHeight` 的注释同步。
- `internal/app/app.go`：`customMenuBar` 改用 `DrawsOwnMenuBar`，Linux 也把
  「文件 / 编辑 / 显示 / 编码 / 帮助」画进标题栏区域。
- `main.go`：`DrawsOwnMenuBar(runtime.GOOS)` 为真时设置
  `TitleBarHidden` + `TitleBarHeight = app.MenuBarHeight`。平台的判断与
  `customMenuBar` 共用同一个函数，避免两处不一致。
- 隐藏标题栏后，MyGo 会自动收起原生 GTK 菜单栏；它仍保留加速器，按 `Alt` /
  `F10` 会临时显示。

## 已知差异

- GTK 窗口按钮的样式来自桌面 GTK 主题，位置遵循 `gtk-decoration-layout`；
  `Theme.SetSource` 会把 GTK 的深浅色与 ZPad 的主题保持同步。
- `Alt` / `F10` 仍可临时呼出原生菜单栏，多出一行；这是 MyGo 的既有行为。
- 窗口内不再显示「ZPad」标题（与 Windows 一致），任务栏标题仍为 ZPad。
- 平铺合成器（Sway、Hyprland）下 MyGo 保留合成器自己的装饰，不隐藏外框。
- X11 与 Wayland、GNOME 与 KDE 的阴影和缩放细节由窗口管理器决定，需要真机
  分别确认。

## 验证

- `go test ./...`、`go vet ./...`、`GOOS=linux GOARCH=amd64 go build ./...`。
- `internal/app`：`TestDrawsOwnMenuBar`，现有 `TestMenuBarSitsAboveTheToolbar`
  继续覆盖菜单栏避开系统按钮的布局。
- `go tool mygo build -platform linux/amd64` 产出测试 deb；真机检查任务栏图标、
  标题栏、窗口按钮、拖动与双击最大化、全屏、`Alt`、菜单弹出、深浅色主题。

## 回退

两处改动互相独立：去掉 `main.go` 的 Linux `SetIcon` 即恢复原图标行为；把
`DrawsOwnMenuBar` 改回只认 Windows 即恢复原生标题栏。macOS 与 Windows 的行为
不变。
