package store

import (
	"context"
	"errors"

	"github.com/GenerateNU/member-portal/api/internal/semester"
)

var (
	ErrTeamNameTaken   = errors.New("this branch already has a team with this name that semester")
	ErrTeamNotInBranch = errors.New("the member's branch has no such team")
)

type Team struct {
	ID       string            `json:"id" format:"uuid" gorm:"default:gen_random_uuid()"`
	Name     string            `json:"name"`
	Branch   string            `json:"branch" doc:"A branch's id."`
	Semester semester.Semester `json:"semester"`
	Year     int               `json:"year"`
}

func (s *Store) ListTeams(ctx context.Context) (teams []Team, err error) {
	err = s.db.WithContext(ctx).
		Order("year DESC, array_position(" + textArraySQL(semester.InYearOrder) + ", semester) DESC, lower(name)").
		Find(&teams).Error
	return teams, err
}

func (s *Store) CreateTeam(ctx context.Context, name string, branchID string, sem semester.Semester, year int) (Team, error) {
	team := Team{Name: name, Branch: branchID, Semester: sem, Year: year}
	err := s.db.WithContext(ctx).Create(&team).Error
	switch {
	case isUniqueViolation(err):
		return Team{}, ErrTeamNameTaken
	case violatesConstraint(err, "teams_branch_known"):
		return Team{}, ErrUnknownBranch
	}
	return team, err
}

// SetTeam puts the user on a team of their branch, or on none when teamID is nil.
func (s *Store) SetTeam(ctx context.Context, userID string, teamID *string) (bool, error) {
	found, err := changedOneRow(s.userByID(ctx, userID).Update("team_id", teamID))
	if violatesConstraint(err, "users_team_in_branch", "users_team_needs_branch") {
		return false, ErrTeamNotInBranch
	}
	return found, err
}
