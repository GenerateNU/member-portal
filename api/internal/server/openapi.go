package server

import (
	"reflect"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
)

const (
	Title   = "Member Portal API"
	Version = "0.1.0"
)

func openAPIConfig() huma.Config {
	cfg := huma.DefaultConfig(Title, Version)
	cfg.Info.Description = "Backend for the Generate member portal. Sign in with your portal.generatenu.com account."
	cfg.OpenAPIPath = "/api/openapi"
	cfg.DocsPath = "/api/docs"
	cfg.SchemasPath = "/api/schemas"
	cfg.Components.Schemas = huma.NewMapRegistry("#/components/schemas/", schemaName)
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		middleware.BearerAuth: {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
			Description:  "Supabase access token from signing in with a portal.generatenu.com account.",
		},
	}
	return cfg
}

var schemaNames = map[reflect.Type]string{
	reflect.TypeFor[capability.Definition](): "CapabilityDefinition",
	reflect.TypeFor[capability.Held]():       "HeldCapability",
}

func schemaName(t reflect.Type, hint string) string {
	if name, ok := schemaNames[t]; ok {
		return name
	}
	return huma.DefaultSchemaNamer(t, hint)
}
