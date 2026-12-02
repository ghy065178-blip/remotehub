# Desktop Shell 控制端使用说明

`desktop-shell` 与 `cmd/remotehub` 提供统一控制端 CLI 和本地 Web 控制台，支持 Windows 与 macOS。

## 1. 核心命令

```bash
# 1. 保存 Hub 地址与 Operator 令牌（写入 ~/.remotehub/controller.json，权限 0600）
./build/bin/remotehub login -hub http://127.0.0.1:8780 -token <operator-token>

# 2. 查看统一设备目录与双栈模式可用性
./build/bin/remotehub devices

# 3. 发起普通远程协助（RustDesk）
./build/bin/remotehub connect <device_id> --mode support

# 4. 发起高刷新桌面流（Sunshine/Moonlight，预设 1080p60 / 1080p120 / 1080p144）
./build/bin/remotehub connect <device_id> --mode high_fps --preset 1080p120

# 5. 启动本地统一控制台（仅监听 127.0.0.1:47900）
./build/bin/remotehub ui -listen 127.0.0.1:47900
```

## 2. 会话韧性与安全约束

- 启动本地 RustDesk / Moonlight 后，会话元数据（`session_id`、`pid`、`mode`）持久化在 `~/.remotehub/sessions/`（`0600`）。
- 当 `remotehub` 控制台异常退出或重启时，**不会终止** 正在运行的 RustDesk 或 Moonlight 进程；重启后调用 `ReattachExisting` 自动重新接管心跳与退出监测。
- 客户端进程正常退出（退出码 0）→ 会话转入 `ending`/`ended` 并释放目标端租约；非 0 退出 → 记为 `failed`，不会永久停留在 `active`。
- `support` 模式禁止传递 `--password`；`high_fps` 模式禁止将 `hbbr` 节点地址用作目标主机。
