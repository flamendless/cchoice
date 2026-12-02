#!/usr/bin/env bash
# Linode / Ubuntu: start an already-built cchoice API (no git pull, no compile).
#
# Prerequisites: Go, mage, .env, binary from `mage prod` or `mage dev`.
# Default clone path on server: /root/cchoice (prod) or /root/cchoice-dev (dev).
#
# Usage:
#   chmod +x scripts/linode-start.sh
#   ./scripts/linode-start.sh [--prod|--dev] start
#   ./scripts/linode-start.sh status
#   ./scripts/linode-start.sh stop
#
# systemd (root; clone at /root/cchoice):
#   cp scripts/systemd/cchoice.service.example /etc/systemd/system/cchoice.service
#   systemctl daemon-reload && systemctl enable --now cchoice

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export PATH="${HOME}/go/bin:${PATH}"

TIER=prod
CMD=start

usage() {
	cat <<'USAGE'
Usage: ./scripts/linode-start.sh [--prod|--dev] {start|stop|status|preflight|foreground}

  start       migrate, stop old process, nohup API (logs: ./out)
  stop        stop matching API process
  status      show whether API is running
  preflight   migrations only; verify binary exists
  foreground  exec API in foreground (for systemd ExecStart)

Default tier: --prod (./tmp/cchoiceprod api). Dev: --dev (./tmp/cchoicedev api).
USAGE
}

load_env() {
	if [[ -f .env ]]; then
		set -a
		# shellcheck disable=SC1091
		source .env
		set +a
	fi
}

resolve_tier() {
	case "$TIER" in
	prod)
		BIN="${ROOT}/tmp/cchoiceprod"
		PROCESS_PATTERN="./tmp/cchoiceprod api"
		;;
	dev)
		BIN="${ROOT}/tmp/cchoicedev"
		PROCESS_PATTERN="./tmp/cchoicedev api"
		;;
	*)
		echo "Error: invalid tier ${TIER}" >&2
		exit 1
		;;
	esac
}

run_migrations() {
	if ! command -v mage >/dev/null 2>&1; then
		echo "Error: mage not found on PATH (install mage or add ~/go/bin to PATH)." >&2
		exit 1
	fi
	echo "Running migrations (mage dbUp)..."
	if ! mage dbUp; then
		echo "Error: mage dbUp failed." >&2
		exit 1
	fi
	echo "Running post-migrate scripts (mage datamigrateup)..."
	if ! mage datamigrateup; then
		echo "Error: mage datamigrateup failed." >&2
		exit 1
	fi
}

require_binary() {
	if [[ ! -x "$BIN" ]]; then
		echo "Error: missing executable ${BIN}. Build with: mage prod (or mage dev), or run sshdeploy." >&2
		exit 1
	fi
}

api_cmd() {
	printf '%s' "${BIN} api"
}

is_running() {
	pgrep -af "$PROCESS_PATTERN" >/dev/null 2>&1
}

do_stop() {
	if is_running; then
		pkill -f "$PROCESS_PATTERN" || true
		sleep 1
	fi
	if is_running; then
		echo "Warning: process may still be running." >&2
		return 1
	fi
	echo "Stopped (or no process was running)."
}

do_status() {
	if is_running; then
		echo "Running (${TIER}):"
		pgrep -af "$PROCESS_PATTERN" || true
	else
		echo "Not running (${TIER})."
	fi
}

do_preflight() {
	load_env
	resolve_tier
	require_binary
	run_migrations
	echo "Preflight OK (${TIER})."
}

do_foreground() {
	load_env
	resolve_tier
	require_binary
	# shellcheck disable=SC2086
	exec "$BIN" api
}

do_start() {
	load_env
	resolve_tier
	require_binary
	run_migrations
	do_stop || true
	echo "Starting: $(api_cmd)"
	nohup "$BIN" api >"${ROOT}/out" 2>&1 &
	disown
	sleep 1
	if is_running; then
		echo "API is running (${TIER}). Log: ${ROOT}/out"
	else
		echo "Warning: API may not have started. Check ${ROOT}/out" >&2
		exit 1
	fi
}

while [[ $# -gt 0 ]]; do
	case "$1" in
	--prod | -p)
		TIER=prod
		;;
	--dev | -d)
		TIER=dev
		;;
	-h | --help)
		usage
		exit 0
		;;
	start | stop | status | preflight | foreground)
		CMD="$1"
		;;
	*)
		echo "Error: unknown argument '$1'." >&2
		usage >&2
		exit 1
		;;
	esac
	shift
done

case "$CMD" in
start) do_start ;;
stop) load_env; resolve_tier; do_stop ;;
status) load_env; resolve_tier; do_status ;;
preflight) do_preflight ;;
foreground) do_foreground ;;
*)
	usage >&2
	exit 1
	;;
esac
