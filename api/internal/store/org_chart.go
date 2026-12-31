package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/role"
)

type OrgChartMember struct {
	ID            string    `json:"id" format:"uuid"`
	Email         *string   `json:"email,omitempty"`
	FullName      *string   `json:"fullName,omitempty" doc:"From the portal profile."`
	PreferredName *string   `json:"preferredName,omitempty" doc:"Set by the user in this app."`
	Role          role.Role `json:"role"`
	Branch        *string   `json:"branch,omitempty" doc:"A branch's id. Absent until someone sets it."`
	Team          *Team     `json:"team,omitempty" doc:"Absent when the user is not on a team."`
}

// ListOrgChartMembers leaves out expired accounts, except those in neverExpireEmails, which must be lowercase.
func (s *Store) ListOrgChartMembers(ctx context.Context, neverExpireEmails []string) ([]OrgChartMember, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT users.id, email, full_name, preferred_name, role, users.branch,
		        CASE WHEN teams.id IS NOT NULL THEN json_build_object(
		            'id', teams.id, 'name', teams.name, 'branch', teams.branch, 'semester', teams.semester, 'year', teams.year) END
		 FROM users LEFT JOIN teams ON teams.id = users.team_id
		 WHERE NOT `+accountExpired+` OR lower(email) = ANY($1::text[])
		 ORDER BY coalesce(preferred_name, full_name, email), users.id`, neverExpireEmails)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[OrgChartMember])
}
