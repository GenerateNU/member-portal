package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func (h *handlers) registerFinanceRequests(api huma.API) {
	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "get-new-request-form",
		Method:      http.MethodGet,
		Path:        "/api/finance/new-request-form",
		Summary:     "What the caller needs to fill in a new request",
		Tags:        []string{"Finance"},
	}, capability.RequestFunds), h.getNewRequestForm)
}

type NewRequestForm struct {
	Budgets     []store.BudgetName `json:"budgets" nullable:"false" doc:"The budgets the caller can charge."`
	OrderNotice string             `json:"orderNotice"`
}

type NewRequestFormOutput struct{ Body NewRequestForm }

func (h *handlers) getNewRequestForm(ctx context.Context, _ *struct{}) (*NewRequestFormOutput, error) {
	canChargeAnyBudget, err := h.canChargeAnyBudget(ctx)
	if err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	budgets, err := h.deps.Store.ChargeableBudgets(ctx, store.BudgetCharger{MemberID: me.ID, CanChargeAnyBudget: canChargeAnyBudget})
	if err != nil {
		return nil, err
	}
	settings, err := h.deps.Store.FinanceSettings(ctx)
	if err != nil {
		return nil, err
	}
	return &NewRequestFormOutput{Body: NewRequestForm{
		Budgets: budgets, OrderNotice: settings.OrderNotice,
	}}, nil
}

func (h *handlers) canChargeAnyBudget(ctx context.Context) (bool, error) {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	return set.HasAny(capability.AccessAdmin, capability.FinanceDashboard), err
}
