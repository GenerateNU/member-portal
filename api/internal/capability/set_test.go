package capability

import (
	"reflect"
	"testing"
)

func TestHeldFromGrants(t *testing.T) {
	s := HeldFromGrants([]Permission{
		{FinanceDashboard, ManageClaims}, // listed before its base: order must not matter
		{FinanceDashboard, ""},
		{FinanceDashboard, ManageClaims}, // duplicate
		{FinanceDashboard, CreateClaims},
		{"retired_capability", ""},      // no longer in the catalog
		{AccessAdmin, "not_a_modifier"}, // modifier without base, and unknown
	})

	if !s.Has(FinanceDashboard) || !s.Has(FinanceDashboard.WithModifier(CreateClaims)) || !s.Has(FinanceDashboard.WithModifier(ManageClaims)) {
		t.Error("expected finance_dashboard with create_claims and manage_claims")
	}
	if s.Has(AccessAdmin) {
		t.Error("a modifier row must not grant its capability")
	}
	// Modifiers come back in catalog order, not grant order.
	want := []Held{{FinanceDashboard, []Modifier{CreateClaims, ManageClaims}}}
	if got := s.Held(); !reflect.DeepEqual(got, want) {
		t.Errorf("Held() = %+v, want %+v", got, want)
	}
}

func TestModifierNeedsBase(t *testing.T) {
	s := HeldFromGrants([]Permission{{FinanceDashboard, ManageClaims}})
	if s.Has(FinanceDashboard.WithModifier(ManageClaims)) || s.Has(FinanceDashboard) {
		t.Error("a modifier without its capability must not count")
	}
}

func TestAllAndWithCapability(t *testing.T) {
	if !All().Has(FinanceDashboard.WithModifier(ManageClaims)) || !All().Has(AccessAdmin) {
		t.Error("All() should hold the whole catalog")
	}
	var empty Set
	if empty.Has(AccessAdmin) {
		t.Error("zero Set should hold nothing")
	}
	s := empty.WithCapability(AccessAdmin)
	if !s.Has(AccessAdmin) || empty.Has(AccessAdmin) {
		t.Error("WithCapability should add to a copy")
	}
}

func TestRequirement(t *testing.T) {
	s := HeldFromGrants([]Permission{{FinanceDashboard, ""}, {FinanceDashboard, CreateClaims}})
	if !s.Has(FinanceDashboard) || !s.Has(FinanceDashboard.WithModifier("")) || !s.Has(FinanceDashboard.WithModifier(CreateClaims)) {
		t.Error("expected finance_dashboard with create_claims")
	}
	if s.Has(FinanceDashboard.WithModifier(ManageClaims)) {
		t.Error("manage_claims was not granted")
	}
	if !s.HasAny(AccessAdmin, FinanceDashboard.WithModifier(CreateClaims)) || s.HasAny(AccessAdmin, FinanceDashboard.WithModifier(ManageClaims)) {
		t.Error("HasAny should hold when any requirement does")
	}
	if s.HasAny() {
		t.Error("HasAny with no requirements should be false")
	}
	if got := FinanceDashboard.WithModifier(ManageClaims).String(); got != "the finance_dashboard capability with manage_claims" {
		t.Errorf("String() = %q", got)
	}
}

func TestGrantableByHolder(t *testing.T) {
	editor := HeldFromGrants([]Permission{{EditCapabilities, ""}, {FinanceDashboard, ""}, {FinanceDashboard, CreateClaims}})
	g := editor.GrantableByHolder()
	if !g.Has(FinanceDashboard.WithModifier(CreateClaims)) || !g.Has(EditCapabilities) {
		t.Error("an editor can grant what they hold")
	}
	if g.Has(FinanceDashboard.WithModifier(ManageClaims)) || g.Has(AccessAdmin) {
		t.Error("an editor must not grant what they do not hold")
	}
	if !HeldFromGrants([]Permission{{AccessAdmin, ""}}).GrantableByHolder().Has(FinanceDashboard.WithModifier(ManageClaims)) {
		t.Error("access_admin can grant anything")
	}
	if HeldFromGrants([]Permission{{FinanceDashboard, ""}}).GrantableByHolder().Has(FinanceDashboard) {
		t.Error("without access_admin or edit_capabilities nothing is grantable")
	}
	if mods, ok := editor.HeldModifiers(FinanceDashboard); !ok || !reflect.DeepEqual(mods, []Modifier{CreateClaims}) {
		t.Errorf("HeldModifiers(finance_dashboard) = %v, %v", mods, ok)
	}
}
