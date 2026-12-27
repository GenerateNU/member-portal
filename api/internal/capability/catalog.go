package capability

import (
	"slices"

	"github.com/danielgtaylor/huma/v2"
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
}

var List = []Definition{
	{
		Name:        AccessAdmin,
		Description: "See every user, set when accounts expire, and grant or revoke any capability.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        GrantAnyCapability,
		Description: "See every member, expired accounts included, and grant or revoke any capability or modifier from their profile, access_admin and this one included.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        EditAccountExpiry,
		Description: "See every member, expired accounts included, and when their accounts expire, and set or clear that date from their profile.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        EditRoles,
		Description: "See every member, expired accounts included, and set their role from their profile.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        ViewMembers,
		Description: "See active members and their profiles.",
		Modifiers:   []ModifierDefinition{},
		Default:     true,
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
