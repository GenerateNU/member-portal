package access

import (
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"
)

type (
	Capability string
	Modifier   string
)

const (
	AccessAdmin      Capability = "access_admin"
	EditCapabilities Capability = "edit_capabilities"

	// Example only; nothing checks it yet.
	FinanceDashboard Capability = "finance_dashboard"
	CreateClaims     Modifier   = "create_claims"
	ManageClaims     Modifier   = "manage_claims"
)

type ModifierDef struct {
	Name        Modifier `json:"name"`
	Description string   `json:"description"`
}

type Def struct {
	Name        Capability    `json:"name"`
	Description string        `json:"description"`
	Modifiers   []ModifierDef `json:"modifiers" nullable:"false"`
	Default     bool          `json:"default"`
}

var Catalog = []Def{
	{
		Name:        AccessAdmin,
		Description: "See every user, set when accounts expire, and grant or revoke any capability.",
		Modifiers:   []ModifierDef{},
	},
	{
		Name:        EditCapabilities,
		Description: "Edit other users' capabilities from their profile. Only what you hold yourself can be handed out or taken away.",
		Modifiers:   []ModifierDef{},
	},
	{
		Name:        FinanceDashboard,
		Description: "View the finance dashboard.",
		Modifiers: []ModifierDef{
			{Name: CreateClaims, Description: "Submit claims."},
			{Name: ManageClaims, Description: "Review and act on everyone's claims."},
		},
	},
}

func Lookup(c Capability) (Def, bool) {
	i := slices.IndexFunc(Catalog, func(d Def) bool { return d.Name == c })
	if i < 0 {
		return Def{}, false
	}
	return Catalog[i], true
}

func Valid(c Capability, m Modifier) bool {
	d, ok := Lookup(c)
	if !ok {
		return false
	}
	return m == "" || slices.ContainsFunc(d.Modifiers, func(md ModifierDef) bool { return md.Name == m })
}

// Permission is a capability, or one of its modifiers when Modifier is set.
type Permission struct {
	Capability Capability
	Modifier   Modifier
}

// Requirement is a Capability alone, or a Permission from Capability.With.
type Requirement interface{ Permission() Permission }

func (c Capability) With(m Modifier) Permission { return Permission{Capability: c, Modifier: m} }

func (c Capability) Permission() Permission { return Permission{Capability: c} }

func (p Permission) Permission() Permission { return p }

func (p Permission) String() string {
	if p.Modifier == "" {
		return fmt.Sprintf("the %s capability", p.Capability)
	}
	return fmt.Sprintf("the %s capability with %s", p.Capability, p.Modifier)
}

type Grant struct {
	Capability Capability
	Modifier   Modifier
}

type Held struct {
	Capability Capability `json:"capability"`
	Modifiers  []Modifier `json:"modifiers" nullable:"false"`
}

type Set struct{ held map[Capability][]Modifier }

func Resolve(grants []Grant) Set {
	s := Set{held: map[Capability][]Modifier{}}
	for _, d := range Catalog {
		if d.Default {
			s.held[d.Name] = []Modifier{}
		}
	}
	for _, g := range grants {
		if g.Modifier == "" && Valid(g.Capability, "") {
			if _, ok := s.held[g.Capability]; !ok {
				s.held[g.Capability] = []Modifier{}
			}
		}
	}
	for _, g := range grants {
		mods, ok := s.held[g.Capability]
		if g.Modifier != "" && ok && Valid(g.Capability, g.Modifier) && !slices.Contains(mods, g.Modifier) {
			s.held[g.Capability] = append(mods, g.Modifier)
		}
	}
	return s
}

func Everything() Set {
	s := Set{held: map[Capability][]Modifier{}}
	for _, d := range Catalog {
		mods := []Modifier{}
		for _, m := range d.Modifiers {
			mods = append(mods, m.Name)
		}
		s.held[d.Name] = mods
	}
	return s
}

func (s Set) With(c Capability) Set {
	out := Set{held: map[Capability][]Modifier{}}
	for k, v := range s.held {
		out.held[k] = v
	}
	if _, ok := out.held[c]; !ok {
		out.held[c] = []Modifier{}
	}
	return out
}

func (s Set) Has(r Requirement) bool {
	p := r.Permission()
	mods, ok := s.held[p.Capability]
	return ok && (p.Modifier == "" || slices.Contains(mods, p.Modifier))
}

func (s Set) HasAny(rs ...Requirement) bool {
	return slices.ContainsFunc(rs, s.Has)
}

func (s Set) Grantable() Set {
	switch {
	case s.Has(AccessAdmin):
		return Everything()
	case s.Has(EditCapabilities):
		return s
	}
	return Set{}
}

func (s Set) Modifiers(c Capability) ([]Modifier, bool) {
	for _, h := range s.List() {
		if h.Capability == c {
			return h.Modifiers, true
		}
	}
	return nil, false
}

func (s Set) List() []Held {
	out := []Held{}
	for _, d := range Catalog {
		mods, ok := s.held[d.Name]
		if !ok {
			continue
		}
		ordered := []Modifier{}
		for _, md := range d.Modifiers {
			if slices.Contains(mods, md.Name) {
				ordered = append(ordered, md.Name)
			}
		}
		out = append(out, Held{Capability: d.Name, Modifiers: ordered})
	}
	return out
}

func (Capability) Schema(huma.Registry) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeString}
	for _, d := range Catalog {
		s.Enum = append(s.Enum, string(d.Name))
	}
	return s
}

func (Modifier) Schema(huma.Registry) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeString}
	for _, d := range Catalog {
		for _, m := range d.Modifiers {
			if !slices.Contains(s.Enum, any(string(m.Name))) {
				s.Enum = append(s.Enum, string(m.Name))
			}
		}
	}
	return s
}
