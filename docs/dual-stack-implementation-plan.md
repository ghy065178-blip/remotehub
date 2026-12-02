# 双栈远程控制融合（RemoteHub）实施方案

## 0. 背景与总体决策（已定，不再讨论）
- 工作区：`/Users/ghy/Documents/远程控制软件开发`（git 仓库，HEAD `83737ab`，无 remote，**不要 push**）。唯一未跟踪文件 `docs/dual-stack-integration-development-report.md`（=用户上传文档，SHA ecd5470…，下称"报告"）。报告就是需求规格，遵循其 §2 边界、§5 数据模型、§6 Agent、§9 AI 规则。
- 融合方式：**侧车进程 + 适配器**。不修改、不内嵌上游代码；RustDesk / RustDesk Server OSS(hbbs/hbbr) / Sunshine / Moonlight 作为独立进程，由统一控制面调度。**禁止**把 Moonlight 媒体走 hbbr；**禁止**截屏转发；**禁止**向 RustDesk 传密码（support 模式靠 RustDesk 自身的接受弹窗 + 我们的 Hub 确认，零密码）。
- 语言：**Go（仅标准库，无第三方依赖）**，单一新模块，根目录 `go.mod`：`module remotehub` / `go 1.22`。只用 Go 1.22 可用的 API（可用 ServeMux 的 `"POST /v1/x/{id}"` 模式；不要用 range-over-func、`iter`、1.23+ 的 `maps`/`slices` 迭代器函数）。`server/signaling` 已有自己的 go.mod，保持原样（嵌套模块会被根模块自动排除）。
- 存储：JSON 文件（原子写：先写临时文件再 rename），不用 sqlite/cgo。
- 测试：沙箱**禁止 loopback 连接**（已验证 `connect` 报 EPERM）。因此所有 HTTP 客户端都注入 `*http.Client`，测试中使用内存 RoundTripper（`pkg/memtransport`）直接调用 handler；上游二进制用 Go 的 helper-process 模式模拟（测试二进制带环境变量重新执行自身）。启动子进程在沙箱里没问题。
- 现有 C++ Phase 0/1 代码、`server/signaling`、CMakeLists.txt 都**不动**（只允许在 Makefile/CI/README/STATUS/validate_docs 里追加内容）。

## 1. 环境准备（第一步执行）
1. 安装 Go：`brew install go`（需要网络，用 `BypassSandbox: true`，这一条命令单独执行）。验证 `go version`（brew 当前版本为 1.27.x）。
2. Go 缓存必须放在工作区里（沙箱写权限）：Makefile 顶部加上
   ```make
   export GOCACHE := $(CURDIR)/.cache/go-build
   export GOMODCACHE := $(CURDIR)/.cache/go-mod
   export GOPATH := $(CURDIR)/.cache/gopath
   export GOTOOLCHAIN := local
   export GOFLAGS := -mod=mod
   ```
   （目录以 `.` 开头，`go ./...` 会忽略它们。）`.gitignore` 里加 `.cache/`。直接在 shell 里跑 go 时也要带这些环境变量，或者统一走 `make`。
3. 基线检查（报告 §1），全部要 PASS 才能继续：`git status --short`、`git log --oneline -8`、`python3 scripts/validate_docs.py`、`make test`、`make phase1-test`。

