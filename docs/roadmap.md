# 跨平台远程控制软件开发规划路线

> 面向后续 AI 开发执行的主规划文档

**版本** 1.0  
**日期** 2026-11-25  
**项目状态** 绿色项目规划，当前工作区没有现有代码、文档和 Git 仓库  
**交付格式** Markdown  
**执行方式** 后续 AI 以本文件为主计划，按阶段完成、验证并记录结果

---

## 1. 目标与范围

### 1.1 产品目标

构建一套跨平台远程控制软件，支持用户在异地查看和操作经过授权的设备。产品覆盖桌面端、移动控制端、屏幕传输、音频、输入控制、文件传输、剪贴板和会话安全。

首要目标是形成稳定的 Windows 和 macOS 桌面被控端，再加入 Android 被控端和 iOS、Android 移动控制端。144Hz 高刷和高质量传输作为第二阶段性能目标，建立在稳定的 1080p/60fps 闭环之上。

### 1.2 平台范围

| 平台 | 控制端 | 被控端 | 规划结论 |
|---|---|---|---|
| Windows | 支持 | 支持 | MVP 完整支持 |
| macOS | 支持 | 支持 | MVP 完整支持，需用户授予系统权限 |
| Android | 支持 | 支持 | 分阶段支持，需处理 MediaProjection、AccessibilityService 和厂商差异 |
| iOS/iPadOS | 支持 | 屏幕共享和有限交互 | 系统级远程触控进入独立可行性评估 |

### 1.3 MVP 功能范围

- 设备注册、登录和设备绑定
- 一次性配对码和用户确认
- 局域网直连
- 互联网点对点连接
- TURN 中继备用路径
- 屏幕共享
- 鼠标、键盘、触控和滚轮
- 音频传输
- 剪贴板文本同步
- 文件传输
- 分辨率和帧率协商
- 断线重连
- 会话开始、结束和权限日志
- 基础诊断指标

### 1.4 明确的产品边界

- iOS 被控端的第一阶段能力定义为屏幕共享、查看和有限应用内交互。
- 系统级 iOS 触控注入需要受管设备、专用硬件或其他经验证的系统能力，单独作为可行性项目处理。
- MVP 需要用户明确确认每次远程控制会话，后台无人值守访问进入后续安全评估。
- 受 DRM 或安全桌面保护的内容遵循操作系统的捕获和输入限制。
- 项目不包含越狱、Root、绕过系统安全策略或绕过受保护内容机制的实现。

---

## 2. 假设、指标与验收目标

### 2.1 关键假设

- 本规划把“30M”解释为 30 Mbps。
- 如果“30M”表示 30 MB/s，则对应约 240 Mbps，网络和中继成本需要按 8 倍重新估算。
- “原画”在产品指标中定义为源分辨率、高画质和可接受的文字清晰度。严格无压缩原始像素流需要远高于 30 Mbps 的带宽。
- 144Hz 只在源显示器、采集 API、编码器、网络、解码器和目标显示器共同满足条件时成立。
- 当前没有现成代码库，因此所有目录和模块均按绿色项目设计。

### 2.2 功能验收目标

| 指标 | 第一阶段目标 | 高性能阶段目标 |
|---|---|---|
| 会话连接 | 局域网和互联网均可建立会话 | 网络切换后可自动恢复 |
| 视频 | 1080p/60fps 稳定传输 | 1080p/144Hz LAN 模式 |
| 控制 | 鼠标、键盘、触控可用 | 高刷新下保持输入顺序和坐标准确 |
| 音频 | 双方可验证播放 | 音频和视频时钟偏差可观测 |
| 码率 | 自适应到网络能力 | 30 Mbps 模式在强网络下稳定运行 |
| 延迟 | 局域网输入到显示目标小于 50 ms | 局域网目标小于 40 ms，互联网以实测 RTT 为准 |
| 重连 | 断线后提示并可恢复 | 网络类型切换后自动协商新路径 |
| 安全 | 配对、会话确认、加密 | 密钥轮换、能力令牌和审计日志 |

### 2.3 高刷模式的建议验收

在源设备和目标设备都支持 144Hz、两端位于同一局域网、码率设置为 30 Mbps 的条件下，连续运行 60 秒，记录采集帧率、编码帧率、接收帧率、解码帧率、实际显示帧率、端到端延迟和丢帧率。

