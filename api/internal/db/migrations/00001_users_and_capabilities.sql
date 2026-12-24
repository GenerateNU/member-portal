-- +goose Up
CREATE TABLE users (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    supabase_id    UUID        NOT NULL UNIQUE,
    email          TEXT        UNIQUE,
    nuid           TEXT        UNIQUE,
    full_name      TEXT,
    preferred_name TEXT,
    expires_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- modifier = '' is the capability itself.
CREATE TABLE capability_grants (
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    capability TEXT        NOT NULL,
    modifier   TEXT        NOT NULL DEFAULT '',
    granted_by BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    granted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, capability, modifier)
);

-- +goose Down
DROP TABLE capability_grants;
DROP TABLE users;