## 2. 目录结构（新增）
```text
go.mod
pkg/model/            model.go types.go availability.go netpath.go errors.go (+ _test)
pkg/redact/           redact.go
pkg/memtransport/     roundtripper.go
pkg/hubclient/        client.go         （agent 和 controller shell 共用的强类型 Hub API 客户端）
control-plane/auth/            tokens.go users.go enroll.go   (package auth)
control-plane/device-registry/ registry.go store.go          (package registry)
control-plane/session-broker/  broker.go statemachine.go commands.go (package broker)
control-plane/audit/           audit.go                      (package audit)
control-plane/api/             server.go middleware.go       (package api)
host-agent/common/             config.go lease.go ipc.go confirm.go confirm_darwin.go confirm_windows.go confirm_other.go agent.go
host-agent/process-supervisor/ supervisor.go proc_unix.go proc_windows.go (package supervisor)
host-agent/rustdesk-adapter/   host.go controller.go profile.go profiles/rustdesk.json (package rustdesk)
host-agent/moonlight-adapter/  sunshine.go serverinfo.go controller.go profile.go profiles/moonlight-qt.json profiles/sunshine.json (package moonlight)
host-agent/capability-probe/   probe.go probe_darwin.go probe_windows.go probe_other.go parse.go testdata/ (package probe)
console/                       embed.go static/index.html static/app.js static/style.css (package console, go:embed)
desktop-shell/                 shell.go launcher.go runner.go (package shell)  + README.md
mobile-shell/                  README.md（D7 只有契约文档）
cmd/hub-api/main.go  cmd/remotehub-agent/main.go  cmd/remotehub/main.go
tests/adapters/fakes/          fakes.go（fake rustdesk/moonlight/sunshine 行为库，由各测试的 TestMain 调用）
tests/integration/             dualstack_test.go
upstream/                      README.md manifest.json licenses/<name>/LICENSE
infra/rustdesk-server/ infra/wireguard/ infra/hub/ infra/coturn/README.md
scripts/check_upstream_versions.py scripts/fetch_upstream.py
docs/dual-stack-decision-log.md docs/dual-stack-implementation-plan.md docs/api/control-plane.md docs/adapters.md docs/data-model.md docs/platform-permissions.md docs/dual-stack-test-matrix.md
NOTICE.md
```
带连字符的目录名可以出现在 import path 里（例如 `remotehub/control-plane/session-broker`），包名用上面括号里的标识符。

## 3. 分阶段执行（每阶段：先写测试，再实现，跑验证，最后提交一个小 commit，提交信息如 `feat(d2): ...`）

### D0 审计与决策记录
- 把本方案原文写入 `docs/dual-stack-implementation-plan.md`。
- 创建 `docs/dual-stack-decision-log.md`，内容包括：基线命令及结果、已有能力（Phase 0/1 C++、signaling 骨架、Windows CI run `45743155473`）、未完成能力，以及决策表（§0 每条，再加上：新增 `approved` 状态；用 manifest 加按需浅克隆代替 submodule；用 HMAC token 做 MVP 认证；JSON 文件存储；内存传输测试；许可证待人工审查）。另外记录待用户决策项：项目自身许可证、真实设备矩阵、生产域名/TLS。
- 提交时一并纳入 `docs/dual-stack-integration-development-report.md`。

