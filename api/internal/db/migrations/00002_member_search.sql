-- +goose Up
-- pg_trgm is a trusted extension, so a database owner can create it without superuser.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

ALTER TABLE users ADD COLUMN search_text TEXT GENERATED ALWAYS AS (
    lower(coalesce(preferred_name, '') || ' ' || coalesce(full_name, ''))
) STORED;

CREATE INDEX users_search_text_trgm ON users USING gin (search_text gin_trgm_ops);

-- +goose Down
DROP INDEX users_search_text_trgm;
ALTER TABLE users DROP COLUMN search_text;
DROP EXTENSION IF EXISTS pg_trgm;
