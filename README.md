# acdesktop

**Give your AI agent reliable desktop control through the OS accessibility tree.**

acdesktop 是一个 Go 1.27 + MyGo 原生 GUI 编写的桌面自动化工具：读取操作系统的无障碍树，返回带 ref 的 JSON，
让 agent 通过 ref 点击、输入、读取状态。观察-动作循环在调用方 agent 里，这里不含任何模型。

**纯 Go，`CGO_ENABLED=0` 全链路**：Windows UI Automation 通过 `golang.org/x/sys/windows` 直接走 COM vtable，
不依赖 cgo，可交叉编译、单文件分发。

---

## 构建与运行

```powershell
# CLI + GUI 单二进制
go build -trimpath -ldflags "-s -w" -o build/acdesktop.exe .

# 无障碍树浏览器（原生 GPU 绘制，无 webview）
.\build\acdesktop.exe gui
.\build\acdesktop.exe gui --app Feishu

# 门禁
go test ./... ; go tool mygo vet
```

Windows 用户可以从 [发行页](https://github.com/neko233-com/acdesktop/releases/latest) 下载发布产物，或按上面的命令自行构建。
发行产物只有一个 `acdesktop.exe`，不需要运行时依赖；`go tool mygo build` 会把它连同安装包一起写到 `build/`。

---

## 使用

```powershell
.\build\acdesktop.exe status
.\build\acdesktop.exe windows
.\build\acdesktop.exe snapshot --app WindowsTerminal --skeleton --compact
.\build\acdesktop.exe find --app WindowsTerminal --role button --limit 5
.\build\acdesktop.exe click '@s8f3k2p9:e2'
.\build\acdesktop.exe snapshot --app WindowsTerminal -i --compact   # 复核
```

PowerShell 里 ref 必须加引号：`'@s8f3k2p9:e2'`。

## 命令

| 命令 | 作用 |
|---|---|
| `status` | 平台、无障碍可用性、支持的 surface |
| `apps` / `windows` | 运行中的应用 / 可见顶层窗口 |
| `snapshot` | 一次完整读取窗口树，分配 ref；`--skeleton` `--depth` `--interactive` `--compact` `--root` |
| `find` | 按 `--role` / `--name` / `--containing` 查元素 |
| `get <ref>` | 读取元素当前字段（`--field role,name,value,bounds,...`） |
| `click` / `toggle` / `select` / `focus` / `scroll` | 语义动作，不抢焦点、不合成键鼠 |
| `set-value <ref> --text T` | 走 ValuePattern 写入 |
| `type <ref> --text T` | 先 set-value；`--headed` 时允许物理输入 |
| `wait` | 轮询到条件成立：窗口出现、`--gone` 消失、`--containing` 元素出现；`--timeout-ms` |
| `screenshot` | 抓一个窗口为 PNG，`--out` 指定路径，缺省落在 `<state root>/captures/` |
| `clipboard get` / `clipboard set --text T` | 文本剪贴板读写 |
| `launch <program> [--args "a b"] [--wait]` | 启动进程并返回 pid；`--wait` 等它的第一个窗口出现 |
| `close-app --app X` | 对该 app 每个窗口发 WM_CLOSE，再用进程存活报告是否真退出（不 kill） |
| `focus-window` / `move-window --x/--y` / `resize-window --width/--height` | 窗口置前、移动、改尺寸 |
| `minimize` / `maximize` / `restore` / `close-window` | 窗口状态与单个窗口关闭 |
| `batch --file F` | 一个进程内按序跑 JSON 命令数组，标准输入同样可用 |
| `session start|end|list|status` | 快照命名空间隔离 |
| `skills get desktop|platform|macos|linux [reference]` | 打印内置技能 |
| `gui` | 打开无障碍树浏览器 |

每个命令输出一个 JSON 信封（契约版本 2.6）：

```json
{"version":"2.6","ok":true,"command":"snapshot","data":{"snapshot_id":"s8f3k2p9","ref_count":14,"complete":true,"tree":{}}}
```

退出码：`0` 成功，`1` 结构化错误，`2` 参数错误。

## ref 语义

- 只能用快照限定形式 `@<snapshot_id>:e<N>`；裸 `@e1` 是 `INVALID_ARGS`。
- ref 只有在“捕获时被一次完整窗口读取证明唯一、当前仍然只有一个元素匹配 role+native_id+name”时才可解析。
- 0 个匹配 → `STALE_REF`，2 个及以上 → `AMBIGUOUS_TARGET`（含孪生元素与控制：重拍快照也不会变）。
- 动作只有 `not_delivered` 才是可安全重试的；其余按 live 状态判断。

## 状态

| 平台 | 状态 |
|---|---|
| Windows | UI Automation 已实现（快照 / 查找 / 读写 / 动作 / 窗口枚举 / 剪贴板 / 截图 / 等待 / batch / 启停与窗口控制） |
| macOS | 未实现，`PLATFORM_NOT_SUPPORTED`（计划走 purego 调 AX，不引入 cgo） |
| Linux | 未实现，`PLATFORM_NOT_SUPPORTED`（计划纯 Go D-Bus 走 AT-SPI） |

通知、拖拽、MCP 服务端、sandbox、trace 仍属后续批次；`screenshot`、`clipboard`、`wait`、`batch`、`launch`、窗口控制已可用。

## 目录

```
main.go                 gui 子命令 / CLI 分发
internal/contract       信封、错误码、退出码
internal/tree           节点、角色表、遍历
internal/refs           快照 id、refmap 存储、身份解析
internal/platform       适配器接口；windows/ 为 UIA + SendInput
internal/commands       命令实现
internal/cli            命令表、全局参数
internal/gui            MyGo 原生视图
skills/                 随二进制编译的 agent 技能
```

开发约束与已验证的 COM 槽位表见 [AGENTS.md](AGENTS.md)。

## License

见 [LICENSE](LICENSE)。
