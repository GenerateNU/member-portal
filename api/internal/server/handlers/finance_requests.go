package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"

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

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "edit-order",
		Method:      http.MethodPut,
		Path:        "/api/finance/orders/{requestId}",
		Summary:     "Edit your own order before finance decides on it",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.RequestFunds), h.editOrder)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "edit-reimbursement",
		Method:      http.MethodPut,
		Path:        "/api/finance/reimbursements/{requestId}",
		Summary:     "Edit your own reimbursement before finance decides on it",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.RequestFunds), h.editReimbursement)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "list-finance-requests",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests",
		Summary:     "Orders and reimbursements, newest first, a page at a time",
		Description: "`scope=mine` lists the caller's own. `scope=orders` lists everyone's orders and needs view_all_orders. `scope=all` lists everything and needs finance_dashboard.",
		Tags:        []string{"Finance"},
	}, capability.RequestFunds, capability.FinanceDashboard), h.listFinanceRequests)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "count-finance-requests",
		Method:      http.MethodGet,
		Path:        "/api/finance/request-count",
		Summary:     "How many orders and reimbursements match, up to a limit",
		Tags:        []string{"Finance"},
	}, capability.FinanceDashboard), h.countFinanceRequests)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "export-finance-requests",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests.csv",
		Summary:     "Every matching order and reimbursement as CSV",
		Tags:        []string{"Finance"},
		Responses:   binaryResponse("text/csv"),
	}, capability.FinanceDashboard), h.exportFinanceRequests)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "get-finance-request",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests/{requestId}",
		Summary:     "One request, with its history and receipts",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound},
	}, capability.RequestFunds, capability.FinanceDashboard), h.getFinanceRequest)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "cancel-finance-request",
		Method:      http.MethodPost,
		Path:        "/api/finance/requests/{requestId}/cancel",
		Summary:     "Cancel your own request before finance decides on it",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.RequestFunds), h.cancelFinanceRequest)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "review-finance-request",
		Method:      http.MethodPut,
		Path:        "/api/finance/requests/{requestId}/status",
		Summary:     "Change a request's status",
		Description: "Nobody can review their own request. Rejecting needs a note.",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.FinanceDashboard.WithModifier(capability.ManageClaims)), h.reviewFinanceRequest)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "set-finance-request-archived",
		Method:      http.MethodPut,
		Path:        "/api/finance/requests/{requestId}/archived",
		Summary:     "Archive a finished request, or restore it",
		Description: "Archived requests are hidden from lists by default and still count against their budget. Requests are never deleted.",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.FinanceDashboard.WithModifier(capability.ManageClaims)), h.setFinanceRequestArchived)
}

type FinanceRequestOutput struct{ Body store.FinanceRequestDetails }

func (h *handlers) financeRequestOutput(ctx context.Context, id string) (*FinanceRequestOutput, error) {
	details, err := h.deps.Store.GetFinanceRequest(ctx, id)
	if err != nil {
		return nil, financeRequestError(err)
	}
	h.addReceiptLinks(&details)
	return &FinanceRequestOutput{Body: details}, nil
}

func financeRequestError(err error) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return huma.Error404NotFound("request not found")
	case errors.Is(err, store.ErrStatusNotAllowed), errors.Is(err, store.ErrReceiptsNotAllowed), errors.Is(err, store.ErrTooManyReceipts),
		errors.Is(err, store.ErrBudgetNotChargeable):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, store.ErrRequestCancelled), errors.Is(err, store.ErrReceiptRequired), errors.Is(err, store.ErrNoLongerInReview),
		errors.Is(err, store.ErrRequestArchived), errors.Is(err, store.ErrRequestUnfinished),
		errors.Is(err, store.ErrRequestChanged):
		return huma.Error409Conflict(err.Error())
	}
	return err
}

var orderViewers = []capability.Requirement{
	capability.FinanceDashboard, capability.RequestFunds.WithModifier(capability.ViewAllOrders),
}

func (h *handlers) memberPortalRequestURL(requestID string) string {
	if h.deps.Config.MemberPortalURL == "" {
		return ""
	}
	return fmt.Sprintf("%s/requests/%s", h.deps.Config.MemberPortalURL, requestID)
}

type FinanceRequestIDInput struct {
	RequestID string `path:"requestId" format:"uuid" maxLength:"36"`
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

func (h *handlers) requireRequester(ctx context.Context, requestID string) (*auth.User, error) {
	me, _ := auth.UserFromContext(ctx)
	details, err := h.deps.Store.GetFinanceRequest(ctx, requestID)
	if err != nil {
		return nil, financeRequestError(err)
	}
	if details.RequesterID != me.ID {
		return nil, huma.Error404NotFound("request not found")
	}
	return me, nil
}
