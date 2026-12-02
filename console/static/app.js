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

function translateCodes(codes) {
  if (!codes || !codes.length) return "";
  return codes.map((c) => REASON_LABELS[c] || c).join("；");
}

function fmtStat(v, unit = "") {
  if (v === null || v === undefined) return "未知";
  return `${v}${unit}`;
}

let isShellMode = false;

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
      document.getElementById("mode-badge").textContent = "控制端控制台";
      document.getElementById("token-box").style.display = "none";
      return;
    }
  } catch {
    // hub mode
  }
  isShellMode = false;
  document.getElementById("mode-badge").textContent = "Hub 管理视图";
}

function renderDevices(devices) {
  const grid = document.getElementById("devices-grid");
  if (!devices || !devices.length) {
    grid.innerHTML = `<div class="card">暂无已注册设备。请先在主机运行 remotehub-agent enroll 与 run。</div>`;
    return;
  }
  grid.innerHTML = devices.map((d) => {
    const sup = (d.modes && d.modes.support) || { available: false, reasons: ["unknown"] };
    const hf = (d.modes && d.modes.high_fps) || { available: false, reasons: ["unknown"] };
    const caps = d.capabilities || {};
    const dispText = (caps.max_width && caps.max_height)
      ? `${caps.max_width}×${caps.max_height} @ ${caps.max_fps || "未知"} Hz`
      : "未知";
    const busyLease = (d.leases || []).find((l) => l.state !== "released");
    const netPaths = [];
    if (d.network && d.network.lan) netPaths.push("局域网");
    if (d.network && d.network.ipv6) netPaths.push("IPv6");
    if (d.network && d.network.wireguard) netPaths.push("WireGuard");
    const reasonLines = [];
    if (!sup.available) reasonLines.push(`普通协助不可用：${translateCodes(sup.reasons)}`);
    if (!hf.available) reasonLines.push(`高刷新不可用：${translateCodes(hf.reasons)}`);
    if (hf.warnings && hf.warnings.length) reasonLines.push(`提示：${translateCodes(hf.warnings)}`);

    return `
      <div class="card">
        <div class="card-head">
          <div class="card-title">${d.name || d.device_id}</div>
          <span class="pill ${d.online ? "online" : "offline"}">${d.revoked ? "已撤销" : (d.online ? "在线" : "离线")}</span>
        </div>
        <div class="meta">
          <div><b>设备 ID：</b>${d.device_id}</div>
          <div><b>系统版本：</b>${d.platform || "未知"} ${d.os_version || ""}</div>
          <div><b>屏幕与刷新率：</b>${dispText}</div>
          <div><b>RustDesk：</b>${d.rustdesk?.installed === "yes" ? (d.rustdesk.online ? `可用 (${d.rustdesk.peer_id})` : "已安装但未运行") : "未安装/未知"}</div>
          <div><b>Sunshine：</b>${d.sunshine?.installed === "yes" ? (d.sunshine.running ? `运行中 (${d.sunshine.host_id})` : "已安装但未运行") : "未安装/未知"}</div>
          <div><b>编码器：</b>${caps.encoder_name || "未知"} (${(caps.codecs || []).join("/") || "未知"})</div>
          <div><b>占用状态：</b>${busyLease ? `被会话 ${busyLease.owner_session_id} 占用 (${busyLease.mode})` : "空闲"}</div>
          <div><b>网络路径：</b>${netPaths.join(" / ") || "未知"}</div>
          <div><b>最近权限错误：</b>${d.last_permission_error || "无"}</div>
        </div>
        ${reasonLines.length ? `<div class="reasons">${reasonLines.join("<br/>")}</div>` : ""}
        <div class="actions">
          <button class="btn" ${sup.available && !busyLease ? "" : "disabled"} onclick="startSession('${d.device_id}','support')">普通远程协助</button>
          <button class="btn high" ${hf.available && !busyLease ? "" : "disabled"} onclick="startSession('${d.device_id}','high_fps')">高刷新</button>
          <button class="btn danger" onclick="revokeDevice('${d.device_id}')">撤销设备</button>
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
          <div class="card-title">${s.session_id} · ${s.mode} (${s.adapter})</div>
          <span class="pill ${active ? "online" : "offline"}">${s.state}</span>
        </div>
        <div class="meta">
          <b>目标设备：</b>${s.device_id} · <b>网络路径：</b>${s.network_path || "未知"} ·
          <b>目标分辨率：</b>${s.requested_resolution} @ ${s.requested_fps}fps
          ${s.error_code ? `<br/><b>错误：</b>${s.error_code} ${s.error_detail || ""}` : ""}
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
        ${active ? `<div class="actions"><button class="btn danger" onclick="stopSession('${s.session_id}')">停止会话</button></div>` : ""}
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
      <div class="meta"><b>${e.timestamp || ""}</b> · ${e.event || ""} · 会话 ${e.session_id || "-"} · 设备 ${e.device_id || "-"} · 协议 ${e.adapter || "-"} · 路径 ${e.network_path || "-"} ${e.error_code ? `· 错误 ${e.error_code}` : ""}</div>
    </div>
  `).join("");
}

window.startSession = async (deviceId, mode) => {
  const preset = document.getElementById("preset-select").value;
  try {
    if (isShellMode) {
      await apiFetch("/api/shell/connect", {
        method: "POST",
        body: JSON.stringify({ device_id: deviceId, mode, preset }),
      });
    } else {
      const s = await apiFetch("/v1/sessions", {
        method: "POST",
        body: JSON.stringify({ device_id: deviceId, mode, permissions: { view: true, input: true } }),
      });
      await apiFetch(`/v1/sessions/${s.session_id}/prepare`, { method: "POST", body: "{}" });
    }
    await refreshAll();
  } catch (err) {
    const reasons = err.data && err.data.reasons ? translateCodes(err.data.reasons) : err.message;
    alert("无法发起会话：" + reasons);
  }
};

window.stopSession = async (sessionId) => {
  try {
    await apiFetch(`/v1/sessions/${sessionId}/stop`, { method: "POST", body: JSON.stringify({ reason: "operator_stop" }) });
    await refreshAll();
  } catch (err) {
    alert("停止失败：" + err.message);
  }
};

window.revokeDevice = async (deviceId) => {
  if (!confirm(`确认撤销设备 ${deviceId}？撤销后该设备的新会话和 Agent 令牌将被拒绝。`)) return;
  try {
    await apiFetch(`/v1/devices/${deviceId}/revoke`, { method: "POST", body: "{}" });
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
    document.getElementById("devices-grid").innerHTML = `<div class="card">无法加载设备列表：${e.message}</div>`;
  }
  try {
    const sess = await apiFetch("/v1/sessions");
    renderSessions(sess.sessions || []);
  } catch {}
  try {
    const aud = await apiFetch("/v1/audit?limit=50");
    renderAudit(aud.entries || []);
  } catch {}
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
