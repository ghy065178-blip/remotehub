# 双栈远程控制融合开发报告

> 面向 AI 开发代理的可执行技术路线
>
> 版本：1.0  
> 日期：2026-11-26  
> 适用工作区：`/Users/ghy/Documents/远程控制软件开发`

## 0. 文档用途

本报告定义以下产品的实施流程：

- 统一产品入口、设备目录、会话权限和诊断界面。
- RustDesk Client 与 RustDesk Server OSS 负责通用远程协助。
- Sunshine 与 Moonlight 负责 Windows、macOS 主机的高刷新桌面流。
- 两套媒体协议独立运行，统一控制面通过适配器调度。
- Android 被控端采用系统授权和有人值守路径。
- iOS 首阶段作为控制端和查看端，系统级被控能力独立评估。

本报告是开发执行手册，不代表所有功能已经实现。AI 代理必须按照阶段顺序开发，每个阶段完成后执行验证并记录证据。

## 1. 当前工作区状态

当前仓库已经存在以下内容：

- Phase 0 协议、需求、安全、平台矩阵、性能和测试文档。
- C++20 协议核心、输入事件编码解码、输入校验和会话状态机。
- Phase 1 设备无关核心契约。
- Windows Desktop Duplication、Media Foundation H.264、SendInput 适配器源码。
- CMake、Makefile、C++ 测试和 Windows CI 编译入口。
- Go 信令服务的基础目录和测试入口。

当前状态以 `docs/STATUS.md` 为准。真实 Windows 到 Windows 会话、完整媒体传输、GPU 渲染、互联网连接、Android、iOS 和高刷新验收仍需独立完成。

AI 代理开始工作时必须先执行：

```bash
git status --short
git log --oneline --decorate -8
python3 scripts/validate_docs.py
make test
make phase1-test
```

如果命令失败，先判断失败是否由本次修改引起。不要覆盖、删除或重写已有 Phase 0 和 Phase 1 代码。

## 2. 第一性原理约束

### 2.1 协议边界

RustDesk 与 Sunshine/Moonlight 使用不同的会话、配对、媒体和中继机制。RustDesk Server OSS 的 `hbbs` 和 `hbbr` 只承担 RustDesk 自身的会合和中继职责。Moonlight 使用 GameStream 协议连接 Sunshine。

本项目采用以下边界：

```text
统一控制面
  ├─ RustDesk Adapter ── RustDesk Client ── hbbs/hbbr
  └─ Moonlight Adapter ─ Moonlight Client ─ Sunshine Host
```

禁止把 `hbbr` 当作 Moonlight 媒体中继使用。高刷新模式第一版采用局域网、IPv6 或 WireGuard/Tailscale 等虚拟网络。后续如需高刷新零配置公网中继，必须单独立项设计协议适配层。

### 2.2 产品能力边界

| 能力 | 本项目承诺 |
|---|---|
| Windows/macOS 被控端 | 支持，按平台权限完成验证 |
| Windows/macOS 控制端 | 支持 |
| Android 控制端 | 支持 |
| Android 被控端 | 分阶段支持，需要 MediaProjection 和 AccessibilityService |
| iOS 控制端 | 支持 |
| iOS 查看端 | 按 ReplayKit 或 ScreenCaptureKit 能力验证 |
| iOS 系统级被控端 | 不纳入普通 App 的已完成承诺 |
| 1080p/60 | 第一版稳定性目标 |
| 1080p/120 或 144 | 高刷新模式目标，需要设备矩阵验证 |
| 30 Mbps | 解释为压缩媒体码率目标，不代表无损原始像素流 |

### 2.3 高刷新和原画口径

1920×1080、24 bit、144 Hz 的原始像素数据量约为 7.17 Gbps。30 Mbps 只能代表高质量压缩流。高刷新模式需要同时满足采集、编码、网络、解码和目标显示器条件。

高刷新验收必须记录：

