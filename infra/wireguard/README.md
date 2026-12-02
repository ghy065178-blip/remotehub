# 高刷新模式虚拟网络配置说明 (WireGuard)

## 1. 公网连接路径优先级（报告 D5）

高刷新模式（Sunshine / Moonlight）严格遵守以下连接路径顺序：

```text
1. 局域网直连 (lan4)
   → 2. IPv6 全局单播直连 (ipv6)
   → 3. UPnP 或路由器手动端口映射
   → 4. WireGuard / Tailscale 虚拟网络 (100.64.0.0/10 或自定义 WG CIDR)
   → 5. 后续独立评估 Moonlight 兼容中继（第一版不实现）
```

**严禁将 Moonlight 媒体流路由至 RustDesk `hbbr` 中继服务器。**

## 2. 使用方式

1. 复制 `wg0.conf.example` 为 `/etc/wireguard/wg0.conf`，使用 `wg genkey | tee privatekey | wg pubkey > publickey` 生成各节点密钥。
2. 建议地址段落在 CGNAT `100.64.0.0/10`（例如 `100.64.20.0/24`），`capability-probe` 与 `pkg/model.SelectPath` 会自动识别为 `wireguard` 路径；若使用其他私网段，在 `agent.json` 的 `wg_cidrs` 中显式配置。
3. 本配置当前处于 **未部署验证** 状态，需在真实公网/双机环境中测试 RTT、丢包与 1080p/120fps 稳定性。
