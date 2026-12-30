-- +goose Up
ALTER TABLE finance_settings
    DROP COLUMN voucher_supervisor,
    DROP COLUMN spending_since;

-- +goose Down
ALTER TABLE finance_settings
    ADD COLUMN voucher_supervisor TEXT NOT NULL DEFAULT '',
    ADD COLUMN spending_since DATE NOT NULL DEFAULT CURRENT_DATE;
