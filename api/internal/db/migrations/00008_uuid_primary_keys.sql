-- +goose Up
-- Old ids stay as sequence_number where they set the order of rows.
ALTER TABLE users ADD COLUMN new_id UUID NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE finance_budgets ADD COLUMN new_id UUID NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE finance_requests ADD COLUMN new_id UUID NOT NULL DEFAULT gen_random_uuid();

ALTER TABLE capability_grants ADD COLUMN new_user_id UUID, ADD COLUMN new_granted_by UUID;
UPDATE capability_grants SET
    new_user_id = (SELECT new_id FROM users WHERE id = user_id),
    new_granted_by = (SELECT new_id FROM users WHERE id = granted_by);

ALTER TABLE capability_grant_events ADD COLUMN new_user_id UUID, ADD COLUMN new_actor_id UUID;
UPDATE capability_grant_events SET
    new_user_id = (SELECT new_id FROM users WHERE users.id = user_id),
    new_actor_id = (SELECT new_id FROM users WHERE users.id = actor_id);

ALTER TABLE finance_requests ADD COLUMN new_requester_id UUID, ADD COLUMN new_budget_id UUID;
UPDATE finance_requests SET
    new_requester_id = (SELECT new_id FROM users WHERE users.id = requester_id),
    new_budget_id = (SELECT new_id FROM finance_budgets WHERE finance_budgets.id = budget_id);

ALTER TABLE finance_request_events ADD COLUMN new_request_id UUID, ADD COLUMN new_actor_id UUID;
UPDATE finance_request_events SET
    new_request_id = (SELECT new_id FROM finance_requests WHERE finance_requests.id = request_id),
    new_actor_id = (SELECT new_id FROM users WHERE users.id = actor_id);

ALTER TABLE finance_receipts ADD COLUMN new_request_id UUID;
UPDATE finance_receipts SET new_request_id = (SELECT new_id FROM finance_requests WHERE finance_requests.id = request_id);

-- Dropping a column also drops the keys and indexes that use it.
ALTER TABLE capability_grants DROP COLUMN user_id, DROP COLUMN granted_by;
ALTER TABLE capability_grant_events DROP COLUMN user_id, DROP COLUMN actor_id;
ALTER TABLE finance_request_events DROP COLUMN request_id, DROP COLUMN actor_id;
ALTER TABLE finance_receipts DROP COLUMN request_id, DROP COLUMN id;
ALTER TABLE finance_requests DROP COLUMN requester_id, DROP COLUMN budget_id;
ALTER TABLE finance_budgets DROP COLUMN id;
ALTER TABLE users DROP COLUMN id;

ALTER TABLE users RENAME COLUMN new_id TO id;
ALTER TABLE users ADD PRIMARY KEY (id);

ALTER TABLE capability_grants RENAME COLUMN new_user_id TO user_id;
ALTER TABLE capability_grants RENAME COLUMN new_granted_by TO granted_by;
ALTER TABLE capability_grants
    ADD PRIMARY KEY (user_id, capability, modifier),
    ADD FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    ADD FOREIGN KEY (granted_by) REFERENCES users (id) ON DELETE SET NULL,
    ADD CONSTRAINT capability_grants_system_has_no_member CHECK (granted_by_kind = 'member' OR granted_by IS NULL);

ALTER TABLE capability_grant_events DROP CONSTRAINT capability_grant_events_pkey;
ALTER TABLE capability_grant_events RENAME COLUMN id TO sequence_number;
ALTER TABLE capability_grant_events RENAME COLUMN new_user_id TO user_id;
ALTER TABLE capability_grant_events RENAME COLUMN new_actor_id TO actor_id;
ALTER TABLE capability_grant_events
    ADD COLUMN id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ADD UNIQUE (sequence_number),
    ALTER COLUMN user_id SET NOT NULL,
    ADD FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    ADD FOREIGN KEY (actor_id) REFERENCES users (id) ON DELETE SET NULL,
    ADD CONSTRAINT capability_grant_events_system_has_no_member CHECK (actor_kind = 'member' OR actor_id IS NULL);
CREATE INDEX capability_grant_events_user_newest_first ON capability_grant_events (user_id, sequence_number DESC);

ALTER TABLE finance_budgets RENAME COLUMN new_id TO id;
ALTER TABLE finance_budgets ADD PRIMARY KEY (id);

