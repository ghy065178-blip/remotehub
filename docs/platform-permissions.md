# 跨平台权限配置说明 (Platform Permissions)

本项目严格遵守操作系统权限边界，**禁止** 绕过系统权限弹窗、UAC、DRM、Root 或越狱机制。

## 1. macOS（被控端与控制端）

在 **系统设置 → 隐私与安全性** 中，按角色授予以下权限：

| 应用 / 进程 | 所需权限 | 用途 | 未授权后果 |
|---|---|---|---|
| **RustDesk** | 屏幕与系统音频录制、辅助功能 | `support` 模式桌面采集与键鼠注入 | 黑屏或无法点击输入 |
| **Sunshine** | 屏幕与系统音频录制、辅助功能、本地网络 | `high_fps` 模式高帧率桌面采集与输入注入 | 无法采集桌面或 Moonlight 无法发现主机 |
| **remotehub-agent** | 自动化（System Events / AppleScript 对话框） | 弹出本地会话确认弹窗（`osascript`） | 确认弹窗失败，默认拒绝会话 |
| **Moonlight** | 本地网络（控制端） | 发现并直连局域网 Sunshine 主机 | 局域网直连超时 |

配置 RustDesk 服务器参数（`remotehub-agent configure-rustdesk`）调用 `rustdesk --option`，需要管理员权限（`sudo`）；无权限时 Agent 返回明确错误而不尝试提权绕过。

## 2. Windows（被控端与控制端）

- **服务与 UAC**：
  - RustDesk 与 Sunshine 如需控制 UAC 提权界面或登录屏，需通过官方安装器以 Windows 服务运行；普通用户态 UI 进程禁止直接以管理员权限执行任意命令。
  - `remotehub-agent` 配置文件默认位于 `%ProgramData%\RemoteHub\agent.json`（ACL/权限限制为本机管理员与服务账号可读）。
  - `remotehub-agent configure-rustdesk` 执行 `rustdesk.exe --option` 需要管理员权限。
- **输入注入（SendInput）**：遵循 UIPI（用户界面特权隔离），普通权限进程无法向更高完整性级别的窗口注入输入。
- **防火墙入站规则**（仅当主机运行 Sunshine 高刷新模式时）：
  - TCP：`47984`（HTTPS nvhttp）、`47989`（HTTP nvhttp）、`48010`（RTSP）；Web UI `47990` 建议仅限本机 `127.0.0.1` 访问。
  - UDP：`47998`、`47999`、`48000`、`48002`、`48010`（视频/音频/控制流）。

## 3. Android（D7 规划边界 — 未实现 / 未测试）

- **被控端**：
  - `MediaProjection`：每次开启会话必须经过系统屏幕共享授权弹窗。
  - 前台服务（Foreground Service）：保持采集会话存活并在通知栏常驻提醒。
  - `AccessibilityService`：用户手动在“系统设置 → 无障碍”开启后才允许远程触控与系统按键。
  - 厂商限制：需在电池优化白名单与后台运行策略中显式测试；任何权限撤回必须立即中断会话并上报 `target_revoked`。

## 4. iOS / iPadOS（D7 规划边界 — 未实现 / 未测试）

- **控制端**：仅需“本地网络”权限（用于局域网连接 Sunshine）。
- **被控端**：首阶段仅评估 ReplayKit / ScreenCaptureKit 屏幕共享查看，**不承诺** 普通 App 的系统级远程触控。系统原生替代方式为 FaceTime 远程控制与 macOS iPhone Mirroring。
