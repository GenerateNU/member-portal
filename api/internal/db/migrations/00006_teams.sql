-- +goose Up
CREATE TABLE teams (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX teams_name_ignoring_case ON teams (lower(name));

INSERT INTO teams (name) SELECT min(team) FROM users WHERE team IS NOT NULL GROUP BY lower(team);

ALTER TABLE users ADD COLUMN team_id BIGINT REFERENCES teams (id) ON DELETE SET NULL;
UPDATE users SET team_id = teams.id FROM teams WHERE lower(teams.name) = lower(users.team);
ALTER TABLE users DROP COLUMN team;

-- +goose Down
ALTER TABLE users ADD COLUMN team TEXT;
UPDATE users SET team = teams.name FROM teams WHERE teams.id = users.team_id;
ALTER TABLE users DROP COLUMN team_id;
DROP TABLE teams;
