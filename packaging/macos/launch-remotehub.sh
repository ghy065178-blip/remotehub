#!/usr/bin/env bash
set -euo pipefail

DIR="$(cd "$(dirname "$0")" && pwd)"
LOG_DIR="${HOME}/Library/Logs/RemoteHub"
mkdir -p "${LOG_DIR}"
CFG_FILE="${HOME}/.remotehub/controller.json"

# Single-software all-in-one launch: if no remote hub is configured yet, start embedded Hub + UI together.
LAUNCH_ARGS=("launch" "-ui-listen" "127.0.0.1:47900")
if [ ! -f "${CFG_FILE}" ] || grep -q "127.0.0.1:8780" "${CFG_FILE}" 2>/dev/null; then
  LAUNCH_ARGS=("launch" "-with-hub" "-hub-listen" "0.0.0.0:8780" "-ui-listen" "127.0.0.1:47900")
fi

if ! pgrep -f "${DIR}/remotehub launch" >/dev/null 2>&1; then
  nohup "${DIR}/remotehub" "${LAUNCH_ARGS[@]}" >>"${LOG_DIR}/ui.log" 2>&1 &
  sleep 1
fi

open "http://127.0.0.1:47900"
