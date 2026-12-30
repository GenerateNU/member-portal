package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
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

type NewRequestForm struct {
	Budgets            []store.BudgetName `json:"budgets" nullable:"false" doc:"The budgets the caller can charge."`
	OrderNotice        string             `json:"orderNotice"`
	LastMailingAddress string             `json:"lastMailingAddress" doc:"From the caller's latest reimbursement."`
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
	address, err := h.deps.Store.LastMailingAddress(ctx, me.ID)
	if err != nil {
		return nil, err
	}
	return &NewRequestFormOutput{Body: NewRequestForm{
		Budgets: budgets, OrderNotice: settings.OrderNotice, LastMailingAddress: address,
	}}, nil
}

func (h *handlers) canChargeAnyBudget(ctx context.Context) (bool, error) {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	return set.HasAny(capability.AccessAdmin, capability.FinanceDashboard), err
}

type OrderFields struct {
	BudgetID      int64  `json:"budgetId" minimum:"1"`
	ProductURL    string `json:"productUrl" maxLength:"2000"`
	Description   string `json:"description" minLength:"3" maxLength:"500"`
	Vendor        string `json:"vendor" minLength:"1" maxLength:"100"`
	UnitCostCents int64  `json:"unitCostCents" minimum:"1" maximum:"10000000"`
	Quantity      int32  `json:"quantity" minimum:"1" maximum:"10000"`
}

func (f OrderFields) validated() (store.FinanceRequestFields, error) {
	productURL, err := url.Parse(strings.TrimSpace(f.ProductURL))
	if err != nil || (productURL.Scheme != "https" && productURL.Scheme != "http") || productURL.Hostname() == "" || !hasValidPort(productURL) {
		return store.FinanceRequestFields{}, huma.Error422UnprocessableEntity("the product link must be a full web address, starting with https://")
	}
	link, vendor := productURL.String(), strings.TrimSpace(f.Vendor)
	if vendor == "" {
		return store.FinanceRequestFields{}, huma.Error422UnprocessableEntity("the vendor can't be blank")
	}
	description, err := validatedDescription(f.Description)
	return store.FinanceRequestFields{
		BudgetID:       f.BudgetID,
		Description:    description,
		RequestedCents: f.UnitCostCents * int64(f.Quantity),
		ProductURL:     &link,
		Vendor:         &vendor,
		UnitCostCents:  &f.UnitCostCents,
		Quantity:       &f.Quantity,
	}, err
}

func hasValidPort(address *url.URL) bool {
	if address.Port() == "" {
		return true
	}
	_, err := strconv.ParseUint(address.Port(), 10, 16)
	return err == nil
}

func validatedDescription(description string) (string, error) {
	description = strings.TrimSpace(description)
	if description == "" {
		return "", huma.Error422UnprocessableEntity("the description can't be blank")
	}
	return description, nil
}

type FinanceRequestOutput struct{ Body store.FinanceRequestDetails }

func (h *handlers) createOrder(ctx context.Context, in *struct{ Body OrderFields }) (*FinanceRequestOutput, error) {
	fields, err := in.Body.validated()
	if err != nil {
		return nil, err
	}
	return h.createFinanceRequest(ctx, finance.Order, fields)
}

type ReimbursementFields struct {
	BudgetID       int64  `json:"budgetId" minimum:"1"`
	Description    string `json:"description" minLength:"3" maxLength:"500"`
	TotalCents     int64  `json:"totalCents" minimum:"1" maximum:"10000000"`
	PurchasedOn    string `json:"purchasedOn" format:"date"`
	MailingAddress string `json:"mailingAddress" minLength:"5" maxLength:"500" doc:"Where the check is sent."`
	PreApproved    bool   `json:"preApproved"`
}

func (f ReimbursementFields) validated() (store.FinanceRequestFields, error) {
	if f.PurchasedOn > finance.TodayInBoston() {
		return store.FinanceRequestFields{}, huma.Error422UnprocessableEntity("the purchase date can't be in the future")
	}
	address := strings.TrimSpace(f.MailingAddress)
	if address == "" {
		return store.FinanceRequestFields{}, huma.Error422UnprocessableEntity("the mailing address can't be blank")
	}
	description, err := validatedDescription(f.Description)
	return store.FinanceRequestFields{
		BudgetID:       f.BudgetID,
		Description:    description,
		RequestedCents: f.TotalCents,
		PurchasedOn:    &f.PurchasedOn,
		MailingAddress: &address,
		PreApproved:    f.PreApproved,
	}, err
}

func (h *handlers) createReimbursement(ctx context.Context, in *struct{ Body ReimbursementFields }) (*FinanceRequestOutput, error) {
	fields, err := in.Body.validated()
	if err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	user, err := h.userByID(ctx, me.ID)
	if err != nil {
		return nil, err
	}
	if !me.IsTestUser && (user.NUID == nil || user.FullName == nil) {
		return nil, huma.Error422UnprocessableEntity("finish your Generate portal profile first: vouchers need your full name and NUID")
	}
	return h.createFinanceRequest(ctx, finance.Reimbursement, fields)
}

func (h *handlers) createFinanceRequest(ctx context.Context, kind finance.Kind, fields store.FinanceRequestFields) (*FinanceRequestOutput, error) {
	canChargeAnyBudget, err := h.canChargeAnyBudget(ctx)
	if err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	id, err := h.deps.Store.CreateFinanceRequest(ctx, store.NewFinanceRequest{
		Kind: kind, RequesterID: me.ID, FinanceRequestFields: fields,
	}, canChargeAnyBudget)
	if err != nil {
		return nil, financeRequestError(err)
	}
	return h.financeRequestOutput(ctx, id)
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
	me, _ := auth.UserFromContext(ctx)
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return nil, err
	}
	canView := out.Body.RequesterID == me.ID || set.Has(capability.FinanceDashboard) ||
		(out.Body.Kind == finance.Order && set.HasAny(orderViewers...))
	if !canView {
		return nil, huma.Error404NotFound("request not found")
	}
	return out, nil
}
