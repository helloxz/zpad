# Windows 便携版数据目录

状态：**待签收**

## 背景

有用户提出：便携版的设置应该和 exe 放在同级目录。现在 Windows 便携 zip 只做到了“文件便携”——里面只有一个 `ZPad.exe`，而 `settings.json`、会话、草稿、片段、统计 ID 和日志都在 `%AppData%\ZPad`，和安装版共用一份。结果是：

- 把文件夹拷到另一台机器或 U 盘，设置带不走；
- 删掉 exe 也清不掉本机留下的数据；
- 同一台机器上的安装版和便携版会抢同一份 `window-state.json`、`session.json`。

便携软件的通行语义是“一个文件夹拿走，不在系统里留东西”，所以便携副本默认把数据放在自己旁边。

## 行为

判定只在 Windows、正式构建（非 `mygo.IsDev()`）里做：

- 读 `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\com.xiaoz.zpad` 的 `InstallLocation`。
- 键不存在，或指向别的目录 → 便携版。
- 与 `os.Executable()` 所在目录相同 → 安装版。
- 读失败、值缺失 → 按安装版处理，不移动任何数据。

便携版把数据放在 exe 同级的 `zpad-data\`，没有就创建：

```
ZPad.exe
zpad-data\
├── settings.json
├── session.json
├── recent-workspaces.json
├── recent-files.json
├── snippets.json
├── stats.json
├── drafts\
├── images\          # 用到图片粘贴时
├── zpad.log
├── window-state.json      # mygo 写
└── recent-documents.json  # mygo 写
```

- 创建或写探测失败（`Program Files`、只读 U 盘、Windows 受控文件夹、只读网络共享）→ 回退 `%AppData%\ZPad`，日志记一条原因。
- 安装版、macOS、Linux 完全不变。
- dev 构建不变：`mygo dev` 的可执行文件在临时目录，数据仍走用户数据目录。
- `ZPAD_DATA_DIR` 覆盖，所有平台生效；它指向的目录不可写时也回退用户数据目录，而不是便携目录。

**不做迁移**：旧便携版升级后从默认设置开始，旧数据仍在 `%AppData%\ZPad`，没有删除。

### 目录名

用 `zpad-data` 而不是 `data`： ZPad 是单 exe 编辑器，用户很可能把它放进桌面或某个项目文件夹，那里已有自己的 `data` 目录并不少见；ZPad 不能往别人的目录里写 `settings.json`、草稿和日志。

## 与更新、卸载的关系

- `zpad-data` 不在 `.mygo-files` 里，也不在更新包里，便携版自更新不会删它。
- 便携版自更新后 `.mygo-files` 会出现（更新包里有），所以**不能**用它判断安装方式；判定只看注册表。
- `Updater.Enabled()` 仍只看安装目录是否可写：便携版放可写目录能自更新，安装在 `Program Files` 的不能。
- 安装版卸载走 NSIS，仍不碰 `%AppData%\ZPad`；便携版删掉整个文件夹即清理干净。

## 实现

| 文件 | 内容 |
| --- | --- |
| `internal/datadir/datadir.go` | `Resolve`、可写探测、目录比较 |
| `internal/datadir/installed_windows.go` | 读注册表卸载项 |
| `internal/datadir/installed_other.go` | 非 Windows 不切换 |
| `main.go` | 先选目录，再 `SetPath(PathUserData)`、建目录、开日志、读设置 |
| `.github/workflows/release.yml` | check 作业加 `GOOS=windows go build ./...` |

- `mygo.App.SetPath(mygo.PathUserData, dir)` 让 mygo 的 `window-state.json` 和 `recent-documents.json` 也跟着走；只改 `SettingsDir` 会漏掉它们。
- 日志在目录选定后才打开，所以 `Resolve` 返回一条说明字符串，`SetupLogging` 之后再写进日志。
- 目录比较先 `os.Stat` + `os.SameFile`（能处理尾部分隔符、大小写和 8.3 短名），取不到时退回 `filepath.Clean` + `strings.EqualFold`。
- 只在启动时判一次：一次注册表读取加建删一个探测文件，本机远小于 1 ms，U 盘几毫秒；没有后台轮询或每帧开销。

## 已知限制

- 便携目录不可写时静默回退，只有日志；设置里的「打开配置目录」会显示实际路径。
- `settings.json` 里有 ImgURL token，`zpad-data` 里还有未保存草稿；把文件夹发给别人前应删掉。
- 同一台机器的多个 Windows 账户共用一个便携目录时设置共享；网络共享同时写入会互相覆盖。按便携语义接受，不加锁。
- 旧便携版升级后设置回默认（见上，不做迁移）。

## 测试

- `go test ./internal/datadir/`
- `go vet ./...`、`go test ./...`、`go build ./...`
- `GOOS=windows GOARCH=amd64 go build ./...`（CI check 作业已加）

Windows 手测（待做）：

- [ ] 全新便携 zip 启动，`zpad-data` 里出现 `settings.json`
- [ ] setup 安装版启动，数据仍在 `%AppData%\ZPad`
- [ ] 安装后把整个文件夹搬到别处运行，数据落到搬过去目录的 `zpad-data`
- [ ] 放在只读目录运行，回退 `%AppData%\ZPad`，日志有原因
- [ ] 便携版自更新后 `zpad-data` 还在，下次启动仍按便携处理

## 验收清单

- [ ] Windows 手测五项通过
- [ ] 官网下载页说明已补
