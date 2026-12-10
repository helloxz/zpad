# 窗口置顶

## 背景

一边写东西一边看别的窗口，是编辑器最常见的用法之一：对着文档改代码，或者盯着日志
排查问题。没有置顶时，ZPad 被后面的窗口盖住，来回切换窗口就得多点两下。

MyGo 0.11.0 提供了两处入口：

- `mygo.WindowOptions.AlwaysOnTop`：创建窗口时就置顶，没有先下沉再抬起的闪一下。
- `(*mygo.Window).SetAlwaysOnTop(bool)`：运行时切换，窗口已经存在时用它。

## 设置

`Settings.AlwaysOnTop`（`internal/settings/settings.go`，JSON `alwaysOnTop`）**默认关闭**。
旧配置没有这个字段时零值即关闭，不会因为升级忽然把窗口钉在最上面。

设置界面在「外观」分区、「界面语言」下方加一行「窗口置顶」，带一句说明。开关一改就
调用 `App.alwaysOnTopChanged`，立刻作用到窗口，不等下次启动。

## 生效路径

三条入口都走 `App.setAlwaysOnTop`，这样设置、菜单勾选和快捷键不会各说各的：

1. **启动**：`main.go` 把 `s.AlwaysOnTop` 交给 `WindowOptions.AlwaysOnTop`；`App.Attach`
   再调一次 `applyAlwaysOnTop()` 兜底，恢复会话、第二实例或测试传来的窗口也能跟上。
2. **菜单**：`视图` 菜单一个勾选项（所有平台），macOS 的 `窗口` 菜单再多一个同样的项。
   `syncAlwaysOnTopMenu` 把勾选状态跟住设置——Windows 的菜单每次打开会重建，macOS 的
   原生菜单栏不会，所以要手动同步。
3. **快捷键**：`shortcutAlwaysOnTop`（`alwaysOnTop`）注册进可自定义动作，默认没有按键，
   在设置里录制即可。

## 平台差异

- Wayland 下只有无边框且不进任务栏的窗口才能真正置顶，普通窗口的置顶由合成器决定，
  可能不生效。
- `SetAlwaysOnTop` 不返回错误，平台拒绝时设置仍然保存，下次启动再试一次。

## 验证

- `go test ./internal/settings/` 覆盖默认值与读写往返。
- `go test ./internal/app/ -run AlwaysOnTop` 覆盖设置项可见、菜单与设置同步、快捷键切换
  和持久化。

## 实现记录

- 2026-12-10：按 Issue #1「添加窗口固定功能」实现窗口置顶，设置项、视图菜单勾选、
  macOS 窗口菜单与可自定义快捷键一并接入。
