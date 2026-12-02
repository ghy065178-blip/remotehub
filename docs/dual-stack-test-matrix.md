# 双栈融合测试矩阵与高刷验收配置 (Dual-Stack Test Matrix)

> 声明：遵循报告 §9 规则，本文档严格区分 **已通过的自动化模拟验证** 与 **尚待真实硬件/网络验证的实测项目**。未取得真实设备证据前，绝不宣称 144 Hz、30 Mbps 或公网互通已通过验收。

## 1. 功能测试矩阵（报告 §8.1）

| 用例 | 自动化模拟测试状态 | 真实设备/网络实测状态 | 证据 / 备注 |
|---|---|---|---|
| 统一登录和设备绑定（Enrollment + Register） | PASS (`tests/integration`) | 未测试 | 内存传输 + 临时目录持久化 |
| 设备撤销（拒绝新会话与 Agent 令牌） | PASS (`tests/integration`) | 未测试 | 返回 `403 device_revoked` |
| RustDesk 普通会话生命周期与租约释放 | PASS (`tests/integration`) | 未测试 | Fake RustDesk helper 进程 |
| RustDesk Relay (`hbbr`) 真实路径切换 | 未测试 | 未测试 | 需公网/NAT 与真实 `hbbs/hbbr` 部署 |
| Sunshine/Moonlight 局域网会话与 `pairing_id` 配对 | PASS (`tests/integration`) | 未测试 | Fake Sunshine API + Fake Moonlight CLI |
| Sunshine/Moonlight WireGuard 虚拟网络会话 | 路径选择单测 PASS (`pkg/model`) | 未测试 | 需双机真实 WireGuard 组网 |
| 显示器租约冲突（`display_busy`） | PASS (`common`, `integration`) | 未测试 | 含 Sunshine streaming 外部占用钩子 |
| Agent / 子进程崩溃恢复与重启防重 | PASS (`process-supervisor`) | 未测试 | 采纳 pidfile 不重复拉起进程 |
| 客户端非 0 退出与 Keepalive 丢失清理 | PASS (`session-broker`, `integration`) | 未测试 | 不永久停留在 `active`，自动释放租约 |
| 一次性 Ticket 防重放与审计/日志脱敏 | PASS (`auth`, `audit`, `redact`, `integration`) | 未测试 | PIN/token/password 严禁落盘 |
| RustDesk 与 Sunshine 同机共存实测 | 未测试 | 未测试 | 待真实 Windows/macOS 测试机 |
| 两套协议独立升级回归 | 未测试 | 未测试 | 依赖 `upstream/manifest.json` + `check_upstream_versions.py` |

## 2. 高刷新三组标准测试预设（报告 D5 / §8.3）

已在 `host-agent/moonlight-adapter/controller.go` 与 `desktop-shell/shell.go` 中内置以下三组测试配置：

| 预设名称 | 分辨率 | 目标帧率 | 压缩目标码率 | 第一版网络要求 | 实测状态 |
|---|---|---:|---:|---|---|
| `1080p60` | `1920x1080` | `60 fps` | `12 Mbps` (`12000 Kbps`) | 局域网 / IPv6 / WireGuard | **未测试** |
| `1080p120` | `1920x1080` | `120 fps` | `30 Mbps` (`30000 Kbps`) | 局域网 / IPv6 / WireGuard（连续 10 分钟无持续冻结） | **未测试** |
| `1080p144` | `1920x1080` | `144 fps` | `30 Mbps` (`30000 Kbps`) | 双方 144 Hz 显示器 + 硬件编码器 + 局域网（连续 60s，平均 ≥135 fps，P95 帧间隔 ≤9 ms，端到端 <40 ms） | **未测试** |

## 3. 12 项高刷实测指标记录模板（报告 §2.3）

每次真实硬件验收必须完整记录（未实测时保持 `null` / 未知）：
- 主机信息：OS/版本、CPU、GPU、驱动、源显示器分辨率与刷新率、编码器/格式/码率/GOP
- 控制端信息：设备型号、OS、显示刷新率、解码器
- 网络信息：路径类型（`lan` / `ipv6` / `wireguard`，严禁 `hbbr`）、RTT、丢包、抖动
- 12 项量化指标：`capture_fps`, `encode_fps`, `send_fps`, `receive_fps`, `decode_fps`, `present_fps`, `bitrate_bps`, `packet_loss_rate`, `rtt_ms`, `encode_queue_ms`, `decode_queue_ms`, `input_to_present_ms`
