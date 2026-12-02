# 当前开发状态

## 当前阶段
Phase 1 进行中

## 已完成
- Phase 0 需求、协议、安全、CI 和 GitHub 仓库已完成
- Phase 1 设备无关核心契约已实现
- 帧元数据、归一化坐标、旋转映射、按键状态和指标聚合测试已通过
- Windows Desktop Duplication、Media Foundation H.264 和 SendInput 适配器源码已加入
- Windows 编译测试入口已加入 CMake

## 验证命令
- `python3 scripts/validate_docs.py`
- `make test`
- `make phase1-test`
- C++ Sanitizer Phase 1 核心测试
- GitHub Actions GitHub Actions Windows adapter compile test，run `45743155473`
- 两台真实 Windows 设备 LAN 闭环，待设备条件

## 验证结果
- 文档验证：PASS
- Phase 0 协议测试：PASS
- Phase 1 核心测试：PASS，输出 `all phase 1 core tests passed`
- Phase 1 Sanitizer 测试：PASS
- Windows API 适配器：Windows CI 编译 PASS，run `45743155473`
- Windows 到 Windows 真实会话：未测试

## 已知限制
- 当前仍没有可下载的完整远程控制客户端安装包
- Windows 适配器必须在 Windows SDK、GPU 和真实桌面会话中编译与验证
- WebRTC、局域网媒体传输、解码、GPU 渲染、Windows 会话整合尚未完成
- 真实设备矩阵和最低系统版本等待用户提供
- 后续 Phase 2–8 尚未开始

## 下一步
- 推送 Phase 1 源码并检查 Windows CI 编译
- 完成局域网传输和 Windows Agent/Controller 会话整合
- 用户提供设备后执行两台 Windows 设备 1080p/60fps 十分钟验收

---

## 双栈集成（D0–D8）

### 已完成（附命令与文件证据）
- **D0 审计与决策记录**：`docs/dual-stack-decision-log.md`、`docs/dual-stack-implementation-plan.md`（commit `521987c`）。
- **D1 上游版本固定与取证**：`upstream/manifest.json` 固定 7 个上游仓库（`rustdesk 1.5.3`、`rustdesk-server 1.1.16`、`sunshine v2026.914.233613`、`moonlight-qt v6.2.0`、`moonlight-android v12.2`、`moonlight-ios v3.0.0`、`moonlight-common-c commit-ff760406382a`），完整复制全部许可证至 `upstream/licenses/*/LICENSE` 并编写 `NOTICE.md`、`docs/adapters.md` 与 `profiles/*.json`（commit `20d24b6`）。
- **D2 统一数据模型、Device Registry 与 Capability Probe**：`pkg/model`、`pkg/redact`、`pkg/memtransport`、`pkg/hubclient`、`control-plane/device-registry`、`host-agent/capability-probe`（commit `3237d94`）。
- **D3 进程监督、显示器租约与本地确认/IPC**：`host-agent/process-supervisor`、`host-agent/common`（commit `fb708fb`）。
- **D4–D5 双栈适配器**：`host-agent/rustdesk-adapter`（零密码、`--connect`、`--get-id`/TOML 回退）与 `host-agent/moonlight-adapter`（Sunshine `serverinfo`/Web API `pairing_id` 流程、Moonlight `pair`/`stream`/`quit`、严禁 `hbbr` 地址）（commit `3adddf4`）。
- **D6 统一控制面、Session Broker、中文控制台与 CLI**：`control-plane/{auth,audit,session-broker,api}`、`console/`、`desktop-shell/`、`cmd/{hub-api,remotehub-agent,remotehub}`、`tests/integration/dualstack_test.go`（10 个集成场景）、`docs/api/control-plane.md`、`docs/data-model.md`（commit `1fdb14c`）。
- **D7–D8 移动端契约、平台权限与部署配置**：`mobile-shell/README.md`、`desktop-shell/README.md`、`docs/platform-permissions.md`、`docs/dual-stack-test-matrix.md`、`infra/{rustdesk-server,wireguard,hub,coturn}`（commit `f567541`）。
- **多平台打包与移动端原生工程**：
  - 移动端响应式 PWA（`console/static/manifest.webmanifest`、移动端深链接拉起流与 `console/console_test.go`）。
  - 桌面与服务端打包脚本 `packaging/build_release.py`（`make package`）、macOS `.app`/`.dmg`/LaunchAgent 模板、Windows `install.ps1`/`Start-RemoteHub.bat`/Inno Setup `remotehub.iss`、全平台 CI 发布流水线 `.github/workflows/release.yml`。
  - Android Kotlin/Gradle 原生工程（`mobile-shell/android/`，含控制端与 `MediaProjection`/`AccessibilityService` 被控端）及 iOS SwiftUI XcodeGen 原生工程（`mobile-shell/ios/`，含控制端与 ReplayKit 只读查看边界）。

### 双栈自动化验证结果
- `make docs` (`python3 scripts/validate_docs.py`)：PASS
- `make upstream-check` (`python3 scripts/check_upstream_versions.py`)：PASS（7 个上游版本 + 许可证 + `docker-compose.yml` 无 `:latest`）
- `make test` & `make phase1-test`：PASS（未破坏已有 Phase 0/1 C++ 代码）
- `make server-test`：PASS（`remote-control/server/signaling`）
- `make go-test`：PASS（`gofmt` + `go vet` + 全部单元与 10 个端到端集成场景通过）
- `make go-cross`：PASS（`GOOS=windows GOARCH=amd64` 与 `GOOS=darwin GOARCH=arm64` 交叉编译通过）
- `make go-build`：PASS（生成 `build/bin/hub-api`、`build/bin/remotehub-agent`、`build/bin/remotehub`）
- 本机 macOS 实机探测 `./build/bin/remotehub-agent probe`：PASS（输出合法 JSON，未安装 RustDesk/Sunshine 时如实报告 `installed: "no"` 且两种模式均不可用并附具体 `reasons`）

### 已知限制与未测试项（严禁宣称为已完成）
- **真实 RustDesk / Sunshine / Moonlight 互通**：未测试（本机未安装上游客户端，且缺乏双机 Windows/macOS 测试环境）；`support` 模式当前无法可靠探测直连还是 `hbbr` 中继路径（上报 `unknown`）。
- **RustDesk Relay (`hbbr`) 真实穿透与回落**：未测试。
- **高刷新 1080p/120 Hz、1080p/144 Hz、30 Mbps 实测**：未测试（三组预设已实现，但无 144 Hz 显示器与双机实测 12 项指标证据）。
- **移动端（Android / iOS）**：未实现 / 未测试（D7 仅交付架构与权限契约文档；iOS 系统级远程触控明确不承诺）。
- **Docker / WireGuard / Caddy 生产部署**：未部署验证（本机无 Docker 与公网节点）。
- **统一安装包签名与法务合规审查**：未完成（商业发行前必须人工审查 AGPL-3.0 与 GPL-3.0 的组合分发方式）。

