-- +goose Up
CREATE TABLE finance_budgets (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code            TEXT    NOT NULL UNIQUE,
    -- Without a branch, a budget is open to every branch.
    branch_id       TEXT    CONSTRAINT finance_budgets_branch_known REFERENCES branches (id),
    team_name       TEXT,
    minimum_role    TEXT    NOT NULL CONSTRAINT finance_budgets_minimum_role_known
                                CHECK (minimum_role IN ('member', 'lead', 'chief', 'director', 'executive_director')),
    line_item       TEXT    NOT NULL,
    index_code      TEXT    NOT NULL,
    active          BOOLEAN NOT NULL DEFAULT true,
    allocated_cents BIGINT  CONSTRAINT finance_budgets_allocation_not_negative CHECK (allocated_cents >= 0),
    CONSTRAINT finance_budgets_team_needs_branch CHECK (team_name IS NULL OR branch_id IS NOT NULL)
);

-- A single row: the primary key can only be true.
CREATE TABLE finance_settings (
    id           BOOLEAN PRIMARY KEY DEFAULT true CHECK (id),
    order_notice TEXT NOT NULL DEFAULT ''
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
    drive_folder_id TEXT,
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
CREATE INDEX finance_requests_status_kind ON finance_requests (status, kind);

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
    action      TEXT        NOT NULL DEFAULT 'status' CHECK (
        action IN ('status', 'archived', 'restored', 'edited', 'receipt_added', 'receipt_removed')),
    status      TEXT        NOT NULL,
    final_cents BIGINT,
    note        TEXT        NOT NULL DEFAULT '',
    actor_id    BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX finance_request_events_request ON finance_request_events (request_id, id);

CREATE TABLE finance_receipts (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    request_id    BIGINT      NOT NULL REFERENCES finance_requests (id),
    filename      TEXT        NOT NULL,
    content_type  TEXT        NOT NULL,
    size_bytes    INTEGER     NOT NULL,
    drive_file_id TEXT        NOT NULL,
    uploaded_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX finance_receipts_request ON finance_receipts (request_id, id);

INSERT INTO finance_budgets (code, branch_id, team_name, minimum_role, line_item, index_code) VALUES
    ('SH-OT-50', NULL, NULL, 'member', 'Pre-Approved', '368429'),
    ('MG-DR-50', NULL, NULL, 'director', 'Discretionary', '368429'),
    ('MG-DR-02', NULL, NULL, 'director', 'Morale', '368429'),
    ('OP-OT-98', 'org_strat', 'Operations', 'member', 'Showcase', '368429'),
    ('OP-OT-05', 'org_strat', 'Operations', 'member', 'Merchandise', '368429'),
    ('OP-IN-03', 'org_strat', 'Alumni Relations & Strategy', 'member', 'General Events', '368429'),
    ('OP-EX-03', 'org_strat', 'External Relations & Content', 'member', 'General Events', '368429'),
    ('OP-OT-02', 'org_strat', 'Operations', 'member', 'Morale', '368429'),
    ('MK-MK-01', 'org_strat', 'Marketing', 'member', 'Project Materials', '368429'),
    ('MK-MK-02', 'org_strat', 'Marketing', 'member', 'Morale', '368429'),
    ('FN-FN-02', 'org_strat', 'Finance', 'member', 'Morale', '368429'),
    ('OP-IT-03', 'org_strat', 'Internal Traditions', 'member', 'General Events', '368429'),
    ('HW-CH-02', 'hardware', NULL, 'chief', 'Morale', '368429'),
    ('HW-CD-01', 'hardware', 'Cicada Health', 'member', 'Project Materials', '390255'),
    ('HW-AX-01', 'hardware', 'Automated X-Ray', 'member', 'Project Materials', '390255'),
    ('HW-MF-01', 'hardware', 'Mycsology Foods', 'member', 'Project Materials', '390255'),
    ('HW-AV-01', 'hardware', 'Affectrum Vault', 'member', 'Project Materials', '390255'),
    ('HW-CD-02', 'hardware', 'Cicada Health', 'member', 'Morale', '368429'),
    ('HW-AX-02', 'hardware', 'Automated X-Ray', 'member', 'Morale', '368429'),
    ('HW-MF-02', 'hardware', 'Mycsology Foods', 'member', 'Morale', '368429'),
    ('HW-AV-02', 'hardware', 'Affectrum Vault', 'member', 'Morale', '368429'),
    ('DT-CH-02', 'data', NULL, 'chief', 'Morale', '368429'),
    ('DT-DT-01', 'data', 'DT', 'member', 'Project Materials', '390255'),
    ('DT-OR-02', 'data', 'Orion', 'member', 'Morale', '368429'),
    ('DT-RT-02', 'data', 'Remetra', 'member', 'Morale', '368429'),
    ('DT-FT-02', 'data', 'Foresight', 'member', 'Morale', '368429'),
    ('SW-CH-02', 'software', NULL, 'chief', 'Morale', '368429'),
    ('SW-SW-01', 'software', 'SW', 'member', 'Project Materials', '390255'),
    ('SW-BT-02', 'software', 'Boutline', 'member', 'Morale', '368429'),
    ('SW-IC-02', 'software', 'Inspirate Consulting', 'member', 'Morale', '368429'),
    ('SW-TJ-02', 'software', 'Tomoji', 'member', 'Morale', '368429'),
    ('SW-BC-02', 'software', 'Birdie and Claire', 'member', 'Morale', '368429'),
    ('SW-IF-02', 'software', 'Infra', 'member', 'Morale', '368429'),
    ('GD-CH-02', 'games', NULL, 'chief', 'Morale', '368429'),
    ('GD-GD-01', 'games', 'Board', 'member', 'Project Materials', '390255'),
    ('GD-DG-01', 'games', 'Deeplight Games', 'member', 'Project Materials', '390255'),
    ('GD-GD-02', 'games', 'Board', 'member', 'Morale', '368429'),
    ('GD-GA-02', 'games', 'Deeplight Games', 'member', 'Morale', '368429');

-- +goose Down
DROP TABLE finance_receipts;
DROP TABLE finance_request_events;
DROP TABLE finance_requests;
DROP FUNCTION refuse_finance_request_deletion;
DROP TABLE finance_settings;
DROP TABLE finance_budgets;