### D1 上游固定与许可证
1. 用 BypassSandbox 单独执行：对每个仓库运行 `curl -s https://api.github.com/repos/<repo>/releases/latest` 拿 `tag_name`（取非 prerelease 的版本；RustDesk 的 `nightly` 要排除），再用 `git ls-remote https://github.com/<repo>.git refs/tags/<tag> refs/tags/<tag>^{}` 拿 40 位 commit（有 `^{}` 时优先用它）。仓库：rustdesk/rustdesk、rustdesk/rustdesk-server、LizardByte/Sunshine、moonlight-stream/moonlight-qt、moonlight-stream/moonlight-android、moonlight-stream/moonlight-ios、moonlight-stream/moonlight-common-c。
2. `upstream/manifest.json`：数组，每项字段为 `{name, repo, role, tag, commit, license_spdx ("AGPL-3.0-only"/"GPL-3.0-only"，按上游 LICENSE 实际文本判断), license_file: "upstream/licenses/<name>/LICENSE", build_deps:[...], platforms:[...], local_patches: []}`。
3. `scripts/fetch_upstream.py [--name X]`：执行 `git clone --depth 1 --branch <tag> <repo> .cache/upstream-src/<name>`，校验 `git rev-parse HEAD`（或 tag 对应的 commit）与 manifest 一致，把 LICENSE/COPYING 复制到 `upstream/licenses/<name>/LICENSE`。参数一律用列表传给 subprocess，不拼 shell 字符串。用 BypassSandbox 跑一次（rustdesk 体积大，depth 1 即可，不拉 submodule）。
4. `scripts/check_upstream_versions.py`：校验 manifest 字段齐全；tag 不能是 latest/main/master/nightly；commit 匹配 `^[0-9a-f]{40}$`；license_file 存在且非空；如果 `.cache/upstream-src/<name>` 存在，则校验其 HEAD 与 manifest 一致。失败时以非零码退出。
5. **接口取证（关键）**：在拉下来的源码里 grep 并记录文件名和行号到 `docs/adapters.md`：
   - rustdesk `src/core_main.rs`（及相关文件）：`--get-id`、`--connect`、`--option`、`--config`。同时确认 URI scheme `rustdesk://`。
   - moonlight-qt `app/cli/commandlineparser.cpp`：actions `stream` / `pair` / `quit` / `list`，选项 `--pin`、`--resolution`、`--fps`、`--bitrate`、`--display-mode`、`--video-codec`。
   - Sunshine `src/confighttp.cpp`：`/api/pin`（body `{pin,name}`）、`/api/apps`、`/api/clients/list`；`src/nvhttp.cpp`：serverinfo XML 字段 `uniqueid`、`hostname`、`appversion`、`state`、`currentgame`、`ServerCodecModeSupport`，端口 47989(http)/47984(https)/47990(web)。
   - rustdesk-server：hbbs 的 `-r`、`-k` 参数，端口 21115–21119，以及 docker 镜像 `rustdesk/rustdesk-server:<tag>`。
   把核实后的参数写进 `profiles/*.json`（go:embed），字段示例：`{"upstream":"moonlight-qt","tag":"…","stream_action":"stream","pair_supported":true,"args":{"pin":"--pin","resolution":"--resolution","fps":"--fps","bitrate_kbps":"--bitrate","display_mode":"--display-mode"}}`。
6. `upstream/README.md`（URL、tag、commit、许可证、构建方式、补丁列表为空、升级流程）和根目录 `NOTICE.md`（各项目名称、许可证、源码地址，说明以独立进程方式调用；AGPL-3.0 与 GPL-3.0 组合分发需要有权限人员审查，见报告 D1 许可证提醒）。
7. Makefile 新增 `upstream-check`；CI 新增步骤 `python scripts/check_upstream_versions.py`。

### D2 数据模型、Device Registry、Capability Probe
- `pkg/model`：
  - `type Tri string`，取值 `"yes"|"no"|"unknown"`。
  - `DeviceRecord{DeviceID, Name, Platform(windows|macos|linux|android|ios), OSVersion, AgentVersion, Revoked bool, LastHeartbeat time.Time, Online bool, RustDesk{Installed Tri, PeerID, Online bool, Version}, Sunshine{Installed Tri, HostID, Running, Paired bool, PairedClients []string, Streaming bool, Version}, Capabilities{HostModes, ControllerModes, Codecs []string, HardwareEncoder Tri, EncoderName string, MaxWidth, MaxHeight, MaxFPS int /*0=unknown*/, HDR Tri, Displays []Display{ID,Name,Width,Height,RefreshHz,Primary}, ProbedAt, ProbeErrors []string}, Network{LAN,IPv4,IPv6,WireGuard bool, Addresses []Address{IP, Kind(lan4|ipv6|wireguard)}}, Leases []Lease, LastPermissionError, Modes map[string]ModeAvailability{Available bool, Reasons, Warnings []string}}`。JSON 字段名与报告 §5.1 一致（snake_case）。
  - `SessionRecord`：报告 §5.2 全部字段，再加上 `ControllerName, ControllerAddresses, NetworkPath, State, ErrorCode, ErrorDetail, LeaseID, CreatedBy, StartedAt, EndedAt, UpdatedAt, Stats SessionStats`。`SessionStats` 包含报告 §2.3 的 12 个指标，类型用 `*float64`（nil 表示 unknown），另有 `ClientState, PID, ExitCode *int, NetworkPath`。
  - `Lease{LeaseID, DisplayID, OwnerSessionID, Mode, State(pending|held|released), AcquiredAt, ExpiresAt, ReleasedAt}`。
  - 错误码常量：device_not_found, device_revoked, device_offline, mode_unavailable, display_busy, target_denied, confirmation_timeout, agent_unreachable, start_timeout, keepalive_lost, invalid_transition, ticket_used, unauthorized, forbidden, upstream_not_installed, upstream_not_running, pairing_failed, no_direct_path, display_refresh_insufficient, refresh_unknown, encoder_unknown, target_revoked, lease_release_unconfirmed。
  - `EvaluateModes(d DeviceRecord, req *ModeRequest) map[string]ModeAvailability`，纯函数：
    - support 可用 ⇔ 未撤销、在线、RustDesk Installed=yes、PeerID 非空、RustDesk.Online。
    - high_fps 可用 ⇔ 未撤销、在线、平台为 windows/macos、Sunshine.Running、HostID 非空、HardwareEncoder≠unknown、请求 fps ≤ MaxFPS（MaxFPS=0 时给 reason `refresh_unknown`）、存在直连路径。HardwareEncoder=no 时仍可用，但加 warning `software_encoder_fallback`。
    - 每个不可用条件都给出具体 reason 码。
  - `SelectPath(controller []Address, device []Address, forbidden []string) (path, hostIP string, err)`：优先级 lan（同一 IPv4 /24，或配置的 lan 子网）> ipv6（双方都有全局单播地址）> wireguard（双方都在 100.64.0.0/10 或配置的 wg CIDR 内）> 否则 `no_direct_path`。命中 forbidden（hbbr 地址）的一律丢弃。必须有测试断言 hbbr 地址永远不会被选中。
