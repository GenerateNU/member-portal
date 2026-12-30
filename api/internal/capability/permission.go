package capability

import (
	"fmt"

	"github.com/GenerateNU/member-portal/api/internal/text"
)

// Permission is a capability, or one of its modifiers when Modifier is set.
type Permission struct {
	Capability Capability
	Modifier   Modifier
}

// Requirement is a Capability alone, or a Permission from Capability.WithModifier.
type Requirement interface{ Permission() Permission }

func (c Capability) WithModifier(m Modifier) Permission {
	return Permission{Capability: c, Modifier: m}
}

func (c Capability) Permission() Permission { return Permission{Capability: c} }

func (p Permission) Permission() Permission { return p }

func (p Permission) String() string {
	if p.Modifier == "" {
		return fmt.Sprintf("the %s capability", p.Capability)
	}
	return fmt.Sprintf("the %s capability with %s", p.Capability, p.Modifier)
}

// Label is how the portal shows it, for example "Finance dashboard: Manage claims".
func (p Permission) Label() string {
	if p.Modifier == "" {
		return text.Humanize(string(p.Capability))
	}
	return text.Humanize(string(p.Capability)) + ": " + text.Humanize(string(p.Modifier))
}
