package server

import "github.com/danielgtaylor/huma/v2"

const (
	Title   = "Member Portal API"
	Version = "0.1.0"
)

func openAPIConfig() huma.Config {
	cfg := huma.DefaultConfig(Title, Version)
	cfg.Info.Description = "Backend for the Generate member portal."
	cfg.OpenAPIPath = "/api/openapi"
	cfg.DocsPath = "/api/docs"
	cfg.SchemasPath = "/api/schemas"
	return cfg
}