- `capture_fps`
- `encode_fps`
- `send_fps`
- `receive_fps`
- `decode_fps`
- `present_fps`
- `bitrate_bps`
- `packet_loss_rate`
- `rtt_ms`
- `encode_queue_ms`
- `decode_queue_ms`
- `input_to_present_ms`

## 3. 总体技术路线

### 3.1 运行时组件

```text
控制端 Remote Hub Client
        │
        ▼
统一控制面 Hub API / Session Broker / Device Registry
        │
        ├── RustDesk Adapter
        │      └── RustDesk Client
        │             └── hbbs / hbbr
        │
        └── Moonlight Adapter
               └── Moonlight Client
                      └── Sunshine Host

被控端主机
        └── Remote Hub Agent
               ├── RustDesk Host 状态和生命周期
               ├── Sunshine 状态和生命周期
               ├── 显示器会话租约
               ├── 能力探测
               ├── 本地权限状态
               └── 诊断指标
```

### 3.2 统一入口的职责

统一入口只负责：

- 用户登录。
- 设备注册和设备列表。
- 设备能力展示。
- 会话模式选择。
- 权限审批和会话确认。
- 启动与停止对应客户端。
- 统一显示连接状态、码率、FPS、延迟和错误。
- 记录会话审计。

统一入口不直接接收 RustDesk 或 Moonlight 的视频帧，不重新编码媒体，不实现第三方协议内部状态机。

### 3.3 两种会话模式

| 模式 | 协议 | 主要场景 | 第一版网络路径 |
|---|---|---|---|
| `support` | RustDesk | 办公远程、文件、剪贴板、Android 被控 | RustDesk 直连或 `hbbr` |
| `high_fps` | Sunshine/Moonlight | Windows/macOS 高刷新桌面流 | 局域网、IPv6 或 WireGuard |

## 4. 推荐仓库结构

在已有仓库基础上增加以下目录，不改变现有 `core/`、`agent/windows/`、`clients/windows/` 和 `server/signaling/` 的职责。

```text
remote-control/
├── control-plane/
│   ├── device-registry/
│   ├── session-broker/
│   ├── auth/
│   └── audit/
├── host-agent/
│   ├── common/
│   ├── process-supervisor/
│   ├── rustdesk-adapter/
│   ├── moonlight-adapter/
│   └── capability-probe/
├── desktop-shell/
│   ├── windows/
│   └── macos/
├── mobile-shell/
│   ├── android/
│   └── ios/
├── upstream/
│   ├── rustdesk/
│   ├── rustdesk-server/
│   ├── sunshine/
│   └── moonlight/
├── infra/
│   ├── rustdesk-server/
│   ├── coturn/
│   └── wireguard/
├── tools/
│   ├── network-shaper/
│   ├── frame-metrics/
│   └── permission-checker/
└── tests/
    ├── adapters/
    ├── integration/
    ├── platform/
    └── performance/
```

上游代码必须固定到 release 或 commit。每个本地补丁都要有说明文件，记录上游版本、修改原因、影响范围和回移上游的可能性。

## 5. 统一数据模型

### 5.1 DeviceRecord

```json
{
  "device_id": "hub-device-001",
  "name": "实验室工作站",
  "platform": "windows",
  "agent_version": "0.1.0",
  "rustdesk": {
    "peer_id": "rustdesk-peer-id",
    "online": true
  },
  "sunshine": {
    "host_id": "sunshine-host-id",
    "paired": true,
    "running": true
  },
  "capabilities": {
    "host_modes": ["support", "high_fps"],
    "controller_modes": ["support", "high_fps"],
    "codecs": ["h264", "hevc", "av1"],
    "max_width": 3840,
    "max_height": 2160,
    "max_fps": 144,
    "hdr": true,
    "displays": []
  },
  "network": {
    "lan": true,
    "ipv4": true,
    "ipv6": true,
    "wireguard": false
  }
}
```

