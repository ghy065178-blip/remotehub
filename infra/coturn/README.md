# coturn 服务边界说明（推迟至后续自研 WebRTC 阶段）

- 当前双栈融合首版中：
  - `support` 模式使用 RustDesk 自身的 `hbbs` / `hbbr` 会合与中继服务。
  - `high_fps` 模式使用局域网、IPv6 或 WireGuard / Tailscale 虚拟网络。
- `coturn` 仅预留给后续自研 WebRTC 媒体与控制平面链路，**严禁** 用于强行承载 Moonlight 原生 GameStream 媒体流。
- 当前状态：**推迟 / 未部署**。
