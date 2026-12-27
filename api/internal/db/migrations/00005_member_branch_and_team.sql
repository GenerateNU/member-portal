-- +goose Up
CREATE TABLE teams (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    semester   TEXT        NOT NULL CONSTRAINT teams_semester_known CHECK (semester IN ('spring', 'fall')),
    year       INTEGER     NOT NULL CONSTRAINT teams_year_sensible CHECK (year BETWEEN 2000 AND 2100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- A name can be used again in another semester.
CREATE UNIQUE INDEX teams_name_once_a_semester ON teams (lower(name), semester, year);

ALTER TABLE users
    ADD COLUMN branch TEXT
        CONSTRAINT users_branch_known CHECK (branch IN ('hardware', 'software', 'data', 'games', 'management')),
    ADD COLUMN team_id BIGINT REFERENCES teams (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE users
    DROP COLUMN team_id,
    DROP COLUMN branch;
DROP TABLE teams;
