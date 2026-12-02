# 跨平台远程控制软件

本项目按“跨平台远程控制软件开发规划路线”分阶段建设，目标是实现经过用户授权的跨平台设备查看与控制。

## 当前阶段

当前处于 **Phase 1：Windows 局域网闭环开发**。

Phase 1 正在实现 Windows 桌面采集、H.264 编码、输入注入和局域网会话边界。当前已完成设备无关核心和 Windows API 适配器源码，仍需 Windows CI 编译和两台真实 Windows 设备验收。

## 快速验证

本地安装 C++20 编译器和 Python 3 后运行：

    make ci

当前开发环境若没有 Go，make ci 会在服务端检查处明确报告缺少 Go 工具链。GitHub Actions 会使用 Go、CMake 和三平台矩阵完成完整构建验证。

也可以分别运行：

    python3 scripts/validate_docs.py
    make test
    cd server/signaling && go test ./...

## 文档

- [完整路线](docs/roadmap.md)
- [需求与边界](docs/requirements.md)
- [架构](docs/architecture.md)
- [协议](docs/protocol.md)
- [安全设计](docs/security.md)
- [平台矩阵](docs/platform-matrix.md)
- [性能口径](docs/performance.md)
- [测试体系](docs/testing.md)
- [开发状态](docs/STATUS.md)

## 阶段顺序

1. Phase 0 需求冻结与工程初始化
2. Phase 1 Windows 局域网闭环
3. Phase 2 信令、身份和互联网连接
4. Phase 3 macOS 桌面端与移动控制端
5. Phase 4 Android 被控端
6. Phase 5 音频、剪贴板和文件传输
7. Phase 6 144Hz、30 Mbps 与高画质模式
8. Phase 7 生产化与安全加固
9. Phase 8 iOS 被控端独立可行性评估

每次只推进一个阶段。后续阶段只有在当前阶段的验收证据齐全后才开始。

## 当前非目标

- 不绕过越狱、Root、DRM 或系统安全策略。
- 不把 iOS 系统级远程触控写成已实现能力。
- 不在 Phase 0 宣称真实设备、媒体链路、权限流程或互联网会话已经通过验证。

---

## 双栈融合架构（RemoteHub：RustDesk + Sunshine/Moonlight）

本项目在保留 Phase 0/1 C++ 核心和信令骨架的基础上，按 [双栈远程控制融合开发报告](docs/dual-stack-integration-development-report.md) 实现了 **侧车进程 + 适配器** 模式的统一远程控制面（Go 1.22+ 零外部依赖）：

- **`support` 模式（通用远程协助）**：通过 `rustdesk-adapter` 调度独立 RustDesk 客户端与自托管 `hbbs`/`hbbr`（零密码，目标端确认）。
- **`high_fps` 模式（高刷新桌面流）**：通过 `moonlight-adapter` 调度独立 Sunshine 与 Moonlight（优先局域网 / IPv6 / WireGuard，严禁使用 `hbbr`）。
- **统一控制面与 Host Agent**：统一设备目录（`device_id`）、能力探测、单主机显示器租约（冲突返回 `display_busy`）、一次性 ticket、脱敏审计日志与内嵌中文 Web 控制台。

### 双栈相关文档

- [双栈实施计划](docs/dual-stack-implementation-plan.md)
- [双栈决策日志](docs/dual-stack-decision-log.md)
- [控制面 API 文档](docs/api/control-plane.md)
- [统一数据模型](docs/data-model.md)
- [适配器接口与源码取证](docs/adapters.md)
- [平台权限指南](docs/platform-permissions.md)
- [双栈测试矩阵](docs/dual-stack-test-matrix.md)
- [上游版本清单](upstream/README.md) 与 [第三方许可证声明](NOTICE.md)

### 双栈快速开始

```bash
# 1. 运行双栈文档校验、上游版本校验、Go 单元与集成测试及 Windows/macOS 交叉编译
make dualstack-test
make go-build

# 2. 初始化并启动 Hub API（默认仅监听 127.0.0.1:8780）
./build/bin/hub-api init -data ./data/hub
./build/bin/hub-api user add admin -data ./data/hub
./build/bin/hub-api enroll-code -data ./data/hub
./build/bin/hub-api serve -listen 127.0.0.1:8780 -data ./data/hub

# 3. 在被控端注册并启动 Host Agent（或单独运行硬件/协议能力探测）
./build/bin/remotehub-agent probe
./build/bin/remotehub-agent enroll -hub http://127.0.0.1:8780 -code <enroll-code>
./build/bin/remotehub-agent run

# 4. 在控制端登录并启动本地统一控制台（127.0.0.1:47900）
./build/bin/remotehub login -hub http://127.0.0.1:8780 -token <operator-token>
./build/bin/remotehub ui -listen 127.0.0.1:47900

# 5. 一键打包 Windows / macOS / Linux 发行包至 dist/（自动附带 NOTICE.md 与上游许可证）
make package
```

### 多平台交付与移动端

- **macOS (`arm64` / `amd64`)**：`make package` 生成 `dist/RemoteHub-0.1.0-macos-arm64.dmg`、`RemoteHub.app` 及 `.zip`（含 `install-agent.sh` LaunchAgent 安装脚本）。
- **Windows (`amd64` / `arm64`)**：`make package` 生成 `dist/RemoteHub-0.1.0-windows-{amd64,arm64}.zip`（含 `.exe`、`Start-RemoteHub.bat`、`install.ps1` / `uninstall.ps1`），并配套 Inno Setup 脚本 [remotehub.iss](packaging/windows/remotehub.iss) 供 Windows CI 产出 `.exe` 安装器。
- **Linux 服务端 (`amd64` / `arm64`)**：`dist/RemoteHub-server-0.1.0-linux-{amd64,arm64}.tar.gz`（含 `hub-api`、`remotehub-agent` 及 `infra/` 部署模板）。
- **移动端（Android / iOS）**：
  - **PWA 即时可用**：手机浏览器直接访问 Hub 控制台即可“添加到主屏幕”，支持目标确认后一键拉起 `rustdesk://` 深链接与高刷配对引导。
  - **原生源码工程与云端出包**：[mobile-shell/android](mobile-shell/android/)（Kotlin + Gradle）与 [mobile-shell/ios](mobile-shell/ios/)（SwiftUI + XcodeGen），已接入 [.github/workflows/release.yml](.github/workflows/release.yml)。



