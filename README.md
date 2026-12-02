# RemoteHub — 双栈融合远程控制软件 (RustDesk + Sunshine/Moonlight)

RemoteHub 将开源的 **RustDesk / RustDesk Server OSS**（通用远程办公、NAT 穿透、弱网中继）与 **Sunshine / Moonlight**（原画高码率 30M+、144Hz–240Hz 低延迟硬件串流）通过 **统一控制面 + Host Agent + 侧车适配器** 深度互补融合为一个跨平台远程控制软件。

- **单入口管理**：统一设备目录（产品级 `device_id`）、中文 Web 控制台与桌面启动器，自动展示每台设备的硬件编码器、刷新率、网络路径与占用状态。
- **双栈互补且互不干扰**：
  - **普通远程协助 (`support`)**：调度 RustDesk（零密码、目标端确认弹窗、支持自建 `hbbs/hbbr` 穿透与中继）。
  - **原画高刷新 (`high_fps`)**：调度 Sunshine + Moonlight（内置 `1080p/144Hz 30M`、`1080p/240Hz 40M`、`2K/144Hz 40M`、`2K/165Hz 50M`、`4K/120Hz 60M` 等 7 组预设，支持 `HEVC`/`AV1`、`YUV 4:4:4` 锐利文字与 `HDR`；自动按 `局域网 > 公网 IPv6 > Tailscale/WireGuard` 选路，**严禁路由至 `hbbr`**）。
- **防冲突与安全**：单主机显示器捕获租约（冲突返回 `display_busy`）、一次性内存配对 PIN（兼容 Sunshine `v2026.914.233613` 的 `pairing_id` 机制）、一次性 Session Ticket 防重放、全量日志与审计脱敏。

---

## 一、各平台安装包下载 (`v0.1.0`)

