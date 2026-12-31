package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/GenerateNU/member-portal/api/internal/semester"
)

var (
	ErrTeamNameTaken   = errors.New("this branch already has a team with this name that semester")
	ErrTeamNotInBranch = errors.New("the member's branch has no such team")
)

type Team struct {
	ID       string            `json:"id" format:"uuid"`
	Name     string            `json:"name"`
	Branch   string            `json:"branch" doc:"A branch's id."`
	Semester semester.Semester `json:"semester"`
	Year     int               `json:"year"`
}

func (s *Store) ListTeams(ctx context.Context) ([]Team, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, name, branch, semester, year FROM teams
		 ORDER BY year DESC, array_position($1::text[], semester) DESC, lower(name)`, semester.InYearOrder)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Team])
}

func (s *Store) CreateTeam(ctx context.Context, name string, branchID string, sem semester.Semester, year int) (Team, error) {
	t := Team{Name: name, Branch: branchID, Semester: sem, Year: year}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO teams (name, branch, semester, year) VALUES ($1, $2, $3, $4) RETURNING id::text`, name, branchID, sem, year).Scan(&t.ID)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return Team{}, ErrTeamNameTaken
	} else if ok && pgErr.ConstraintName == "teams_branch_known" {
		return Team{}, ErrUnknownBranch
	}
	return t, err
}

// SetTeam puts the user on a team of their branch, or on none when teamID is nil.
func (s *Store) SetTeam(ctx context.Context, userID string, teamID *string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET team_id = $2 WHERE id = $1`, userID, teamID)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && (pgErr.ConstraintName == "users_team_in_branch" || pgErr.ConstraintName == "users_team_needs_branch") {
		return false, ErrTeamNotInBranch
	}
	return tag.RowsAffected() == 1, err
}
