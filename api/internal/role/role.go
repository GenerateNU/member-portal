package role

import (
	"slices"

	"github.com/danielgtaylor/huma/v2"
)

type Role string

// Roles are ranked, and the ranking decides who can edit whom, so be careful when adding one. It must also go in Ranked
// at the right position, in ROLE_LABELS in frontend/src/roles.ts in the same order, and in the users_role_known check
// in the database, through a migration.
const (
	Member            Role = "member"
	Lead              Role = "lead"
	Chief             Role = "chief"
	Director          Role = "director"
	ExecutiveDirector Role = "executive_director"
)

// Ranked runs from lowest to highest. The order matters: moving a role changes who its holders can edit and which roles
// they can give. A role missing from here ranks below every other, so anyone who can edit members could edit its holders.
var Ranked = []Role{Member, Lead, Chief, Director, ExecutiveDirector}

func (r Role) Outranks(other Role) bool {
	return slices.Index(Ranked, r) > slices.Index(Ranked, other)
}

func (Role) Schema(huma.Registry) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeString}
	for _, r := range Ranked {
		s.Enum = append(s.Enum, string(r))
	}
	return s
}
