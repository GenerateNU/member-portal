package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrUnknownBranch = errors.New("there is no such branch")

type Branch struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color" doc:"Hex, like #187dff."`
}

func (s *Store) ListBranches(ctx context.Context) ([]Branch, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, color FROM branches ORDER BY name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Branch])
}

// SetBranch also takes the user off their team if they change branch, since a team belongs to one.
func (s *Store) SetBranch(ctx context.Context, userID string, branchID *string) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE users SET branch = $2, team_id = CASE WHEN branch = $2 THEN team_id END WHERE id = $1`, userID, branchID)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.ConstraintName == "users_branch_known" {
		return false, ErrUnknownBranch
	}
	return tag.RowsAffected() == 1, err
}
