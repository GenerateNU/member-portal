package role

import (
	"slices"

	"github.com/danielgtaylor/huma/v2"
)

type Role string

const (
	Member            Role = "member"
	Lead              Role = "lead"
	Chief             Role = "chief"
	Director          Role = "director"
	ExecutiveDirector Role = "executive_director"
)

// Ranked runs from lowest to highest.
var Ranked = []Role{Member, Lead, Chief, Director, ExecutiveDirector}

func (r Role) Outranks(other Role) bool {
	return slices.Index(Ranked, r) > slices.Index(Ranked, other)
}

func (Role) Schema(huma.Registry) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeString}
	for _, r := range Ranked {
		s.Enum = append(s.Enum, string(r))
	}
	return s
}
