package handlers

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/josh-torre/member-portal/api/internal/auth"
	"github.com/josh-torre/member-portal/api/internal/capability"
	"github.com/josh-torre/member-portal/api/internal/server/middleware"
	"github.com/josh-torre/member-portal/api/internal/store"
)

const grantableNote = "Holders of edit_capabilities may only grant or revoke capabilities and modifiers they hold themselves; access_admin may grant or revoke anything."

func (h *handlers) registerGrants(api huma.API) {
	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "grant-capability",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/grants",
		Summary:     "Grant a capability or one of its modifiers",
		Description: "Granting something the user already has changes nothing. A modifier can only be granted to a user who already holds its capability. " + grantableNote,
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound, http.StatusUnprocessableEntity},
	}, capability.AccessAdmin, capability.EditCapabilities), h.grantCapability)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "set-capability",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/capabilities/{capability}",
		Summary:     "Grant a capability with exactly these modifiers",
		Description: "Grants the capability if the user lacks it, then grants or revokes its modifiers so the ones you may grant match `modifiers`. Modifiers you may not grant are left as they are. " + grantableNote,
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound, http.StatusUnprocessableEntity},
	}, capability.AccessAdmin, capability.EditCapabilities), h.setCapability)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID:   "revoke-capability",
		Method:        http.MethodDelete,
		Path:          "/api/users/{userId}/grants",
		Summary:       "Revoke a capability or one of its modifiers",
		Description:   "Revoking a capability also revokes its modifiers. " + grantableNote,
		Tags:          []string{"Access"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, capability.AccessAdmin, capability.EditCapabilities), h.revokeCapability)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "list-capability-history",
		Method:      http.MethodGet,
		Path:        "/api/users/{userId}/capability-history",
		Summary:     "Every grant and revoke of a user's capabilities, newest first, a page at a time",
		Description: "Requests that changed nothing are not recorded. Revoking a capability records a revoke for each of its modifiers too.",
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound},
	}, capability.AccessAdmin, capability.EditCapabilities), h.listCapabilityHistory)
}

type CapabilityHistoryInput struct {
	UserID int64 `path:"userId" minimum:"1"`
	Before int64 `query:"before" minimum:"1" doc:"Only events older than this one: the previous page's nextBefore. Leave out for the newest."`
	Limit  int   `query:"limit" minimum:"1" maximum:"100" default:"50" doc:"Page size."`
}

type CapabilityHistoryPage struct {
	Events     []store.CapabilityGrantEvent `json:"events" nullable:"false"`
	NextBefore *int64                       `json:"nextBefore,omitempty" doc:"Pass as before for the next page. Absent on the last page."`
}

type CapabilityHistoryOutput struct{ Body CapabilityHistoryPage }

func (h *handlers) listCapabilityHistory(ctx context.Context, in *CapabilityHistoryInput) (*CapabilityHistoryOutput, error) {
	if err := h.requireUserExists(ctx, in.UserID); err != nil {
		return nil, err
	}
	var before *int64
	if in.Before > 0 {
		before = &in.Before
	}
	events, more, err := h.deps.Store.CapabilityHistory(ctx, in.UserID, before, in.Limit)
	if err != nil {
		return nil, err
	}
	page := CapabilityHistoryPage{Events: events}
	if page.Events == nil {
		page.Events = []store.CapabilityGrantEvent{}
	}
	if more {
		page.NextBefore = &events[len(events)-1].ID
	}
	return &CapabilityHistoryOutput{Body: page}, nil
}

type GrantRequest struct {
	Capability capability.Capability `json:"capability"`
	Modifier   capability.Modifier   `json:"modifier,omitempty" doc:"Leave out to grant the capability itself."`
}

type GrantInput struct {
	UserID int64 `path:"userId" minimum:"1"`
	Body   GrantRequest
}

type GrantOutput struct{ Body store.Grant }

func (h *handlers) grantCapability(ctx context.Context, in *GrantInput) (*GrantOutput, error) {
	req := in.Body
	if !capability.InList(req.Capability, req.Modifier) {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("%s is not a modifier of %s", req.Modifier, req.Capability))
	}
	if err := h.requireCallerCanGrant(ctx, req.Capability, req.Modifier); err != nil {
		return nil, err
	}
	if err := h.requireUserExists(ctx, in.UserID); err != nil {
		return nil, err
	}
	if req.Modifier != "" {
		grants, _, err := h.deps.Store.Grants(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		if !capability.HeldFromGrants(grants).Has(req.Capability) {
			return nil, huma.Error422UnprocessableEntity(
				fmt.Sprintf("grant %s before its modifier %s", req.Capability, req.Modifier))
		}
	}

	me, _ := auth.UserFromContext(ctx)
	g, err := h.deps.Store.AddGrant(ctx, in.UserID, req.Capability, req.Modifier, store.ChangedByMember(me.ID))
	if err != nil {
		return nil, err
	}
	return &GrantOutput{Body: g}, nil
}

type SetCapabilityInput struct {
	UserID     int64                 `path:"userId" minimum:"1"`
	Capability capability.Capability `path:"capability"`
	Body       struct {
		Modifiers []capability.Modifier `json:"modifiers" nullable:"false" doc:"The modifiers of the capability the user should hold. Empty for the capability alone."`
	}
}

func (h *handlers) setCapability(ctx context.Context, in *SetCapabilityInput) (*UserWithCapabilitiesOutput, error) {
	c, want := in.Capability, in.Body.Modifiers
	for _, m := range want {
		if !capability.InList(c, m) {
			return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("%s is not a modifier of %s", m, c))
		}
	}
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return nil, err
	}
	grantableModifiers, ok := set.GrantableByHolder().HeldModifiers(c)
	if !ok {
		return nil, h.requireCallerCanGrant(ctx, c, "")
	}
	for _, m := range want {
		if !slices.Contains(grantableModifiers, m) {
			return nil, h.requireCallerCanGrant(ctx, c, m)
		}
	}
	if err := h.requireUserExists(ctx, in.UserID); err != nil {
		return nil, err
	}

	me, _ := auth.UserFromContext(ctx)
	if err := h.deps.Store.SetCapabilityModifiers(ctx, in.UserID, c, want, grantableModifiers, store.ChangedByMember(me.ID)); err != nil {
		return nil, err
	}
	d, err := h.userWithCapabilities(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &UserWithCapabilitiesOutput{Body: d}, nil
}

type RevokeInput struct {
	UserID     int64                 `path:"userId" minimum:"1"`
	Capability capability.Capability `query:"capability" required:"true"`
	Modifier   capability.Modifier   `query:"modifier" doc:"Leave out to revoke the capability and all its modifiers."`
}

func (h *handlers) revokeCapability(ctx context.Context, in *RevokeInput) (*struct{}, error) {
	if err := h.requireCallerCanGrant(ctx, in.Capability, in.Modifier); err != nil {
		return nil, err
	}
	if err := h.requireUserExists(ctx, in.UserID); err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	ok, err := h.deps.Store.DeleteGrant(ctx, in.UserID, in.Capability, in.Modifier, store.ChangedByMember(me.ID))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, huma.Error404NotFound("the user does not have that grant")
	}
	return nil, nil
}

func (h *handlers) requireCallerCanGrant(ctx context.Context, c capability.Capability, m capability.Modifier) error {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return err
	}
	if !set.GrantableByHolder().Has(c.WithModifier(m)) {
		return huma.Error403Forbidden(fmt.Sprintf("you can only grant or revoke what you hold yourself, and you do not hold %s", c.WithModifier(m)))
	}
	return nil
}
