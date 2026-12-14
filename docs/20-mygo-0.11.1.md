# MyGo 0.11.1 升级

## 背景

ZPad 在 0.9.0 锁定 MyGo v0.11.0。上游在 2026-12-02 发布 v0.11.1：自 v0.11.0 起
15 个文件、+54/−54，Go API 只有新增、没有删改，属于补丁版本，因此按「先验证再升级」
的方式评估并入。

## 变更内容

- `go.mod`：`github.com/egoist/mygo v0.11.0` → `v0.11.1`；`tool github.com/egoist/mygo/cmd/mygo`
  指向的 CLI 随之变为 0.11.1（`go tool mygo version` 输出 `mygo 0.11.1`）。
- `go.sum`：只替换 mygo 的两行；上游 0.11.0 与 0.11.1 的 `go.mod` 完全相同，间接依赖没有变动。
- `.opencode/skills/mygo/SKILL.md`：锁定版本号与 `MOD=` 路径同步为 v0.11.1。
- 代码未做适配修改：0.11.1 只新增 `FlyoutOptions.BackgroundColor`，其余改动是内部修复。
- `mygo.json` 字段、macOS 最低版本、打包流程与产物命名均不变；`go tool mygo generate`
  生成的 catalog 无 diff。

## 行为差异（已确认接受）

1. **缩进检测不再把注释行当作缩进**（#2643）：`editor.DetectIndent` 忽略「1 个空格 +
   `*`」的行，也就是块注释 ` /* ...` 的写法。ZPad 的「缩进跟随文件」与 Vim 自动缩进都用
   这份检测（`internal/app/indent.go`），所以注释比代码多的 Tab 缩进文件从此保持 Tab，
   不再被判成空格缩进。属修复，`internal/app/indent_test.go` 全部通过。
2. **Markdown 表格转义**（#2661/#2662）：反斜杠后的 `|` 留在单元格内，不再拆列。只影响
   Markdown 预览里含 `\|` 的表格；大纲只解析标题，不受影响。
3. **富文本表格**（#2665）：以表格开头的空列表项保持从属关系。ZPad 未使用 `ui/richtext`，无影响。
4. **`FlyoutOptions.BackgroundColor`**（#2663）：新字段，未设置时 Flyout 仍为透明，行为与
   0.11.0 一致。macOS 上 popover 的新布局只在设置该字段时启用，大纲面板（`ui.PopoverBase`）
   与弹出菜单的绘制不变。

已知问题（0.11.0 起即有，非本次引入）：macOS 26 上带标题窗口的 `CornerRadius` 不生效。

## 验证

```
go tool mygo generate     # catalog 无 diff
gofmt -l .                # 无输出
go vet ./...              # 通过
go test ./...             # 通过（internal/app 等全部 ok）
go tool mygo build        # 产出 ZPad.app 与 dmg
```

手测清单（`go tool mygo dev`）：弹出菜单与标签 `⋯` 菜单、Markdown 预览大纲面板、打开 Tab
缩进且注释密集的 Go 文件看「缩进跟随文件」与 Vim `o`、含 `\|` 的 Markdown 表格预览。

升级前另在一份仓库副本上用同一份源码验证过：`go build ./...`、`go vet ./...`、
`go test ./...` 全通过。

## 回退

没有数据格式变化。回退只需把 `go.mod` 改回 `v0.11.0` 再 `go mod tidy`，代码无需还原。
