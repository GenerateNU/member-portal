-- +goose Up
CREATE TABLE teams (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    branch     TEXT        NOT NULL CONSTRAINT teams_branch_known CHECK (branch IN ('hardware', 'software', 'data', 'games', 'management')),
    semester   TEXT        NOT NULL CONSTRAINT teams_semester_known CHECK (semester IN ('spring', 'fall')),
    year       INTEGER     NOT NULL CONSTRAINT teams_year_sensible CHECK (year BETWEEN 2000 AND 2100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT teams_id_branch UNIQUE (id, branch) -- Lets users_team_in_branch refer to both.
);

-- A name can be used again in another branch or semester.
CREATE UNIQUE INDEX teams_name_once_a_semester ON teams (lower(name), branch, semester, year);

ALTER TABLE users
    ADD COLUMN branch TEXT
        CONSTRAINT users_branch_known CHECK (branch IN ('hardware', 'software', 'data', 'games', 'management')),
    ADD COLUMN team_id BIGINT,
    -- Members can only be on a team of their own branch, so not on any without one.
    ADD CONSTRAINT users_team_needs_branch CHECK (team_id IS NULL OR branch IS NOT NULL),
    ADD CONSTRAINT users_team_in_branch FOREIGN KEY (team_id, branch) REFERENCES teams (id, branch) ON DELETE SET NULL (team_id);

-- +goose Down
ALTER TABLE users
    DROP COLUMN team_id,
    DROP COLUMN branch;
DROP TABLE teams;