`device_id` 是产品级身份。RustDesk Peer ID 和 Sunshine Host ID 只作为底层协议映射，不能互相替代。

### 5.2 SessionRecord

```json
{
  "session_id": "session-001",
  "device_id": "hub-device-001",
  "controller_device_id": "hub-controller-001",
  "mode": "support",
  "state": "awaiting_target_confirmation",
  "requested_display_id": "display-1",
  "requested_resolution": "1920x1080",
  "requested_fps": 60,
  "requested_bitrate_bps": 12000000,
  "permissions": {
    "view": true,
    "input": true,
    "clipboard": false,
    "file_transfer": false,
    "terminal": false,
    "reboot": false
  },
  "adapter": "rustdesk",
  "created_at": "2026-11-26T00:00:00Z",
  "expires_at": "2026-11-26T00:10:00Z"
}
```

### 5.3 Adapter 接口

RustDesk Adapter 和 Moonlight Adapter 都实现相同的产品级接口：

```text
probe(device_id)
get_capabilities(device_id)
prepare_session(session_id)
request_target_confirmation(session_id)
start_session(session_id)
get_session_status(session_id)
get_session_stats(session_id)
stop_session(session_id)
health_check(device_id)
```

适配器内部可以使用命令行、深链接、配置文件或本地 IPC。适配器不能把上游项目的内部对象暴露给统一控制面。

## 6. Host Agent 设计

Host Agent 是主机上的本地生命周期控制器。

### 6.1 Host Agent 负责

- 启动、停止和检查 RustDesk Host。
- 启动、停止和检查 Sunshine。
- 读取 RustDesk Peer ID 和 Sunshine Host ID。
- 探测 GPU、显示器、刷新率、编码器和系统权限。
- 管理显示器会话租约。
- 生成一次性配对信息。
- 汇报进程状态和诊断指标。
- 清理崩溃后残留进程和输入状态。

### 6.2 Host Agent 不负责

- 重新实现 RustDesk 媒体协议。
- 重新实现 GameStream 协议。
- 截屏后再转发到统一控制面。
- 将用户密码写入日志或中心数据库。
- 绕过系统权限、DRM、Root 或越狱限制。

### 6.3 显示器会话租约

两个完整项目可以同时安装，但默认不允许两个会话同时控制同一显示器。

```text
capture_lease
├── lease_id
├── display_id
├── owner_session_id
├── mode
├── acquired_at
├── expires_at
└── released_at
```

租约规则：

1. 创建会话时申请租约。
2. 目标端确认后才能成为租约持有者。
3. 会话结束、超时、权限撤回或 Agent 崩溃时释放租约。
4. 已有会话持有租约时，第二个会话返回 `display_busy`。
5. 多显示器并发进入后续版本，不在首版实现。

## 7. 分阶段开发流程

## D0 现状审计和上游固定

### 目标

确认现有仓库、工具链和上游依赖，避免 AI 代理从零重建已有功能。

### AI 执行步骤

1. 执行本报告第 1 节的现状检查命令。
2. 阅读 `docs/STATUS.md`、`docs/roadmap.md`、`docs/architecture.md`、`docs/requirements.md`、`docs/protocol.md` 和 `docs/testing.md`。
3. 检查 CMake 是否已经包含新增模块。
4. 检查 Git 工作树是否有未提交修改。
5. 确认 RustDesk、Server OSS、Sunshine 和 Moonlight 的目标版本。
6. 创建 `upstream/README.md`，记录项目 URL、commit、许可证、构建方式和本地补丁列表。
7. 创建 `docs/dual-stack-decision-log.md`，记录本次融合采用侧车进程和适配器的决定。

### 验收

- 没有覆盖现有源代码。
- 上游项目版本固定且可重复取得。
- 每个上游项目的许可证、构建依赖和平台范围已有记录。
- 报告中所有“已完成”描述都有命令或文件证据。

### AI 提示词

