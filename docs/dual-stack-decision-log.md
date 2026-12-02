# 双栈融合开发决策日志 (Dual-Stack Decision Log)

> 日期：2026-12-02  
> 阶段：D0 现状审计与上游固定

## 1. D0 仓库审计结果

### 1.1 基线验证命令与实际输出

| 命令 | 结果 | 证据摘要 |
|---|---|---|
| `git status --short` | PASS | 仅 `?? docs/dual-stack-integration-development-report.md`（与用户提供文档 SHA256 一致，无其他未提交修改） |
| `git log --oneline --decorate -8` | PASS | HEAD 为 `83737ab (HEAD -> main) feat: add phase 1 lan packet and session boundary` |
| `python3 scripts/validate_docs.py` | PASS | 输出 `documentation checks passed` |
| `make test` | PASS | 编译并运行 `build/remote_control_protocol_tests`，输出 `all protocol tests passed` |
| `make phase1-test` | PASS | 编译并运行 `build/remote_control_phase1_core_tests`，输出 `all phase 1 core tests passed` |

### 1.2 已有能力（来自仓库代码与历史记录）

- **Phase 0 文档与协议核心**：`docs/` 下已有需求、架构、协议、安全、平台矩阵、性能口径、测试体系及决策日志；`core/protocol/` 实现了 C++20 输入事件编解码、校验和会话状态机，单元测试通过。
- **Phase 1 设备无关核心与 Windows 适配器源码**：`core/capture`、`core/input`、`core/metrics`、`core/transport` 已实现并通过核心测试；`agent/windows/`（Desktop Duplication、Media Foundation H.264、SendInput、会话边界）与 `clients/windows/session/` 已入库；`docs/STATUS.md` 记录 Windows CI 编译测试（GitHub Actions run `45743155473`）通过。
- **Go 信令服务骨架**：`server/signaling/` 提供 `/health`、`/version` HTTP 端点和单元测试（独立 `go.mod`）。
- **C++ 构建与 CI**：`CMakeLists.txt`、`Makefile`、`.github/workflows/ci.yml` 已配置。

### 1.3 待完成能力与环境边界

- 真实 Windows 到 Windows 桌面会话、完整媒体传输、GPU 渲染、公网连接、Android、iOS 和高刷（120/144 Hz）均未在本机实测。
- 本机开发环境（macOS arm64）：无 Docker，未预装 RustDesk / Sunshine / Moonlight 应用，沙箱环境禁止本机 loopback TCP `connect`（测试需采用内存 `http.RoundTripper` 与子进程 helper 模式）。
- 上游项目目标：
  - `rustdesk/rustdesk`（通用远程协助客户端/被控端，AGPL-3.0）
  - `rustdesk/rustdesk-server`（`hbbs`/`hbbr` 会合与中继服务，AGPL-3.0）
  - `LizardByte/Sunshine`（高性能桌面流被控端，GPL-3.0）
  - `moonlight-stream/moonlight-qt`（桌面高刷控制端，GPL-3.0）
  - `moonlight-stream/moonlight-android`、`moonlight-stream/moonlight-ios`、`moonlight-stream/moonlight-common-c`（移动端/公共协议参考与版本固定）

## 2. 架构与工程决策

| 决策项 | 选择 | 理由 | 影响与约束 |
|---|---|---|---|
| 融合架构 | 侧车进程 + 适配器模式（Sidecar + Adapter） | 遵守报告第 2/3 节边界，不修改或内嵌上游媒体/协议代码 | 通过独立进程生命周期、CLI、本地 Web API 和深链接调度；禁止将 `hbbr` 用作 Moonlight 中继，禁止截屏转发 |
| 技术栈与模块划分 | Go 1.22+（仅标准库，零第三方依赖），根目录独立 `go.mod`（`module remotehub`） | 编译快、单文件二进制跨平台（Windows/macOS）、内置 `embed` 与并发原语；无外部依赖避免供应链风险 | 保留现有 C++ `core/`、`agent/`、`clients/` 及嵌套模块 `server/signaling/` 不变；只使用 Go 1.22 兼容语法与 API |
| 上游版本管理 | `upstream/manifest.json` 固定 release tag + 40 位 commit + 按需浅克隆脚本 `scripts/fetch_upstream.py` | 避免 Git submodule 体积过大（如 RustDesk）和克隆失败，同时保证可重复取证与校验 | `.cache/upstream-src/` 纳入 `.gitignore`；`scripts/check_upstream_versions.py` 强制检查版本与许可证文件 |
| 会话状态机扩展 | 在报告状态机基础上于 `awaiting_target_confirmation` 与 `active` 之间显式增加 `approved` 状态 | 目标端确认授权与控制端拉起底层客户端（并换取一次性 ticket）之间存在异步窗口 | 状态：`new -> preparing -> awaiting_target_confirmation -> approved -> active -> ending -> ended`（任一非终态可转 `failed`） |
| 控制面认证 | HMAC-SHA256 签名令牌 + SHA-256 摘要存储 + 一次性注册码与一次性会话 ticket | MVP 阶段轻量、无状态验证，且可绑定 `device_id`/`session_id`/`scope`/`nonce` | 秘钥与用户令牌文件权限严格为 `0600`；明文秘钥/PIN/令牌通过 `pkg/redact` 脱敏，禁止落盘审计 |
| 持久化存储 | JSON / JSONL 文件 + 原子写（临时文件 + `rename`） | 无需 CGO 或外部数据库，跨平台编译与部署最简 | 适合单 Hub 实例与 MVP 验证；大规模多副本部署需在后续阶段替换为 PostgreSQL/Redis |
| 沙箱与集成测试方案 | 注入 `*http.Client`，测试使用内存 `pkg/memtransport` 与 Go helper-process fakes | 当前沙箱策略禁止 loopback `connect`，但允许创建子进程与文件 I/O | 完整覆盖状态机、租约、脱敏、ticket 重放和进程崩溃，同时避免测试环境依赖真实外部二进制 |
| 认证与零密码原则 | `support` 模式不向 RustDesk 传递或保存长期密码 | 遵守报告第 6.2/D4 节安全约束，采用目标端确认 + RustDesk 原生会话确认 | 需人工在目标端配合确认（或按策略配置） |
| 许可证合规边界 | 独立进程隔离 + 完整保留 `upstream/licenses/` 与 `NOTICE.md` | RustDesk/Server OSS 为 AGPL-3.0，Sunshine/Moonlight 为 GPL-3.0 | 独立进程降低衍生耦合但不能自动免除分发与源码披露义务；商业发行前必须人工法务审查 |

## 3. 待用户决策事项

以下事项超出当前开发阶段范围，需在后续生产/发布前由产品负责人确认：
1. **本项目自身开源/商业许可证选择**：确定本仓库统一控制面与控制台代码采用的许可证（需与 AGPL-3.0 / GPL-3.0 侧车分发方式兼容）。
2. **真实测试设备矩阵**：提供 Windows 10/11、macOS、Android、iOS 测试硬件（含 120/144 Hz 显示器及 NVENC/AMF/QSV/VideoToolbox 编码器设备）以完成 D5/D7/D8 实测门禁。
3. **生产域名与 TLS 证书方案**：确定生产 Hub API 与 `hbbs`/`hbbr`/WireGuard 节点的公网域名与证书签发机制。
