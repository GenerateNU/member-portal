package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrTeamNameTaken = errors.New("a team with this name already exists")
	ErrTeamNotFound  = errors.New("team not found")
)

type Team struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (s *Store) ListTeams(ctx context.Context) ([]Team, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM teams ORDER BY lower(name)`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Team])
}

func (s *Store) CreateTeam(ctx context.Context, name string) (Team, error) {
	t := Team{Name: name}
	err := s.pool.QueryRow(ctx, `INSERT INTO teams (name) VALUES ($1) RETURNING id`, name).Scan(&t.ID)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return Team{}, ErrTeamNameTaken
	}
	return t, err
}

// SetTeam puts the user on a team, or on none when teamID is nil.
func (s *Store) SetTeam(ctx context.Context, userID int64, teamID *int64) (bool, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET team_id = $2 WHERE id = $1`, userID, teamID)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23503" {
		return false, ErrTeamNotFound
	}
	return tag.RowsAffected() == 1, err
}
