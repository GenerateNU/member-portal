-- +goose Up
CREATE TABLE finance_budgets (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code            TEXT    NOT NULL UNIQUE,
    branch          TEXT    NOT NULL,
    team            TEXT    NOT NULL,
    line_item       TEXT    NOT NULL,
    index_code      TEXT    NOT NULL,
    restricted      BOOLEAN NOT NULL DEFAULT false,
    active          BOOLEAN NOT NULL DEFAULT true,
    allocated_cents BIGINT  CONSTRAINT finance_budgets_allocation_not_negative CHECK (allocated_cents >= 0)
);

-- A single row: the primary key can only be true.
CREATE TABLE finance_settings (
    id                 BOOLEAN PRIMARY KEY DEFAULT true CHECK (id),
    order_notice       TEXT NOT NULL DEFAULT '',
    voucher_supervisor TEXT NOT NULL DEFAULT '',
    spending_since     DATE NOT NULL DEFAULT CURRENT_DATE
);
INSERT INTO finance_settings DEFAULT VALUES;

CREATE TABLE finance_requests (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind            TEXT        NOT NULL,
    status          TEXT        NOT NULL,
    requester_id    BIGINT      NOT NULL REFERENCES users (id),
    budget_id       BIGINT      NOT NULL REFERENCES finance_budgets (id),
    description     TEXT        NOT NULL,
    requested_cents BIGINT      NOT NULL CHECK (requested_cents > 0),
    final_cents     BIGINT      CHECK (final_cents >= 0),
    product_url     TEXT,
    vendor          TEXT,
    unit_cost_cents BIGINT,
    quantity        INTEGER,
    purchased_on    DATE,
    mailing_address TEXT,
    pre_approved    BOOLEAN     NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    archived_at     TIMESTAMPTZ,
    CONSTRAINT finance_requests_archived_when_finished CHECK (
        archived_at IS NULL OR status IN ('arrived', 'paid', 'rejected', 'cancelled')),
    CONSTRAINT finance_requests_fields_match_kind CHECK (
        (kind = 'order'
            AND status IN ('pending_review', 'approved', 'ordered', 'arrived', 'rejected', 'cancelled')
            AND num_nulls(product_url, vendor, unit_cost_cents, quantity) = 0)
        OR (kind = 'reimbursement'
            AND status IN ('missing_receipt', 'in_review', 'approved', 'paid', 'rejected', 'cancelled')
            AND num_nulls(purchased_on, mailing_address) = 0)
    )
);
CREATE INDEX finance_requests_requester_newest_first ON finance_requests (requester_id, id DESC);
CREATE INDEX finance_requests_budget ON finance_requests (budget_id);

-- +goose StatementBegin
CREATE FUNCTION refuse_finance_request_deletion() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'orders and reimbursements are never deleted: set archived_at instead';
END
$$;
-- +goose StatementEnd
CREATE TRIGGER finance_requests_are_never_deleted BEFORE DELETE OR TRUNCATE ON finance_requests
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_finance_request_deletion();

