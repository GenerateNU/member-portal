-- +goose Up
ALTER TABLE finance_requests ADD COLUMN drive_folder_id TEXT;
-- Fails if any receipt exists, rather than losing its file.
ALTER TABLE finance_receipts ADD COLUMN drive_file_id TEXT NOT NULL;
ALTER TABLE finance_receipts DROP COLUMN content;

-- +goose Down
-- Fails if any receipt exists, rather than losing track of its file.
ALTER TABLE finance_receipts ADD COLUMN content BYTEA NOT NULL;
ALTER TABLE finance_receipts ALTER COLUMN content SET STORAGE EXTERNAL;
ALTER TABLE finance_receipts DROP COLUMN drive_file_id;
ALTER TABLE finance_requests DROP COLUMN drive_folder_id;
