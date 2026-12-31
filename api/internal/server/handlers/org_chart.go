package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func (h *handlers) registerOrgChart(api huma.API) {
	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID: "get-org-chart",
		Method:      http.MethodGet,
		Path:        "/api/org-chart",
		Summary:     "Everyone whose account hasn't expired, with their role, branch and team",
		Description: "Ordered by name, and not paged. " + activeAccountNote,
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusForbidden},
	}), h.getOrgChart)
}

type OrgChartOutput struct {
	Body []store.OrgChartMember `nullable:"false"`
}

func (h *handlers) getOrgChart(ctx context.Context, _ *struct{}) (*OrgChartOutput, error) {
	if err := h.requireActiveAccount(ctx); err != nil {
		return nil, err
	}
	members, err := h.deps.Store.ListOrgChartMembers(ctx, h.deps.Config.AlwaysAdminEmails)
	if err != nil {
		return nil, err
	}
	return &OrgChartOutput{Body: members}, nil
}