- `control-plane/device-registry`：`Store` 接口加 JSON 文件实现；方法 Register / Heartbeat / Get / List / Revoke / UpdateCapabilities；注入时钟；在线判定为 30s 内有心跳；List/Get 时计算 Online 和 Modes。
- `host-agent/capability-probe`：
  - darwin：`sw_vers -productVersion`、`sysctl -n machdep.cpu.brand_string`、`system_profiler SPDisplaysDataType -json`（解析 GPU 名称、分辨率、刷新率；Apple Silicon/Metal 推断为 videotoolbox h264/hevc hardware=yes，标注为 inferred）。
  - windows：`powershell -NoProfile -Command "Get-CimInstance Win32_VideoController | Select Name,CurrentHorizontalResolution,CurrentVerticalResolution,CurrentRefreshRate,MaxRefreshRate | ConvertTo-Json"`（NVIDIA→nvenc，AMD→amf，Intel→quicksync）。
  - 通用：`net.Interfaces` 生成地址分类（接口名 utun/wg/tailscale 或位于 CGNAT 段 → wireguard）。
  - 解析函数写成纯函数，用 `testdata/` 下的 fixture JSON 做测试。凡是探测失败的项目一律记为 unknown，并写入 ProbeErrors。
- 验收测试（报告 D2）：RustDesk 在线而 Sunshine 离线 → support 可用、high_fps 不可用且带 reason；没有硬件编码器 → 出现 fallback warning；HardwareEncoder 为 unknown → 给出 reason `encoder_unknown`；撤销后创建会话被拒（在 D6 的集成测试中覆盖）。

