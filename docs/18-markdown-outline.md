# Markdown 预览大纲

## 需求

Markdown 预览只显示正文，长文档要找到某一节只能滚动。状态栏在预览时增加「大纲」入口，
列出文档标题，点一下跳到对应位置。只服务预览，不改源码编辑区。

## 设计

- **入口**：状态栏「预览」按钮旁的列表图标，只在 Markdown 预览时出现；tooltip 与无障碍名称
  是「文档大纲 / Document Outline」。
- **悬停**：指针在图标上停留 150ms 自动打开；指针在图标或面板上时保持，离开两者 250ms 后
  关闭，避免穿过图标与面板之间的空隙时闪断。点击按钮固定打开，再点、点外面或 Escape 关闭；
  触屏和键盘仍走点击。
- **面板**：`ui.PopoverBase` 以按钮为锚点，从状态栏上方浮出（底部空间不足时自动翻转），宽 280 DIP，
  高度取标题行总高与 `min(420, 窗口高度 × 0.6)` 的较小值；内容用 `ui.List`，只构建可见行。
  面板外观按 `internal/theme` 的颜色复刻 MyGo `Popover` 的背景、边框、圆角与阴影。
- **标题来源**：`parser.New(parser.Default)` 解析 `PreviewText()`，按文档顺序取
  `Kind == Heading` 的区块，`parser.PlainText(p.Inlines(i))` 取纯文本；代码块里的 `#`、
  分隔线、普通段落不会进入列表。
- **缓存**：结果挂在 `Document` 上，按 `Buffer.Version()` 判断是否重建；关闭预览时随
  `dropPreviewOptions` 一起清空。解析只取标题的行内元素，`*parser.Document` 提取完即丢弃，
  不常驻第二份完整解析。
- **跳转**：每个标题生成 `zpad-toc-<区块号>` 锚点，`Options.AnchorBlock` 只认这个前缀，
  其余返回 -1，沿用 MyGo 原来的 `#标题 slug` 查找。因此重复标题也能精确跳到被点击的那一个，
  现有 `#链接` 行为不变。点击后设置 `doc.md.Anchor`、`AnchorVersion++` 并关闭面板。
- **限制**：
  - 超过 2 MB 的文档不生成大纲，面板显示「文件过大，无法显示大纲」。
  - 不做「当前章节高亮」：MyGo 的 Markdown 视图不暴露区块的屏幕位置，只能按滚动比例估算，
    会漂；等上游提供区块可见性 API 再补。
  - `Options` 按文档共享，同一文档在左右两栏同时预览时，点大纲两边一起滚动，与现有
    `#链接` 一致。
- **生命周期**：退出预览、文档不再是 Markdown、关闭分屏等都会关闭面板并清掉悬停计时；
  Escape 只关面板，不会退出预览。

## 实现记录

| 文件 | 内容 |
| --- | --- |
| `internal/app/preview_toc.go` | 标题提取、缓存、`AnchorBlock`、悬停/固定、按钮与面板样式 |
| `internal/app/preview.go` | 设置 `AnchorBlock`；退出预览时关面板、清缓存与悬停计时 |
| `internal/app/app.go` | `Tab.tocOpen`、`tocPinned`、`tocHoverAt`、`tocLeaveAt`、`tocList` |
| `internal/app/document.go` | `Document.toc`、`tocVersion`、`tocLoaded` |
| `internal/app/icons.go` | `iconOutline` |
| `internal/app/view.go` | 状态栏接入 |
| `locales/*.json` | `documentOutline`、`noHeadings`、`outlineTooLarge`，并重新 generate |
| `internal/app/preview_toc_test.go` | 标题提取、缓存、锚点、悬停打开、移入面板保持、离开关闭、点击固定、Escape、跳转 |

## 验证

```sh
gofmt -l .
go test ./...
go vet ./...
go build ./...
go tool mygo generate   # catalog 无 diff
```

手测清单（`go tool mygo dev`）：

1. 指针扫过大纲图标不打开；停留约 150ms 打开；从图标移入面板不闪断。
2. 打开后点击固定，指针移开不关闭；再点按钮关闭；点面板外或 Escape 也关闭。
3. 中英文、亮色 / 暗色、字号 12 / 16 / 22 下打开大纲，面板对齐与截断正常。
4. 重复标题（两处 `## Example`）分别点击，跳到各自的位置。
5. 没有标题、只有代码块里的 `#`、只有分隔线时，列表为空或数量正确。
6. 打开大纲后按 Escape：只关面板，预览仍在；再按 Escape 才回源码。
7. 分屏：左侧源码编辑、右侧预览并打开大纲，标题随编辑更新，点击能跳。
8. 超长文档（> 2 MB）预览时打开大纲，显示「文件过大」，不卡顿。
9. 窗口缩到最小 800 × 520 时，面板仍在窗口内、可以滚动。
