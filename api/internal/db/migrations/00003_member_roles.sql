-- +goose Up
ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'member'
    CONSTRAINT users_role_known CHECK (role IN ('member', 'lead', 'chief', 'director', 'executive_director'));

-- +goose Down
ALTER TABLE users DROP COLUMN role;