### D3 Host Agent、进程监督、显示器租约
- `process-supervisor`：`Spec{Name, Path, Args []string, Env []string, Restart{MaxRestarts int, Backoff time.Duration}}`。方法 Start / Stop（先发 SIGTERM，超时后 kill）/ Status{Running, PID, Restarts, LastExitCode, LastError, LogTail []string（最近 200 行，经过 redact）}。pidfile 放在 agent 状态目录；启动前先采纳已有进程（pidfile 中的 pid 存活且可执行名匹配，或按进程名查找：unix 用 `pgrep -x`，windows 用 `tasklist /FI "IMAGENAME eq x" /FO CSV /NH`），避免重复启动。只使用 `exec.Command(path, args...)`，绝不经过 shell。
- `common/lease.go`：`LeaseManager` 提供 Acquire(display, session, mode, ttl) → pending（同一显示器已有 pending/held 时返回 `display_busy`）、Confirm、Renew、Release、Sweep；外部占用钩子 `ExternalBusy func(display) (bool, reason)`，例如 Sunshine `currentgame≠0` 或 `state` 显示 busy 时，support 会话返回 display_busy。状态持久化到 `state.json`，重启时加载并丢弃已过期的租约。首版不支持多显示器并发。
- `common/confirm.go`：`Confirmer` 接口 `Confirm(ctx, SessionPrompt) (bool, error)`。
  - darwin 用 `osascript -e 'on run argv' -e 'display dialog (item 1 of argv) buttons {"拒绝","允许"} default button "拒绝" giving up after 60' -e 'end run' <msg>`，消息作为 argv 传入。
  - windows 用 PowerShell 固定脚本，消息通过环境变量 `REMOTEHUB_CONFIRM_MSG` 传入。
  - other 平台默认拒绝。
  - 开发用 `auto-approve` 仅在 `REMOTEHUB_DEV=1` 时允许，并打印警告。
  - 提示文本包含控制端名称、模式和权限。
- `common/ipc.go`：本地 HTTP handler（运行时绑定 127.0.0.1:47801），随机 token 存于文件（权限 0600）。路由 `GET /local/status`、`POST /local/sessions/{id}/revoke`（本地用户撤销会话 → 释放租约并通知 Hub stop，reason `target_revoked`）。
- `common/config.go`：agent 配置文件，路径 macOS `~/Library/Application Support/RemoteHub/agent.json`、Windows `%ProgramData%\RemoteHub\agent.json`，可用 `-config` 覆盖。字段：hub_url, device_id, device_token, rustdesk_path, sunshine_path, sunshine_api{user, password_file}, manage_processes(默认 false), rustdesk_server{id_server, relay_server, key}, hbbr_hosts（作为 forbidden）, lan_subnets, wg_cidrs。秘密只能从文件读，不得写入日志。
- `common/agent.go`：主循环。启动时探测并 register；每 10s 心跳（带上 rustdesk/sunshine 状态、leases、network）；长轮询 `GET /v1/agent/commands?wait=25s` 执行命令：
  - `prepare_session`：Acquire lease → 弹确认 → 结果为 approve 时 Confirm lease 并 POST approve，否则 deny。
  - `release_session`：Release。
  - `submit_pin`：Sunshine POST /api/pin，每 2s 重试，最多 60s。
  每条命令都带 Hub 签发的 capability token（HMAC，绑定 device_id/session_id/type/exp），agent 校验后才执行。
- 测试：进程崩溃后按策略重启并记录退出码；agent 重启（新建 Supervisor 加同一 pidfile）后不重复启动；Sunshine streaming 时 support 会话的租约返回 display_busy；租约超时释放；状态文件重建。

### D4 RustDesk Adapter（support）
- host：`Locate()`，默认路径 macOS `/Applications/RustDesk.app/Contents/MacOS/RustDesk`，Windows `C:\Program Files\RustDesk\rustdesk.exe`，Linux `rustdesk`（在 PATH 中查找）。`GetPeerID()` 执行 `<bin> --get-id`（10s 超时），失败则解析 RustDesk.toml 里的 `id = '...'`（路径：macOS `~/Library/Preferences/com.carriez.RustDesk/RustDesk.toml`，Windows `%APPDATA%\RustDesk\config\RustDesk.toml`，Linux `~/.config/rustdesk/RustDesk.toml`）。`Status()` 判断进程是否存活。`ApplyServerConfig()` 依次执行 `--option custom-rendezvous-server`、`relay-server`、`key`（参数名以 D1 取证为准，需要管理员权限，失败时返回明确错误）。
- controller：`LaunchSpec(peerID)` 生成 `[--connect, peerID]`。peerID 用 `^[0-9A-Za-z_-]{1,64}$` 校验。
- 接入统一状态机（D6 中实现）；进程退出码为 0 → ended，非 0 → failed，ErrorDetail 取日志摘要。网络路径（直连还是 relay）当前无法可靠探测，填 `unknown`，并在 STATUS 中如实写明。
- 测试使用 fake-rustdesk：`--get-id` 输出固定 ID；`--connect` 阻塞到收到 SIGTERM，或在 `FAKE_EXIT_AFTER_MS` 后以 `FAKE_EXIT_CODE` 退出。