```text
先只做仓库审计，不写业务代码。读取当前状态、路线、协议、架构和测试文档，检查 Git 工作树和构建入口。输出已有能力、待完成能力、冲突文件和上游依赖清单。只有在审计结果写入 docs/dual-stack-decision-log.md 后才允许进入下一步。
```

## D1 建立上游依赖和许可证边界

### 目标

让上游项目可以独立构建、测试和升级，统一项目只通过适配器调用。

### AI 执行步骤

1. 在 `upstream/` 中使用 Git submodule、固定源码归档或固定二进制清单。
2. 为 RustDesk Client、RustDesk Server OSS、Sunshine 和 Moonlight 分别保存版本信息。
3. 为每个上游项目保存许可证和 NOTICE 文件。
4. 记录构建所需的 Windows SDK、Xcode、Android SDK、Qt、FFmpeg、CMake、Go 和 Rust 版本。
5. 不在这一阶段修改上游核心协议。
6. 增加 `scripts/check_upstream_versions.py`，检查版本清单和工作树是否一致。
7. 增加 CI 任务，先验证版本文件和许可证文件存在。

### 验收

- 可以从干净工作树取得完全相同的上游版本。
- 版本检查失败时 CI 退出非零。
- 所有分发包都能关联对应许可证和源码地址。
- AGPL-3.0 与 GPL-3.0 的组合方式已经进入许可证审查记录。

### 许可证提醒

RustDesk 和 Server OSS 使用 AGPL-3.0。Sunshine 和 Moonlight 使用 GPL-3.0。独立进程降低代码耦合，但不自动免除分发、署名、许可证和网络交互源码义务。商业发行前必须让有权限的人员审查最终分发方式。

## D2 实现 Device Registry 和 Capability Probe

### 目标

统一设备目录，不把任何一个上游项目的 ID 当作产品级设备身份。

### AI 执行步骤

1. 在 `control-plane/device-registry/` 增加设备注册、查询、心跳和撤销接口。
2. 在 `host-agent/capability-probe/` 增加平台、系统版本、CPU、GPU、显示器、刷新率、编码器和权限探测。
3. 增加 RustDesk Peer ID 读取适配器。
4. 增加 Sunshine Host ID 和运行状态读取适配器。
5. 统一输出 `DeviceRecord`。
6. 对能力值采用明确的 unknown 状态，不把未探测值填写成支持。
7. 记录设备版本和能力探测时间。

### 推荐接口

```text
POST /v1/devices/register
POST /v1/devices/{device_id}/heartbeat
GET  /v1/devices
GET  /v1/devices/{device_id}
GET  /v1/devices/{device_id}/capabilities
POST /v1/devices/{device_id}/revoke
```

### 验收

- Windows 主机可以注册并显示两个底层协议状态。
- RustDesk 在线而 Sunshine 离线时，`support` 可用，`high_fps` 不可用。
- 没有 GPU 硬件编码时，能力结果显示软件回退或不支持。
- 设备撤销后，新的会话创建请求被拒绝。

## D3 实现 Host Agent、进程监督和显示器租约

### 目标

在 Windows/macOS 主机上安全管理两个完整项目。

### AI 执行步骤

1. 在 `host-agent/process-supervisor/` 实现子进程启动、停止、重启、退出码和日志摘要。
2. 在 `host-agent/rustdesk-adapter/` 实现 RustDesk Host 状态读取和启动参数封装。
3. 在 `host-agent/moonlight-adapter/` 实现 Sunshine 状态读取、配置检查和启动参数封装。
4. 在 `host-agent/common/` 实现本地 IPC 和 capability token 验证。
5. 实现 `capture_lease` 的申请、续期、释放和超时清理。
6. 增加进程崩溃模拟测试。
7. 增加 Agent 重启后状态重建测试。

### 安全要求

- UI 进程不能直接使用管理员权限启动任意命令。
- 子进程参数必须使用结构化参数数组，不能直接拼接用户输入到 shell 字符串。
- 会话令牌使用一次性、短时有效和能力绑定的设计。
- 私钥、密码、配对 PIN 和完整令牌不得写入日志。

