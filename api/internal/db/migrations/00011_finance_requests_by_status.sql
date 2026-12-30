-- +goose Up
CREATE INDEX finance_requests_status_kind ON finance_requests (status, kind);

-- +goose Down
DROP INDEX finance_requests_status_kind;
