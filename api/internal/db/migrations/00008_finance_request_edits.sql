-- +goose Up
ALTER TABLE finance_request_events DROP CONSTRAINT finance_request_events_action_check;
ALTER TABLE finance_request_events ADD CONSTRAINT finance_request_events_action_check
    CHECK (action IN ('status', 'archived', 'restored', 'edited'));

-- +goose Down
-- Fails if any request was edited, rather than losing its history.
ALTER TABLE finance_request_events DROP CONSTRAINT finance_request_events_action_check;
ALTER TABLE finance_request_events ADD CONSTRAINT finance_request_events_action_check
    CHECK (action IN ('status', 'archived', 'restored'));
