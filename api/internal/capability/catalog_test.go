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
