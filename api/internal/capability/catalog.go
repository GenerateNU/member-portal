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
	Default     bool                 `json:"default"`
}

var List = []Definition{
	{
		Name:        AccessAdmin,
		Description: "See every user, set when accounts expire, and grant or revoke any capability.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        GrantAnyCapability,
		Description: "See members, and grant or revoke any capability or modifier from their profile, access_admin and this one included.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        EditAccountExpiry,
		Description: "See members and when their accounts expire, and set or clear that date from their profile. Accounts holding access_admin or grant_any_capability never expire.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        EditRoles,
		Description: "See members and set their role from their profile.",
		Modifiers:   []ModifierDefinition{},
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

var AdminCapabilities = []Capability{AccessAdmin, GrantAnyCapability}

func GrantsIncludeAdmin(grants []Permission) bool {
	return slices.ContainsFunc(grants, func(g Permission) bool {
		return g.Modifier == "" && slices.Contains(AdminCapabilities, g.Capability)
	})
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