建议将平均显示帧率达到 135fps、P95 帧间隔不高于 9ms、输入到显示延迟小于 40ms 作为第一版高刷验收目标。该目标是工程测试门槛，平台和设备组合需要分别记录实际结果。

---

## 3. 第一性原理架构

### 3.1 四条逻辑链路

```text
控制端
  │
  ├─ 控制平面
  │    登录、设备发现、配对、会话授权、能力协商、在线状态
  │
  ├─ 媒体平面
  │    屏幕、音频、编码、传输、解码、渲染
  │
  ├─ 输入与数据平面
  │    鼠标、键盘、触控、剪贴板、文件、会话控制
  │
  └─ 诊断平面
       延迟、帧率、码率、丢包、重连、权限和错误日志
```

### 3.2 主要组件

#### 控制端客户端

负责设备列表、配对、远程画面显示、输入采集、文件和剪贴板界面。视频帧直接交给 Metal、Direct3D、Vulkan 或平台原生渲染层，避免高刷场景经过普通 UI 组件的额外拷贝。

#### 被控端 Agent

负责屏幕采集、音频采集、硬件编码、输入注入、权限状态、设备信息和会话生命周期。Agent 需要区分用户界面进程与后台会话进程，以适配 Windows 服务、macOS LaunchAgent、Android 前台服务等系统模型。

#### 信令与认证服务

负责账号、设备身份、配对码、会话协商、ICE 候选交换、权限令牌、在线状态和审计摘要。服务端只负责建立会话和中继需要的元数据，媒体是否经过中继由连接条件决定。

#### STUN/TURN 服务

负责 NAT 穿透和无法点对点连接时的中继。第一版使用 coturn，服务端记录中继流量和会话时长，用于成本统计。

#### 诊断和运维服务

负责结构化日志、客户端指标、连接失败原因、编码器能力、权限状态、崩溃信息和版本信息。

### 3.3 推荐的首版传输方案

首版使用 WebRTC 传输媒体和 DataChannel 控制消息。媒体采用 RTP/DTLS-SRTP，控制消息采用两个 DataChannel。

| 通道 | 配置 | 内容 |
|---|---|---|
| 控制可靠通道 | 有序、可靠 | 会话命令、键盘按键、鼠标按钮、触控开始结束、剪贴板、文件元数据 |
| 指针低延迟通道 | 无序、有限重传 | 鼠标移动、触控移动、滚轮移动 |
| 媒体通道 | 视频和音频 | 屏幕帧、音频帧、同步时间戳 |

