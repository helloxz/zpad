# 缩进跟随文件与分栏最小尺寸

## 背景

MyGo 0.11.0 带来两项对编辑器布局有用的能力：

- `editor.State.Indent = editor.IndentDetect`：编辑器在拿到 buffer 时读一次文本的缩进，
  按文件自身的风格与宽度缩进。
- `ui.SplitLimits`：把分隔条两侧的最小 / 最大尺寸交给 Split，拖动时就不越界。

对应到 ZPad 的两个问题：2 空格的文件按 Tab 仍插 4 空格；双栏编辑器的分隔条可以拖到把
一侧压得几乎看不见。

## 缩进跟随文件

### 设置

`Settings.IndentDetect`（`internal/settings/settings.go`，JSON `indentDetect`）**默认开启**，
是混合模式：文件自己有缩进就跟随文件，文件没有缩进（新建、空文件、所有行都顶格）就用
「Tab 大小」与「缩进」设置。旧配置没有这个字段，`Load()` 先取 `Default()` 再反序列化，
因此也得到默认的开启状态。设置界面在「编辑器」分区、缩进方式下方加一行开关「缩进跟随文件」，
关掉后所有文件都按设置走。

### 编辑器

`configureEditor`（`internal/app/view.go`）：

```go
if a.Settings.IndentDetect && tab.doc.indentation().Style != editor.IndentAuto {
    st.Indent = editor.IndentDetect
    st.TabSize = 0
} else {
    st.TabSize = a.Settings.TabSize
    // IndentTabs / IndentSpaces 按 Settings.UseTabs
}
```

`TabSize = 0` 是必须的：MyGo 的 `tabSize()` 里，非零的 `TabSize` 优先于检测结果，
只设 `IndentDetect` 的话只会跟随「Tab 还是空格」，宽度仍会固定成设置里的值。

先判断 `IndentAuto` 再决定走哪条路，是为了让没有缩进的文件（新建文件是典型）用设置，
而不是让 MyGo 回落到语言默认——这正是「新文件用 4 空格、老文件跟随」的混合行为。

### Vim 模式

Vim 的自动缩进由 `vimHost.Indent()` 提供。它现在走 `App.indentUnit(doc)`，与编辑器用同一份
检测结果，避免「Vim 里回车插空格、编辑器 Tab 插制表符」的分裂。

检测结果的缓存放在 `Document`（`internal/app/indent.go`）：

- `Document.indentation()` 首次调用时读 buffer 前 64 KiB（与 MyGo 的 `indentSample` 同量），
  之后复用；不读整份文件，20 MB 文件也不会因为检测而卡住。
- `applyLanguage` 开头调用 `forgetIndent()`，打开、重载、切换语言时重新读取。
- 文本自身没有缩进（新文件、单行）时检测结果是 `IndentAuto`，回落到「Tab 大小」与
  「缩进」设置，不会出现 0 宽，也不会被语言默认替掉用户的设置。

### 已知边界

- 文本对比面板的 `DiffView` 仍按「Tab 大小」设置显示宽度，不参与文件检测。
- 检测只在文件载入时读一次：新建文件在本次打开期间一直按设置缩进，另存为文件后重新检测。
- 关闭开关后所有文件都按设置走，和升级前一致。

## 分栏最小尺寸

### 侧栏

`ui.Split` 加 `SplitLimits{FirstMin: settings.MinSidebarWidth, FirstMax: settings.MaxSidebarWidth}`
（180 / 360）。原有的 `ClampSidebarWidth` 前后调用保留：Split 对越界值是「保留字段、显示时夹住」，
而 ZPad 别处用 `Settings.SidebarWidth` 计算剩余宽度，字段本身必须始终在范围内。

### 双栏编辑器

`internal/app/view.go` 新增常量：

```go
minEditorPaneWidth  float32 = 200
minEditorPaneHeight float32 = 150
```

横向与纵向的 `ui.Split` / `ui.SplitVertical` 都设 `FirstMin`、`SecondMin`。窗口最小尺寸
（`main.go` 的 `MinWidth: 800`、`MinHeight: 520`）在侧栏最宽 360 时仍能让两栏各 200 宽、
各 150 高，不会溢出。修改窗口最小尺寸时要同步这两个常量。

## 验证

```
go tool mygo generate   # 新增文案，生成 catalog
gofmt -l .
go vet ./...
go test ./...           # 含新增测试
go tool mygo build
```

新增测试：

- `internal/app/indent_test.go`：默认开启、有缩进的文件走 `IndentDetect` + `TabSize 0`、
  新建 / 无缩进文件（含 Go）回落到设置、关闭开关后按设置、重新设置文本后重新读取。
- `internal/app/splitlimits_test.go`：侧栏拖到两端停在 180 / 360；双栏编辑器左右都拖不满，
  两栏各自不小于 200。

手测：打开 2 空格缩进的 YAML/JS 与 Tab 缩进的 Go 文件，Tab / 回车缩进是否跟随；新建文件是否
仍是 4 空格；Vim 模式 `o` 与 `Enter`；双栏分隔条拖到两端；侧栏宽度拖到两端后重启是否保持。
