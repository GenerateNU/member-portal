package handlers

import (
	"context"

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
