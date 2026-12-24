package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func (h *handlers) registerSystem(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-health",
		Method:      http.MethodGet,
		Path:        "/api/health",
		Summary:     "Health check",
		Tags:        []string{"System"},
	}, h.health)
}

type Health struct {
	Status   string `json:"status" enum:"ok,degraded"`
	Database string `json:"database" enum:"ok,unavailable"`
	TestMode bool   `json:"testMode"`
}

type HealthOutput struct{ Body Health }

func (h *handlers) health(ctx context.Context, _ *struct{}) (*HealthOutput, error) {
	out := Health{Status: "ok", Database: "ok", TestMode: h.deps.Config.TestMode}
	if h.deps.Store == nil || h.deps.Store.Ping(ctx) != nil {
		out.Status, out.Database = "degraded", "unavailable"
	}
	return &HealthOutput{Body: out}, nil
}
