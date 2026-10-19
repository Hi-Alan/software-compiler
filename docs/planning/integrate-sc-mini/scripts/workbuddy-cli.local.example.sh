#!/usr/bin/env bash
# 复制为 workbuddy-cli.local.sh 并填入 CODEBUDDY_API_KEY（*.local.sh 已在 .gitignore）
set -euo pipefail

export CODEBUDDY_FORCE_LITE_WB_BUNDLE=1
export WORKBUDDY_CONFIG_DIR="${WORKBUDDY_CONFIG_DIR:-$HOME/.workbuddy}"
export CODEBUDDY_API_KEY="<paste-from-console>"

CODEBUDDY_BIN="${CODEBUDDY_BIN:-/Applications/WorkBuddy.app/Contents/Resources/app.asar.unpacked/cli/bin/codebuddy}"
ROOT="$(cd "$(dirname "$0")/../../../.." && pwd)"
cd "$ROOT"

exec "$CODEBUDDY_BIN" "$@"
