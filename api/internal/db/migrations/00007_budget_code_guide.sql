-- +goose Up
ALTER TABLE finance_settings ADD COLUMN budget_code_guide TEXT NOT NULL DEFAULT '';
UPDATE finance_settings SET budget_code_guide =
'Code, such as HW-CD-01: branch, team and line item number
Line item numbers: 01 Project Materials, 02 Morale, 03 General Events, 05 Merchandise, 50 Discretionary or Pre-Approved, 98 Showcase
Index codes: 390255 client project materials, 368429 everything else';

-- +goose Down
ALTER TABLE finance_settings DROP COLUMN budget_code_guide;
