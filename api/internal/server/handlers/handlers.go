package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/config"
	"github.com/GenerateNU/member-portal/api/internal/portal"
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
