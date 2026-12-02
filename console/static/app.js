const REASON_LABELS = {
  device_revoked: "设备已被撤销",
  device_offline: "设备当前离线",
  upstream_not_installed: "未安装对应协议客户端/服务端",
  upstream_not_running: "底层协议服务未运行",
  encoder_unknown: "硬件编码器能力未知",
  refresh_unknown: "显示器刷新率未知",
  display_refresh_insufficient: "显示器刷新率低于请求值",
  no_direct_path: "缺少直连/IPv6/WireGuard 网络路径（不可使用 hbbr）",
  mode_unavailable: "当前平台不支持该模式",
  display_busy: "显示器正在被其他会话占用",
  software_encoder_fallback: "未检测到硬件编码器，将回退到软件编码"
};

const PRESET_CONFIG = {
  "1080p60": { resolution: "1920x1080", fps: 60, bitrate_bps: 12000000 },
  "1080p120": { resolution: "1920x1080", fps: 120, bitrate_bps: 30000000 },
  "1080p144": { resolution: "1920x1080", fps: 144, bitrate_bps: 30000000 },
  "1080p240": { resolution: "1920x1080", fps: 240, bitrate_bps: 40000000 },
  "1440p144": { resolution: "2560x1440", fps: 144, bitrate_bps: 40000000 },
  "1440p165": { resolution: "2560x1440", fps: 165, bitrate_bps: 50000000 },
  "4k120": { resolution: "3840x2160", fps: 120, bitrate_bps: 60000000 }
};

function translateCodes(codes) {
  if (!codes || !codes.length) return "";
  return codes.map((c) => REASON_LABELS[c] || c).join("；");
}

function fmtStat(v, unit = "") {
  if (v === null || v === undefined) return "未知";
  return `${v}${unit}`;
}

