# 适配器接口与上游参数取证文档

本文档记录统一控制面与 Host Agent 调度上游项目（RustDesk Client、RustDesk Server OSS、Sunshine、Moonlight PC）的产品级适配器契约，以及从固定版本上游源码中核实得到的 CLI、HTTP/HTTPS API 和 URI 接口依据。

## 1. 产品级适配器统一接口（对应报告 §5.3）

RustDesk Adapter（`support` 模式）与 Moonlight Adapter（`high_fps` 模式）在概念上实现统一的产品级操作契约，严禁向统一控制面暴露上游内部数据结构或协议对象：

| 抽象操作 | 说明 | 对应实现位置 |
|---|---|---|
| `probe(device_id)` | 探测平台、硬件编码器、显示器与上游安装/运行状态 | `host-agent/capability-probe` + 各 Adapter `Status()` |
| `get_capabilities(device_id)` | 返回模式可用性及不可用原因（`unknown` 不得伪造为支持） | `pkg/model.EvaluateModes` |
| `prepare_session(session_id)` | 申请显示器租约（冲突返回 `display_busy`）并触发目标端确认 | `host-agent/common/lease.go` + `confirm.go` |
| `request_target_confirmation(session_id)` | 弹出本地授权对话框并等待用户确认/拒绝 | `host-agent/common/confirm*.go` |
| `start_session(session_id)` | 兑换一次性 ticket，按需完成配对并拉起独立客户端进程 | `desktop-shell/runner.go` + 各 Adapter `LaunchSpec` |
| `get_session_status(session_id)` | 跟踪客户端进程存活、退出码及状态机流转 | `control-plane/session-broker` |
| `get_session_stats(session_id)` | 上报帧率/码率/延迟/路径及客户端进程指标（未探测字段为 `null`） | `pkg/model.SessionStats` |
| `stop_session(session_id)` | 停止会话并通知 Agent 释放显示器租约 | `control-plane/session-broker` + `host-agent/common` |
| `health_check(device_id)` | 检查控制面心跳与本地进程监督健康度 | `host-agent/process-supervisor` |

---

## 2. 上游源码接口取证

### 2.1 RustDesk Client (`rustdesk/rustdesk` @ `1.5.3`)

核实文件：`.cache/upstream-src/rustdesk/src/core_main.rs`、`src/common.rs`、`flutter/test/uri_login_method_test.dart`

| 接口/参数 | 源码位置 | 核实行为 |
|---|---|---|
| `--get-id` | `src/core_main.rs:464` | 打印本地 Peer ID 到标准输出后退出 |
| `--connect <peer_id>` | `src/core_main.rs:70,130,766` | 发起到指定 Peer ID 的出站控制会话；支持 `--request-approval`（`src/core_main.rs:782`） |
| `--option <key> [<val>]` | `src/core_main.rs:514` | 读取或设置配置项，如 `custom-rendezvous-server`、`relay-server`、`key`（需安装且具管理员权限） |
| `--config <cfg>` | `src/core_main.rs:489` | 解析加密配置字符串并写入服务器参数（需安装且具管理员权限） |
| `rustdesk://` URI | `src/common.rs:1236`, `src/core_main.rs:187,803`, `flutter/test/uri_login_method_test.dart:18-43` | 移动端/桌面深链接 `rustdesk://<connect-id>?request-approval=true` 映射为 `--connect <id> --request-approval` |

配置与安全约束：
- **零密码原则**：`support` 模式禁止传递 `--password`，不保存长期密码。
- 当 `--get-id` 失败或超时时，回退读取本地 `RustDesk.toml` 中的 `id` 字段（macOS: `~/Library/Preferences/com.carriez.RustDesk/RustDesk.toml`；Windows: `%APPDATA%\RustDesk\config\RustDesk.toml`；Linux: `~/.config/rustdesk/RustDesk.toml`）。

### 2.2 RustDesk Server OSS (`rustdesk/rustdesk-server` @ `1.1.16`)

核实文件：`.cache/upstream-src/rustdesk-server/src/main.rs`、`src/hbbr.rs`、`src/utils.rs`、`docker-compose.yml`

