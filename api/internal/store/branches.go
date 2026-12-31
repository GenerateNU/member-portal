package store

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var ErrUnknownBranch = errors.New("there is no such branch")

type Branch struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color" doc:"Hex, like #187dff."`
}

func (s *Store) ListBranches(ctx context.Context) (branches []Branch, err error) {
	err = s.db.WithContext(ctx).Order("name").Find(&branches).Error
	return branches, err
}

// SetBranch also takes the user off their team if they change branch, since a team belongs to one.
func (s *Store) SetBranch(ctx context.Context, userID string, branchID *string) (bool, error) {
	found, err := changedOneRow(s.userByID(ctx, userID).Updates(map[string]any{
		"branch":  branchID,
		"team_id": gorm.Expr("CASE WHEN branch = ? THEN team_id END", branchID),
	}))
	if violatesConstraint(err, "users_branch_known") {
		return false, ErrUnknownBranch
	}
	return found, err
}
