package access

import (
	"reflect"
	"testing"
)

func TestResolve(t *testing.T) {
	s := Resolve([]Grant{
		{FinanceDashboard, ManageClaims}, // listed before its base: order must not matter
		{FinanceDashboard, ""},
		{FinanceDashboard, ManageClaims}, // duplicate
		{FinanceDashboard, CreateClaims},
		{"retired_capability", ""},      // no longer in the catalog
		{AccessAdmin, "not_a_modifier"}, // modifier without base, and unknown
	})

	if !s.Has(FinanceDashboard) || !s.Has(FinanceDashboard.With(CreateClaims)) || !s.Has(FinanceDashboard.With(ManageClaims)) {
		t.Error("expected finance_dashboard with create_claims and manage_claims")
	}
	if s.Has(AccessAdmin) {
		t.Error("a modifier row must not grant its capability")
	}
	// Modifiers come back in catalog order, not grant order.
	want := []Held{{FinanceDashboard, []Modifier{CreateClaims, ManageClaims}}}
	if got := s.List(); !reflect.DeepEqual(got, want) {
		t.Errorf("List() = %+v, want %+v", got, want)
	}
}

func TestModifierNeedsBase(t *testing.T) {
	s := Resolve([]Grant{{FinanceDashboard, ManageClaims}})
	if s.Has(FinanceDashboard.With(ManageClaims)) || s.Has(FinanceDashboard) {
		t.Error("a modifier without its capability must not count")
	}
}

func TestEverythingAndWith(t *testing.T) {
	if !Everything().Has(FinanceDashboard.With(ManageClaims)) || !Everything().Has(AccessAdmin) {
		t.Error("Everything() should hold the whole catalog")
	}
	var empty Set
	if empty.Has(AccessAdmin) {
		t.Error("zero Set should hold nothing")
	}
	s := empty.With(AccessAdmin)
	if !s.Has(AccessAdmin) || empty.Has(AccessAdmin) {
		t.Error("With should add to a copy")
	}
}

func TestRequirement(t *testing.T) {
	s := Resolve([]Grant{{FinanceDashboard, ""}, {FinanceDashboard, CreateClaims}})
	if !s.Has(FinanceDashboard) || !s.Has(FinanceDashboard.With("")) || !s.Has(FinanceDashboard.With(CreateClaims)) {
		t.Error("expected finance_dashboard with create_claims")
	}
	if s.Has(FinanceDashboard.With(ManageClaims)) {
		t.Error("manage_claims was not granted")
	}
	if !s.HasAny(AccessAdmin, FinanceDashboard.With(CreateClaims)) || s.HasAny(AccessAdmin, FinanceDashboard.With(ManageClaims)) {
		t.Error("HasAny should hold when any requirement does")
	}
	if s.HasAny() {
		t.Error("HasAny with no requirements should be false")
	}
	if got := FinanceDashboard.With(ManageClaims).String(); got != "the finance_dashboard capability with manage_claims" {
		t.Errorf("String() = %q", got)
	}
}

func TestValid(t *testing.T) {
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
		if got := Valid(c.c, c.m); got != c.want {
			t.Errorf("Valid(%q, %q) = %v", c.c, c.m, got)
		}
	}
}

func TestGrantable(t *testing.T) {
	editor := Resolve([]Grant{{EditCapabilities, ""}, {FinanceDashboard, ""}, {FinanceDashboard, CreateClaims}})
	g := editor.Grantable()
	if !g.Has(FinanceDashboard.With(CreateClaims)) || !g.Has(EditCapabilities) {
		t.Error("an editor can grant what they hold")
	}
	if g.Has(FinanceDashboard.With(ManageClaims)) || g.Has(AccessAdmin) {
		t.Error("an editor must not grant what they do not hold")
	}
	if !Resolve([]Grant{{AccessAdmin, ""}}).Grantable().Has(FinanceDashboard.With(ManageClaims)) {
		t.Error("access_admin can grant anything")
	}
	if Resolve([]Grant{{FinanceDashboard, ""}}).Grantable().Has(FinanceDashboard) {
		t.Error("without access_admin or edit_capabilities nothing is grantable")
	}
	if mods, ok := editor.Modifiers(FinanceDashboard); !ok || !reflect.DeepEqual(mods, []Modifier{CreateClaims}) {
		t.Errorf("Modifiers(finance_dashboard) = %v, %v", mods, ok)
	}
}
