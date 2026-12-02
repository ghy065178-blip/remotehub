#!/usr/bin/env bash
set -euo pipefail

# Installs RemoteHub Host Agent as a user LaunchAgent on macOS.
# Usage: ./install-agent.sh <hub-url> <enrollment-code> [device-name]

HUB_URL="${1:-}"
ENROLL_CODE="${2:-}"
DEVICE_NAME="${3:-$(hostname -s)}"

if [ -z "${HUB_URL}" ] || [ -z "${ENROLL_CODE}" ]; then
  echo "用法: $0 <hub-url> <enrollment-code> [device-name]" >&2
  exit 2
fi

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
APP_BIN="${SCRIPT_DIR}/RemoteHub.app/Contents/MacOS/remotehub-agent"
if [ ! -x "${APP_BIN}" ]; then
  APP_BIN="/Applications/RemoteHub.app/Contents/MacOS/remotehub-agent"
fi
if [ ! -x "${APP_BIN}" ]; then
  echo "错误：未找到 remotehub-agent，请先将 RemoteHub.app 拖入 /Applications。" >&2
  exit 1
fi

CFG_DIR="${HOME}/Library/Application Support/RemoteHub"
LOG_DIR="${HOME}/Library/Logs/RemoteHub"
PLIST_DIR="${HOME}/Library/LaunchAgents"
PLIST_PATH="${PLIST_DIR}/io.remotehub.agent.plist"
mkdir -p "${CFG_DIR}" "${LOG_DIR}" "${PLIST_DIR}"

"${APP_BIN}" enroll -hub "${HUB_URL}" -code "${ENROLL_CODE}" -name "${DEVICE_NAME}" -config "${CFG_DIR}/agent.json"

cat > "${PLIST_PATH}" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>io.remotehub.agent</string>
  <key>ProgramArguments</key>
  <array>
    <string>${APP_BIN}</string>
    <string>run</string>
    <string>-config</string>
    <string>${CFG_DIR}/agent.json</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <true/>
  <key>StandardOutPath</key>
  <string>${LOG_DIR}/agent.out.log</string>
  <key>StandardErrorPath</key>
  <string>${LOG_DIR}/agent.err.log</string>
</dict>
</plist>
EOF

launchctl unload "${PLIST_PATH}" >/dev/null 2>&1 || true
launchctl load "${PLIST_PATH}"
echo "RemoteHub Host Agent 已注册并启动。"
echo "请在 系统设置 -> 隐私与安全性 中为 RustDesk、Sunshine 授予“屏幕录制”与“辅助功能”权限。"
