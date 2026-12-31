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

-- +goose Down
DROP TABLE finance_receipts;
DROP TABLE finance_request_events;
DROP TABLE finance_requests;
DROP FUNCTION refuse_finance_request_deletion;
DROP TABLE finance_settings;
DROP TABLE finance_budgets;