ALTER TABLE finance_requests DROP CONSTRAINT finance_requests_pkey;
ALTER TABLE finance_requests RENAME COLUMN id TO sequence_number;
ALTER TABLE finance_requests RENAME COLUMN new_id TO id;
ALTER TABLE finance_requests RENAME COLUMN new_requester_id TO requester_id;
ALTER TABLE finance_requests RENAME COLUMN new_budget_id TO budget_id;
ALTER TABLE finance_requests
    ADD PRIMARY KEY (id),
    ADD UNIQUE (sequence_number),
    ALTER COLUMN requester_id SET NOT NULL,
    ALTER COLUMN budget_id SET NOT NULL,
    ADD FOREIGN KEY (requester_id) REFERENCES users (id),
    ADD FOREIGN KEY (budget_id) REFERENCES finance_budgets (id);
CREATE INDEX finance_requests_requester_newest_first ON finance_requests (requester_id, sequence_number DESC);
CREATE INDEX finance_requests_budget ON finance_requests (budget_id);

ALTER TABLE finance_request_events DROP CONSTRAINT finance_request_events_pkey;
ALTER TABLE finance_request_events RENAME COLUMN id TO sequence_number;
ALTER TABLE finance_request_events RENAME COLUMN new_request_id TO request_id;
ALTER TABLE finance_request_events RENAME COLUMN new_actor_id TO actor_id;
ALTER TABLE finance_request_events
    ADD COLUMN id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ADD UNIQUE (sequence_number),
    ALTER COLUMN request_id SET NOT NULL,
    ADD FOREIGN KEY (request_id) REFERENCES finance_requests (id),
    ADD FOREIGN KEY (actor_id) REFERENCES users (id) ON DELETE SET NULL;
CREATE INDEX finance_request_events_request ON finance_request_events (request_id, sequence_number);

ALTER TABLE finance_receipts RENAME COLUMN new_request_id TO request_id;
ALTER TABLE finance_receipts
    ADD COLUMN id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ALTER COLUMN request_id SET NOT NULL,
    ADD FOREIGN KEY (request_id) REFERENCES finance_requests (id);
CREATE INDEX finance_receipts_request ON finance_receipts (request_id, uploaded_at);

-- +goose Down
ALTER TABLE users ADD COLUMN old_id BIGINT GENERATED ALWAYS AS IDENTITY;
ALTER TABLE finance_budgets ADD COLUMN old_id BIGINT GENERATED ALWAYS AS IDENTITY;

ALTER TABLE capability_grants ADD COLUMN old_user_id BIGINT, ADD COLUMN old_granted_by BIGINT;
UPDATE capability_grants SET
    old_user_id = (SELECT old_id FROM users WHERE id = user_id),
    old_granted_by = (SELECT old_id FROM users WHERE id = granted_by);

ALTER TABLE capability_grant_events ADD COLUMN old_user_id BIGINT, ADD COLUMN old_actor_id BIGINT;
UPDATE capability_grant_events SET
    old_user_id = (SELECT old_id FROM users WHERE users.id = user_id),
    old_actor_id = (SELECT old_id FROM users WHERE users.id = actor_id);

ALTER TABLE finance_requests ADD COLUMN old_requester_id BIGINT, ADD COLUMN old_budget_id BIGINT;
UPDATE finance_requests SET
    old_requester_id = (SELECT old_id FROM users WHERE users.id = requester_id),
    old_budget_id = (SELECT old_id FROM finance_budgets WHERE finance_budgets.id = budget_id);

ALTER TABLE finance_request_events ADD COLUMN old_request_id BIGINT, ADD COLUMN old_actor_id BIGINT;
UPDATE finance_request_events SET
    old_request_id = (SELECT sequence_number FROM finance_requests WHERE finance_requests.id = request_id),
    old_actor_id = (SELECT old_id FROM users WHERE users.id = actor_id);

ALTER TABLE finance_receipts ADD COLUMN old_request_id BIGINT;
UPDATE finance_receipts SET old_request_id = (SELECT sequence_number FROM finance_requests WHERE finance_requests.id = request_id);

