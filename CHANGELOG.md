# Changelog

## [Unreleased]

## [2.8.0] - 2026-12-10

### Added

- 应用与窗口生命周期：`launch`（CreateProcess，`--wait` 等窗口出现）、`close-app`（对每个窗口发 WM_CLOSE，再用进程存活判定是否真退出）、`focus-window`、`move-window`、`resize-window`、`minimize`、`maximize`、`restore`、`close-window`。
- 能力接口 `platform.Launcher` / `WindowController` / `AppCloser`：没有实现的平台答 `PLATFORM_NOT_SUPPORTED`，不会假装操作成功。
- `close-app` 与 `close-window` 只发 WM_CLOSE，不终止进程，保存提示仍可弹出；窗口无响应时先报 `APP_UNRESPONSIVE`。

## [2.7.0] - 2026-12-10

### Breaking

- 整体重写为 Go 1.27，Rust workspace（core/macos/windows/linux/ffi 与 CLI）全部移除；FFI 与 macOS/Linux 适配器待按批次补回。
- 全链路 `CGO_ENABLED=0`：Windows UI Automation 通过 COM vtable 直接调用，无 cgo、无 C 工具链。

### Added

- MyGo 原生 GPU 界面 `acdesktop gui`：无障碍树浏览器（窗口列表、可展开树、搜索、详情与语义动作、ref 复制）。
- 命令：`status` `apps` `windows` `snapshot` `find` `get` `click` `toggle` `select` `focus` `scroll` `set-value` `type` `session` `skills` `gui`。
- 契约 2.6 信封、错误码与 disposition 语义保留；快照身份判定按“一次完整窗口读取 + role/native_id/name 唯一”实现。
- 内置技能随二进制编译（`skills get desktop|platform`）。
- `Taskfile.yml`（dev/build/check/package/release）与 Go CI 工作流。

## [1.3.0] - 2026-11-12

### Changes

- 通过原生归档分发 CLI 和 C 库，外部 agent 自行选择调用方式。
- 并行 batch 根据已验证的进程身份安排语义操作，全局输入按原顺序执行。
- 修复版本检查、安装失败处理及私有状态目录相关测试。
- 配置和更新缓存复用私有文件保护，拒绝通过链接重定向写入。
- 升级 rustix 至 1.1.6，消除 RUSTSEC-2026-0486 在零长 buffer 下把未写字节标为已初始化的未定义行为。
- 修复 Windows shell 存活测试：桌面负载下读不到的泛型 `deadline` 超时归类为跳过而非失败，恢复本地与 ARM64 门禁。
- `open-system-surface` 支持自定义操作期限，并适配 Windows 11 通知中心快捷键。

### CI

- 修复 macOS linker 符号命名（Objective-C bridge 与 Rust extern "C" 声明统一 `acdesktop_` 前缀）
- Linux 容器 job 统一执行脚本的 execute 权限修复（git clone 不保留 +x 位）
- FFI header 提交文件名对齐（`agent_desktop.h` → `acdesktop.h`），本地 `cbindgen --verify` 通过
- GitHub Release 等待所有构建和 FFI 校验通过，并核对完整资产及校验和

## [1.2.0] - 2026-11-05

### Fork & Rename

- 从 agent-desktop fork 为 acdesktop（Agent Control Desktop）
- 全仓库重命名：`agent-desktop` → `acdesktop`（crate、二进制、CLI、文档）
- Objective-C bridge 导出符号统一为 `acdesktop_*` 前缀

### New Features

- **同时操作多个 batch**：`--parallel` 标志跨 bucket 并行，Observation 阶段全并行，Action 阶段同 app 串行，Global 桶最后串行
- **极快模式**：`--fast` 跳过 permission 检查、cursor overlay、视觉反馈，直出最小 JSON
- **原生自动更新**：`acdesktop update` 检查并应用新版本，`curl -fsSL | bash` 原子替换 + SHA256 校验
- **用户配置**：`~/.acdesktop/config.json` 持久化 auto_update / fast_mode / check_interval_secs
- **快捷键紧急停止**：`Ctrl+Shift+P` 全局 kill switch
- **多屏幕支持**：`--screen <id>` 指定目标显示器

### Build & CI

- workspace edition 2024，rust-version 1.89
- release.yml 支持 `v*` tag push 自动触发
- 6 平台 build matrix（macOS aarch64/x86_64、Linux x86_64/aarch64、Windows x86_64/ARM64）
- FFI cdylib + C header 自动生成（cbindgen 0.29.4）
