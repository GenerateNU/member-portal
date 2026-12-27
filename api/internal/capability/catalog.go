package capability

import (
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/role"
)

type (
	Capability string
	Modifier   string
)

const (
	AccessAdmin        Capability = "access_admin"
	GrantAnyCapability Capability = "grant_any_capability"
	EditAccountExpiry  Capability = "edit_account_expiry"
	EditRoles          Capability = "edit_roles"
	ViewMembers        Capability = "view_members"
	ViewAllMembers     Capability = "view_all_members"
	EditAllBranches    Capability = "edit_all_branches"
	ManageBranches     Capability = "manage_branches"
	ManageTeams        Capability = "manage_teams"

	// Example only; nothing checks it yet.
	FinanceDashboard Capability = "finance_dashboard"
	CreateClaims     Modifier   = "create_claims"
	ManageClaims     Modifier   = "manage_claims"
)

type ModifierDefinition struct {
	Name        Modifier `json:"name"`
	Description string   `json:"description"`
}

type Definition struct {
	Name        Capability           `json:"name"`
	Description string               `json:"description"`
	Modifiers   []ModifierDefinition `json:"modifiers" nullable:"false"`
	Default     bool                 `json:"default" doc:"Granted to every account when it is created. It can be revoked like any other."`

	// Members are granted it when their role reaches this one, and can have it revoked like any other.
	GrantedFromRole role.Role `json:"grantedFromRole,omitempty" doc:"Granted automatically on reaching this role, and removed on dropping below it. Absent if no role brings it."`
}

var List = []Definition{
	{
		Name:        AccessAdmin,
		Description: "See every user, set when accounts expire, and grant or revoke any capability.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        GrantAnyCapability,
		Description: "See active members, and grant or revoke any capability or modifier from their profile, access_admin and this one included.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        EditAccountExpiry,
		Description: "See active members and when their accounts expire, and set or clear that date from their profile.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        EditRoles,
		Description: "See active members, and set their role from their profile.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        ViewMembers,
		Description: "See active members and their profiles.",
		Modifiers:   []ModifierDefinition{},
		Default:     true,
	},
	{
		Name:            ViewAllMembers,
		Description:     "See every member and their profile, expired accounts included.",
		Modifiers:       []ModifierDefinition{},
		GrantedFromRole: role.Chief,
	},
	{
		Name:        EditAllBranches,
		Description: "Edit members of every branch, not just your own. What you can change depends on your other capabilities.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:            ManageBranches,
		Description:     "See active members, and set which branch they are in.",
		Modifiers:       []ModifierDefinition{},
		GrantedFromRole: role.Chief,
	},
	{
		Name:            ManageTeams,
		Description:     "See active members, create teams, and set which team members are on.",
		Modifiers:       []ModifierDefinition{},
		GrantedFromRole: role.Chief,
	},
	{
		Name:        FinanceDashboard,
		Description: "View the finance dashboard.",
		Modifiers: []ModifierDefinition{
			{Name: CreateClaims, Description: "Submit claims."},
			{Name: ManageClaims, Description: "Review and act on everyone's claims."},
		},
	},
}

// Defaults are granted to an account when it is created. Accounts that already exist are not backfilled: as of
// 2026-12-27, when view_members was added, nothing had been deployed. Once something is, a new default needs a
// migration that grants it to them.
func Defaults() []Permission {
	var out []Permission
	for _, d := range List {
		if d.Default {
			out = append(out, d.Name.Permission())
		}
	}
	return out
}

// GrantedWithRole lists what a member is granted for having a role. Accounts that already hold a role are not backfilled:
// as of 2026-12-27, when view_all_members, manage_branches and manage_teams were added, nothing had been deployed.
func GrantedWithRole(r role.Role) []Permission {
	var out []Permission
	for _, d := range List {
		if d.GrantedFromRole != "" && !d.GrantedFromRole.Outranks(r) {
			out = append(out, d.Name.Permission())
		}
	}
	return out
}

func FindDefinition(c Capability) (Definition, bool) {
	i := slices.IndexFunc(List, func(d Definition) bool { return d.Name == c })
	if i < 0 {
		return Definition{}, false
	}
	return List[i], true
}

func InList(c Capability, m Modifier) bool {
	d, ok := FindDefinition(c)
	if !ok {
		return false
	}
	return m == "" || slices.ContainsFunc(d.Modifiers, func(md ModifierDefinition) bool { return md.Name == m })
}

func (Capability) Schema(huma.Registry) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeString}
	for _, d := range List {
		s.Enum = append(s.Enum, string(d.Name))
	}
	return s
}

func (Modifier) Schema(huma.Registry) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeString}
	for _, d := range List {
		for _, m := range d.Modifiers {
			if !slices.Contains(s.Enum, any(string(m.Name))) {
				s.Enum = append(s.Enum, string(m.Name))
			}
		}
	}
	return s
}
