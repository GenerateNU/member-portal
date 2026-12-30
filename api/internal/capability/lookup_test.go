package capability

import (
	"testing"

	"github.com/GenerateNU/member-portal/api/internal/role"
)

func TestOnlyAlwaysAdminsKeepCapabilitiesAfterExpiry(t *testing.T) {
	lookup := NewCapabilityLookup(nil, []string{"always@generatenu.test"})
	grants := []Permission{{AccessAdmin, ""}, {FinanceDashboard, ""}}

	alwaysAdmin := lookup.CapabilitiesFromGrants(grants, role.Member, true, "Always@generatenu.test", false)
	if !alwaysAdmin.Has(AccessAdmin) || !alwaysAdmin.Has(FinanceDashboard) {
		t.Errorf("expired always-admin holds %+v, want access_admin and finance_dashboard", alwaysAdmin.Held())
	}
	if held := lookup.CapabilitiesFromGrants(grants, role.Member, true, "granted@generatenu.test", false).Held(); len(held) != 0 {
		t.Errorf("expired granted admin holds %+v, want nothing", held)
	}
}

func TestExecutiveDirectorsHoldAccessAdminUntilExpiry(t *testing.T) {
	lookup := NewCapabilityLookup(nil, nil)
	for _, r := range role.Ranked {
		held := lookup.CapabilitiesFromGrants(nil, r, false, "someone@generatenu.test", false)
		if want := r == role.ExecutiveDirector; held.Has(AccessAdmin) != want {
			t.Errorf("%s holds access_admin = %t, want %t", r, !want, want)
		}
	}
	if held := lookup.CapabilitiesFromGrants(nil, role.ExecutiveDirector, true, "someone@generatenu.test", false).Held(); len(held) != 0 {
		t.Errorf("expired executive director holds %+v, want nothing", held)
	}
}
