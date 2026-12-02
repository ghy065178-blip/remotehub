# RustDesk Server OSS 部署说明 (`hbbs` / `hbbr`)

> 协议边界：`hbbs` 与 `hbbr` **仅服务于 `support` 模式（RustDesk 协议）**，严禁将其用于 Sunshine / Moonlight 高刷新媒体流中继。  
> 当前验证状态：**未部署验证**（本机开发环境未安装 Docker，已通过 `scripts/check_upstream_versions.py` 校验配置未引用 `:latest`）。

## 1. 镜像版本固定说明

- `docker-compose.yml` 固定引用 `rustdesk/rustdesk-server:1.1.16`（与 `upstream/manifest.json` 源码固定版本 `1.1.16` 对齐）。
- 部署前请核实 Docker Hub 上该精确版本号或对应 Digest 是否可用；如需切换版本，必须同步更新 `upstream/manifest.json` 与镜像固定 tag/digest，**禁止使用 `:latest`**。

## 2. 端口与防火墙

| 端口 | 协议 | 用途 |
|---|---|---|
| `21115` | TCP | NAT 类型测试（`hbbs`） |
| `21116` | TCP & UDP | ID 注册、心跳与 NAT 打洞（`hbbs`） |
| `21117` | TCP | 中继流量（`hbbr`，建议配置带宽与连接数限流） |
| `21118` / `21119` | TCP | 可选 Web 客户端端口，默认注释关闭 |

## 3. 密钥管理与分发

1. 启动命令中的 `-k _` 强制要求所有客户端验证服务器公钥，防止未授权主机接入。
2. 首次启动会在 `./data/` 下自动生成 `id_ed25519`（私钥，严格保密，禁止提交到 Git）和 `id_ed25519.pub`（公钥）。
3. 将 `id_ed25519.pub` 内容填入 `agent.json` 的 `rustdesk_server.key`，由管理员运行 `remotehub-agent configure-rustdesk` 下发至本机 RustDesk。
4. 务必将 `hbbr` 公网 IP / 域名同时加入 `hub-api` 的 `-hbbr-hosts` 与 Agent 的 `hbbr_hosts`，确保高刷新路径选择器永久排除该中继地址。