### D5 Sunshine/Moonlight Adapter（high_fps）
- host（sunshine.go/serverinfo.go）：
  - `GET http://127.0.0.1:47989/serverinfo` 解析 XML（uniqueid→HostID, hostname, appversion, state, currentgame）。
  - Web API `https://127.0.0.1:47990` 使用 Basic Auth，凭据来自文件；只对 127.0.0.1 跳过证书校验（`InsecureSkipVerify` 仅限 loopback）。接口：GetApps、ListClients（取名称）、SubmitPIN(pin, name)。
  - Sunshine 可执行路径：macOS `/opt/homebrew/bin/sunshine` 或 `/Applications/Sunshine.app/...`，Windows `C:\Program Files\Sunshine\sunshine.exe`。
- controller（controller.go）：
  - 默认路径 macOS `/Applications/Moonlight.app/Contents/MacOS/Moonlight`，Windows `C:\Program Files\Moonlight Game Streaming\Moonlight.exe`。
  - `PairSpec(host, pin)` 生成 `[pair, host, --pin, pin]`。
  - `StreamSpec(host, app="Desktop", w, h, fps, kbps, display="fullscreen")` 生成 `[stream, host, app, --resolution, WxH, --fps, N, --bitrate, K, --display-mode, fullscreen]`。
  - `QuitSpec(host)`。
  - 参数一律从 profile 读取。若 profile 中 `pair_supported=false`：走手动配对流程，由 shell UI 提示用户启动 Moonlight，读出 Moonlight 显示的 PIN 后在 RemoteHub 界面输入，经 Hub 转给 agent 执行 submit_pin。
- 配对：controller 名称固定为 `remotehub-<controller_name>`。若 agent 心跳上报的 PairedClients 中已有该名称，则跳过配对；否则 broker 用 crypto/rand 生成 4 位 PIN，放进一次性 ticket，同时给 agent 下发 submit_pin。PIN 只存在内存中，60s 过期，不得写入日志、审计或存储。
- 提供三组预设：1080p60（12 Mbps）、1080p120（30 Mbps）、1080p144（30 Mbps），写入 `docs/dual-stack-test-matrix.md`，状态全部为"未测试"。
- 测试：serverinfo 和 clients 的 XML/JSON 解析（fixture）；参数生成；SubmitPIN 先失败几次后成功的重试逻辑；fake Sunshine API 通过 memtransport 提供；断言 high_fps 选出的 host 永远不是 hbbr。

### D6 Session Broker、Hub API、控制台、Controller Shell
- 状态机：`new → preparing → awaiting_target_confirmation → approved → active → ending → ended`；任何非终态都可以转为 `failed{error_code}`。转移表用一张 map 实现，非法转移返回 `invalid_transition`，并有测试覆盖。超时 Sweep：preparing 30s → agent_unreachable；等待确认 120s → confirmation_timeout；approved 后 60s 未 start → start_timeout；active 状态下 30s 没有 stats keepalive → keepalive_lost（不杀客户端进程，只释放租约）。进入 ending 时给 agent 下发 release_session，agent ack 后转 ended，15s 内没有 ack 也转 ended 并标记 `lease_release_unconfirmed`。
- 认证（control-plane/auth）：
  - HMAC-SHA256 token，claims 为 `{sub, role(operator|agent), device_id, session_id, scope, exp, nonce}`，比较用 constant-time。
  - 用户以 `users.json` 存 `{username, token_sha256, role}`，`hub-api user add <name>` 只打印一次明文 token。
  - 注册码一次性、10 分钟有效，用于 `POST /v1/enroll` 换取 device_token。
  - ticket 是一次性的（nonce 存储），重复使用返回 `ticket_used`。
