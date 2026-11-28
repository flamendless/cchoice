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
export CPOINT_HMAC_SECRET="${CPOINT_HMAC_SECRET:-e2e-local-cpoint-secret}"
export BUSINESS_LAT="${BUSINESS_LAT:-14.5995}"
export BUSINESS_LNG="${BUSINESS_LNG:-120.9842}"
export BUSINESS_ADDRESS="${BUSINESS_ADDRESS:-E2E Store}"
export BUSINESS_LINE1="${BUSINESS_LINE1:-E2E Line 1}"
export BUSINESS_LINE2="${BUSINESS_LINE2:-Metro Manila}"
export BUSINESS_CITY="${BUSINESS_CITY:-Manila}"
export BUSINESS_STATE="${BUSINESS_STATE:-NCR}"
export BUSINESS_POSTAL_CODE="${BUSINESS_POSTAL_CODE:-1000}"
export BUSINESS_COUNTRY="${BUSINESS_COUNTRY:-PH}"
export GOOGLE_MAPS_API_KEY="${GOOGLE_MAPS_API_KEY:-e2e-dummy-maps-key}"
export PORT_FS="${PORT_FS:-7070}"

mkdir -p logs
exec ./tmp/main api