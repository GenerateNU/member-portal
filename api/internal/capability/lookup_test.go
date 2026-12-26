package capability

import "testing"

func TestOnlyAlwaysAdminsKeepCapabilitiesAfterExpiry(t *testing.T) {
	lookup := NewCapabilityLookup(nil, []string{"always@generatenu.test"})
	grants := []Permission{{AccessAdmin, ""}, {FinanceDashboard, ""}}

	alwaysAdmin := lookup.CapabilitiesFromGrants(grants, true, "Always@generatenu.test", false)
	if !alwaysAdmin.Has(AccessAdmin) || !alwaysAdmin.Has(FinanceDashboard) {
		t.Errorf("expired always-admin holds %+v, want access_admin and finance_dashboard", alwaysAdmin.Held())
	}
	if held := lookup.CapabilitiesFromGrants(grants, true, "granted@generatenu.test", false).Held(); len(held) != 0 {
		t.Errorf("expired granted admin holds %+v, want nothing", held)
	}
}