WebRTC 官方文档提供实时音视频和 DataChannel 能力，适合先完成跨网络闭环。后续若高刷桌面模式对传输调度、分块编码或无损文字区域有更高要求，再评估自定义 QUIC 或 RTP 扩展。[WebRTC 官方介绍](https://webrtc.org/)、[WebRTC DataChannel](https://webrtc.org/getting-started/data-channels)

### 3.4 核心数据模型

所有输入事件统一使用目标设备无关的坐标和键值模型。

```text
InputEvent
  session_id
  sequence
  timestamp_monotonic
  display_id
  event_type
  normalized_x       0.0 到 1.0
  normalized_y       0.0 到 1.0
  pointer_id
  button_or_key_code
  modifiers
  orientation
  capability_token
```

服务端和 Agent 需要验证会话标识、序号、时间戳、能力令牌和当前权限状态。目标平台适配器负责把统一事件转换为 Windows、macOS 或 Android 的原生输入事件。

### 3.5 视频处理链路

```text
平台采集
  → 色彩和尺寸转换
  → dirty region 与移动区域分析
  → GPU 纹理或零拷贝表面
  → 硬件编码
  → WebRTC 码率和拥塞控制
  → 接收端硬件解码
  → GPU 渲染
  → 鼠标指针和状态叠加
```

鼠标指针建议单独传输和渲染，减少指针移动对视频编码的影响。办公桌面和视频游戏可以使用不同编码配置。办公桌面优先文字清晰度和脏区域处理，游戏模式优先帧率和低延迟。

---

## 4. 平台适配计划

### 4.1 Windows

- 屏幕采集使用 Desktop Duplication API。
- 优先处理 dirty rectangles、move rectangles、鼠标指针和显示器变化。
- 输入使用 SendInput，并记录 UIPI、管理员权限和安全桌面错误。
- 编码使用 Media Foundation 或 GPU 厂商硬件编码路径。
- Agent 采用用户会话进程加服务进程的结构，分别承担桌面交互和生命周期管理。
- 验证 UAC、锁屏、显示器拔插、睡眠唤醒、多显示器、缩放比例和远程会话。

Windows Desktop Duplication API 提供逐帧桌面更新和区域元数据，SendInput 提供键盘和鼠标事件合成。两者的权限边界需要在真实系统中测试。[Desktop Duplication API](https://learn.microsoft.com/en-us/windows/win32/direct3ddxgi/desktop-dup-api)、[SendInput](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput)

### 4.2 macOS

- 屏幕和音频采集使用 ScreenCaptureKit。
- 第一次运行时展示屏幕录制权限说明和检查结果。
- 输入使用 Core Graphics 事件，并显示辅助功能或输入监控权限状态。
- 编码和解码优先使用 VideoToolbox。
- Agent 采用签名、安装和权限引导流程，适配 LaunchAgent 或用户会话生命周期。
- 验证多显示器、Retina 缩放、显示器刷新率、应用窗口采集、权限撤回和系统升级。

ScreenCaptureKit 支持显示器、窗口和音频流，Core Graphics 提供低级输入事件对象和事件发布接口。[macOS ScreenCaptureKit](https://developer.apple.com/documentation/screencapturekit/capturing-screen-content-in-macos)、[CGEvent](https://developer.apple.com/documentation/coregraphics/cgevent)、[CGEventPost](https://developer.apple.com/documentation/coregraphics/cgevent/post%28tap%3A%29)

### 4.3 Android

- 屏幕采集使用 MediaProjection。
- Android 14 及以上验证单应用分享和全屏分享行为。
- 触控控制使用 AccessibilityService 的 dispatchGesture。
- 屏幕采集运行在前台服务，并处理用户授权撤回。
- 编码使用 MediaCodec，并按设备记录 H.264、HEVC 和 AV1 能力。
- 验证旋转、分辨率变化、应用切换、通知遮挡、后台限制、厂商权限管控和电量消耗。

MediaProjection 需要用户授权并通过虚拟显示产生采集内容。AccessibilityService 在声明可执行手势能力后可派发手势。[MediaProjection](https://developer.android.com/media/grow/media-projection)、[AccessibilityService](https://developer.android.com/reference/android/accessibilityservice/AccessibilityService)

### 4.4 iOS/iPadOS

- 第一阶段作为控制端和查看端。
- 屏幕共享使用 ScreenCaptureKit 或 ReplayKit，按目标系统版本选择实现路径。
- 控制端需要处理前后台切换、音频会话和横竖屏变化。
- 被控端只纳入屏幕共享、查看和有限应用内交互的验证。
- 系统级远程触控建立独立技术验证，不进入普通 App Store MVP 承诺。

Apple 的公开文档覆盖屏幕流式传输、录制和应用自身的触摸处理。普通应用的系统级远程触控路径需要单独验证并接受平台审核约束。[iOS ScreenCaptureKit](https://developer.apple.com/documentation/screencapturekit/capturing-screen-content-on-ios)、[ReplayKit](https://developer.apple.com/documentation/replaykit)、[UIResponder](https://developer.apple.com/documentation/uikit/uiresponder)

---

## 5. 建议的工程目录

```text
remote-control/
├─ docs/
│  ├─ requirements.md
│  ├─ architecture.md
│  ├─ protocol.md
│  ├─ platform-matrix.md
│  ├─ security.md
│  ├─ performance.md
│  └─ testing.md
├─ core/
│  ├─ protocol/
│  ├─ session/
│  ├─ security/
│  ├─ metrics/
│  └─ transport/
├─ agent/
│  ├─ common/
│  ├─ windows/
│  ├─ macos/
│  └─ android/
├─ clients/
│  ├─ windows/
│  ├─ macos/
│  ├─ android/
│  └─ ios/
├─ server/
│  ├─ signaling/
│  ├─ auth/
│  ├─ device-registry/
│  └─ telemetry/
├─ infra/
│  ├─ coturn/
│  ├─ local-dev/
│  └─ deployment/
├─ tests/
│  ├─ unit/
│  ├─ integration/
│  ├─ platform/
│  └─ performance/
└─ tools/
   ├─ network-shaper/
   ├─ frame-metrics/
   └─ permission-checker/
```

首版建议使用 C++20 作为媒体和传输核心，原因是 libwebrtc、Windows、Apple 和 Android 的原生集成路径较成熟。macOS 和 iOS 使用 Swift 加 Objective-C++ 桥接，Android 使用 Kotlin 加 JNI，Windows 使用 C++ 原生壳层。信令服务使用 Go，数据存储使用 PostgreSQL，短期状态和限流使用 Redis，TURN 使用 coturn。

界面框架可以后置决定。高刷视频视图必须直接使用 Metal、Direct3D 或 Vulkan 等原生渲染路径，跨平台 UI 框架只承担设备列表、设置和权限引导。

---

## 6. 分阶段开发路线

### Phase 0 需求冻结与工程初始化

**目标** 建立可执行的绿色项目和第一版协议边界。

**AI 执行任务**

- [ ] 创建 Git 仓库和基础目录。
- [ ] 创建 `docs/requirements.md`，写入平台范围、MVP 功能和非目标。
- [ ] 创建 `docs/platform-matrix.md`，记录每个平台的采集、输入、权限和测试设备。
- [ ] 创建 `docs/protocol.md`，定义会话状态、设备身份、输入事件、能力协商和错误码。
- [ ] 创建 `docs/security.md`，定义配对、会话确认、密钥存储、令牌和日志要求。
- [ ] 建立跨平台构建命令和最小 CI，先验证格式检查、单元测试和服务端构建。
- [ ] 建立 `docs/decision-log.md`，记录 30 Mbps、iOS 被控端和高刷验收目标等决策。

**验收**

- 所有文档可以独立解释项目目标和限制。
- 协议文档包含版本号、消息方向、字段类型、序号规则和错误码。
- CI 能在没有真实设备时完成核心库和服务端的静态检查与单元测试。

### Phase 1 Windows 局域网闭环

**目标** 先完成一个可测量的 Windows 到 Windows 远程控制闭环。

**AI 执行任务**

- [ ] 实现 Windows 屏幕采集模块，输出时间戳、尺寸、刷新率和脏区域信息。
- [ ] 实现 H.264 硬件编码适配器，保留软件编码回退并记录实际编码器。
- [ ] 实现接收端解码和原生 GPU 渲染。
- [ ] 实现鼠标、键盘、滚轮和指针坐标映射。
- [ ] 实现本机环回或局域网媒体传输，先不加入账号系统。
- [ ] 加入帧率、帧间隔、码率、解码耗时和输入到显示延迟指标。
- [ ] 为坐标映射、按键状态和会话状态机编写单元测试。

**验收**

- 两台 Windows 设备在同一局域网可以显示和操作目标桌面。
- 1080p/60fps 连续运行 10 分钟，画面无持续性冻结。
- 鼠标点击、拖动、键盘组合键和滚轮行为可复现。
- 窗口大小、显示器缩放和分辨率变化可被检测并重新协商。

### Phase 2 信令、身份和互联网连接

**目标** 从本机或局域网实验升级为可授权的异地会话。

**AI 执行任务**

- [ ] 实现账号、设备注册和设备公钥登记。
- [ ] 实现一次性配对码和目标设备确认。
- [ ] 实现信令服务和 ICE 候选交换。
- [ ] 部署 coturn，并加入点对点、TURN 中继和失败原因记录。
- [ ] 为媒体和控制通道加入会话密钥、DTLS-SRTP 和令牌验证。
- [ ] 实现断线检测、候选重协商和手动结束会话。
- [ ] 为失效令牌、重复序号、过期会话和未经确认的输入编写测试。

**验收**

- 两个不同家庭网络可以完成配对和远程控制。
- 点对点失败后可以自动使用 TURN 中继。
- 目标端未确认会话前，控制端的输入不会生效。
- 会话结束后旧令牌无法重新注入输入。

### Phase 3 macOS 桌面端与移动控制端

**目标** 加入 macOS 被控端和 iOS、Android 控制端。

**AI 执行任务**

- [ ] 实现 macOS ScreenCaptureKit 采集适配器。
- [ ] 实现 macOS 屏幕录制权限和输入权限引导。
- [ ] 实现 Core Graphics 输入适配器。
- [ ] 实现 iOS 控制端的视频接收、触控映射、键盘和会话控制界面。
- [ ] 实现 Android 控制端的视频接收、触控映射和键盘界面。
- [ ] 加入横竖屏、Retina 缩放、多显示器和坐标系转换测试。
- [ ] 加入移动端前后台切换和网络切换测试。

**验收**

- iOS 或 Android 控制端可以控制 Windows 和 macOS 被控端。
- macOS 权限未授予时界面能显示明确状态和恢复步骤。
- 触控坐标在不同分辨率、缩放和旋转下保持准确。
- 移动端进入后台后，会话按产品规则暂停或结束，并向用户显示状态。

### Phase 4 Android 被控端

**目标** 让 Android 设备能够被 Windows、macOS、iOS 或 Android 控制端操作。

**AI 执行任务**

- [ ] 实现 MediaProjection 授权和前台服务。
- [ ] 实现 MediaCodec 编码适配器并记录设备编码能力。
- [ ] 实现 AccessibilityService 配置和 dispatchGesture 输入映射。
- [ ] 实现屏幕旋转、分辨率变化、应用切换和授权撤回处理。
- [ ] 记录不同 Android 版本和主要厂商设备的限制。
- [ ] 为权限丢失、服务被系统回收和设备休眠编写恢复测试。

**验收**

- 至少三种 Android 设备可以完成屏幕共享和点击、滑动、返回、主页等操作。
- 用户撤回屏幕捕获或辅助功能权限后，会话立即停止输入并显示原因。
- 前台服务、通知和电量消耗符合产品预期。

### Phase 5 音频、剪贴板和文件传输

**目标** 补齐远程协助的基础配套功能。

**AI 执行任务**

- [ ] 为音频定义采样率、声道、时间戳和静音策略。
- [ ] 实现文本剪贴板的单向和双向同步，并对大小和字符集进行限制。
- [ ] 实现文件元数据、分块、校验、暂停、恢复和取消。
- [ ] 将文件传输与视频通道隔离，避免大文件阻塞控制消息。
- [ ] 为权限拒绝、磁盘不足、传输中断和目标路径冲突编写测试。

**验收**

- 音频和视频可以同时运行，时钟偏差可记录。
- 剪贴板同步不会覆盖未经用户确认的敏感内容。
- 大文件传输中断后可以从上次校验通过的分块继续。
- 文件传输不会造成鼠标和键盘事件明显排队。

### Phase 6 144Hz、30 Mbps 与高画质模式

**目标** 在稳定传输基础上建立可测量的高性能模式。

**AI 执行任务**

- [ ] 为 Windows 和 macOS 建立源显示器刷新率探测。
- [ ] 让采集、编码、接收和渲染链路传递统一帧时间戳。
- [ ] 加入硬件编码器能力探测和低延迟配置。
- [ ] 加入脏区域、移动区域和静止帧跳过策略。
- [ ] 将指针、点击反馈和远程状态叠加从视频帧中分离。
- [ ] 加入 1080p/60、1080p/120、1080p/144、1440p/144 的配置档。
- [ ] 实现基于 RTT、丢包、解码队列和显示队列的自适应码率。
- [ ] 使用固定测试场景测量文字、滚动、视频、游戏和多窗口桌面。

**验收**

- 高刷模式只在源显示器和目标显示器具备相应能力时展示。
- 144Hz LAN 场景达到本报告第 2.3 节的工程验收目标。
- 网络带宽下降时，系统先降低码率或分辨率，控制通道保持可用。
- 静态文字场景和快速运动场景均有独立的质量记录。
- 报告记录硬件、驱动、操作系统、编码器和网络条件，避免只记录一个平均值。

### Phase 7 生产化与安全加固

**目标** 达到可持续测试、发布和运维的产品状态。

**AI 执行任务**

- [ ] 加入设备密钥安全存储，Windows 使用系统凭据保护，Apple 使用 Keychain，Android 使用 Keystore。
- [ ] 实现设备撤销、会话撤销、令牌过期、密钥轮换和异常登录告警。
- [ ] 对 Agent、桌面客户端和移动客户端执行签名、更新和版本回滚测试。
- [ ] 加入崩溃收集、结构化日志、指标聚合和中继流量统计。
- [ ] 完成 Windows UAC、macOS 权限、Android 权限和移动端隐私声明审查。
- [ ] 完成压力测试、弱网测试、长时间稳定性测试和资源泄漏测试。
- [ ] 对控制命令、文件传输和设备管理接口执行独立安全审查。

**验收**

- 关键组件拥有明确版本、构建产物和回滚路径。
- 会话、设备和权限日志可以追溯到设备和用户。
- 断网、睡眠、应用崩溃和权限撤回都有可预期的恢复行为。
- 远程控制、文件传输和设备管理接口通过安全测试。

### Phase 8 iOS 被控端独立可行性评估

**目标** 形成关于 iOS 系统级远程控制的证据和产品决策。

**AI 执行任务**

- [ ] 仅使用公开 API 制作屏幕共享和查看原型。
- [ ] 记录系统级输入注入、后台持续运行、锁屏状态和应用间控制的实际结果。
- [ ] 调查受管设备、MDM、专用硬件或企业场景能提供的能力。
- [ ] 将实验结果、平台要求、审核风险和用户体验写入 `docs/ios-controlled-endpoint.md`。
- [ ] 根据证据决定产品继续支持屏幕共享，或启动单独的受管设备产品线。

**验收**

- 报告明确列出公开 API 能力、实验结果和受限场景。
- 产品文案和客户端 UI 不宣称尚未验证的系统级 iOS 控制能力。

---

## 7. 测试与验证体系

### 7.1 单元测试

- 协议编码和解码
- 会话状态机
- 设备能力协商
- 坐标归一化和旋转变换
- 键盘修饰键和按键释放
- 序号、时间戳和令牌验证
- 码率策略和降级策略

### 7.2 集成测试

- 采集到编码
- 编码到解码
- WebRTC 点对点连接
- TURN 中继连接
- DataChannel 控制消息
- 音频和视频同步
- 剪贴板和文件传输
- 权限授予、拒绝和撤回

### 7.3 弱网测试

固定测试档至少包括以下组合。

| 场景 | RTT | 丢包 | 带宽 | 目标 |
|---|---:|---:|---:|---|
| 局域网 | 1–10ms | 小于 0.1% | 100 Mbps 以上 | 高刷和低延迟 |
| 普通宽带 | 20–60ms | 0.5% | 30 Mbps | 1080p 稳定传输 |
| 移动网络 | 40–120ms | 1%–3% | 5–30 Mbps | 自适应和重连 |
| 严重弱网 | 100ms 以上 | 3% 以上 | 1–5 Mbps | 控制通道保持可用 |

### 7.4 平台测试矩阵

每次发布至少记录操作系统版本、CPU、GPU、显示器分辨率、显示器刷新率、硬件编码器、网络类型、权限状态和客户端版本。实际设备矩阵在 Phase 0 的 `docs/platform-matrix.md` 中冻结。

### 7.5 指标采集

视频链路至少采集以下指标。

```text
capture_fps
encode_fps
send_fps
receive_fps
decode_fps
present_fps
bitrate_bps
packet_loss_rate
rtt_ms
encode_queue_ms
decode_queue_ms
input_to_present_ms
reconnect_count
relay_bytes
```

---

## 8. 安全设计要求

- 每台设备生成独立身份密钥，私钥保存在操作系统安全存储中。
- 配对采用一次性短码和目标端确认，短码不承担长期身份功能。
- 每次会话使用独立会话密钥，令牌具备过期时间、设备范围和能力范围。
- 控制命令包含会话标识、序号、单调时钟和能力令牌，目标端拒绝重复、过期和跨会话命令。
- 默认关闭未经用户确认的远程输入。
- 文件传输使用独立权限和独立通道，记录文件名、大小、哈希和操作结果。
- Agent 和客户端使用签名安装包和签名更新包。
- 日志记录设备、用户、会话开始结束时间、权限状态、连接路径和关键错误，不记录不必要的屏幕内容。
- 发生权限撤回、设备撤销、会话结束或身份异常时，立即停止输入注入。

---

## 9. 主要风险与应对

| 风险 | 影响 | 应对 |
|---|---|---|
| iOS 系统级控制能力不足 | 无法实现完整互相控制 | 将 iOS 被控端单独验证，首版保证 iOS 控制其他平台 |
| 144Hz 受设备链路限制 | 配置值高但实际显示帧率低 | 采集、编码、接收、解码和显示分别测量 |
| 30 Mbps 无法覆盖复杂画面 | 快速运动或细密文字出现压缩 | 使用自适应码率、脏区域、指针分离和质量档位 |
| 硬件编码器差异 | 部分设备掉帧或不支持特定编码 | 启动时探测能力，保留兼容编码和降级路径 |
| NAT 无法直连 | 会话建立失败或成本升高 | STUN 优先，TURN 备用，记录中继比例 |
| 系统权限被撤回 | 采集或输入突然停止 | 权限状态机、清晰引导和可恢复会话 |
| 中继带宽成本 | 高码率场景成本快速增长 | 优先点对点、限制高码率中继、记录流量 |
| 受保护内容 | 画面或输入受系统限制 | 遵循平台行为，明确提示用户 |
| 多端功能不一致 | 用户体验和测试复杂 | 统一核心协议，平台能力矩阵单独维护 |
| 远程控制安全事件 | 数据和设备风险 | 默认用户确认、密钥绑定、能力令牌和独立安全测试 |

---

## 10. 后续 AI 的执行规约

后续 AI 开始开发时，必须先读取本文件和 `docs/` 目录中的当前文档，再执行当前阶段任务。

- 一次只推进一个 Phase，完成验收后再进入下一个 Phase。
- 每个功能先写可复现的测试或最小验证脚本，再写实现。
- 每次修改只触及当前阶段需要的文件，避免无关重构。
- 每完成一个任务，更新 `docs/STATUS.md`，记录变更文件、测试命令、结果和已知限制。
- 每出现一个平台差异，更新 `docs/platform-matrix.md` 和 `docs/decision-log.md`。
- 每个性能结论都记录设备、系统、驱动、网络和编码器条件。
- 任何 iOS 系统级控制结论都必须来自公开文档或可重复实验。
- 没有通过当前阶段验收时，AI 应修复当前阶段问题，不能用后续功能掩盖失败。
- 完成一个可独立验证的阶段后创建 Git 提交，提交信息包含阶段编号和结果。
- 最终交付必须列出已实现功能、测试结果、平台限制、未完成决策和下一阶段入口。

建议的状态文件格式如下。

```markdown
# 当前开发状态

## 当前阶段
Phase 0

## 已完成
- 项目初始化

## 验证命令
`command here`

## 验证结果
PASS 或 FAIL，并附关键输出

## 已知限制
- 具体限制

## 下一步
- 下一项可执行任务
```

---

## 11. 开始开发前需要冻结的决策

AI 可以使用本规划中的默认值继续推进，以下决策需要在 Phase 0 写入 `docs/decision-log.md`。

1. “30M”采用 30 Mbps 还是 30 MB/s。
2. 第一版产品优先远程办公运维，还是优先高刷游戏和图形工作站。
3. MVP 是否允许无人值守访问。默认答案是每次会话需要目标端确认。
4. 首批测试设备和最低系统版本。
5. 是否接受 iOS 被控端第一阶段只提供屏幕共享和查看。
6. 是否部署自有云、私有化服务，或先使用单区域测试环境。
7. 是否纳入 HEVC 和 AV1。默认先使用 H.264，其他编码器通过能力探测加入。

---

## 12. 官方资料

- [WebRTC 官方介绍](https://webrtc.org/)
- [WebRTC DataChannel](https://webrtc.org/getting-started/data-channels)
- [Windows Desktop Duplication API](https://learn.microsoft.com/en-us/windows/win32/direct3ddxgi/desktop-dup-api)
- [Windows SendInput](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput)
- [Windows H.264 Video Encoder](https://learn.microsoft.com/en-us/windows/win32/medfound/h-264-video-encoder)
- [macOS ScreenCaptureKit](https://developer.apple.com/documentation/screencapturekit/capturing-screen-content-in-macos)
- [Apple CGEvent](https://developer.apple.com/documentation/coregraphics/cgevent)
- [Apple VideoToolbox](https://developer.apple.com/documentation/videotoolbox)
- [Android MediaProjection](https://developer.android.com/media/grow/media-projection)
- [Android AccessibilityService](https://developer.android.com/reference/android/accessibilityservice/AccessibilityService)
- [iOS ScreenCaptureKit](https://developer.apple.com/documentation/screencapturekit/capturing-screen-content-on-ios)
- [Apple ReplayKit](https://developer.apple.com/documentation/replaykit)
- [Apple UIResponder](https://developer.apple.com/documentation/uikit/uiresponder)

---

## 13. 报告结论

本项目适合按“Windows 局域网闭环、互联网安全会话、macOS 和移动控制端、Android 被控端、高刷性能、生产化安全、iOS 被控端专项验证”的顺序推进。

最重要的工程判断是，远程控制体验由采集、编码、网络、解码、渲染和输入注入共同决定。144Hz 与 30 Mbps 应以端到端实测指标验收，平台权限和 iOS 被控端能力应以官方 API 和可重复实验为依据。
