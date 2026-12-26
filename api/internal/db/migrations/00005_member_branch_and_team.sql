-- +goose Up
ALTER TABLE users
    ADD COLUMN branch TEXT
        CONSTRAINT users_branch_known CHECK (branch IN ('hardware', 'software', 'data', 'games', 'management')),
    ADD COLUMN team TEXT;

-- +goose Down
ALTER TABLE users
    DROP COLUMN team,
    DROP COLUMN branch;
