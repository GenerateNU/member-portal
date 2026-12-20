package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/josh-torre/member-portal/api/internal/capability"
	"github.com/josh-torre/member-portal/api/internal/server/middleware"
)

func (h *handlers) registerCapabilities(api huma.API) {
	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID: "list-capabilities",
		Method:      http.MethodGet,
		Path:        "/api/capabilities",
		Summary:     "Every capability and its modifiers",
		Tags:        []string{"Access"},
	}), h.listCapabilities)
}

type CapabilitiesOutput struct {
	Body []capability.Definition `nullable:"false"`
}

func (h *handlers) listCapabilities(context.Context, *struct{}) (*CapabilitiesOutput, error) {
	return &CapabilitiesOutput{Body: capability.List}, nil
}
