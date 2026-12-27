package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/branch"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/config"
	"github.com/GenerateNU/member-portal/api/internal/portal"
	"github.com/GenerateNU/member-portal/api/internal/role"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

type Deps struct {
	Config           config.Config
	Store            *store.Store
	Portal           *portal.Client
	CapabilityLookup *capability.CapabilityLookup
}

type handlers struct{ deps Deps }

func Register(api huma.API, deps Deps) {
	h := &handlers{deps: deps}
	h.registerSystem(api)
	h.registerAuth(api)
	h.registerMe(api)
	h.registerCapabilities(api)
	h.registerUsers(api)
	h.registerGrants(api)
	h.registerTeams(api)
}

func (h *handlers) requireCapability(ctx context.Context, r capability.Requirement) error {
	return h.requireAnyCapability(ctx, r)
}

func (h *handlers) requireAnyCapability(ctx context.Context, reqs ...capability.Requirement) error {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return err
	}
	if !set.HasAny(reqs...) {
		return huma.Error403Forbidden("you need " + middleware.DescribeRequirements(reqs))
	}
	return nil
}

const whoCanBeEditedNote = "Without access_admin, which executive directors always hold, you can't edit someone whose role ranks above yours, or anyone else outside your branch."

// requireCanEdit checks that the user exists, doesn't outrank the caller, and is in a branch the caller can edit.
func (h *handlers) requireCanEdit(ctx context.Context, userID int64) error {
	target, err := h.userNotOutrankingCaller(ctx, userID)
	if err != nil {
		return err
	}
	scope, err := h.callerEditScope(ctx)
	if err != nil {
		return err
	}
	if !scope.everyBranch && target.ID != scope.callerID && !scope.isOwnBranch(target.Branch) {
		return huma.Error403Forbidden("you can only edit people in your own branch")
	}
	return nil
}

func (h *handlers) userNotOutrankingCaller(ctx context.Context, userID int64) (store.User, error) {
	target, err := h.userByID(ctx, userID)
	if err != nil {
		return store.User{}, err
	}
	return target, h.requireRole(ctx, target.Role, "you can't edit someone whose role ranks above yours")
}

type editScope struct {
	callerID    int64
	everyBranch bool
	branch      *branch.Branch
}

func (s editScope) isOwnBranch(b *branch.Branch) bool {
	return b != nil && s.branch != nil && *b == *s.branch
}

func (h *handlers) callerEditScope(ctx context.Context) (editScope, error) {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return editScope{}, err
	}
	me, _ := auth.UserFromContext(ctx)
	caller, err := h.userByID(ctx, me.ID)
	if err != nil {
		return editScope{}, err
	}
	return editScope{
		callerID:    caller.ID,
		everyBranch: set.Has(capability.AccessAdmin),
		branch:      caller.Branch,
	}, nil
}

const chiefsOnlyNote = "Only chiefs and above, or holders of access_admin, can do this."

func (h *handlers) requireChiefOrAbove(ctx context.Context) error {
	return h.requireRole(ctx, role.Chief, "you need to be a chief or above")
}

const memberReadersNote = "Needs view_members, a capability that edits members, or a role of chief or above."

const memberManagersNote = "Only those with a capability that edits members, and chiefs and above, see expired accounts, `nuid`, `supabaseId` and `grants`: for others the first two fields are absent and `grants` is empty."

// requireCanViewMembers also reports whether the caller manages members: holds a capability that edits them, or is a
// chief or above. Managers don't need view_members, so revoking it can't stop them finding the members they edit.
func (h *handlers) requireCanViewMembers(ctx context.Context) (managesMembers bool, err error) {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return false, err
	}
	if set.HasAny(memberEditors...) {
		return true, nil
	}
	me, _ := auth.UserFromContext(ctx)
	caller, err := h.userByID(ctx, me.ID)
	if err != nil {
		return false, err
	}
	if !caller.Expired && !role.Chief.Outranks(caller.Role) {
		return true, nil
	}
	return false, h.requireCapability(ctx, capability.ViewMembers)
}

// requireRole checks that the caller ranks at least as high as minimum. access_admin counts as every role, and an
// expired account as none.
func (h *handlers) requireRole(ctx context.Context, minimum role.Role, message string) error {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return err
	}
	if set.Has(capability.AccessAdmin) {
		return nil
	}
	me, _ := auth.UserFromContext(ctx)
	caller, err := h.userByID(ctx, me.ID)
	if err != nil {
		return err
	}
	if caller.Expired || minimum.Outranks(caller.Role) {
		return huma.Error403Forbidden(message)
	}
	return nil
}