- 路由（control-plane/api），所有错误统一返回 `{"error":code,"detail":...,"reasons":[...]}`：
  - `GET /healthz`
  - `POST /v1/enrollment-codes` (operator), `POST /v1/enroll`
  - `POST /v1/devices/register` (agent), `POST /v1/devices/{device_id}/heartbeat` (agent, 只能是自己)
  - `GET /v1/devices`, `GET /v1/devices/{device_id}`, `GET /v1/devices/{device_id}/capabilities`, `POST /v1/devices/{device_id}/revoke` (operator)
  - `GET /v1/agent/commands?wait=25s` (agent), `POST /v1/agent/commands/{cmd_id}/result` (agent)
  - `POST /v1/sessions` (operator) → 409 mode_unavailable 时带 reasons 和 available_modes
  - `POST /v1/sessions/{id}/prepare|approve(agent)|start|stop|stats`, `GET /v1/sessions/{id}`, `GET /v1/sessions/{id}/stats`, `GET /v1/sessions`
  - `GET /v1/audit?limit=N` (operator)
  - `GET /` → 内嵌 console（hub 模式：设备、会话、审计只读视图）
- 审计（control-plane/audit）：JSONL 追加写，每条经过 `pkg/redact`（键名包含 password/pin/token/secret/key 的值一律替换为 `***`）。记录内容：协议、设备、路径、开始/结束时间、错误摘要。
- `cmd/hub-api`：子命令 `init -data DIR`（生成 secret 文件，权限 0600）、`user add NAME`、`enroll-code`、`serve -listen 127.0.0.1:8780 -data DIR [-tls-cert -tls-key]`。默认只监听 127.0.0.1。
- `cmd/remotehub-agent`：子命令 `enroll -hub URL -code CODE`、`run`、`probe`（输出 DeviceRecord JSON）、`status`、`configure-rustdesk`。
- `desktop-shell` + `cmd/remotehub`（控制端）：
  - 子命令 `login -hub URL -token T`（配置文件路径 `~/.remotehub/controller.json`，权限 0600）、`devices`、`connect <device_id> --mode support|high_fps [--preset 1080p120]`。
  - `ui -listen 127.0.0.1:47900`：本地控制台，复用 console 静态资源（shell 模式），并在本地反向代理 Hub API。
  - Runner 流程：create → prepare → 轮询直到 approved → start 拿 ticket → 启动 RustDesk 或 Moonlight（high_fps 需要时先 pair）→ 每 5s POST stats keepalive → 进程退出后 POST stop（带 exit_code）。
  - 运行中的会话持久化（pid、session_id）。shell 重启后重新接管仍存活的进程，不会杀掉正在进行的 RustDesk 会话（对应报告 D4 验收）。
- console（中文界面，原生 HTML/JS，无构建步骤）：
  - 设备卡片显示：在线状态、OS 及版本、分辨率/刷新率、RustDesk 可用、Sunshine 可用、编码器、是否被占用（租约）、网络路径、最近权限错误。
  - 两个按钮"普通远程协助"和"高刷新"，不可用时置灰并把 reasons 翻译成中文说明。
  - 会话面板显示状态、统计（null 显示"未知"），以及停止按钮。
  - hub 模式额外提供审计页。
- 集成测试 `tests/integration/dualstack_test.go`（全内存 transport + helper-process fakes + auto-approve confirmer + 注入时钟），覆盖 10 个核心场景。
- Makefile 新增 `go-test`、`go-build`、`go-cross`、`dualstack-test`，更新 `ci` 目标和 `.github/workflows/ci.yml`。
- `scripts/validate_docs.py` 追加必需文件检查。

### D7 移动端（只写文档契约，不写 App 代码）
`mobile-shell/README.md` 和 `docs/platform-permissions.md`。

### D8 部署与运维文件
- `infra/rustdesk-server/docker-compose.yml` + README
- `infra/wireguard/wg0.conf.example` + README
- `infra/hub/remotehub-hub.service` + `Caddyfile.example`
- `infra/coturn/README.md`
- 检查脚本断言 compose 文件中没有 `:latest`。

### 收尾
- 更新 `docs/STATUS.md`、`README.md`、`docs/api/control-plane.md`、`docs/data-model.md`、`docs/adapters.md`。
- 运行全套验证并提交。
