package capability

import "fmt"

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
