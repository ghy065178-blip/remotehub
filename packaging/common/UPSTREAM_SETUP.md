# 上游配套软件安装指南 (RustDesk + Sunshine + Moonlight)

本发行包包含 RemoteHub 统一控制面、Host Agent 与统一控制台。出于许可证合规（AGPL-3.0 与 GPL-3.0 独立进程隔离）与系统签名要求，上游原生媒体引擎需独立安装以下经过源码核验的固定版本：

## 1. 被控端主机（Windows / macOS）

| 能力模式 | 需安装上游软件 | 固定兼容版本 | 官方发布页 |
|---|---|---|---|
| 普通远程协助 (`support`) | RustDesk | `1.5.3` | https://github.com/rustdesk/rustdesk/releases/tag/1.5.3 |
| 高刷新桌面流 (`high_fps`) | Sunshine | `v2026.914.233613` | https://github.com/LizardByte/Sunshine/releases/tag/v2026.914.233613 |

安装后请注意：
- **macOS**：在 `系统设置 → 隐私与安全性` 中为 RustDesk 和 Sunshine 授予“屏幕录制”与“辅助功能”权限。
- **Sunshine 凭据**：首次打开 `https://127.0.0.1:47990` 设置管理员账号密码，并将密码写入权限为 `0600` 的独立文件，在 `agent.json` 的 `sunshine_api.password_file` 中引用（禁止把密码明文写入日志或 Git）。

## 2. 控制端设备

- **Windows / macOS**：安装 RustDesk (`1.5.3`) 与 Moonlight PC (`v6.2.0`: https://github.com/moonlight-stream/moonlight-qt/releases/tag/v6.2.0)。
- **Android**：安装 RustDesk Android 与 Moonlight Android (`v12.2`)；可直接用手机浏览器访问 Hub 地址（支持添加到主屏幕成为 PWA），或编译安装 `mobile-shell/android/` 原生 App。
- **iOS / iPadOS**：从 App Store 安装 RustDesk 与 Moonlight；直接用 Safari 访问 Hub 地址并“添加到主屏幕”即可通过 `rustdesk://` 深链接一键拉起控制，或通过 Xcode 编译 `mobile-shell/ios/`。

## 3. 许可证说明

所有上游项目的完整许可证原文均随本包附带于 `licenses/` 目录及 `NOTICE.md`。
