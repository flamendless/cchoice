-- name: CreateStaffLeaveCreditGrant :one
INSERT INTO tbl_staff_leave_credit_grants (
    staff_id,
    hours,
    note,
    granted_by,
    valid_from,
    valid_until,
    created_at,
    updated_at
) VALUES (
    ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now')
) RETURNING id;

-- name: SumActiveStaffLeaveCreditHours :one
SELECT COALESCE(SUM(hours), 0)
FROM tbl_staff_leave_credit_grants
WHERE staff_id = ?
  AND datetime('now') >= valid_from
  AND datetime('now') <= valid_until;

-- name: NearestActiveStaffLeaveCreditValidUntil :one
SELECT valid_until
FROM tbl_staff_leave_credit_grants
WHERE staff_id = ?
  AND datetime('now') >= valid_from
  AND datetime('now') <= valid_until
ORDER BY valid_until ASC
LIMIT 1;