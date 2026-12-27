package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/GenerateNU/member-portal/api/internal/semester"
)

var (
	ErrTeamNameTaken = errors.New("a team with this name already exists that semester")
	ErrTeamNotFound  = errors.New("team not found")
)

type Team struct {
	ID       int64             `json:"id"`
	Name     string            `json:"name"`
	Semester semester.Semester `json:"semester"`
	Year     int               `json:"year"`
}

func (s *Store) ListTeams(ctx context.Context) ([]Team, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, semester, year FROM teams
		 ORDER BY year DESC, array_position($1::text[], semester) DESC, lower(name)`, semester.InYearOrder)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Team])
}

func (s *Store) CreateTeam(ctx context.Context, name string, sem semester.Semester, year int) (Team, error) {
	t := Team{Name: name, Semester: sem, Year: year}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO teams (name, semester, year) VALUES ($1, $2, $3) RETURNING id`, name, sem, year).Scan(&t.ID)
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
