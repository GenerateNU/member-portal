package capability

import "slices"

type Held struct {
	Capability Capability `json:"capability"`
	Modifiers  []Modifier `json:"modifiers" nullable:"false"`
}

type Set struct{ held map[Capability][]Modifier }

func HeldFromGrants(grants []Permission) Set {
	s := Set{held: map[Capability][]Modifier{}}
	for _, d := range List {
		if d.Default {
			s.held[d.Name] = []Modifier{}
		}
	}
	for _, g := range grants {
		if g.Modifier == "" && InList(g.Capability, "") {
			if _, ok := s.held[g.Capability]; !ok {
				s.held[g.Capability] = []Modifier{}
			}
		}
	}
	for _, g := range grants {
		mods, ok := s.held[g.Capability]
		if g.Modifier != "" && ok && InList(g.Capability, g.Modifier) && !slices.Contains(mods, g.Modifier) {
			s.held[g.Capability] = append(mods, g.Modifier)
		}
	}
	return s
}

func (s Set) WithCapability(c Capability) Set {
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

func (s Set) Held() []Held {
	out := []Held{}
	for _, d := range List {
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
