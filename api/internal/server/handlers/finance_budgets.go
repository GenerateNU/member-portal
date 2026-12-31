package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func (h *handlers) registerFinanceBudgets(api huma.API) {
	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "list-budgets",
		Method:      http.MethodGet,
		Path:        "/api/finance/budgets",
		Summary:     "Every budget and how much of it is spent",
		Tags:        []string{"Finance"},
	}, capability.FinanceDashboard), h.listBudgets)

	manageBudgets := capability.FinanceDashboard.WithModifier(capability.ManageBudgets)
	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID:   "create-budget",
		Method:        http.MethodPost,
		Path:          "/api/finance/budgets",
		Summary:       "Add a budget",
		Tags:          []string{"Finance"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, manageBudgets), h.createBudget)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID:   "update-budget",
		Method:        http.MethodPut,
		Path:          "/api/finance/budgets/{budgetId}",
		Summary:       "Edit a budget",
		Tags:          []string{"Finance"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound, http.StatusConflict},
	}, manageBudgets), h.updateBudget)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "get-finance-settings",
		Method:      http.MethodGet,
		Path:        "/api/finance/settings",
		Summary:     "Finance settings",
		Tags:        []string{"Finance"},
	}, capability.FinanceDashboard), h.getFinanceSettings)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID:   "save-finance-settings",
		Method:        http.MethodPut,
		Path:          "/api/finance/settings",
		Summary:       "Change finance settings",
		Tags:          []string{"Finance"},
		DefaultStatus: http.StatusNoContent,
	}, manageBudgets), h.saveFinanceSettings)
}

type BudgetsOutput struct {
	Body []store.Budget `nullable:"false"`
}

func (h *handlers) listBudgets(ctx context.Context, _ *struct{}) (*BudgetsOutput, error) {
	budgets, err := h.deps.Store.ListBudgets(ctx)
	if err != nil {
		return nil, err
	}
	return &BudgetsOutput{Body: budgets}, nil
}

type BudgetFieldsInput struct{ Body store.BudgetFields }

type CreatedBudgetOutput struct {
	Body struct {
		ID string `json:"id" format:"uuid"`
	}
}

func (h *handlers) createBudget(ctx context.Context, in *BudgetFieldsInput) (*CreatedBudgetOutput, error) {
	fields, err := trimBudgetFields(in.Body)
	if err != nil {
		return nil, err
	}
	id, err := h.deps.Store.CreateBudget(ctx, fields)
	if err != nil {
		return nil, budgetError(err)
	}
	out := &CreatedBudgetOutput{}
	out.Body.ID = id
	return out, nil
}

type UpdateBudgetInput struct {
	BudgetID string `path:"budgetId" format:"uuid" maxLength:"36"`
	Body     store.BudgetFields
}

func (h *handlers) updateBudget(ctx context.Context, in *UpdateBudgetInput) (*struct{}, error) {
	fields, err := trimBudgetFields(in.Body)
	if err != nil {
		return nil, err
	}
	ok, err := h.deps.Store.UpdateBudget(ctx, in.BudgetID, fields)
	if err != nil {
		return nil, budgetError(err)
	}
	if !ok {
		return nil, huma.Error404NotFound("budget not found")
	}
	return nil, nil
}

func trimBudgetFields(f store.BudgetFields) (store.BudgetFields, error) {
	for _, field := range []*string{&f.Code, &f.LineItem, &f.IndexCode} {
		if *field = strings.TrimSpace(*field); *field == "" {
			return f, huma.Error422UnprocessableEntity("code, line item and index code can't be blank")
		}
	}
	if f.TeamName != nil {
		teamName := strings.TrimSpace(*f.TeamName)
		f.TeamName = &teamName
		if teamName == "" {
			f.TeamName = nil
		}
	}
	if f.TeamName != nil && f.BranchID == nil {
		return f, huma.Error422UnprocessableEntity("a budget with a team needs a branch")
	}
	return f, nil
}

func budgetError(err error) error {
	if errors.Is(err, store.ErrBudgetCodeTaken) {
		return huma.Error409Conflict(err.Error())
	}
	if errors.Is(err, store.ErrUnknownBranch) {
		return huma.Error422UnprocessableEntity(err.Error())
	}
	return err
}

type FinanceSettingsBody struct{ Body store.FinanceSettings }

func (h *handlers) getFinanceSettings(ctx context.Context, _ *struct{}) (*FinanceSettingsBody, error) {
	settings, err := h.deps.Store.FinanceSettings(ctx)
	if err != nil {
		return nil, err
	}
	return &FinanceSettingsBody{Body: settings}, nil
}

func (h *handlers) saveFinanceSettings(ctx context.Context, in *FinanceSettingsBody) (*struct{}, error) {
	return nil, h.deps.Store.SaveFinanceSettings(ctx, in.Body)
}
