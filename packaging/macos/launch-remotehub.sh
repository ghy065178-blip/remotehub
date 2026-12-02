#!/usr/bin/env bash
set -euo pipefail

DIR="$(cd "$(dirname "$0")" && pwd)"
LOG_DIR="${HOME}/Library/Logs/RemoteHub"
mkdir -p "${LOG_DIR}"
CFG_FILE="${HOME}/.remotehub/controller.json"

if [ ! -f "${CFG_FILE}" ]; then
  mkdir -p "${HOME}/.remotehub"
  cat > "${CFG_FILE}" <<'EOF'
{
  "hub_url": "http://127.0.0.1:8780",
  "token": ""
}
EOF
  chmod 600 "${CFG_FILE}"
fi

# Start local controller UI server if not already listening on 47900
if ! pgrep -f "${DIR}/remotehub ui" >/dev/null 2>&1; then
  nohup "${DIR}/remotehub" ui -listen 127.0.0.1:47900 >>"${LOG_DIR}/ui.log" 2>&1 &
  sleep 1
fi

open "http://127.0.0.1:47900"
