//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"testing"
)

type budget struct {
	ID                                           int64
	Code                                         string
	CommittedCents, PendingCents, AllocatedCents int64
}

func signInFinanceReviewer(t *testing.T) (email string) {
	t.Helper()
	email = "finance-reviewer@generatenu.test"
	id := signIn(t, email).ID
	request(t, adminEmail, http.MethodPut, userPath(id, "/capabilities/finance_dashboard"), `{"modifiers":["manage_claims","manage_budgets"]}`, http.StatusOK, nil)
	return email
}

func budgetByCode(t *testing.T, code string) budget {
	t.Helper()
	var budgets []budget
	request(t, signInFinanceReviewer(t), http.MethodGet, "/api/finance/budgets", "", http.StatusOK, &budgets)
	for _, b := range budgets {
		if b.Code == code {
			return b
		}
	}
	t.Fatalf("no budget %s", code)
	return budget{}
}

func createBudget(t *testing.T, code string) budget {
	t.Helper()
	request(t, signInFinanceReviewer(t), http.MethodPost, "/api/finance/budgets",
		fmt.Sprintf(`{"code":%q,"branchId":null,"teamName":null,"minimumRole":"member","lineItem":"Materials","indexCode":"390255","active":true,"allocatedCents":100000}`, code),
		http.StatusCreated, nil)
	return budgetByCode(t, code)
}

func TestBudgetCodesAreUnique(t *testing.T) {
	finance := signInFinanceReviewer(t)
	createBudget(t, "SW-SW-01")
	b := createBudget(t, "TEST-UNIQUE")
	body := `{"code":"SW-SW-01","branchId":null,"teamName":null,"minimumRole":"member","lineItem":"Materials","indexCode":"390255","active":true,"allocatedCents":null}`
	request(t, finance, http.MethodPut, fmt.Sprintf("/api/finance/budgets/%d", b.ID), body, http.StatusConflict, nil)
}

func TestFinanceSettings(t *testing.T) {
	finance := signInFinanceReviewer(t)
	request(t, finance, http.MethodPut, "/api/finance/settings",
		`{"orderNotice":"Orders go out on Fridays","budgetCodeGuide":"98 is Showcase"}`, http.StatusNoContent, nil)
	var settings struct{ OrderNotice, BudgetCodeGuide string }
	request(t, finance, http.MethodGet, "/api/finance/settings", "", http.StatusOK, &settings)
	if settings.BudgetCodeGuide != "98 is Showcase" {
		t.Errorf("budgetCodeGuide = %q", settings.BudgetCodeGuide)
	}
	if settings.OrderNotice != "Orders go out on Fridays" {
		t.Errorf("orderNotice = %q", settings.OrderNotice)
	}
}

func TestBudgetBranchAndTeamAreValidated(t *testing.T) {
	finance := signInFinanceReviewer(t)
	for _, access := range []string{
		`"branchId":"nowhere","teamName":null,"minimumRole":"member"`,
		`"branchId":null,"teamName":"Rovers","minimumRole":"member"`,
		`"branchId":null,"teamName":null,"minimumRole":"boss"`,
	} {
		request(t, finance, http.MethodPost, "/api/finance/budgets",
			`{"code":"TEST-INVALID",`+access+`,"lineItem":"Materials","indexCode":"390255","active":true,"allocatedCents":null}`,
			http.StatusUnprocessableEntity, nil)
	}
}