### 验收

- 两个服务都能被启动、停止和检查。
- Sunshine 正在占用显示器时，RustDesk 会话返回 `display_busy`。
- Sunshine 进程崩溃后，Agent 记录失败原因并可按策略重启。
- Agent 重启后不产生重复的 RustDesk 或 Sunshine 进程。

## D4 实现 RustDesk Adapter 和通用远程协助路径

### 目标

统一控制台可以发起 RustDesk 普通远程协助，媒体仍由 RustDesk 自己传输。

### AI 执行步骤

1. 实现 `prepare_session(session_id)`。
2. 验证目标设备在线、具备 `support` 能力且没有显示器租约冲突。
3. 请求目标端确认。
4. 目标端确认后获取临时会话信息。
5. 通过锁定版本支持的 CLI、深链接或本地 IPC 启动 RustDesk Controller。
6. 读取 RustDesk 进程退出状态和会话结束状态。
7. 将状态映射为统一状态机：`new`、`preparing`、`awaiting_confirmation`、`active`、`ending`、`ended`、`failed`。
8. 在统一控制面记录协议、设备、路径、开始时间、结束时间和错误摘要。

### 不允许的做法

- 不从屏幕截图重新转发 RustDesk 画面。
- 不在统一控制面保存长期 RustDesk 密码。
- 不用 GUI 点击坐标自动化作为正式控制接口。
- 不把某个临时版本的内部文件格式当作公开 API。

### 验收

- 统一控制台可以发起、确认、结束和重连 RustDesk 会话。
- RustDesk 直连失败后能使用 `hbbr`，并能显示当前路径。
- 统一控制台异常退出不破坏正在运行的 RustDesk 会话。
- RustDesk 客户端退出后，统一会话进入 `ended` 或 `failed`，不会永久停留在 `active`。

## D5 实现 Sunshine/Moonlight 高刷新路径

### 目标

统一控制台可以为支持的 Windows/macOS 主机启动 Sunshine/Moonlight 高刷新会话。

### AI 执行步骤

1. 检查 Sunshine 是否运行、显示器是否在线、GPU 是否有硬件编码器。
2. 检查显示器实际支持的分辨率和刷新率。
3. 申请 `high_fps` 显示器租约。
4. 生成一次性 Moonlight 配对信息，不把永久 PIN 保存到中心数据库。
5. 通过稳定的启动入口启动 Moonlight。
6. 先支持局域网、IPv6 和 WireGuard 网络。
7. 记录 Host ID、分辨率、FPS、编码器和连接路径。
8. 退出 Moonlight 后释放租约。
9. 增加 1080p/60、1080p/120 和 1080p/144 三组测试配置。

### 公网路径顺序

```text
局域网直连
  → IPv6 直连
  → UPnP 或手动端口配置
  → WireGuard/Tailscale 虚拟网络
  → 后续评估 Moonlight 兼容中继
```

