# 统一数据模型规范 (Data Model)

所有数据模型定义位于 [`pkg/model`](../../pkg/model/types.go)，与报告 §5 及 §2.3 保持一致。

## 1. 三态字段 (`Tri`)

能力与安装探测禁止把未知状态伪造为支持，统一使用三态字符串：
- `"yes"`：已明确确认支持/已安装
- `"no"`：已明确确认不支持/未安装
- `"unknown"`：探测失败、未配置或当前平台无法确定

## 2. `DeviceRecord`

`device_id` 为产品级身份；`rustdesk.peer_id` 与 `sunshine.host_id` 仅作为底层适配器映射，互不替代。

关键字段：
- `device_id`, `name`, `platform` (`windows` | `macos` | `linux` | `android` | `ios`), `os_version`, `agent_version`
- `revoked` (bool), `last_heartbeat` (RFC3339), `online` (bool，心跳 30s 内有效)
- `rustdesk`: `{installed, peer_id, online, version}`
- `sunshine`: `{installed, host_id, running, paired, paired_clients, streaming, version}`
- `capabilities`: `{host_modes, controller_modes, codecs, hardware_encoder, encoder_name, max_width, max_height, max_fps (0=unknown), hdr, displays[], probed_at, probe_errors[]}`
- `network`: `{lan, ipv4, ipv6, wireguard, addresses[{ip, kind}]}`
- `leases`: 当前活跃 `Lease` 列表
- `modes`: 由 `EvaluateModes` 实时计算的 `support` 与 `high_fps` 可用性及 `reasons`/`warnings`

## 3. `SessionRecord` 与状态机

```text
new ──▶ preparing ──▶ awaiting_target_confirmation ──▶ approved ──▶ active ──▶ ending ──▶ ended
 │          │                     │                       │           │           │
 └──────────┴─────────────────────┴───────────────────────┴───────────┴───────────┴──▶ failed
```

说明：
- 相比报告 §5.2，本实现在 `awaiting_target_confirmation` 与 `active` 之间显式增加 `approved` 状态，用于隔离“目标端授权”与“控制端拉起客户端/兑换一次性 ticket”的异步窗口。
- 任一终态（`ended` / `failed`）不可迁移回 `active`；非法转移统一返回 `invalid_transition`。
- 超时清理（`Sweep`）：`preparing` > 30s → `agent_unreachable`；`awaiting_target_confirmation` > 120s → `confirmation_timeout`；`approved` > 60s → `start_timeout`；`active` > 30s 无 keepalive → `keepalive_lost`；`ending` > 15s 未收到释放 ack → `ended`（标记 `lease_release_unconfirmed`）。

## 4. `SessionStats`（12 项高刷口径指标）

对应报告 §2.3，所有数值指标类型为 `*float64`，未采集到时序列化为 `null`（UI 展示为“未知”）：
- `capture_fps`, `encode_fps`, `send_fps`, `receive_fps`, `decode_fps`, `present_fps`
- `bitrate_bps`, `packet_loss_rate`, `rtt_ms`, `encode_queue_ms`, `decode_queue_ms`, `input_to_present_ms`
- 进程与路径状态：`client_state`, `pid`, `exit_code`, `network_path`

## 5. `Lease` (`capture_lease`)

`{lease_id, display_id, owner_session_id, mode, state ("pending"|"held"|"released"), acquired_at, expires_at, released_at}`。首版每台主机同时仅允许一个活跃捕获租约（多显示器并发进入后续版本），冲突或 Sunshine 正在串流时返回 `display_busy`。

## 6. 标准错误码 (`pkg/model/errors.go`)

`device_not_found`, `device_revoked`, `device_offline`, `mode_unavailable`, `display_busy`, `target_denied`, `confirmation_timeout`, `agent_unreachable`, `start_timeout`, `keepalive_lost`, `invalid_transition`, `ticket_used`, `unauthorized`, `forbidden`, `upstream_not_installed`, `upstream_not_running`, `pairing_failed`, `no_direct_path`, `display_refresh_insufficient`, `refresh_unknown`, `encoder_unknown`, `target_revoked`, `lease_release_unconfirmed`, `invalid_request`。
