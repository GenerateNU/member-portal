package handlers

import (
	"context"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

type NewRequestForm struct {
	Budgets            []store.BudgetName `json:"budgets" nullable:"false" doc:"The budgets the caller can charge."`
	OrderNotice        string             `json:"orderNotice"`
	LastMailingAddress string             `json:"lastMailingAddress" doc:"From the caller's latest reimbursement."`
}

type NewRequestFormOutput struct{ Body NewRequestForm }

func (h *handlers) getNewRequestForm(ctx context.Context, _ *struct{}) (*NewRequestFormOutput, error) {
	charger, err := h.budgetCharger(ctx)
	if err != nil {
		return nil, err
	}
	budgets, err := h.deps.Store.ChargeableBudgets(ctx, charger)
	if err != nil {
		return nil, err
	}
	settings, err := h.deps.Store.FinanceSettings(ctx)
	if err != nil {
		return nil, err
	}
	address, err := h.deps.Store.LastMailingAddress(ctx, charger.MemberID)
	if err != nil {
		return nil, err
	}
	return &NewRequestFormOutput{Body: NewRequestForm{
		Budgets: budgets, OrderNotice: settings.OrderNotice, LastMailingAddress: address,
	}}, nil
}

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

func (h *handlers) editFinanceRequest(ctx context.Context, requestID string, kind finance.Kind, fields store.FinanceRequestFields) (*FinanceRequestOutput, error) {
	me, err := h.requireRequester(ctx, requestID)
	if err != nil {
		return nil, err
	}
	canChargeAnyBudget, err := h.canChargeAnyBudget(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.deps.Store.EditFinanceRequest(ctx, store.FinanceRequestEdit{
		RequestID: requestID, Kind: kind, EditorID: me.ID, FinanceRequestFields: fields,
	}, canChargeAnyBudget); err != nil {
		return nil, financeRequestError(err)
	}
	return h.financeRequestOutput(ctx, requestID)
}
