package capability

import "testing"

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

func TestGrantsIncludeAdmin(t *testing.T) {
	cases := []struct {
		grants []Permission
		want   bool
	}{
		{nil, false},
		{[]Permission{{FinanceDashboard, ""}, {FinanceDashboard, CreateClaims}}, false},
		{[]Permission{{AccessAdmin, ""}}, true},
		{[]Permission{{FinanceDashboard, ""}, {GrantAnyCapability, ""}}, true},
		{[]Permission{{AccessAdmin, "not_a_modifier"}}, false},
	}
	for _, c := range cases {
		if got := GrantsIncludeAdmin(c.grants); got != c.want {
			t.Errorf("GrantsIncludeAdmin(%v) = %v", c.grants, got)
		}
	}
}