第一版不能把 Moonlight 媒体流发送到 `hbbr`。Moonlight 官方部署文档主要围绕端口转发和虚拟网络路径展开。[Moonlight Setup Guide](https://github.com/moonlight-stream/moonlight-docs/wiki/Setup-Guide)

### 验收

- Windows/macOS 主机在局域网中能以 Moonlight 客户端连接 Sunshine。
- 统一控制台能显示当前高刷会话的 Host ID、FPS、码率和连接路径。
- 1080p/120 连续运行 10 分钟无持续性冻结。
- 具备 144 Hz 显示器和兼容编码器时，可以进入 144 Hz 测试配置。
- 不具备硬件编码器时，控制台明确显示不支持或软件回退。

## D6 实现统一 Session Broker 和控制台

### 目标

用户只看到一个设备列表和一个连接入口，底层模式由能力协商决定。

### 推荐接口

```text
GET  /v1/devices
GET  /v1/devices/{device_id}/capabilities
POST /v1/sessions
POST /v1/sessions/{session_id}/prepare
POST /v1/sessions/{session_id}/approve
POST /v1/sessions/{session_id}/start
POST /v1/sessions/{session_id}/stop
GET  /v1/sessions/{session_id}
GET  /v1/sessions/{session_id}/stats
```

### 会话选择逻辑

```text
用户点击连接
  │
  ├─ 用户指定普通远程协助
  │    └─ RustDesk Adapter
  │
  ├─ 用户指定高刷新
  │    ├─ 目标支持 Sunshine
  │    ├─ 网络支持当前路径
  │    └─ Moonlight Adapter
  │
  └─ 目标不支持请求模式
       └─ 返回可用模式和原因
```

### 控制台展示

设备卡片至少显示：

- 在线状态。
- 操作系统和版本。
- 屏幕分辨率和刷新率。
- RustDesk 是否可用。
- Sunshine 是否可用。
- 支持的编码器。
- 当前是否被其他会话占用。
- 当前网络路径。
- 最近一次权限错误。

### 验收

- 用户不需要手动打开两个项目来选择设备。
- 普通远程协助和高刷新模式显示不同的能力条件。
- 目标不满足高刷时，控制台显示具体原因，例如显示器不支持、编码器不可用或网络路径不满足。
- 会话停止后底层客户端、Agent 状态和设备租约保持一致。

## D7 移动端集成

### Android 控制端

- 可以先把 Moonlight Android 和 RustDesk Android 作为外部客户端启动。
- 统一控制台保存协议模式和目标设备映射。
- 第二阶段再把 Moonlight Android 的核心代码接入统一移动客户端。
- 控制器需要处理屏幕旋转、触控映射、软键盘、外接键盘和前后台切换。

### Android 被控端

- 使用 MediaProjection 获取画面。
- 使用前台服务保持屏幕共享状态。
- 使用 AccessibilityService 处理触控和系统级动作。
- 每次屏幕采集授权和辅助功能状态都要在控制台展示。
- 对厂商后台限制、电池优化和重启后的授权状态分别测试。

### iOS 控制端

- 首阶段支持控制 Windows、macOS 和 Android。
- 控制器使用原生视频解码和 Metal 渲染。
- 处理横竖屏、键盘、触控、鼠标和前后台恢复。

### iOS 被控端

- 首阶段只验证屏幕共享和查看。
- 系统级远程触控不写入普通 App 的完成标准。
- FaceTime 远程控制和 iPhone Mirroring 作为系统替代路径记录在产品说明中，不纳入统一第三方协议。

### 验收

- Android 和 iOS 控制端可以从统一设备列表进入 RustDesk 模式。
- Android 控制端在目标支持 Sunshine 时可以进入高刷新模式，具体 FPS 以目标显示器和客户端能力为准。
- Android 被控端的授权撤回会立即停止会话。
- iOS 被控端能力不会被错误展示为通用全量远程控制。

## D8 公网、部署和运维

### 服务部署

```text
hub-api
hub-db
hub-cache
hbbs
hbbr
coturn
wireguard
reverse-proxy
monitoring
```

RustDesk 普通模式使用 `hbbs/hbbr`。高刷新模式第一版使用 WireGuard 或其他虚拟网络。coturn 用于统一 WebRTC 媒体链路和控制链路的后续自研部分，不用于强行承载 Moonlight 原生流。

### 服务器安全

- 管理接口不直接暴露到公网。
- `hbbs`、`hbbr`、Hub API 和 TURN 使用独立端口和访问控制。
- 中继节点使用带宽限制、连接数限制和 IP 限流。
- 设备公钥、服务器公钥和会话令牌分开管理。
- 中继日志不记录屏幕内容、输入内容或文件内容。
- 每次发布记录镜像摘要、上游版本和配置变更。

### 监控指标

- 在线设备数。
- 活跃会话数。
- RustDesk 直连和 Relay 比例。
- Sunshine/Moonlight 直连和 WireGuard 比例。
- TURN 使用量。
- 中继入站和出站流量。
- P50/P95 会话建立时间。
- P50/P95 输入延迟。
- 高刷新模式实际显示 FPS。
- 会话异常结束比例。

## 8. 测试矩阵

### 8.1 功能测试

- [ ] 统一登录和设备绑定。
- [ ] 设备撤销。
- [ ] RustDesk 普通会话。
- [ ] RustDesk Relay 会话。
- [ ] Sunshine/Moonlight 局域网会话。
- [ ] Sunshine/Moonlight WireGuard 会话。
- [ ] 显示器租约冲突。
- [ ] Agent 崩溃恢复。
- [ ] 会话结束清理。
- [ ] RustDesk 与 Sunshine 同时安装。
- [ ] 两个协议分别升级。

### 8.2 网络测试

| 场景 | RTT | 丢包 | 带宽 | 目标 |
|---|---:|---:|---:|---|
| 局域网 | 1–10 ms | 小于 0.1% | 100 Mbps 以上 | 普通和高刷新 |
| 普通宽带 | 20–60 ms | 0.5% | 30 Mbps | RustDesk 稳定传输 |
| 移动网络 | 40–120 ms | 1%–3% | 5–30 Mbps | 自适应和重连 |
| 严重弱网 | 100 ms 以上 | 3% 以上 | 1–5 Mbps | 控制通道保持可用 |

### 8.3 高刷新测试

每个组合记录：

- 主机操作系统、版本、CPU、GPU、驱动。
- 源显示器分辨率和刷新率。
- 编码器、编码格式、码率和 GOP。
- 控制端设备和显示刷新率。
- 网络类型、RTT、丢包、抖动和路径。
- 采集、编码、发送、接收、解码、显示各阶段 FPS。
- 输入到显示延迟和 P95 帧间隔。

建议第一版高刷验收条件：

- 源和目标都具备 144 Hz 能力。
- 1080p。
- 码率 30 Mbps。
- 连续运行 60 秒。
- 平均显示帧率达到 135 fps。
- P95 帧间隔不高于 9 ms。
- 输入到显示延迟小于 40 ms。

## 9. AI 代理执行规则

每次 AI 开发任务都必须遵循以下顺序：

1. 读取当前状态、路线、协议和测试文档。
2. 检查工作树和最近提交。
3. 明确本任务涉及的文件和不涉及的文件。
4. 先写测试或验证入口，再写实现。
5. 只完成一个阶段内的最小任务。
6. 运行与本次修改相关的验证命令。
7. 记录实际结果和已知限制。
8. 提交一个可回滚的小 commit。
9. 不自动进入下一阶段。

### 固定 AI 任务模板

```text
任务阶段：<D0-D8>
任务目标：<一句话>
允许修改：<文件或目录列表>
禁止修改：<文件或目录列表>
已有前置条件：<验证命令和结果>
实现要求：
1. 先检查现有代码和接口
2. 先写或补充测试
3. 实现最小功能
4. 运行指定验证命令
5. 记录实际结果、失败原因和未完成项
6. 提交一个小 commit
完成标准：<可观察验收条件>
```

### AI 不得做的事

- 不得把文档中的规划写成已验证功能。
- 不得为了通过测试删除测试或放宽断言。
- 不得在没有设备证据时宣称 144 Hz、30 Mbps 或互联网连接通过。
- 不得直接修改第三方项目核心协议来绕过适配器设计。
- 不得把 RustDesk Relay 当作 Moonlight Relay。
- 不得把 iOS 系统级远程触控写成普通 App 已实现能力。
- 不得把密码、密钥、令牌写入日志、测试输出或 Git 历史。
- 不得在工作树存在外部修改时重置或覆盖文件。

## 10. 阶段门禁

### Phase 1 进入 D0 的条件

- 当前 Phase 1 状态已记录。
- Windows 适配器 CI 编译证据可追溯。
- 核心测试和文档验证通过。
- 未将真实 Windows 会话写成已完成。

### D4 完成条件

- RustDesk 统一入口会话可用。
- 普通会话直连和 Relay 路径均有证据。
- 会话结束、重连、权限撤回和进程崩溃有测试结果。

### D5 完成条件

- Sunshine/Moonlight 局域网高刷新会话可用。
- 1080p/60、1080p/120 和 1080p/144 的测试条件已记录。
- 高刷新模式没有使用 `hbbr` 作为媒体中继。

### D6 完成条件

- 用户只使用统一控制台。
- 设备能力能够解释为什么某种模式可用或不可用。
- 两套协议状态不会相互覆盖。

### D8 发布条件

- 设备矩阵和网络矩阵有真实测试证据。
- 安装包签名、许可证、NOTICE 和上游源码地址齐全。
- 密钥轮换、设备撤销、会话撤销、日志脱敏和升级回滚通过验证。
- 生产环境中继流量、并发数和成本有容量预算。

## 11. 预计研发投入

以下为工程量级估算，实际投入取决于已有团队、平台经验和测试设备。

| 阶段 | 建议时间 | 主要角色 | 估算人月 |
|---|---:|---|---:|
| D0–D1 | 2–4 周 | 技术负责人、构建工程师 | 2–4 |
| D2–D3 | 4–8 周 | 后端、系统工程师、平台工程师 | 5–9 |
| D4 | 4–6 周 | RustDesk 集成、后端、客户端 | 4–7 |
| D5 | 6–10 周 | Sunshine/Moonlight 集成、GPU/网络工程师 | 6–12 |
| D6 | 4–8 周 | 控制台、后端、客户端 | 5–9 |
| D7 | 8–12 周 | Android、iOS、平台权限工程师 | 8–14 |
| D8 | 6–10 周 | 测试、运维、安全、发布 | 6–10 |

预计双栈集成 MVP 为 36–65 人月。该估算不包含大规模 Relay 流量、商业驱动授权、长期系统兼容维护和独立安全测试。

## 12. 最终交付清单

AI 代理完成双栈集成后，必须交付：

- 统一控制台安装包。
- Windows/macOS Host Agent 安装包。
- RustDesk Server OSS 部署文件。
- Sunshine/Moonlight 版本和配置说明。
- WireGuard 或等效高刷新公网网络配置。
- 控制面 API 文档。
- 设备和会话数据模型文档。
- 适配器接口文档。
- 平台权限配置说明。
- 许可证和 NOTICE 文件。
- 测试设备矩阵。
- 网络和性能测试报告。
- 已知限制和未完成事项。
- 每个阶段的 commit、命令输出和验收记录。

## 13. 参考资料

- [RustDesk Client](https://github.com/rustdesk/rustdesk)
- [RustDesk Server OSS](https://github.com/rustdesk/rustdesk-server)
- [Sunshine](https://github.com/LizardByte/Sunshine)
- [Moonlight PC](https://github.com/moonlight-stream/moonlight-qt)
- [Moonlight Android](https://github.com/moonlight-stream/moonlight-android)
- [Moonlight iOS](https://github.com/moonlight-stream/moonlight-ios)
- [Moonlight Common](https://github.com/moonlight-stream/moonlight-common-c)
- [Moonlight Setup Guide](https://github.com/moonlight-stream/moonlight-docs/wiki/Setup-Guide)
- [Windows Desktop Duplication API](https://learn.microsoft.com/en-us/windows/win32/direct3ddxgi/desktop-dup-api)
- [Windows SendInput](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput)
- [Apple ScreenCaptureKit](https://developer.apple.com/documentation/screencapturekit)
- [Android MediaProjection](https://developer.android.com/media/grow/media-projection)
- [Android AccessibilityService](https://developer.android.com/reference/android/accessibilityservice/AccessibilityService)