CREATE TABLE finance_request_events (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id  BIGINT      NOT NULL REFERENCES finance_requests (id),
    action      TEXT        NOT NULL DEFAULT 'status' CHECK (action IN ('status', 'archived', 'restored')),
    status      TEXT        NOT NULL,
    final_cents BIGINT,
    note        TEXT        NOT NULL DEFAULT '',
    actor_id    BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX finance_request_events_request ON finance_request_events (request_id, id);

CREATE TABLE finance_receipts (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id   BIGINT      NOT NULL REFERENCES finance_requests (id),
    filename     TEXT        NOT NULL,
    content_type TEXT        NOT NULL,
    size_bytes   INTEGER     NOT NULL,
    content      BYTEA       NOT NULL,
    uploaded_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Images and PDFs are already compressed.
ALTER TABLE finance_receipts ALTER COLUMN content SET STORAGE EXTERNAL;
CREATE INDEX finance_receipts_request ON finance_receipts (request_id, id);

INSERT INTO finance_budgets (code, branch, team, line_item, index_code, restricted) VALUES
    ('SH-OT-50', 'Shared', 'Other', 'Pre-Approved', '368429', false),
    ('MG-DR-50', 'Management', 'Director', 'Discretionary', '368429', true),
    ('MG-DR-02', 'Management', 'Director', 'Morale', '368429', true),
    ('OP-OT-98', 'Organizational Strategy', 'Operations', 'Showcase', '368429', false),
    ('OP-OT-05', 'Organizational Strategy', 'Operations', 'Merchandise', '368429', false),
    ('OP-IN-03', 'Organizational Strategy', 'Alumni Relations & Strategy', 'General Events', '368429', false),
    ('OP-EX-03', 'Organizational Strategy', 'External Relations & Content', 'General Events', '368429', false),
    ('OP-OT-02', 'Organizational Strategy', 'Operations', 'Morale', '368429', false),
    ('MK-MK-01', 'Organizational Strategy', 'Marketing', 'Project Materials', '368429', false),
    ('MK-MK-02', 'Organizational Strategy', 'Marketing', 'Morale', '368429', false),
    ('FN-FN-02', 'Organizational Strategy', 'Finance', 'Morale', '368429', false),
    ('OP-IT-03', 'Organizational Strategy', 'Internal Traditions', 'General Events', '368429', false),
    ('HW-CH-02', 'Hardware', 'Chiefs', 'Morale', '368429', false),
    ('HW-CD-01', 'Hardware', 'Cicada Health', 'Project Materials', '390255', false),
    ('HW-AX-01', 'Hardware', 'Automated X-Ray', 'Project Materials', '390255', false),
    ('HW-MF-01', 'Hardware', 'Mycsology Foods', 'Project Materials', '390255', false),
    ('HW-AV-01', 'Hardware', 'Affectrum Vault', 'Project Materials', '390255', false),
    ('HW-CD-02', 'Hardware', 'Cicada Health', 'Morale', '368429', false),
    ('HW-AX-02', 'Hardware', 'Automated X-Ray', 'Morale', '368429', false),
    ('HW-MF-02', 'Hardware', 'Mycsology Foods', 'Morale', '368429', false),
    ('HW-AV-02', 'Hardware', 'Affectrum Vault', 'Morale', '368429', false),
    ('DT-CH-02', 'Data', 'Chiefs', 'Morale', '368429', false),
    ('DT-DT-01', 'Data', 'DT', 'Project Materials', '390255', false),
    ('DT-OR-02', 'Data', 'Orion', 'Morale', '368429', false),
    ('DT-RT-02', 'Data', 'Remetra', 'Morale', '368429', false),
    ('DT-FT-02', 'Data', 'Foresight', 'Morale', '368429', false),
    ('SW-CH-02', 'Software', 'Chiefs', 'Morale', '368429', false),
    ('SW-SW-01', 'Software', 'SW', 'Project Materials', '390255', false),
    ('SW-BT-02', 'Software', 'Boutline', 'Morale', '368429', false),
    ('SW-IC-02', 'Software', 'Inspirate Consulting', 'Morale', '368429', false),
    ('SW-TJ-02', 'Software', 'Tomoji', 'Morale', '368429', false),
    ('SW-BC-02', 'Software', 'Birdie and Claire', 'Morale', '368429', false),
    ('SW-IF-02', 'Software', 'Infra', 'Morale', '368429', false),
    ('GD-CH-02', 'Games', 'Chiefs', 'Morale', '368429', false),
    ('GD-GD-01', 'Games', 'Board', 'Project Materials', '390255', false),
    ('GD-DG-01', 'Games', 'Deeplight Games', 'Project Materials', '390255', false),
    ('GD-GD-02', 'Games', 'Board', 'Morale', '368429', false),
    ('GD-GA-02', 'Games', 'Deeplight Games', 'Morale', '368429', false);

-- +goose Down
DROP TABLE finance_receipts;
DROP TABLE finance_request_events;
DROP TABLE finance_requests;
DROP FUNCTION refuse_finance_request_deletion;
DROP TABLE finance_settings;
DROP TABLE finance_budgets;
