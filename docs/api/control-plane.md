# 统一控制面 API 文档 (Control-Plane HTTP API v1)

基础监听地址（默认仅本机回环）：`127.0.0.1:8780`（生产环境通过反向代理暴露 TLS 入口，管理接口不得直接暴露到公网）。

## 1. 认证与令牌体系

- **Operator Token**（控制端操作员）：通过 `hub-api user add <name>` 生成，服务端仅以 SHA-256 摘要保存在 `users.json`（`0600`），请求头携带 `Authorization: Bearer <token>`。
- **Device Token**（被控端 Agent）：通过一次性注册码（10 分钟有效）调用 `POST /v1/enroll` 签发 HMAC-SHA256 令牌（绑定 `role="agent"` 与 `device_id`）。设备被 `revoke` 后立即拒绝该令牌。
- **Capability Token**：下发给 Agent 的 `prepare_session` / `release_session` / `submit_pin` 命令携带短期签名令牌，绑定 `device_id`、`session_id` 与 `scope`。
- **One-Time Session Ticket**：`POST /v1/sessions/{id}/start` 签发一次性 ticket，仅限兑换一次，重放返回 `409 ticket_used`。

## 2. 统一错误响应结构

```json
{
  "error": "mode_unavailable",
  "detail": "upstream_not_running",
  "reasons": ["upstream_not_running"],
  "available_modes": {
    "support": {"available": true},
    "high_fps": {"available": false, "reasons": ["upstream_not_running"]}
  }
}
```

## 3. 接口清单

### 3.1 健康检查与设备注册

| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `GET /healthz` | 公开 | 返回 `{"status":"ok"}` |
| `POST /v1/enrollment-codes` | Operator | 生成 10 分钟有效的一次性设备注册码 |
| `POST /v1/enroll` | 公开（持注册码） | 使用注册码换取 `device_id` 与 `device_token` |

### 3.2 设备目录 (Device Registry)

| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `POST /v1/devices/register` | Agent | 注册设备并提交初始能力探测结果 |
| `POST /v1/devices/{device_id}/heartbeat` | Agent（仅限本人） | 30 秒 TTL 心跳，更新协议运行状态、网络地址与租约 |
| `GET /v1/devices` | Operator | 列出所有设备及实时计算后的 `online` 与 `modes` |
| `GET /v1/devices/{device_id}` | Operator | 获取单个设备详情 |
| `GET /v1/devices/{device_id}/capabilities` | Operator | 获取设备能力与模式可用性原因 |
| `POST /v1/devices/{device_id}/revoke` | Operator | 撤销设备，立即拒绝新会话与 Agent 令牌 |

### 3.3 Agent 命令长轮询

| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `GET /v1/agent/commands?wait=25s` | Agent | 长轮询待执行命令（`prepare_session` / `release_session` / `submit_pin`） |
| `POST /v1/agent/commands/{cmd_id}/result` | Agent | 上报命令执行结果（如租约释放确认或配对结果） |

### 3.4 会话代理 (Session Broker)

| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `POST /v1/sessions` | Operator | 创建会话；模式不可用返回 `409 mode_unavailable`，显示器占用返回 `409 display_busy` |
| `POST /v1/sessions/{id}/prepare` | Operator | 迁移至 `preparing` 并下发 `prepare_session` 给目标 Agent |
| `POST /v1/sessions/{id}/approve` | Agent | 目标端确认/拒绝；通过后（若 `high_fps` 需配对）自动生成一次性 4 位内存 PIN 并下发 `submit_pin` |
| `POST /v1/sessions/{id}/start` | Operator | 消费 `approved` 状态并签发一次性 `SessionTicket`，迁移至 `active`（重复调用返回 `409 ticket_used`） |
| `POST /v1/sessions/{id}/stop` | Operator / Agent | 结束会话（非 0 退出码记为 `failed`）并向 Agent 下发 `release_session` |
| `POST /v1/sessions/{id}/stats` | Operator / Agent | 上报心跳与诊断指标（未探测指标保持 `null`） |
| `GET /v1/sessions/{id}` | Operator | 查询会话状态 |
| `GET /v1/sessions/{id}/stats` | Operator | 查询会话诊断统计 |
| `GET /v1/sessions` | Operator | 列出全部会话 |

### 3.5 审计与控制台

| 方法与路径 | 权限 | 说明 |
|---|---|---|
| `GET /v1/audit?limit=50` | Operator | 读取经脱敏处理的 JSONL 审计日志（绝不包含密码/PIN/令牌） |
| `GET /` | 浏览器 | 内嵌中文控制台（Hub 只读管理与触发视图） |