function escHTML(s) {
  return String(s ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

let isShellMode = false;
let activeKeepaliveTimer = null;

function getToken() {
  return localStorage.getItem("remotehub_token") || "";
}

async function apiFetch(path, opts = {}) {
  const headers = Object.assign({ "Content-Type": "application/json" }, opts.headers || {});
  const tok = getToken();
  if (tok && !isShellMode) {
    headers["Authorization"] = `Bearer ${tok}`;
  }
  const resp = await fetch(path, Object.assign({}, opts, { headers }));
  const text = await resp.text();
  let data = {};
  try { data = text ? JSON.parse(text) : {}; } catch { data = { raw: text }; }
  if (!resp.ok) {
    const err = new Error(data.error || resp.statusText);
    err.data = data;
    throw err;
  }
  return data;
}

async function detectMode() {
  try {
    const info = await apiFetch("/api/shell/info");
    if (info && info.mode === "shell") {
      isShellMode = true;
      document.getElementById("mode-badge").textContent = "一体桌面控制台";
      document.getElementById("token-box").style.display = "none";
      return;
    }
  } catch {
    // hub / mobile PWA mode
  }
  isShellMode = false;
  const mobile = /Android|iPhone|iPad|iPod/i.test(navigator.userAgent);
  document.getElementById("mode-badge").textContent = mobile ? "移动控制端 (PWA)" : "Hub 统一控制台";
}

function showHandoff(html) {
  const el = document.getElementById("handoff-banner");
  el.innerHTML = html;
  el.classList.remove("hidden");
}

function hideHandoff() {
  const el = document.getElementById("handoff-banner");
  el.classList.add("hidden");
  el.innerHTML = "";
}

function stopKeepalive() {
  if (activeKeepaliveTimer) {
    clearInterval(activeKeepaliveTimer);
    activeKeepaliveTimer = null;
  }
}

function startWebKeepalive(sessionId, networkPath) {
  stopKeepalive();
  const beat = () => {
    apiFetch(`/v1/sessions/${encodeURIComponent(sessionId)}/stats`, {
      method: "POST",
      body: JSON.stringify({ client_state: "external_client_handed_off", network_path: networkPath || "unknown" })
    }).catch(() => stopKeepalive());
  };
  beat();
  activeKeepaliveTimer = setInterval(beat, 10000);
}

window.copyText = async (text) => {
  try {
    await navigator.clipboard.writeText(text);
    alert("已复制到剪贴板");
  } catch {
    prompt("请手动复制：", text);
  }
};

function renderDevices(devices) {
  const grid = document.getElementById("devices-grid");
  if (!devices || !devices.length) {
    grid.innerHTML = `<div class="card">暂无已注册设备。请点击上方“环境装配与异地体检”确认双端环境并启动 Host Agent。</div>`;
    return;
  }
  grid.innerHTML = devices.map((d) => {
    const sup = (d.modes && d.modes.support) || { available: false, reasons: ["unknown"] };
    const hf = (d.modes && d.modes.high_fps) || { available: false, reasons: ["unknown"] };
    const caps = d.capabilities || {};
    const dispText = (caps.max_width && caps.max_height)
      ? `${caps.max_width}×${caps.max_height} @ ${caps.max_fps || "未知"} Hz`
      : "未知";
    const nowMs = Date.now();
    const busyLease = (d.leases || []).find((l) => l.state !== "released" && (!l.expires_at || Date.parse(l.expires_at) > nowMs));
    const netPaths = [];
    if (d.network && d.network.lan) netPaths.push("局域网");
    if (d.network && d.network.ipv6) netPaths.push("IPv6");
    if (d.network && d.network.wireguard) netPaths.push("Tailscale/WireGuard");
    const reasonLines = [];
    if (!sup.available) reasonLines.push(`普通协助不可用：${translateCodes(sup.reasons)}`);
    if (!hf.available) reasonLines.push(`高刷新不可用：${translateCodes(hf.reasons)}`);
    if (hf.warnings && hf.warnings.length) reasonLines.push(`提示：${translateCodes(hf.warnings)}`);

    return `
      <div class="card">
        <div class="card-head">
          <div class="card-title">${escHTML(d.name || d.device_id)}</div>
          <span class="pill ${d.online ? "online" : "offline"}">${d.revoked ? "已撤销" : (d.online ? "在线" : "离线")}</span>
        </div>
        <div class="meta">
          <div><b>设备 ID：</b>${escHTML(d.device_id)}</div>
          <div><b>系统版本：</b>${escHTML(d.platform || "未知")} ${escHTML(d.os_version || "")}</div>
          <div><b>屏幕与刷新率：</b>${escHTML(dispText)}</div>
          <div><b>RustDesk：</b>${d.rustdesk?.installed === "yes" ? (d.rustdesk.online ? `可用 (${escHTML(d.rustdesk.peer_id)})` : "已安装但未运行") : "未安装/未知"}</div>
          <div><b>Sunshine：</b>${d.sunshine?.installed === "yes" ? (d.sunshine.running ? `运行中 (${escHTML(d.sunshine.host_id)})` : "已安装但未运行") : "未安装/未知"}</div>
          <div><b>编码器：</b>${escHTML(caps.encoder_name || "未知")} (${escHTML((caps.codecs || []).join("/") || "未知")})</div>
          <div><b>占用状态：</b>${busyLease ? `被会话 ${escHTML(busyLease.owner_session_id)} 占用 (${escHTML(busyLease.mode)})` : "空闲"}</div>
          <div><b>网络路径：</b>${escHTML(netPaths.join(" / ") || "未知")}</div>
          <div><b>最近权限错误：</b>${escHTML(d.last_permission_error || "无")}</div>
        </div>
        ${reasonLines.length ? `<div class="reasons">${reasonLines.map(escHTML).join("<br/>")}</div>` : ""}
        <div class="actions">
          <button class="btn" ${sup.available && !busyLease ? "" : "disabled"} onclick="startSession('${escHTML(d.device_id)}','support')">普通远程协助</button>
          <button class="btn high" ${hf.available && !busyLease ? "" : "disabled"} onclick="startSession('${escHTML(d.device_id)}','high_fps')">原画高刷新</button>
          <button class="btn danger" onclick="revokeDevice('${escHTML(d.device_id)}')">撤销设备</button>
        </div>
      </div>
    `;
  }).join("");
}

function renderSessions(sessions) {
  const el = document.getElementById("sessions-list");
  if (!sessions || !sessions.length) {
    el.innerHTML = `<div class="card">暂无会话记录。</div>`;
    return;
  }
  el.innerHTML = sessions.map((s) => {
    const st = s.stats || {};
    const active = !["ended", "failed"].includes(s.state);
    return `
      <div class="card">
        <div class="card-head">
          <div class="card-title">${escHTML(s.session_id)} · ${escHTML(s.mode)} (${escHTML(s.adapter)})</div>
          <span class="pill ${active ? "online" : "offline"}">${escHTML(s.state)}</span>
        </div>
        <div class="meta">
          <b>目标设备：</b>${escHTML(s.device_id)} · <b>网络路径：</b>${escHTML(s.network_path || "未知")} ·
          <b>画质配置：</b>${escHTML(s.requested_resolution)} @ ${escHTML(s.requested_fps)}Hz / ${Math.round((s.requested_bitrate_bps || 0) / 1000000)} Mbps ${s.requested_codec ? `(${escHTML(s.requested_codec)})` : ""} ${s.requested_yuv444 ? "YUV444" : ""}
          ${s.error_code ? `<br/><b>错误：</b>${escHTML(s.error_code)} ${escHTML(s.error_detail || "")}` : ""}
        </div>
        <div class="stats-grid">
          <div>采集 FPS：${fmtStat(st.capture_fps)}</div>
          <div>编码 FPS：${fmtStat(st.encode_fps)}</div>
          <div>发送 FPS：${fmtStat(st.send_fps)}</div>
          <div>接收 FPS：${fmtStat(st.receive_fps)}</div>
          <div>解码 FPS：${fmtStat(st.decode_fps)}</div>
          <div>显示 FPS：${fmtStat(st.present_fps)}</div>
          <div>码率：${fmtStat(st.bitrate_bps, " bps")}</div>
          <div>丢包率：${fmtStat(st.packet_loss_rate)}</div>
          <div>RTT：${fmtStat(st.rtt_ms, " ms")}</div>
          <div>端到端延迟：${fmtStat(st.input_to_present_ms, " ms")}</div>
        </div>
        ${active ? `<div class="actions"><button class="btn danger" onclick="stopSession('${escHTML(s.session_id)}')">停止会话</button></div>` : ""}
      </div>
    `;
  }).join("");
}

function renderAudit(entries) {
  const el = document.getElementById("audit-list");
  if (!entries || !entries.length) {
    el.innerHTML = `<div class="card">暂无审计记录。</div>`;
    return;
  }
  el.innerHTML = entries.slice().reverse().map((e) => `
    <div class="card">
      <div class="meta"><b>${escHTML(e.timestamp || "")}</b> · ${escHTML(e.event || "")} · 会话 ${escHTML(e.session_id || "-")} · 设备 ${escHTML(e.device_id || "-")} · 协议 ${escHTML(e.adapter || "-")} · 路径 ${escHTML(e.network_path || "-")} ${e.error_code ? `· 错误 ${escHTML(e.error_code)}` : ""}</div>
    </div>
  `).join("");
}

async function refreshSetupPanel() {
  const panel = document.getElementById("setup-panel");
  if (!isShellMode) {
    panel.innerHTML = `<div class="card">
      <div class="card-title">移动端 / 浏览器远程模式</div>
      <div class="meta">当前通过 Hub 网页控制台访问。请在目标电脑运行桌面版 <b>RemoteHub</b> 执行“一键装配环境”，并在手机安装 RustDesk 与 Moonlight 客户端以便一键深链接拉起。</div>
    </div>`;
    return;
  }
  try {
    const data = await apiFetch("/api/shell/env");
    const env = data.environment || {};
    const net = data.network || {};
    const compHTML = (env.components || []).map((c) => `
      <div class="card">
        <div class="card-head">
          <div class="card-title">${escHTML(c.display_name)}</div>
          <span class="pill ${c.installed ? "online" : "offline"}">${c.installed ? "已就绪" : "未安装"}</span>
        </div>
        <div class="meta">
          <b>固定版本：</b>${escHTML(c.version)} · <b>许可证：</b>${escHTML(c.license)}<br/>
          <b>路径 / 安装命令：</b><code>${escHTML(c.installed ? c.path : c.install_hint)}</code>
        </div>
        ${!c.installed ? `<div class="actions"><a class="btn secondary" href="${escHTML(c.download_url)}" target="_blank">官方发布页</a></div>` : ""}
      </div>
    `).join("");

    panel.innerHTML = `
      <div class="card">
        <div class="card-head">
          <div class="card-title">异地跨网高刷体检（办公室 ↔ 宿舍）</div>
          <span class="pill ${net.high_fps_cross_net_ready ? "online" : "offline"}">${net.high_fps_cross_net_ready ? "具备跨网高刷路径" : "暂仅支持普通协助"}</span>
        </div>
        <div class="meta">
          <div><b>诊断结论：</b>${escHTML(net.summary_cn || "")}</div>
          <div><b>局域网 IPv4：</b>${escHTML((net.lan_ipv4 || []).join(", ") || "无")}</div>
          <div><b>公网 IPv6：</b>${escHTML((net.public_ipv6 || []).join(", ") || "未检测到")}</div>
          <div><b>Tailscale / WireGuard 虚拟 IP：</b>${escHTML((net.overlay_ips || []).join(", ") || "未检测到")} ${net.tailscale_backend_state ? `(${escHTML(net.tailscale_backend_state)})` : ""}</div>
        </div>
        <div class="reasons">${(net.guidance_cn || []).map(escHTML).join("<br/>")}</div>
        <div class="actions">
          <button class="btn high" id="bootstrap-all-btn" onclick="runAutoBootstrap()">一键自动装配缺失引擎 + Tailscale 异地组网</button>
        </div>
      </div>
      <div class="grid">${compHTML}</div>
    `;
  } catch (e) {
    panel.innerHTML = `<div class="card">加载环境信息失败：${escHTML(e.message)}</div>`;
  }
}

window.runAutoBootstrap = async () => {
  const btn = document.getElementById("bootstrap-all-btn");
  if (btn) { btn.disabled = true; btn.textContent = "正在通过系统包管理器自动装配，请稍候…"; }
  try {
    const res = await apiFetch("/api/shell/bootstrap", {
      method: "POST",
      body: JSON.stringify({ role: "both", include_tailscale: true })
    });
    const summary = (res.results || []).map((r) => `${r.component}: ${r.status}${r.detail ? " (" + r.detail + ")" : ""}`).join("\n");
    alert("自动装配执行完成：\n" + summary);
    await refreshSetupPanel();
  } catch (e) {
    alert("自动装配失败：" + e.message);
  } finally {
    if (btn) { btn.disabled = false; btn.textContent = "一键自动装配缺失引擎 + Tailscale 异地组网"; }
  }
};

async function waitForApproval(sessionId, timeoutMs = 120000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const cur = await apiFetch(`/v1/sessions/${encodeURIComponent(sessionId)}`);
    if (cur.state === "approved") return cur;
    if (cur.state === "failed" || cur.state === "ended") {
      throw new Error(cur.error_code || "会话已终止");
    }
    await new Promise((r) => setTimeout(r, 1000));
  }
  throw new Error("等待目标端确认超时");
}

window.startSession = async (deviceId, mode) => {
  const presetKey = document.getElementById("preset-select").value;
  const preset = PRESET_CONFIG[presetKey] || PRESET_CONFIG["1080p144"];
  const codec = document.getElementById("codec-select").value;
  const customFps = parseInt(document.getElementById("custom-fps").value || "0", 10) || 0;
  const customMbps = parseInt(document.getElementById("custom-mbps").value || "0", 10) || 0;
  const yuv444 = document.getElementById("opt-yuv444").checked;
  const hdr = document.getElementById("opt-hdr").checked;
  const overlay = document.getElementById("opt-overlay").checked;

  try {
    if (isShellMode) {
      await apiFetch("/api/shell/connect", {
        method: "POST",
        body: JSON.stringify({
          device_id: deviceId,
          mode,
          preset: presetKey,
          custom_fps: customFps,
          custom_bitrate_mbps: customMbps,
          codec,
          yuv444,
          hdr,
          performance_overlay: overlay
        }),
      });
      await refreshAll();
      return;
    }

    const reqFPS = customFps > 0 ? customFps : preset.fps;
    const reqBps = customMbps > 0 ? customMbps * 1000000 : preset.bitrate_bps;

    showHandoff(`正在向设备 <b>${escHTML(deviceId)}</b> 发起 <b>${escHTML(mode)}</b> 会话，等待目标端用户确认…`);
    const s = await apiFetch("/v1/sessions", {
      method: "POST",
      body: JSON.stringify({
        device_id: deviceId,
        controller_name: /Android|iPhone|iPad/i.test(navigator.userAgent) ? "mobile-web" : "web-console",
        mode,
        requested_resolution: preset.resolution,
        requested_fps: reqFPS,
        requested_bitrate_bps: reqBps,
        requested_codec: codec,
        requested_yuv444: yuv444,
        requested_hdr: hdr,
        performance_overlay: overlay,
        permissions: { view: true, input: true }
      }),
    });
    await apiFetch(`/v1/sessions/${encodeURIComponent(s.session_id)}/prepare`, { method: "POST", body: "{}" });
    await waitForApproval(s.session_id);
    const ticket = await apiFetch(`/v1/sessions/${encodeURIComponent(s.session_id)}/start`, { method: "POST", body: "{}" });
    startWebKeepalive(s.session_id, ticket.network_path);

    if (mode === "support") {
      const deepLink = `rustdesk://${encodeURIComponent(ticket.target_peer_id)}`;
      showHandoff(`
        <div><b>目标端已同意 RustDesk 普通远程协助！</b></div>
        <div>Peer ID：<code>${escHTML(ticket.target_peer_id)}</code>（零密码模式）</div>
        <div class="handoff-actions">
          <a class="btn" href="${deepLink}">一键打开 RustDesk 客户端</a>
          <button class="btn secondary" onclick="copyText('${escHTML(ticket.target_peer_id)}')">复制 Peer ID</button>
          <button class="btn danger" onclick="stopSession('${escHTML(s.session_id)}')">结束并释放租约</button>
        </div>
      `);
    } else {
      const pinInfo = ticket.pair_required && ticket.pairing_pin
        ? `<div><b>首次配对一次性 PIN（仅显示本次）：</b><code>${escHTML(ticket.pairing_pin)}</code></div>`
        : `<div>该控制端已配对或无需再次配对。</div>`;
      showHandoff(`
        <div><b>目标端已同意原画高刷新会话（Sunshine / Moonlight）！</b></div>
        <div>主机地址：<code>${escHTML(ticket.target_host_ip)}</code>（路径：${escHTML(ticket.network_path)}，配置：${escHTML(ticket.requested_width)}×${escHTML(ticket.requested_height)} @ ${escHTML(ticket.requested_fps)}Hz / ${escHTML(ticket.requested_bitrate_kbps)} Kbps / ${escHTML(ticket.requested_codec || "HEVC")}）</div>
        ${pinInfo}
        <div class="handoff-actions">
          <button class="btn high" onclick="copyText('${escHTML(ticket.target_host_ip)}')">复制主机 IP 到 Moonlight</button>
          <button class="btn danger" onclick="stopSession('${escHTML(s.session_id)}')">结束并释放租约</button>
        </div>
      `);
    }
    await refreshAll();
  } catch (err) {
    hideHandoff();
    const reasons = err.data && err.data.reasons && err.data.reasons.length
      ? translateCodes(err.data.reasons)
      : (err.data && err.data.detail ? `${err.message}: ${err.data.detail}` : err.message);
    alert("无法发起会话：" + reasons);
  }
};

window.stopSession = async (sessionId) => {
  try {
    stopKeepalive();
    hideHandoff();
    await apiFetch(`/v1/sessions/${encodeURIComponent(sessionId)}/stop`, { method: "POST", body: JSON.stringify({ reason: "operator_stop" }) });
    await refreshAll();
  } catch (err) {
    alert("停止失败：" + err.message);
  }
};

window.revokeDevice = async (deviceId) => {
  if (!confirm(`确认撤销设备 ${deviceId}？撤销后该设备的新会话和 Agent 令牌将被拒绝。`)) return;
  try {
    await apiFetch(`/v1/devices/${encodeURIComponent(deviceId)}/revoke`, { method: "POST", body: "{}" });
    await refreshAll();
  } catch (err) {
    alert("撤销失败：" + err.message);
  }
};

async function refreshAll() {
  try {
    const devs = await apiFetch("/v1/devices");
    renderDevices(devs.devices || []);
  } catch (e) {
    document.getElementById("devices-grid").innerHTML = `<div class="card">无法加载设备列表：${escHTML(e.message)}</div>`;
  }
  try {
    const sess = await apiFetch("/v1/sessions");
    renderSessions(sess.sessions || []);
  } catch {}
  try {
    const aud = await apiFetch("/v1/audit?limit=50");
    renderAudit(aud.entries || []);
  } catch {}
  await refreshSetupPanel();
}

document.querySelectorAll(".tab").forEach((btn) => {
  btn.addEventListener("click", () => {
    document.querySelectorAll(".tab").forEach((b) => b.classList.remove("active"));
    document.querySelectorAll(".panel").forEach((p) => p.classList.remove("active"));
    btn.classList.add("active");
    document.getElementById("tab-" + btn.dataset.tab).classList.add("active");
  });
});

document.getElementById("save-token").addEventListener("click", () => {
  localStorage.setItem("remotehub_token", document.getElementById("token-input").value.trim());
  refreshAll();
});
document.getElementById("refresh-btn").addEventListener("click", refreshAll);

(async () => {
  document.getElementById("token-input").value = getToken();
  await detectMode();
  await refreshAll();
})();
