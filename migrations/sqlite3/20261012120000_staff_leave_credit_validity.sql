-- +goose Up
-- +goose StatementBegin
ALTER TABLE tbl_staff_leave_credit_grants ADD COLUMN valid_from TEXT NOT NULL DEFAULT (datetime('now'));
ALTER TABLE tbl_staff_leave_credit_grants ADD COLUMN valid_until TEXT NOT NULL DEFAULT (datetime('now', '+1 year'));

UPDATE tbl_staff_leave_credit_grants
SET
    valid_from = COALESCE(created_at, datetime('now')),
    valid_until = datetime(COALESCE(created_at, datetime('now')), '+1 year');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- SQLite: cannot drop columns without table rebuild; forward-only shape.
-- +goose StatementEnd