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
	EditAllBranches    Capability = "edit_all_branches"
	ManageBranches     Capability = "manage_branches"
	ManageTeams        Capability = "manage_teams"

	RequestFunds         Capability = "request_funds"
	ViewAllOrders        Modifier   = "view_all_orders"
	UseRestrictedBudgets Modifier   = "use_restricted_budgets"

	FinanceDashboard Capability = "finance_dashboard"
	ManageBudgets    Modifier   = "manage_budgets"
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
		Description: "See members, and grant or revoke any capability or modifier from their profile, access_admin and this one included.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        EditAccountExpiry,
		Description: "See members and when their accounts expire, and set or clear that date from their profile.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        EditRoles,
		Description: "See members and set their role from their profile.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:        EditAllBranches,
		Description: "Edit members of every branch, not just your own. What you can change depends on your other capabilities.",
		Modifiers:   []ModifierDefinition{},
	},
	{
		Name:            ManageBranches,
		Description:     "See members, and set which branch they are in.",
		Modifiers:       []ModifierDefinition{},
		GrantedFromRole: role.Chief,
	},
	{
		Name:            ManageTeams,
		Description:     "See members, create teams, and set which team members are on.",
		Modifiers:       []ModifierDefinition{},
		GrantedFromRole: role.Chief,
	},
	{
		Name:        RequestFunds,
		Description: "Request orders and reimbursements, and track your own. Everyone holds this.",
		Default:     true,
		Modifiers: []ModifierDefinition{
			{Name: ViewAllOrders, Description: "See every team's orders."},
			{Name: UseRestrictedBudgets, Description: "Charge restricted budgets, such as Management's."},
		},
	},
	{
		Name:        FinanceDashboard,
		Description: "See everyone's orders, reimbursements and receipts, and every budget's balance.",
		Modifiers: []ModifierDefinition{
			{Name: ManageBudgets, Description: "Create and edit budgets, and change finance settings."},
			{Name: ManageClaims, Description: "Review everyone's orders and reimbursements, and change their status."},
		},
	},
}

// GrantedWithRole lists what a member is granted on reaching a role.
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
