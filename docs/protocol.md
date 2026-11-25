# Protocol 0.1

## Protocol version

当前协议版本为 0.1。协议字段和错误码在后续版本中只能通过显式版本协商变更。

## Message directions

- controller → agent：会话请求、确认后的输入事件、剪贴板和文件控制消息。
- agent → controller：设备能力、会话状态、权限状态、指标摘要和错误。
- server ↔ endpoint：设备注册、配对、会话协商、ICE 候选和令牌状态。

Phase 0 只实现输入事件结构、校验和会话状态迁移。以上方向不代表服务端功能已经实现。

## Transport channels

| 通道 | 顺序与可靠性 | Phase 0 约定 |
|---|---|---|
| 控制可靠通道 | 有序、可靠 DataChannel | 会话命令、键盘按键、鼠标按钮、触控开始结束、剪贴板和文件元数据 |
| 指针低延迟通道 | 无序、有限重传 DataChannel | 鼠标移动、触控移动和滚轮移动 |
| 媒体通道 | RTP/DTLS-SRTP | Phase 0 只冻结方向和指标字段，不传输媒体 |

## Field types

InputEvent 的字段类型和边界如下。

| 字段 | 类型 | 约束 |
|---|---|---|
| session_id | string | 非空，会话范围内稳定 |
| sequence | uint64 | 从 1 开始，单调递增 |
| timestamp_monotonic_ms | uint64 | 单调时钟毫秒值 |
| display_id | string | 非空，目标显示器标识 |
| event_type | enum string | pointer_move、pointer_button、wheel、key_down、key_up、touch_start、touch_move、touch_end |
| normalized_x | float64 | 0.0 到 1.0 |
| normalized_y | float64 | 0.0 到 1.0 |
| pointer_id | uint32 | 平台指针或触控标识 |
| button_or_key_code | int32 | 平台无关的按钮或键码 |
| modifiers | uint32 | 修饰键位掩码 |
| orientation | enum string | deg0、deg90、deg180、deg270 |
| capability_token | string | 非空，会话能力令牌 |

C++ 核心库使用同名字段和同样的类型范围。

## JSON example

下面的对象是 C++ 核心库对一个指针移动事件的规范化编码。

    {"session_id":"session-01","sequence":1,"timestamp_monotonic_ms":1000,"display_id":"display-1","event_type":"pointer_move","normalized_x":0.25,"normalized_y":0.75,"pointer_id":7,"button_or_key_code":0,"modifiers":3,"orientation":"deg0","capability_token":"token"}

对象字段采用固定顺序。字符串只允许 JSON 转义形式。未知字段、重复字段、缺失字段、错误类型、非法枚举和尾随内容都必须拒绝。

## Session state machine

允许的状态迁移只有：

    New → Pairing
    Pairing → AwaitingTargetConfirmation
    AwaitingTargetConfirmation → Active
    Active → Ending
    Ending → Ended

目标端确认前，控制端的输入事件不会生效。Ended 状态不能重新进入 Active。Phase 0 的 can_transition 函数只判断迁移是否允许，不保存会话实例。

## Sequence rules

- 每个 session_id 的第一个事件 sequence 必须为 1。
- 同一会话后续事件序号必须严格递增。
- 目标端拒绝重复序号和跨会话序号。
- timestamp_monotonic_ms 使用目标端可比较的单调时钟。
- 核心校验拒绝比当前时间晚超过 1000 ms 的事件。
- 会话结束、权限撤回、设备撤销或能力令牌失效后，输入事件必须被拒绝。

## Capability negotiation

后续能力消息至少需要表达协议版本、设备角色、显示器标识、分辨率、刷新率、音频能力、H.264 编码能力、输入能力和权限状态。能力协商未完成时，不得开始媒体或输入通道。

## Error codes

| 错误码 | 含义 | 处理 |
|---|---|---|
| invalid_message | 消息结构、字段或 JSON 无效 | 丢弃消息并记录摘要 |
| invalid_session | 会话不存在或会话标识不匹配 | 拒绝消息 |
| invalid_sequence | 序号为零、重复或不单调 | 拒绝消息并结束输入通道 |
| expired_timestamp | 时间戳过期或超出未来窗口 | 拒绝消息 |
| missing_capability | 缺少能力令牌 | 拒绝输入 |
| invalid_state | 当前会话状态不允许该操作 | 拒绝操作 |
| permission_denied | 平台权限未授予或已撤回 | 停止输入并提示恢复步骤 |
| internal_error | 无法分类的内部失败 | 停止受影响通道并记录关联 ID |

## Phase 0 limits

协议文件和 C++ 核心库没有实现密码学、令牌签发、设备注册、ICE、媒体、权限 API、平台输入映射或重放状态存储。它们将在后续阶段按路线实现并分别验证。