| 组件/参数 | 源码位置 | 核实行为 |
|---|---|---|
| `hbbs -r <relay> -k <key>` | `src/main.rs:20-25` | 会合服务器；`-r`/`--relay-servers` 指定默认中继地址，`-k`/`--key` 强制密钥校验 |
| `hbbr -k <key>` | `src/hbbr.rs:17` | 中继服务器；仅服务 RustDesk 协议 |
| 端口规范 | `src/utils.rs:113-117`, `docker/Dockerfile:18` | `21115/tcp`（NAT 测试）、`21116/tcp+udp`（ID 注册/心跳/打洞）、`21117/tcp`（`hbbr` 中继）、`21118/21119`（Web 客户端可选） |

严禁将 `hbbr` 地址或端口用于 Sunshine/Moonlight 高刷新会话。

### 2.3 Sunshine (`LizardByte/Sunshine` @ `v2026.914.233613`)

核实文件：`.cache/upstream-src/sunshine/src/confighttp.cpp`、`src/nvhttp.cpp`、`src/config.cpp`、`src/confighttp.h`、`src/nvhttp.h`

| 接口/端口 | 源码位置 | 核实行为 |
|---|---|---|
| 基础端口与偏移 | `src/config.cpp:885,1861`, `src/nvhttp.h:47,52`, `src/confighttp.h:29` | 基础端口 `47989`：HTTP nvhttp `47989`（偏移 0）、HTTPS nvhttp `47984`（偏移 -5）、Web 管理 API `47990`（偏移 +1） |
| `GET /serverinfo` | `src/nvhttp.cpp:1207-1267` | 返回 XML：`<root status_code="200">` 下含 `hostname`、`appversion`、`uniqueid`、`ServerCodecModeSupport`、`currentgame`、`state`（`SUNSHINE_SERVER_BUSY` / `SUNSHINE_SERVER_FREE`） |
| `GET /api/pin` | `src/confighttp.cpp:1744-1759` | Web API（Basic Auth），返回 `{"pairings":[{"id":"<32-hex>","name":"...","address":"..."}]}` |
| `POST /api/pin` | `src/confighttp.cpp:1825-1864` | 提交配对 PIN，JSON Body：`{"pairing_id":"<32-hex>","pin":"<4-digit>","name":"<1..128 bytes>"}`（旧版兼容回退：无 `pairing_id` 仅传 `pin` 与 `name`） |
| `GET /api/apps` | `src/confighttp.cpp:1023,2358` | 获取已配置应用列表 |
| `GET /api/clients/list` | `src/confighttp.cpp:1260-1275`, `src/nvhttp.cpp:1276-1289` | 返回 `{"named_certs":[{"name":"...","uuid":"...","enabled":true}],"status":true}` |

### 2.4 Moonlight PC (`moonlight-stream/moonlight-qt` @ `v6.2.0`)

核实文件：`.cache/upstream-src/moonlight-qt/app/cli/commandlineparser.cpp`

| Action / 参数 | 源码位置 | 核实行为 |
|---|---|---|
| `stream <host> <app>` | `commandlineparser.cpp:151-190,330-530` | 启动直连流式会话；支持 `--resolution <WxH>`、`--fps <N>`（10..480）、`--bitrate <Kbps>`（500..500000）、`--display-mode <fullscreen\|windowed\|borderless>`、`--video-codec <auto\|H.264\|HEVC\|AV1>` |
| `pair <host> --pin <4-digit>` | `commandlineparser.cpp:252-290` | 发起配对并指定 4 位预设 PIN |
| `quit <host>` | `commandlineparser.cpp:210-245` | 停止目标主机当前运行的应用 |
| `list <host>` | `commandlineparser.cpp:544-580` | 列出主机可用应用 |

---

## 3. 嵌入式 Profile 映射

上述核实参数固化为以下嵌入式 JSON 配置，供 Go 适配器在运行时加载：
- `host-agent/rustdesk-adapter/profiles/rustdesk.json`
- `host-agent/moonlight-adapter/profiles/moonlight-qt.json`
- `host-agent/moonlight-adapter/profiles/sunshine.json`
