# Mobile Shell 集成契约与原生工程 (D7)

> 当前状态：
> - **移动端 PWA 控制端（`console/` 内嵌于 `hub-api`）**：已实现并通过单元测试，手机浏览器（Android Chrome / iOS Safari）打开 Hub 地址即可添加到主屏幕并一键触发 `rustdesk://` 深链接或高刷新配对引导。
> - **Android 原生工程（`mobile-shell/android/`）**：已编写 Kotlin + Gradle 源码工程（控制端 + `MediaProjection` 前台服务 + `AccessibilityService` 有人值守被控端）；本机无 JDK/Android SDK，需通过 `.github/workflows/release.yml` 或本地 Android Studio 编译 APK 并真机实测。
> - **iOS 原生工程（`mobile-shell/ios/`）**：已编写 SwiftUI + XcodeGen 源码工程（控制端 + ReplayKit 只读查看边界说明）；本机无完整 Xcode，需通过 `.github/workflows/release.yml` 或 macOS Xcode 编译并真机实测。

## 1. 架构定位

移动端控制端复用统一的 Hub API（`GET /v1/devices`、`POST /v1/sessions`、`POST /v1/sessions/{id}/prepare`、`POST /v1/sessions/{id}/start`、`POST /v1/sessions/{id}/stop`），不自研 RustDesk 或 GameStream 媒体协议。

## 2. Android 控制端（未实现 / 未测试）

- **第一阶段（外部客户端拉起）**：
  - `support` 模式：兑换 `SessionTicket` 获取 `target_peer_id` 后，通过 Android Intent 拉起 RustDesk Android 客户端：
    `rustdesk://<peer_id>`（或配置需要审批提示时附加 `?request-approval=true`，已于 RustDesk `1.5.3` `flutter/test/uri_login_method_test.dart:18-43` 核实）。**严禁在 URI 中传递长期密码。**
  - `high_fps` 模式：当目标主机支持 Sunshine 且存在局域网 / IPv6 / WireGuard 路径时，拉起固定版本的 Moonlight Android（参考上游 `moonlight-stream/moonlight-android` @ `v12.2`），传递 `target_host_ip`、分辨率、FPS 与码率配置；若尚未配对，通过统一界面显示一次性配对指引并由 Hub 驱动目标端 `submit_pin`。
- **第二阶段（嵌入式核心评估）**：在保持 GPL-3.0 许可证合规审查前提下评估集成 `moonlight-common-c`。
- **交互验收要求**：必须验证横竖屏切换、触控映射、软键盘、外接键盘和前后台切换恢复。

## 3. Android 被控端（未实现 / 未测试）

- **授权路径（有人值守）**：
  - 屏幕采集：`MediaProjection`（每次授权弹窗不可绕过）。
  - 后台保活：Android 前台服务（`mediaProjection` foregroundServiceType）并展示持续通知。
  - 输入注入：`AccessibilityService`（仅在用户显式启用后开放输入能力）。
- **状态上报与即时撤回**：
  - Agent 心跳必须将 `MediaProjection` 与 `AccessibilityService` 授权状态及最近错误写入 `last_permission_error`。
  - **强制规则**：一旦用户在系统设置或通知栏撤回屏幕共享或无障碍授权，Android 被控端必须立即调用 `POST /v1/sessions/{id}/stop`（`error_code: "target_revoked"`）终止当前会话并释放租约。
- **厂商兼容测试清单**：需针对电池优化、后台自启限制和设备重启后授权失效分别实测。

## 4. iOS 控制端（未实现 / 未测试）

- 首阶段支持从统一设备列表连接 Windows、macOS、Android（`support` 模式经 `rustdesk://<peer_id>` 外部拉起；`high_fps` 模式经 Moonlight iOS 参考上游 `v3.0.0` 拉起，使用原生解码与 Metal 渲染）。
- 需验证横竖屏、外接键鼠、触控与前后台恢复。

## 5. iOS 被控端边界（未实现 / 未测试）

- 首阶段 **仅评估屏幕共享与查看（ReplayKit / ScreenCaptureKit）**。
- **明确不承诺**：系统级 iOS 远程触控注入 **不纳入** 普通 App 的能力承诺，控制台绝不将 iOS 设备展示为支持全量远程控制。
- 系统原生替代方案（如 FaceTime 远程控制、iPhone Mirroring）仅作为产品说明中的平台自带路径，不接入本项目的统一第三方协议。
