package capability

import (
	"context"
	"slices"
	"strings"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/role"
)

type GrantReader interface {
	Grants(ctx context.Context, userID string) (grants []Permission, r role.Role, expired bool, err error)
}

type CapabilityLookup struct {
	grants            GrantReader
	alwaysAdminEmails []string
}

func NewCapabilityLookup(grants GrantReader, alwaysAdminEmails []string) *CapabilityLookup {
	return &CapabilityLookup{grants: grants, alwaysAdminEmails: alwaysAdminEmails}
}

func (l *CapabilityLookup) CapabilitiesOf(ctx context.Context, u *auth.User) (Set, error) {
	grants, r, expired, err := l.grants.Grants(ctx, u.ID)
	if err != nil {
		return Set{}, err
	}
	return l.CapabilitiesFromGrants(grants, r, expired, u.Email, u.IsTestUser), nil
}

func (l *CapabilityLookup) IsAlwaysAdmin(email string) bool {
	return slices.Contains(l.alwaysAdminEmails, strings.ToLower(email))
}

// CapabilitiesFromGrants adds what the user holds without a grant: executive directors hold access_admin through their role.
func (l *CapabilityLookup) CapabilitiesFromGrants(grants []Permission, r role.Role, expired bool, email string, isTestUser bool) Set {
	isAlwaysAdmin := l.IsAlwaysAdmin(email)
	var set Set
	if !expired || isTestUser || isAlwaysAdmin {
		set = HeldFromGrants(grants)
	}
	if isTestUser || isAlwaysAdmin || (r == role.ExecutiveDirector && !expired) {
		set = set.WithCapability(AccessAdmin)
	}
	return set
}

type callerCapabilitiesKey struct{}

func WithCallerCapabilities(ctx context.Context, set Set) context.Context {
	return context.WithValue(ctx, callerCapabilitiesKey{}, set)
}

func (l *CapabilityLookup) CallerCapabilities(ctx context.Context) (Set, error) {
	if set, ok := ctx.Value(callerCapabilitiesKey{}).(Set); ok {
		return set, nil
	}
	u, _ := auth.UserFromContext(ctx)
	return l.CapabilitiesOf(ctx, u)
}
