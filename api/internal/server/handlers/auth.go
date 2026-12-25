package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func (h *handlers) registerAuth(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-auth-config",
		Method:      http.MethodGet,
		Path:        "/api/auth/config",
		Summary:     "How the frontend should sign users in",
		Tags:        []string{"Auth"},
	}, h.authConfig)
}

type AuthConfig struct {
	TestMode               bool   `json:"testMode" doc:"When true, the API signs every request in as a dev user and the frontend skips its login screen."`
	SupabaseURL            string `json:"supabaseUrl" doc:"Supabase project behind portal.generatenu.com."`
	SupabasePublishableKey string `json:"supabasePublishableKey"`
	PortalURL              string `json:"portalUrl" doc:"Where users create accounts and reset passwords."`
}

type AuthConfigOutput struct{ Body AuthConfig }

func (h *handlers) authConfig(_ context.Context, _ *struct{}) (*AuthConfigOutput, error) {
	c := h.deps.Config
	return &AuthConfigOutput{Body: AuthConfig{
		TestMode:               c.TestMode,
		SupabaseURL:            c.SupabaseURL,
		SupabasePublishableKey: c.SupabasePublishableKey,
		PortalURL:              c.PortalURL,
	}}, nil
}
