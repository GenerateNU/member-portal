-- +goose Up
CREATE TABLE branches (
    id    TEXT PRIMARY KEY,
    name  TEXT NOT NULL UNIQUE,
    color TEXT NOT NULL CONSTRAINT branches_color_hex CHECK (color ~ '^#[0-9a-f]{6}$')
);

INSERT INTO branches (id, name, color) VALUES
    ('hardware', 'Hardware', '#fb2c36'),
    ('software', 'Software', '#187dff'),
    ('data', 'Data', '#00c950'),
    ('games', 'Games', '#ffbf3c'),
    ('org_strat', 'Org. Strat', '#ad46ff');

CREATE TABLE teams (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT        NOT NULL,
    branch     TEXT        NOT NULL CONSTRAINT teams_branch_known REFERENCES branches (id),
    semester   TEXT        NOT NULL CONSTRAINT teams_semester_known CHECK (semester IN ('spring', 'fall')),
    year       INTEGER     NOT NULL CONSTRAINT teams_year_sensible CHECK (year BETWEEN 2000 AND 2100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT teams_id_branch UNIQUE (id, branch) -- Lets users_team_in_branch refer to both.
);

-- A name can be used again in another branch or semester.
CREATE UNIQUE INDEX teams_name_once_a_semester ON teams (lower(name), branch, semester, year);

ALTER TABLE users
    ADD COLUMN branch TEXT
        CONSTRAINT users_branch_known REFERENCES branches (id),
    ADD COLUMN team_id UUID,
    -- Members can only be on a team of their own branch, so not on any without one.
    ADD CONSTRAINT users_team_needs_branch CHECK (team_id IS NULL OR branch IS NOT NULL),
    ADD CONSTRAINT users_team_in_branch FOREIGN KEY (team_id, branch) REFERENCES teams (id, branch) ON DELETE SET NULL (team_id);

-- +goose Down
ALTER TABLE users
    DROP COLUMN team_id,
    DROP COLUMN branch;
DROP TABLE teams;
DROP TABLE branches;
