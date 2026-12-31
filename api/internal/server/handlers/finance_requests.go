package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/finance"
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

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID:   "create-order",
		Method:        http.MethodPost,
		Path:          "/api/finance/orders",
		Summary:       "Request an order",
		Tags:          []string{"Finance"},
		DefaultStatus: http.StatusCreated,
	}, capability.RequestFunds), h.createOrder)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID:   "create-reimbursement",
		Method:        http.MethodPost,
		Path:          "/api/finance/reimbursements",
		Summary:       "Request a reimbursement",
		Description:   "It waits for a receipt before finance reviews it.",
		Tags:          []string{"Finance"},
		DefaultStatus: http.StatusCreated,
	}, capability.RequestFunds), h.createReimbursement)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "get-finance-request",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests/{requestId}",
		Summary:     "One request, with its history and receipts",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound},
	}, capability.RequestFunds, capability.FinanceDashboard), h.getFinanceRequest)
}

type FinanceRequestOutput struct{ Body store.FinanceRequestDetails }

func (h *handlers) createFinanceRequest(ctx context.Context, kind finance.Kind, fields store.FinanceRequestFields) (*FinanceRequestOutput, error) {
	charger, err := h.budgetCharger(ctx)
	if err != nil {
		return nil, err
	}
	id, err := h.deps.Store.CreateFinanceRequest(ctx, store.NewFinanceRequest{
		Kind: kind, RequesterID: charger.MemberID, FinanceRequestFields: fields,
	}, charger.CanChargeAnyBudget)
	if err != nil {
		return nil, financeRequestError(err)
	}
	return h.financeRequestOutput(ctx, id)
}

func (h *handlers) budgetCharger(ctx context.Context) (store.BudgetCharger, error) {
	canChargeAnyBudget, err := h.canChargeAnyBudget(ctx)
	if err != nil {
		return store.BudgetCharger{}, err
	}
	me, _ := auth.UserFromContext(ctx)
	return store.BudgetCharger{MemberID: me.ID, CanChargeAnyBudget: canChargeAnyBudget}, nil
}

func (h *handlers) canChargeAnyBudget(ctx context.Context) (bool, error) {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	return set.HasAny(capability.AccessAdmin, capability.FinanceDashboard), err
}

func trimRequiredText(fieldName, text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", huma.Error422UnprocessableEntity("the " + fieldName + " can't be blank")
	}
	return text, nil
}

func (h *handlers) financeRequestOutput(ctx context.Context, id int64) (*FinanceRequestOutput, error) {
	details, err := h.deps.Store.GetFinanceRequest(ctx, id)
	if err != nil {
		return nil, financeRequestError(err)
	}
	return &FinanceRequestOutput{Body: details}, nil
}

func financeRequestError(err error) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return huma.Error404NotFound("request not found")
	case errors.Is(err, store.ErrBudgetNotChargeable):
		return huma.Error422UnprocessableEntity(err.Error())
	}
	return err
}

var orderViewers = []capability.Requirement{
	capability.FinanceDashboard, capability.RequestFunds.WithModifier(capability.ViewAllOrders),
}

type FinanceRequestIDInput struct {
	RequestID int64 `path:"requestId" minimum:"1"`
}

func (h *handlers) getFinanceRequest(ctx context.Context, in *FinanceRequestIDInput) (*FinanceRequestOutput, error) {
	out, err := h.financeRequestOutput(ctx, in.RequestID)
	if err != nil {
		return nil, err
	}
	canView, err := h.canViewFinanceRequest(ctx, out.Body.FinanceRequest)
	if err != nil {
		return nil, err
	}
	if !canView {
		return nil, huma.Error404NotFound("request not found")
	}
	return out, nil
}

func (h *handlers) canViewFinanceRequest(ctx context.Context, request store.FinanceRequest) (bool, error) {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return false, err
	}
	me, _ := auth.UserFromContext(ctx)
	return request.RequesterID == me.ID || set.Has(capability.FinanceDashboard) ||
		(request.Kind == finance.Order && set.HasAny(orderViewers...)), nil
}
