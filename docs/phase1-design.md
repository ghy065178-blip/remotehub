# Phase 1 Windows 局域网闭环设计

## 目标

在不引入账号和互联网信令的前提下，建立 Windows 到 Windows 的局域网闭环。被控端负责桌面采集、H.264 编码和输入注入，控制端负责接收、解码、渲染和输入发送。所有端到端验收必须在两台真实 Windows 设备上完成。

## 组件边界

- core/capture 定义带单调时间戳、尺寸、刷新率和脏区域的帧描述。
- core/input 定义显示器无关的归一化坐标、旋转变换和按键状态。
- core/metrics 定义采集、编码、发送、接收、解码、显示和输入延迟指标。
- agent/windows 使用 Desktop Duplication API、Media Foundation H.264 编码器和 SendInput。
- clients/windows 使用 Windows 原生解码和 GPU 渲染入口。
- core/transport 先提供局域网传输抽象，媒体实现必须明确使用的编码格式、序号、时间戳和丢包处理。

## 关键数据流

    Desktop Duplication
      -> CaptureFrame
      -> hardware H.264 encoder
      -> LAN media transport
      -> decoder
      -> native GPU presentation

    controller input
      -> normalized InputEvent
      -> LAN control transport
      -> Windows SendInput

所有链路共享 monotonic timestamp。鼠标指针可在媒体帧外单独传输。

## 安全边界

Phase 1 不加入账号和无人值守访问。目标端必须显示本机会话确认状态，确认前禁止 SendInput。重复序号、错误会话和失效能力令牌在 Agent 入口拒绝。

## 验收

- 两台 Windows 设备在同一局域网建立会话。
- 1080p/60fps 连续运行 10 分钟无持续冻结。
- 鼠标点击、拖动、键盘组合键和滚轮可复现。
- 显示器缩放、窗口尺寸和分辨率变化触发重新协商。
- 记录采集、编码、发送、接收、解码、显示帧率、码率和输入到显示延迟。
- GitHub Actions 只验证 Windows 编译和设备无关单元测试，不能替代真实设备验收。

