#!/usr/bin/env bash
set -euo pipefail

E2E_DB_NAME="${E2E_DB_NAME:-e2e.db}"
E2E_DB_PATH="file:./${E2E_DB_NAME}"
ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR"

load_e2e_env() {
	if [[ ! -f "$ROOT_DIR/.env" ]]; then
		return
	fi
	set -a
	# shellcheck disable=SC1091
	source "$ROOT_DIR/.env"
	set +a
	export DB_URL="${DB_URL:-file:./${E2E_DB_NAME:-e2e.db}}"
	export GOOSE_DBSTRING="${GOOSE_DBSTRING:-$DB_URL}"
	export APP_ENV="${APP_ENV:-LOCAL}"
	# Sqids panics if ENCODE_SALT has duplicate runes; keep e2e deterministic.
	export ENCODE_SALT=abcdefghijklmnopqrstuvwxyz
}

# Password123 — same convention as customer/admin e2e fixtures.
E2E_STAFF_PASSWORD_HASH='$2a$10$bxxt5UWXU3QJXGMe1tM8cO4MVqkS5zU4eXxBI32ORXHgkDS7deWPq'

patch_e2e_local_product_image_urls() {
	# LOCAL staticfs serves webp with image/*; /products/image returns a data-URI body (text/plain) which <img> cannot load.
	echo "Patching e2e product image CDN URLs to static paths..."
	sqlite3 "$E2E_DB_NAME" <<'SQL'
UPDATE tbl_product_images
SET
	cdn_url = '/cchoice/' || thumbnail,
	cdn_url_thumbnail = '/cchoice/' || replace(thumbnail, '640x640', '1280x1280')
WHERE thumbnail IS NOT NULL
	AND thumbnail != ''
	AND thumbnail != 'static/images/empty_96x96.webp';
SQL
}

ensure_e2e_product_image_variants() {
	if [[ ! -d ./cmd/web/static/images/product_images/bosch/original ]]; then
		echo "e2e-seed: no Bosch product originals; skipping image variants"
		return 0
	fi
	local sample="./cmd/web/static/images/product_images/bosch/webp/640x640/GBL_650.webp"
	if [[ -f "$sample" ]]; then
		echo "e2e product webp variants already present"
		return 0
	fi
	echo "Generating e2e product image variants (dev-only static assets)..."
	if [[ ! -x ./tmp/genimages ]]; then
		go build -tags="imageprocessing,staticfs" -o ./tmp/genimages .
	fi
	./tmp/genimages prepare_image_variants \
		--inpath=./cmd/web/static/images/product_images/bosch \
		--outpath=./cmd/web/static/images/product_images
}

populate_product_slugs_for_e2e() {
	echo "Populating product slugs for e2e..."
	# Slugs are seeded via migration/datamigrate markers before products exist; always refresh.
	sqlite3 "$E2E_DB_NAME" "UPDATE tbl_products SET slug = NULL;"
	export DB_URL="$E2E_DB_PATH"
	export GOOSE_DBSTRING="$E2E_DB_PATH"
	if ! go run -tags="fts5,staticfs" ./main.go populate_product_slugs --dry-run=false; then
		echo "e2e-seed: populate_product_slugs failed" >&2
		return 1
	fi
	# populate_product_slugs collides without power/specs (e.g. GBL blowers); pin cart/search fixture slugs.
	sqlite3 "$E2E_DB_NAME" <<'SQL'
UPDATE tbl_products SET slug = 'bosch-blowers-gbl-650w'
WHERE serial = 'BOSCH-GBL-26-0';
UPDATE tbl_products SET slug = 'bosch-blowers-gbl-82270'
WHERE serial = 'BOSCH-GBL-173-0';
SQL
}