ALTER TABLE capability_grants DROP COLUMN user_id, DROP COLUMN granted_by;
ALTER TABLE capability_grant_events DROP COLUMN user_id, DROP COLUMN actor_id, DROP COLUMN id;
ALTER TABLE finance_request_events DROP COLUMN request_id, DROP COLUMN actor_id, DROP COLUMN id;
ALTER TABLE finance_receipts DROP COLUMN request_id, DROP COLUMN id;
ALTER TABLE finance_requests DROP COLUMN requester_id, DROP COLUMN budget_id, DROP COLUMN id;
ALTER TABLE finance_budgets DROP COLUMN id;
ALTER TABLE users DROP COLUMN id;

ALTER TABLE users RENAME COLUMN old_id TO id;
ALTER TABLE users ADD PRIMARY KEY (id);

ALTER TABLE capability_grants RENAME COLUMN old_user_id TO user_id;
ALTER TABLE capability_grants RENAME COLUMN old_granted_by TO granted_by;
ALTER TABLE capability_grants
    ADD PRIMARY KEY (user_id, capability, modifier),
    ADD FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    ADD FOREIGN KEY (granted_by) REFERENCES users (id) ON DELETE SET NULL,
    ADD CONSTRAINT capability_grants_system_has_no_member CHECK (granted_by_kind = 'member' OR granted_by IS NULL);

ALTER TABLE capability_grant_events DROP CONSTRAINT capability_grant_events_sequence_number_key;
ALTER TABLE capability_grant_events RENAME COLUMN sequence_number TO id;
ALTER TABLE capability_grant_events RENAME COLUMN old_user_id TO user_id;
ALTER TABLE capability_grant_events RENAME COLUMN old_actor_id TO actor_id;
ALTER TABLE capability_grant_events
    ADD PRIMARY KEY (id),
    ALTER COLUMN user_id SET NOT NULL,
    ADD FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    ADD FOREIGN KEY (actor_id) REFERENCES users (id) ON DELETE SET NULL,
    ADD CONSTRAINT capability_grant_events_system_has_no_member CHECK (actor_kind = 'member' OR actor_id IS NULL);
CREATE INDEX capability_grant_events_user_newest_first ON capability_grant_events (user_id, id DESC);

ALTER TABLE finance_budgets RENAME COLUMN old_id TO id;
ALTER TABLE finance_budgets ADD PRIMARY KEY (id);

ALTER TABLE finance_requests DROP CONSTRAINT finance_requests_sequence_number_key;
ALTER TABLE finance_requests RENAME COLUMN sequence_number TO id;
ALTER TABLE finance_requests RENAME COLUMN old_requester_id TO requester_id;
ALTER TABLE finance_requests RENAME COLUMN old_budget_id TO budget_id;
ALTER TABLE finance_requests
    ADD PRIMARY KEY (id),
    ALTER COLUMN requester_id SET NOT NULL,
    ALTER COLUMN budget_id SET NOT NULL,
    ADD FOREIGN KEY (requester_id) REFERENCES users (id),
    ADD FOREIGN KEY (budget_id) REFERENCES finance_budgets (id);
CREATE INDEX finance_requests_requester_newest_first ON finance_requests (requester_id, id DESC);
CREATE INDEX finance_requests_budget ON finance_requests (budget_id);

ALTER TABLE finance_request_events DROP CONSTRAINT finance_request_events_sequence_number_key;
ALTER TABLE finance_request_events RENAME COLUMN sequence_number TO id;
ALTER TABLE finance_request_events RENAME COLUMN old_request_id TO request_id;
ALTER TABLE finance_request_events RENAME COLUMN old_actor_id TO actor_id;
ALTER TABLE finance_request_events
    ADD PRIMARY KEY (id),
    ALTER COLUMN request_id SET NOT NULL,
    ADD FOREIGN KEY (request_id) REFERENCES finance_requests (id),
    ADD FOREIGN KEY (actor_id) REFERENCES users (id) ON DELETE SET NULL;
CREATE INDEX finance_request_events_request ON finance_request_events (request_id, id);

ALTER TABLE finance_receipts RENAME COLUMN old_request_id TO request_id;
ALTER TABLE finance_receipts
    ADD COLUMN id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ALTER COLUMN request_id SET NOT NULL,
    ADD FOREIGN KEY (request_id) REFERENCES finance_requests (id);
CREATE INDEX finance_receipts_request ON finance_receipts (request_id, id);
