#!/usr/bin/env bash
# Start API on E2E_PORT using repo .env and e2e.db (for catalog screenshots / QA).
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

E2E_PORT="${E2E_PORT:-7332}"
set -a
# shellcheck disable=SC1091
source "$ROOT_DIR/.env"
set +a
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