所有预编译发行包均托管在 **[GitHub Releases v0.1.0](https://github.com/ghy065178-blip/remotehub/releases/tag/v0.1.0)**，每个压缩包内均完整附带 `NOTICE.md`、7 个上游项目许可证原文及配套安装指南。

### 1. 桌面端安装包（Windows & macOS，内置 Hub 控制面 + Agent + 一体控制台）

| 目标系统与架构 | 适用设备 | 发行包下载链接 | 大小 | 内含内容与推荐用法 |
|---|---|---|---:|---|
| **Windows x64 (64位)** | 主流 Intel / AMD 台式机与笔记本 | [RemoteHub-0.1.0-windows-amd64.zip](https://github.com/ghy065178-blip/remotehub/releases/download/v0.1.0/RemoteHub-0.1.0-windows-amd64.zip) | 19 MB | `hub-api.exe`、`remotehub-agent.exe`、`remotehub.exe`、`Start-RemoteHub.bat`、`install.ps1`（自动装配引擎并建快捷方式）、`uninstall.ps1` |
| **Windows ARM64** | 高通骁龙等 ARM 架构 Windows 电脑 | [RemoteHub-0.1.0-windows-arm64.zip](https://github.com/ghy065178-blip/remotehub/releases/download/v0.1.0/RemoteHub-0.1.0-windows-arm64.zip) | 17 MB | 同上（ARM64 原生编译） |
| **macOS Apple Silicon (`.dmg` 推荐)** | M1 / M2 / M3 / M4 系列 Mac | [RemoteHub-0.1.0-macos-arm64.dmg](https://github.com/ghy065178-blip/remotehub/releases/download/v0.1.0/RemoteHub-0.1.0-macos-arm64.dmg) | 12 MB | 拖拽安装的 `RemoteHub.app`、`install-agent.sh`（LaunchAgent 自启安装） |
| **macOS Apple Silicon (`.zip`)** | M1 / M2 / M3 / M4 系列 Mac | [RemoteHub-0.1.0-macos-arm64.zip](https://github.com/ghy065178-blip/remotehub/releases/download/v0.1.0/RemoteHub-0.1.0-macos-arm64.zip) | 12 MB | 解压即用的 `RemoteHub.app` 与脚本 |
| **macOS Intel (`.zip`)** | Intel 芯片 Mac | [RemoteHub-0.1.0-macos-amd64.zip](https://github.com/ghy065178-blip/remotehub/releases/download/v0.1.0/RemoteHub-0.1.0-macos-amd64.zip) | 13 MB | 解压即用的 Intel 版 `RemoteHub.app` 与脚本 |

> **Windows EXE 安装向导**：仓库内已提供 Inno Setup 脚本 [packaging/windows/remotehub.iss](packaging/windows/remotehub.iss) 及自动构建流水线 [.github/workflows/release.yml](.github/workflows/release.yml)，在 GitHub Actions 运行即可自动产出 `RemoteHub-Setup-windows-amd64.exe`。

### 2. Linux 自托管服务端包（可选：用于搭建个人公网中枢与中继）

| 目标系统与架构 | 适用服务器 | 发行包下载链接 | 大小 | 内含内容 |
|---|---|---|---:|---|
| **Linux x64 (`amd64`)** | 常见 x86_64 云服务器 / 软路由 / NAS | [RemoteHub-server-0.1.0-linux-amd64.tar.gz](https://github.com/ghy065178-blip/remotehub/releases/download/v0.1.0/RemoteHub-server-0.1.0-linux-amd64.tar.gz) | 12 MB | `hub-api`、`remotehub-agent`、`infra/`（`hbbs/hbbr` Compose、WireGuard、systemd、Caddy） |
| **Linux ARM64 (`arm64`)** | ARM 云服务器 / 树莓派 / ARM NAS | [RemoteHub-server-0.1.0-linux-arm64.tar.gz](https://github.com/ghy065178-blip/remotehub/releases/download/v0.1.0/RemoteHub-server-0.1.0-linux-arm64.tar.gz) | 11 MB | 同上（ARM64 原生编译） |

### 3. 移动端支持（Android & iOS）

| 平台 | 使用方式 | 当前交付形态 |
|---|---|---|
| **Android & iOS（即时可用 PWA）** | 手机 Chrome / Safari 访问 Hub 控制台地址 → “添加到主屏幕” | 内嵌于 `hub-api`，支持发起审批、一键拉起 `rustdesk://` 零密码深链接与 Moonlight 高刷配对引导 |
| **Android 原生工程** | 位于 [mobile-shell/android/](mobile-shell/android/)（Kotlin + Gradle） | 包含控制端 + 有人值守被控端（`MediaProjection` 前台服务 + `AccessibilityService`）；通过 [.github/workflows/release.yml](.github/workflows/release.yml) 或 Android Studio 构建 APK |
| **iOS 原生工程** | 位于 [mobile-shell/ios/](mobile-shell/ios/)（SwiftUI + XcodeGen） | 包含控制端 + ReplayKit 只读查看边界（**明确不承诺**普通 App 系统级 iOS 远程触控）；通过 macOS Xcode 或 Actions 构建 |

### 4. SHA-256 完整性校验文件

下载校验清单：[SHA256SUMS.txt](https://github.com/ghy065178-blip/remotehub/releases/download/v0.1.0/SHA256SUMS.txt)

```text
b96e486d7db8e58d8cc79ed9fcae4d931abec9a9db0857b376ef9972fe164397  RemoteHub-0.1.0-macos-amd64.zip
615f35fa8d3925a63b77287739cce0d2a23dfd6feea54ebc9e82a9f00fe36729  RemoteHub-0.1.0-macos-arm64.dmg
4c4067c128321fa8988a278efd0b2ee920987291d547eef26ac81d2347f2fa98  RemoteHub-0.1.0-macos-arm64.zip
56553ae7e97f9e33cd0af3946b4cf8165999047fa28331b2f0d55c6c21d8927b  RemoteHub-0.1.0-windows-amd64.zip
4b71144e6f598f5cd4de919a9625781a50f09261abea2f8c79ad8a19a58f69fb  RemoteHub-0.1.0-windows-arm64.zip
fe9408b78145cbdbc6b4281fc664e7bf5a7d7c5324f8c9fb2a46f5c878e31a83  RemoteHub-server-0.1.0-linux-amd64.tar.gz
d096fa468b0315ea2a95c848d1cc93128008a01224c32e16deff158b5b7400ce  RemoteHub-server-0.1.0-linux-arm64.tar.gz
```

---

## 二、快速上手（办公室 ↔ 宿舍零服务器异地直连）

### Windows 快速安装
1. 下载并解压 `RemoteHub-0.1.0-windows-amd64.zip`（或 `arm64`）。
2. 在解压目录右键使用 PowerShell 运行 `install.ps1`（会自动调用 `winget` 静默装配 RustDesk、Sunshine、Moonlight 与 Tailscale，并创建开始菜单快捷方式）；或直接双击 `Start-RemoteHub.bat` 打开一体化控制台。
3. 打开控制台后进入 **“环境装配与异地体检”** 确认状态，两台电脑登录同一个 **Tailscale 免费账号**（或确认双方有公网 IPv6）。
4. 常开机的一端直接运行 RemoteHub（已内置 `hub-api`），另一端注册接入其 Tailscale IP（如 `http://100.64.x.x:8780`）即可互相发起连接。

### macOS 快速安装
1. 下载并打开 `RemoteHub-0.1.0-macos-arm64.dmg`，将 `RemoteHub.app` 拖入 `/Applications` 并双击打开。
2. 在弹出的统一控制台中点击 **“环境装配与异地体检” → “一键自动装配缺失引擎 + Tailscale”**（依赖 Homebrew，也可点击卡片上的官方发布页手动安装）。
3. 按 [平台权限指南](docs/platform-permissions.md) 在 `系统设置 → 隐私与安全性` 中为 RustDesk、Sunshine 授予“屏幕录制”与“辅助功能”权限。
4. 如需作为被控端开机自启，运行包内 `install-agent.sh <hub-url> <enrollment-code>`。

### 是否需要自建服务器？
- **局域网 / 办公室↔宿舍（推荐）**：**不需要**购买云服务器。桌面端默认内置 `hub-api`，搭配公网 IPv6 或 Tailscale 免费 P2P 组网即可点对点直连。
- **严格对称 NAT 防火墙 / 多人团队**：可在 1 台入门级 Linux VPS 上部署 `RemoteHub-server-0.1.0-linux-*.tar.gz`（含 `hub-api` + Caddy + `hbbs/hbbr` + WireGuard 模板）。

---

## 三、原画（30 Mbps+）与 144Hz–240Hz 高刷新说明

内置 7 组预设：`1080p/60Hz (12M)`、`1080p/120Hz (30M)`、`1080p/144Hz (30M)`、`1080p/240Hz (40M)`、`2K/144Hz (40M)`、`2K/165Hz (50M)`、`4K/120Hz (60M)`，支持自定义帧率（最高 480 Hz）、码率（最高 150 Mbps）、`HEVC`/`AV1` 与 `YUV 4:4:4`。

> **物理口径与实测声明**：
> - “原画 30 Mbps”指源分辨率高码率硬件压缩流（非 7.17 Gbps 未压缩原始像素流）。
> - 跨网稳定跑满 `30 Mbps + 144Hz` 需要：**被控端宽带上传带宽 ≥ 38 Mbps**、**公网 IPv6 或 Tailscale P2P 直连**、两端硬件编解码及对应刷新率显示器（或虚拟显示器驱动）。
> - 当前自动化单元、10 场景端到端集成测试与多平台交叉编译均已 **PASS**；双机真实硬件联调与 144Hz/240Hz 实测指标待真实设备矩阵补充验证（详见 [开发状态](docs/STATUS.md) 与 [双栈测试矩阵](docs/dual-stack-test-matrix.md)）。

---

## 四、开发者构建与测试

```bash
# 运行文档校验、上游版本/许可证校验、C++ 核心测试、Go 全量测试与信令测试
make ci

# 运行 Windows/macOS 交叉编译检查
make go-cross

# 一键重新生成 dist/ 下全部桌面与服务端发行包
make package
```

## 五、文档索引与许可证声明

- **双栈设计**：[双栈融合开发报告](docs/dual-stack-integration-development-report.md) · [实施方案](docs/dual-stack-implementation-plan.md) · [决策日志](docs/dual-stack-decision-log.md)
- **接口与契约**：[控制面 API](docs/api/control-plane.md) · [统一数据模型](docs/data-model.md) · [适配器与源码取证](docs/adapters.md) · [平台权限指南](docs/platform-permissions.md) · [移动端说明](mobile-shell/README.md)
- **原有路线与状态**：[完整路线](docs/roadmap.md) · [需求与边界](docs/requirements.md) · [架构](docs/architecture.md) · [协议](docs/protocol.md) · [安全设计](docs/security.md) · [平台矩阵](docs/platform-matrix.md) · [性能口径](docs/performance.md) · [测试体系](docs/testing.md) · [开发状态](docs/STATUS.md)
- **上游版本与合规**：[上游固定清单](upstream/README.md) · [第三方许可证声明 (AGPL-3.0 / GPL-3.0)](NOTICE.md)
