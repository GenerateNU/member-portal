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
		{FinanceDashboard, ManageBudgets},
		{"retired_capability", ""},      // no longer in the catalog
		{AccessAdmin, "not_a_modifier"}, // modifier without base, and unknown
	})

	if !s.Has(FinanceDashboard) || !s.Has(FinanceDashboard.WithModifier(ManageBudgets)) || !s.Has(FinanceDashboard.WithModifier(ManageClaims)) {
		t.Error("expected finance_dashboard with manage_budgets and manage_claims")
	}
	if s.Has(AccessAdmin) {
		t.Error("a modifier row must not grant its capability")
	}
	// Modifiers come back in catalog order, not grant order.
	want := []Held{{RequestFunds, []Modifier{}}, {FinanceDashboard, []Modifier{ManageBudgets, ManageClaims}}}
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

func TestWithCapability(t *testing.T) {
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
	s := HeldFromGrants([]Permission{{FinanceDashboard, ""}, {FinanceDashboard, ManageBudgets}})
	if !s.Has(FinanceDashboard) || !s.Has(FinanceDashboard.WithModifier("")) || !s.Has(FinanceDashboard.WithModifier(ManageBudgets)) {
		t.Error("expected finance_dashboard with manage_budgets")
	}
	if s.Has(FinanceDashboard.WithModifier(ManageClaims)) {
		t.Error("manage_claims was not granted")
	}
	if !s.HasAny(AccessAdmin, FinanceDashboard.WithModifier(ManageBudgets)) || s.HasAny(AccessAdmin, FinanceDashboard.WithModifier(ManageClaims)) {
		t.Error("HasAny should hold when any requirement does")
	}
	if s.HasAny() {
		t.Error("HasAny with no requirements should be false")
	}
	if got := FinanceDashboard.WithModifier(ManageClaims).String(); got != "the finance_dashboard capability with manage_claims" {
		t.Errorf("String() = %q", got)
	}
}
