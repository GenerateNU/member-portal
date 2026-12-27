package capability

import (
	"reflect"
	"testing"

	"github.com/GenerateNU/member-portal/api/internal/role"
)

func TestGrantedWithRole(t *testing.T) {
	fromChief := []Permission{{Capability: ViewAllMembers}, {Capability: ManageBranches}, {Capability: ManageTeams}}
	for r, want := range map[role.Role][]Permission{
		role.Member: nil, role.Lead: nil,
		role.Chief: fromChief, role.Director: fromChief, role.ExecutiveDirector: fromChief,
	} {
		if got := GrantedWithRole(r); !reflect.DeepEqual(got, want) {
			t.Errorf("GrantedWithRole(%s) = %+v, want %+v", r, got, want)
		}
	}
}

func TestInList(t *testing.T) {
	cases := []struct {
		c    Capability
		m    Modifier
		want bool
	}{
		{FinanceDashboard, "", true},
		{FinanceDashboard, CreateClaims, true},
		{FinanceDashboard, ManageClaims, true},
		{AccessAdmin, ManageClaims, false},
		{FinanceDashboard, "adjudicate_claims", false},
		{"nope", "", false},
	}
	for _, c := range cases {
		if got := InList(c.c, c.m); got != c.want {
			t.Errorf("InList(%q, %q) = %v", c.c, c.m, got)
		}
	}
}
