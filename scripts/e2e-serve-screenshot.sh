#!/usr/bin/env bash
# Start API on E2E_PORT using repo .env and e2e.db (for catalog screenshots / QA).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
DEFAULT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
ROOT_DIR="${E2E_REPO_ROOT:-$DEFAULT_ROOT}"
cd "$ROOT_DIR"

E2E_PORT="${E2E_PORT:-7332}"
ENV_FILE="${E2E_ENV_FILE:-$DEFAULT_ROOT/.env}"
if [[ -f "$ENV_FILE" ]]; then
	set -a
	# shellcheck disable=SC1090
	source "$ENV_FILE"
	set +a
fi
export APP_ENV=LOCAL
export DB_URL="file:./e2e.db"
export GOOSE_DBSTRING="file:./e2e.db"
export PORT="$E2E_PORT"
export FSMODE="${FSMODE:-staticfs}"
export USEHTTP2=0
export ENCODE_SALT=abcdefghijklmnopqrstuvwxyz
export PORT_FS="${PORT_FS:-7070}"

mkdir -p logs
exec ./tmp/main api