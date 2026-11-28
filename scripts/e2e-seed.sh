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

ensure_e2e_catalog_products() {
	if [[ ! -f "$E2E_DB_NAME" ]]; then
		return
	fi
	local count
	count="$(sqlite3 "$E2E_DB_NAME" "SELECT count(*) FROM tbl_products;")"
	if [[ "$count" -gt 0 ]]; then
		return
	fi
	echo "e2e-seed: tbl_products empty; parsing Bosch catalog into $E2E_DB_NAME..."
	load_e2e_env
	export DB_URL="file:./${E2E_DB_NAME}"
	export GOOSE_DBSTRING="$DB_URL"
	go run -tags="fts5,staticfs" ./main.go parse_products \
		-p assets/xlsx/bosch.xlsx \
		-s DATABASE -t BOSCH \
		--use_db --db_path "$DB_URL" \
		--verify_prices=1 --panic_on_error=1 \
		--images_basepath=./cmd/web/static/images/product_images/bosch/original/ \
		--images_format=webp
	populate_product_slugs_for_e2e
	patch_e2e_local_product_image_urls
}

seed_admin_demo_data() {
	if [[ ! -f "$E2E_DB_NAME" ]]; then
		return
	fi
	echo "Seeding e2e admin demo data..."
	sqlite3 "$E2E_DB_NAME" <<SQL
-- Customers
INSERT INTO tbl_customers (
	first_name, middle_name, last_name, birthdate, sex, email, mobile_no, password,
	customer_type, status, created_at, updated_at, deleted_at
)
SELECT 'Ana', 'M', 'Reyes', '1992-05-20', 'F', 'e2e-customer@cchoice.test', '9171000001',
	'${E2E_STAFF_PASSWORD_HASH}', 'CUSTOMER', 'VERIFIED', datetime('now'), datetime('now'),
	'1970-01-01 00:00:00+00:00'
WHERE NOT EXISTS (SELECT 1 FROM tbl_customers WHERE email = 'e2e-customer@cchoice.test');

INSERT INTO tbl_customers (
	first_name, middle_name, last_name, birthdate, sex, email, mobile_no, password,
	customer_type, status, created_at, updated_at, deleted_at
)
SELECT 'Blue', NULL, 'Builders Inc', '1985-01-01', 'M', 'e2e-b2b@cchoice.test', '9171000002',
	'${E2E_STAFF_PASSWORD_HASH}', 'COMPANY', 'VERIFIED', datetime('now'), datetime('now'),
	'1970-01-01 00:00:00+00:00'
WHERE NOT EXISTS (SELECT 1 FROM tbl_customers WHERE email = 'e2e-b2b@cchoice.test');

-- Attendance (superuser + staff, several days)
INSERT INTO tbl_staff_attendances (staff_id, for_date, time_in, time_out, lunch_break_in, lunch_break_out, created_at, updated_at)
SELECT s.id, date('now'), '08:02', '17:01', '12:00', '13:00', datetime('now'), datetime('now')
FROM tbl_staffs s WHERE s.email = 'e2e-superuser@cchoice.test'
	AND NOT EXISTS (SELECT 1 FROM tbl_staff_attendances a WHERE a.staff_id = s.id AND a.for_date = date('now'));

INSERT INTO tbl_staff_attendances (staff_id, for_date, time_in, time_out, lunch_break_in, lunch_break_out, created_at, updated_at)
SELECT s.id, date('now', '-1 day'), '08:10', '17:15', '12:05', '13:05', datetime('now'), datetime('now')
FROM tbl_staffs s WHERE s.email = 'e2e-superuser@cchoice.test'
	AND NOT EXISTS (SELECT 1 FROM tbl_staff_attendances a WHERE a.staff_id = s.id AND a.for_date = date('now', '-1 day'));

INSERT INTO tbl_staff_attendances (staff_id, for_date, time_in, time_out, lunch_break_in, lunch_break_out, created_at, updated_at)
SELECT s.id, date('now'), '08:30', '17:30', '12:00', '13:00', datetime('now'), datetime('now')
FROM tbl_staffs s WHERE s.email = 'e2e-staff@cchoice.test'
	AND NOT EXISTS (SELECT 1 FROM tbl_staff_attendances a WHERE a.staff_id = s.id AND a.for_date = date('now'));

-- Holidays
INSERT INTO tbl_holidays (date, name, type, created_at, updated_at)
SELECT '2026-01-01', 'New Year''s Day', 'PUBLIC', datetime('now'), datetime('now')
WHERE NOT EXISTS (SELECT 1 FROM tbl_holidays WHERE date = '2026-01-01');

INSERT INTO tbl_holidays (date, name, type, created_at, updated_at)
SELECT '2026-06-12', 'Independence Day', 'REGULAR', datetime('now'), datetime('now')
WHERE NOT EXISTS (SELECT 1 FROM tbl_holidays WHERE date = '2026-06-12');

-- Promos
INSERT INTO tbl_promos (title, description, media_url, start_date, end_date, type, status, created_at, updated_at, deleted_at, banner_only, priority)
SELECT 'E2E Summer Tools', 'Demo promo for admin screenshots',
	'/cchoice/static/images/empty_96x96.webp', date('now', '-7 day'), date('now', '+30 day'),
	'BANNER_IMAGE', 'ACTIVE', datetime('now'), datetime('now'), '1970-01-01 00:00:00+00:00', 1, 1
WHERE NOT EXISTS (SELECT 1 FROM tbl_promos WHERE title = 'E2E Summer Tools');

-- Staff time off
INSERT INTO tbl_staff_time_offs (type, start_date, end_date, staff_id, description, approved, approved_by, approved_at, created_at, updated_at)
SELECT 'VL', datetime('now', '+14 day'), datetime('now', '+15 day'), s.id,
	'E2E vacation leave', 1, su.id, datetime('now'), datetime('now'), datetime('now')
FROM tbl_staffs s, tbl_staffs su
WHERE s.email = 'e2e-staff@cchoice.test' AND su.email = 'e2e-superuser@cchoice.test'
	AND NOT EXISTS (
		SELECT 1 FROM tbl_staff_time_offs t WHERE t.staff_id = s.id AND t.description = 'E2E vacation leave'
	);

-- Staff logs
INSERT INTO tbl_staff_logs (staff_id, action, module, result, created_at)
SELECT s.id, 'list', 'orders', 'success', datetime('now', '-2 hours')
FROM tbl_staffs s WHERE s.email = 'e2e-superuser@cchoice.test'
	AND NOT EXISTS (SELECT 1 FROM tbl_staff_logs l WHERE l.module = 'orders' AND l.action = 'list' AND l.staff_id = s.id);

INSERT INTO tbl_staff_logs (staff_id, action, module, result, created_at)
SELECT s.id, 'export', 'products', 'success', datetime('now', '-1 day')
FROM tbl_staffs s WHERE s.email = 'e2e-superuser@cchoice.test'
	AND NOT EXISTS (SELECT 1 FROM tbl_staff_logs l WHERE l.module = 'products' AND l.action = 'export' AND l.staff_id = s.id);

INSERT INTO tbl_staff_logs (staff_id, action, module, result, created_at)
SELECT s.id, 'create', 'customers', 'success', datetime('now', '-3 hours')
FROM tbl_staffs s WHERE s.email = 'e2e-superuser@cchoice.test'
	AND NOT EXISTS (SELECT 1 FROM tbl_staff_logs l WHERE l.module = 'customers' AND l.action = 'create' AND l.staff_id = s.id);

-- Quotations
INSERT INTO tbl_quotations (customer_id, acknowledged_by_staff_id, status, created_at, updated_at)
SELECT c.id, s.id, 'SENT', datetime('now', '-1 day'), datetime('now')
FROM tbl_customers c, tbl_staffs s
WHERE c.email = 'e2e-customer@cchoice.test' AND s.email = 'e2e-superuser@cchoice.test'
	AND NOT EXISTS (
		SELECT 1 FROM tbl_quotations q
		WHERE q.customer_id = c.id AND q.status = 'SENT'
	);

INSERT INTO tbl_quotation_lines (quotation_id, product_id, quantity, original_price_snapshot, sale_price_snapshot, currency, created_at, updated_at)
SELECT q.id, p.id, 2, p.unit_price_with_vat, p.unit_price_with_vat, 'PHP', datetime('now'), datetime('now')
FROM tbl_quotations q
INNER JOIN tbl_customers c ON c.id = q.customer_id AND c.email = 'e2e-customer@cchoice.test'
INNER JOIN tbl_products p ON p.id = (SELECT id FROM tbl_products ORDER BY id LIMIT 1)
WHERE NOT EXISTS (
	SELECT 1 FROM tbl_quotation_lines ql WHERE ql.quotation_id = q.id AND ql.product_id = p.id
);

-- Checkout + order (requires products)
INSERT INTO tbl_checkouts (session_id, created_at, updated_at)
SELECT 'e2e-admin-order-session', datetime('now'), datetime('now')
WHERE NOT EXISTS (SELECT 1 FROM tbl_orders WHERE order_number = 'E2E-10001');

INSERT INTO tbl_checkout_payments (
	id, gateway, checkout_id, status, description, total_amount, checkout_url, client_key,
	reference_number, payment_method_type, paid_at, metadata_remarks, metadata_notes,
	metadata_customer_number, created_at, updated_at
)
SELECT 'e2e-pay-10001', 'MANUAL', c.id, 'PAID', 'E2E payment', 150000, '', '',
	'E2E-REF-10001', 'COD', datetime('now'), '', '', '9171000001', datetime('now'), datetime('now')
FROM tbl_checkouts c
WHERE c.session_id = 'e2e-admin-order-session'
	AND NOT EXISTS (SELECT 1 FROM tbl_checkout_payments WHERE id = 'e2e-pay-10001');

INSERT INTO tbl_checkout_lines (
	checkout_id, product_id, name, serial, description, amount, currency, quantity, created_at, updated_at
)
SELECT c.id, p.id, p.name, p.serial, COALESCE(p.description, ''), p.unit_price_with_vat, 'PHP', 1, datetime('now'), datetime('now')
FROM tbl_checkouts c
INNER JOIN tbl_products p ON p.id = (SELECT id FROM tbl_products ORDER BY id LIMIT 1)
WHERE c.session_id = 'e2e-admin-order-session'
	AND NOT EXISTS (
		SELECT 1 FROM tbl_checkout_lines cl WHERE cl.checkout_id = c.id AND cl.product_id = p.id
	);

INSERT INTO tbl_orders (
	checkout_id, checkout_payment_id, order_number, status,
	customer_name, customer_email, customer_phone,
	billing_address_line1, billing_address_line2, billing_city, billing_state, billing_postal_code, billing_country,
	shipping_address_line1, shipping_address_line2, shipping_city, shipping_state, shipping_postal_code, shipping_country,
	subtotal_amount, shipping_amount, discount_amount, total_amount, currency,
	customer_id, paid_at, created_at, updated_at
)
SELECT c.id, 'e2e-pay-10001', 'E2E-10001', 'CONFIRMED',
	'Ana M Reyes', 'e2e-customer@cchoice.test', '9171000001',
	'123 Rizal St', '', 'Manila', 'NCR', '1000', 'PH',
	'123 Rizal St', '', 'Manila', 'NCR', '1000', 'PH',
	cl.amount, 50000, 0, cl.amount + 50000, 'PHP',
	cust.id, datetime('now'), datetime('now', '-2 day'), datetime('now')
FROM tbl_checkouts c
INNER JOIN tbl_checkout_lines cl ON cl.checkout_id = c.id
INNER JOIN tbl_customers cust ON cust.email = 'e2e-customer@cchoice.test'
WHERE c.session_id = 'e2e-admin-order-session'
	AND NOT EXISTS (SELECT 1 FROM tbl_orders WHERE order_number = 'E2E-10001');

INSERT INTO tbl_order_lines (
	order_id, checkout_line_id, product_id, name, serial, description,
	unit_price, quantity, total_price, currency, created_at, updated_at
)
SELECT o.id, cl.id, cl.product_id, cl.name, cl.serial, cl.description,
	cl.amount, cl.quantity, cl.amount * cl.quantity, 'PHP', datetime('now'), datetime('now')
FROM tbl_orders o
INNER JOIN tbl_checkout_lines cl ON cl.checkout_id = o.checkout_id
WHERE o.order_number = 'E2E-10001'
	AND NOT EXISTS (SELECT 1 FROM tbl_order_lines ol WHERE ol.order_id = o.id);

INSERT INTO tbl_checkouts (session_id, created_at, updated_at)
SELECT 'e2e-admin-order-session-2', datetime('now'), datetime('now')
WHERE NOT EXISTS (SELECT 1 FROM tbl_orders WHERE order_number = 'E2E-10002');

INSERT INTO tbl_checkout_payments (
	id, gateway, checkout_id, status, description, total_amount, checkout_url, client_key,
	reference_number, payment_method_type, paid_at, metadata_remarks, metadata_notes,
	metadata_customer_number, created_at, updated_at
)
SELECT 'e2e-pay-10002', 'MANUAL', c.id, 'PAID', 'E2E payment 2', 89000, '', '',
	'E2E-REF-10002', 'COD', datetime('now'), '', '', '9171000002', datetime('now'), datetime('now')
FROM tbl_checkouts c
WHERE c.session_id = 'e2e-admin-order-session-2'
	AND NOT EXISTS (SELECT 1 FROM tbl_checkout_payments WHERE id = 'e2e-pay-10002');

INSERT INTO tbl_checkout_lines (
	checkout_id, product_id, name, serial, description, amount, currency, quantity, created_at, updated_at
)
SELECT c.id, p.id, p.name, p.serial, COALESCE(p.description, ''), p.unit_price_with_vat, 'PHP', 1, datetime('now'), datetime('now')
FROM tbl_checkouts c
INNER JOIN tbl_products p ON p.id = (SELECT id FROM tbl_products ORDER BY id LIMIT 1 OFFSET 1)
WHERE c.session_id = 'e2e-admin-order-session-2'
	AND (SELECT count(*) FROM tbl_products) > 1
	AND NOT EXISTS (
		SELECT 1 FROM tbl_checkout_lines cl WHERE cl.checkout_id = c.id
	);

INSERT INTO tbl_orders (
	checkout_id, checkout_payment_id, order_number, status,
	customer_name, customer_email, customer_phone,
	billing_address_line1, billing_address_line2, billing_city, billing_state, billing_postal_code, billing_country,
	shipping_address_line1, shipping_address_line2, shipping_city, shipping_state, shipping_postal_code, shipping_country,
	subtotal_amount, shipping_amount, discount_amount, total_amount, currency,
	customer_id, paid_at, created_at, updated_at
)
SELECT c.id, 'e2e-pay-10002', 'E2E-10002', 'PROCESSING',
	'Blue Builders Inc', 'e2e-b2b@cchoice.test', '9171000002',
	'456 Corp Ave', 'Unit 2', 'Quezon City', 'NCR', '1100', 'PH',
	'456 Corp Ave', 'Unit 2', 'Quezon City', 'NCR', '1100', 'PH',
	COALESCE((SELECT SUM(amount * quantity) FROM tbl_checkout_lines WHERE checkout_id = c.id), 0),
	39000, 0,
	COALESCE((SELECT SUM(amount * quantity) FROM tbl_checkout_lines WHERE checkout_id = c.id), 0) + 39000,
	'PHP', cust.id, datetime('now'), datetime('now', '-1 day'), datetime('now')
FROM tbl_checkouts c
INNER JOIN tbl_customers cust ON cust.email = 'e2e-b2b@cchoice.test'
WHERE c.session_id = 'e2e-admin-order-session-2'
	AND NOT EXISTS (SELECT 1 FROM tbl_orders WHERE order_number = 'E2E-10002');
SQL
}

ensure_e2e_catalog_products
seed_admin_demo_data

ensure_e2e_product_image_variants
patch_e2e_local_product_image_urls

echo "e2e database ready: $E2E_DB_NAME"
