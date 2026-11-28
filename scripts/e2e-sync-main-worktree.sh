#!/usr/bin/env bash
# Share seeded e2e.db and generated product webp assets with the origin/main worktree for before/after captures.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
MAIN_DIR="${E2E_MAIN_WORKTREE:-/agent/repos/cchoice-main-snap}"

if [[ ! -d "$MAIN_DIR" ]]; then
	echo "e2e-sync-main-worktree: missing worktree at $MAIN_DIR" >&2
	exit 1
fi

if command -v sqlite3 >/dev/null 2>&1; then
	sqlite3 "$ROOT_DIR/e2e.db" "PRAGMA wal_checkpoint(TRUNCATE);"
fi
cp -f "$ROOT_DIR/e2e.db" "$MAIN_DIR/e2e.db"
rm -f "$MAIN_DIR/e2e.db-shm" "$MAIN_DIR/e2e.db-wal"

src="$ROOT_DIR/cmd/web/static/images/product_images/bosch/webp"
dst="$MAIN_DIR/cmd/web/static/images/product_images/bosch/webp"
if [[ -d "$src" ]]; then
	rm -rf "$dst"
	mkdir -p "$(dirname "$dst")"
	cp -a "$src" "$dst"
fi

echo "Synced e2e.db and product webp assets to $MAIN_DIR"