bootstrap_db() {
	load_e2e_env
	echo "Bootstrapping e2e database..."
	rm -f "$E2E_DB_NAME" "${E2E_DB_NAME}-shm" "${E2E_DB_NAME}-wal"

	if [[ ! -x ./tmp/goose ]]; then
		echo "Building goose..."
		git submodule update --init --recursive ./cmd/goose
		(
			cd ./cmd/goose
			go mod tidy
			go build -tags="no_postgres,no_mysql,no_clickhouse,no_mssql,no_vertica,no_ydb" -o ../../tmp/goose ./cmd/goose
		)
		chmod +x ./tmp/goose
	fi

	go tool sqlc generate

	export DB_URL="$E2E_DB_PATH"
	export GOOSE_DBSTRING="$E2E_DB_PATH"
	./tmp/goose up

	go run -tags="fts5,staticfs" ./main.go parse_products \
		-p assets/xlsx/bosch.xlsx \
		-s DATABASE -t BOSCH \
		--use_db --db_path "$E2E_DB_PATH" \
		--verify_prices=1 --panic_on_error=1 \
		--images_basepath=./cmd/web/static/images/product_images/bosch/original/ \
		--images_format=webp

	ensure_e2e_product_image_variants
	populate_product_slugs_for_e2e
	patch_e2e_local_product_image_urls
}

seed_staff() {
	if [[ ! -f "$E2E_DB_NAME" ]]; then
		echo "e2e-seed: $E2E_DB_NAME not found; skipping staff seed"
		return
	fi

	echo "Seeding e2e staff accounts..."
	sqlite3 "$E2E_DB_NAME" <<SQL
INSERT INTO tbl_staffs (
    first_name,
    middle_name,
    last_name,
    birthdate,
    sex,
    date_hired,
    time_in_schedule,
    time_out_schedule,
    position,
    user_type,
    email,
    mobile_no,
    password,
    require_in_shop,
    status,
    created_at,
    updated_at,
    deleted_at
)
SELECT
    'Test',
    'E2E',
    'Superuser',
    '1990-01-15',
    'M',
    '2020-01-01',
    NULL,
    NULL,
    'E2E Superuser',
    'SUPERUSER',
    'e2e-superuser@cchoice.test',
    '9171234567',
    '${E2E_STAFF_PASSWORD_HASH}',
    0,
    'REGULAR',
    datetime('now'),
    datetime('now'),
    '1970-01-01 00:00:00+00:00'
WHERE NOT EXISTS (
    SELECT 1
    FROM tbl_staffs
    WHERE email = 'e2e-superuser@cchoice.test'
        AND deleted_at = '1970-01-01 00:00:00+00:00'
);

INSERT INTO tbl_staffs (
    first_name,
    middle_name,
    last_name,
    birthdate,
    sex,
    date_hired,
    time_in_schedule,
    time_out_schedule,
    position,
    user_type,
    email,
    mobile_no,
    password,
    require_in_shop,
    status,
    created_at,
    updated_at,
    deleted_at
)
SELECT
    'Test',
    'E2E',
    'Staff',
    '1990-01-15',
    'M',
    '2020-01-01',
    NULL,
    NULL,
    'E2E Staff',
    'STAFF',
    'e2e-staff@cchoice.test',
    '9171234568',
    '${E2E_STAFF_PASSWORD_HASH}',
    0,
    'REGULAR',
    datetime('now'),
    datetime('now'),
    '1970-01-01 00:00:00+00:00'
WHERE NOT EXISTS (
    SELECT 1
    FROM tbl_staffs
    WHERE email = 'e2e-staff@cchoice.test'
        AND deleted_at = '1970-01-01 00:00:00+00:00'
);
SQL
}

if [[ -f "$E2E_DB_NAME" && "${E2E_FORCE_DB:-}" != "1" ]]; then
	echo "e2e.db exists; skipping bootstrap (set E2E_FORCE_DB=1 to rebuild)"
else
	bootstrap_db
fi

seed_staff

seed_admin_demo_data() {
	if [[ ! -f "$E2E_DB_NAME" ]]; then
		return
	fi
	echo "Seeding e2e admin demo data (attendance)..."
	sqlite3 "$E2E_DB_NAME" <<'SQL'
INSERT INTO tbl_staff_attendances (
	staff_id,
	for_date,
	time_in,
	time_out,
	lunch_break_in,
	lunch_break_out,
	created_at,
	updated_at
)
SELECT
	s.id,
	date('now'),
	'08:02',
	'17:01',
	'12:00',
	'13:00',
	datetime('now'),
	datetime('now')
FROM tbl_staffs s
WHERE s.email = 'e2e-superuser@cchoice.test'
	AND NOT EXISTS (
		SELECT 1 FROM tbl_staff_attendances a
		WHERE a.staff_id = s.id AND a.for_date = date('now')
	);
SQL
}

seed_admin_demo_data

ensure_e2e_product_image_variants
patch_e2e_local_product_image_urls

echo "e2e database ready: $E2E_DB_NAME"
