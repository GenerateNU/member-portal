package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/config"
	"github.com/GenerateNU/member-portal/api/internal/linkpreview"
	"github.com/GenerateNU/member-portal/api/internal/portal"
	"github.com/GenerateNU/member-portal/api/internal/role"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/slack"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

type Deps struct {
	Config           config.Config
	Store            *store.Store
	Portal           *portal.Client
	Slack            *slack.Client
	ReceiptFiles     ReceiptFiles
	CapabilityLookup *capability.CapabilityLookup
}

type handlers struct {
	deps         Deps
	linkPreviews *linkpreview.Client
}

func Register(api huma.API, deps Deps) {
	h := &handlers{deps: deps, linkPreviews: linkpreview.NewClient()}
	h.registerSystem(api)
	h.registerAuth(api)
	h.registerMe(api)
	h.registerCapabilities(api)
	h.registerUsers(api)
	h.registerGrants(api)
	h.registerBranches(api)
	h.registerTeams(api)
	h.registerOrgChart(api)
	h.registerFinanceRequests(api)
	h.registerFinanceReceipts(api)
	h.registerProductPreview(api)
	h.registerFinanceBudgets(api)
}

func missingCapability(purpose string, reqs ...capability.Requirement) error {
	message, details := middleware.MissingCapability(purpose, reqs...)
	return huma.Error403Forbidden(message, details...)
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
		return missingCapability("", reqs...)
	}
	return nil
}

const whoCanBeEditedNote = "Without access_admin, which executive directors always hold, you can't edit someone whose role ranks above yours. Without that or edit_all_branches, you can't edit anyone else outside your branch."

// requireCanEdit checks that the user exists, doesn't outrank the caller, and is in a branch the caller can edit.
func (h *handlers) requireCanEdit(ctx context.Context, userID string) error {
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

func (h *handlers) userNotOutrankingCaller(ctx context.Context, userID string) (store.User, error) {
	target, err := h.userByID(ctx, userID)
	if err != nil {
		return store.User{}, err
	}
	return target, h.requireRole(ctx, target.Role, "you can't edit someone whose role ranks above yours")
}

type editScope struct {
	callerID    string
	everyBranch bool
	branch      *string
}

func (s editScope) isOwnBranch(branchID *string) bool {
	return branchID != nil && s.branch != nil && *branchID == *s.branch
}

func (h *handlers) callerEditScope(ctx context.Context) (editScope, error) {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return editScope{}, err
	}
	caller, err := h.caller(ctx)
	if err != nil {
		return editScope{}, err
	}
	return editScope{
		callerID:    caller.ID,
		everyBranch: set.HasAny(capability.AccessAdmin, capability.EditAllBranches),
		branch:      caller.Branch,
	}, nil
}

const memberManagersNote = "Only those with a capability that edits members see `nuid`, `supabaseId` and `grants`: for others the first two are absent and `grants` is empty."

// caller loads the signed-in user. The built-in test user never counts as expired.
func (h *handlers) caller(ctx context.Context) (store.User, error) {
	me, _ := auth.UserFromContext(ctx)
	u, err := h.userByID(ctx, me.ID)
	if err != nil {
		return store.User{}, err
	}
	u.Expired = u.Expired && !me.IsTestUser
	return u, nil
}

const activeAccountNote = "Open to any account that hasn't expired."

func (h *handlers) requireActiveAccount(ctx context.Context) error {
	caller, err := h.caller(ctx)
	if err != nil {
		return err
	}
	if caller.Expired {
		return huma.Error403Forbidden("your account has expired")
	}
	return nil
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
	caller, err := h.caller(ctx)
	if err != nil {
		return err
	}
	if caller.Expired || minimum.Outranks(caller.Role) {
		return huma.Error403Forbidden(message)
	}
	return nil
}
