# MyGo 0.11.0 升级

## 背景

ZPad 从项目初始化起锁定 MyGo v0.10.0。上游在 2026-12-01 发布 v0.11.0（441 commits），
Go API 无破坏性变更，因此按「先验证再升级」的方式评估并入。

## 变更内容

- `go.mod`：`github.com/egoist/mygo v0.10.0` → `v0.11.0`；`tool github.com/egoist/mygo/cmd/mygo`
  指向的 CLI 随之变为 0.11.0（`go tool mygo version` 输出 `mygo 0.11.0`）。
- `AGENTS.md`、`.opencode/skills/mygo/SKILL.md`：锁定版本号同步为 v0.11.0。
- 代码未做适配修改：155 个 `ui.*` 与 78 个 `editor.*` 引用全部通过编译，`ui` / `ui/editor`
  没有新增 deprecated 符号，`mygo.json` 字段（`linux.webview`、`resourcesExclude`、`updates`）
  仍被 0.11.0 的 CLI 接受。
- macOS 最低版本仍为 12.0，打包流程与产物命名不变。

## 行为差异（已确认接受）

1. **列表选中态**：v0.11.0 起，List / Table / Outline 在没有键盘焦点时把选中行画成
   `theme.SurfacePressed` 灰色（新增 `ListState.KeepAccent`、`ListState.Emphasized`、
   `ListState.SelectionColor`），与 AppKit 一致。`Theme.InactiveAccent` 不影响这一行为。
   影响侧栏文件树（`treeState`、`dirState`）、搜索结果（`searchList`）与片段列表
   （`snippetsList`）。ZPad 接受系统灰，保持默认，不设 `KeepAccent`。
2. **Markdown 回车续写**：`ui/editor` 新增 `markdownNewline`，语言名是 `Markdown` 时回车
   自动续写列表、任务项与引用。Vim 模式自行处理 Enter，不受影响。
3. **元素身份重构**（identity stages 2/3）：元素的存活、引用与 overlay 归属改为按
   incarnation 与 opener 决定，hover / focus 不再在 overlay 之间跳动。这是运行时最大的
   风险面，靠手测覆盖 tooltip、菜单与弹出面板。

## 顺带收益

- 编辑器的一次编辑只重排受影响的文本行，大文件输入与滚动更快。
- macOS 上长段落换行不再二次方增长。
- 更新器的长版本号按数字比较（`0.8.10` 不会被判成小于 `0.8.9`）。
- 单实例消息等到 app ready 再投递。
- 新增 `editor.Buffer.MixedLineEndings`、`editor.State.GutterDigits` / `TextX` / `ShowPopup`、
  `editor.State.Blocks` 等能力，后续需要时再接入。

## 验证

```
go tool mygo generate     # catalog 无 diff
gofmt -l .                # 无输出
go vet ./...              # 通过
go test ./...             # 通过（internal/app 等全部 ok）
go tool mygo build        # 产出 ZPad.app 与 dmg
```

手测清单（`go tool mygo dev`）：侧栏文件树点选与右键菜单、标签 `⋯` 菜单、tooltip、
搜索对话框、片段对话框、`.md` 回车续写、Vim 模式回车、大文件输入流畅度。

## 回退

没有数据格式变化。回退只需把 `go.mod` 改回 `v0.10.0` 再 `go mod tidy`，代码无需还原。
