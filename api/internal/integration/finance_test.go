//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"slices"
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
	var settings struct{ BudgetCodeGuide string }
	request(t, finance, http.MethodGet, "/api/finance/settings", "", http.StatusOK, &settings)
	if settings.BudgetCodeGuide != "98 is Showcase" {
		t.Errorf("budgetCodeGuide = %q", settings.BudgetCodeGuide)
	}
	var options struct{ OrderNotice string }
	request(t, finance, http.MethodGet, "/api/finance/new-request-form", "", http.StatusOK, &options)
	if options.OrderNotice != "Orders go out on Fridays" {
		t.Errorf("orderNotice = %q", options.OrderNotice)
	}
}

func TestMembersChargeOnlyBudgetsAtOrBelowTheirPlaceInTheOrgChart(t *testing.T) {
	for _, team := range []struct{ name, branch, semester string }{
		{"Rovers", "hardware", "spring"}, {"Rovers", "hardware", "fall"}, {"Drones", "hardware", "fall"}, {"Rovers", "software", "fall"},
	} {
		request(t, adminEmail, http.MethodPost, "/api/teams",
			fmt.Sprintf(`{"name":%q,"branch":%q,"semester":%q,"year":2026}`, team.name, team.branch, team.semester), http.StatusCreated, nil)
	}
	budgetIDs := map[string]int64{}
	for code, access := range map[string]string{
		"ACCESS-ALL":        `"branchId":null,"teamName":null,"minimumRole":"member"`,
		"ACCESS-DIRECTORS":  `"branchId":null,"teamName":null,"minimumRole":"director"`,
		"ACCESS-HARDWARE":   `"branchId":"hardware","teamName":null,"minimumRole":"member"`,
		"ACCESS-HW-CHIEFS":  `"branchId":"hardware","teamName":null,"minimumRole":"chief"`,
		"ACCESS-ROVERS":     `"branchId":"hardware","teamName":" rovers ","minimumRole":"member"`,
		"ACCESS-ROVER-LEAD": `"branchId":"hardware","teamName":"Rovers","minimumRole":"lead"`,
		"ACCESS-DRONES":     `"branchId":"hardware","teamName":"Drones","minimumRole":"member"`,
		"ACCESS-SW-ROVERS":  `"branchId":"software","teamName":"Rovers","minimumRole":"member"`,
	} {
		var created struct{ ID int64 }
		request(t, signInFinanceReviewer(t), http.MethodPost, "/api/finance/budgets",
			fmt.Sprintf(`{"code":%q,%s,"lineItem":"Materials","indexCode":"390255","active":true,"allocatedCents":null}`, code, access),
			http.StatusCreated, &created)
		budgetIDs[code] = created.ID
	}

	hardware := []string{"ACCESS-ALL", "ACCESS-HARDWARE", "ACCESS-HW-CHIEFS", "ACCESS-ROVERS", "ACCESS-ROVER-LEAD", "ACCESS-DRONES"}
	everything := append([]string{"ACCESS-DIRECTORS", "ACCESS-SW-ROVERS"}, hardware...)
	for _, c := range []struct {
		name, role, branch, team, semester string
		want                               []string
	}{
		{"unassigned", "member", "", "", "", []string{"ACCESS-ALL"}},
		{"teamless", "member", "hardware", "", "", []string{"ACCESS-ALL", "ACCESS-HARDWARE"}},
		{"member", "member", "hardware", "Rovers", "fall", []string{"ACCESS-ALL", "ACCESS-HARDWARE", "ACCESS-ROVERS"}},
		{"past-member", "member", "hardware", "Rovers", "spring", []string{"ACCESS-ALL", "ACCESS-HARDWARE", "ACCESS-ROVERS"}},
		{"software-member", "member", "software", "Rovers", "fall", []string{"ACCESS-ALL", "ACCESS-SW-ROVERS"}},
		{"lead", "lead", "hardware", "Rovers", "fall", []string{"ACCESS-ALL", "ACCESS-HARDWARE", "ACCESS-ROVERS", "ACCESS-ROVER-LEAD"}},
		{"chief", "chief", "hardware", "", "", hardware},
		{"director", "director", "hardware", "", "", append([]string{"ACCESS-DIRECTORS"}, hardware...)},
		{"executive", "executive_director", "", "", "", everything},
	} {
		t.Run(c.name, func(t *testing.T) {
			email := "access-" + c.name + "@generatenu.test"
			id := signIn(t, email).ID
			if _, err := database.Pool.Exec(t.Context(),
				`UPDATE users SET role = $2, branch = NULLIF($3, ''),
					team_id = (SELECT id FROM teams WHERE name = $4 AND branch = $3 AND semester = $5 AND year = 2026) WHERE id = $1`,
				id, c.role, c.branch, c.team, c.semester); err != nil {
				t.Fatal(err)
			}
			var form struct{ Budgets []budget }
			request(t, email, http.MethodGet, "/api/finance/new-request-form", "", http.StatusOK, &form)
			for code, budgetID := range budgetIDs {
				allowed := slices.Contains(c.want, code)
				if listed := slices.ContainsFunc(form.Budgets, func(b budget) bool { return b.ID == budgetID }); listed != allowed {
					t.Errorf("%s listed = %t, want %t", code, listed, allowed)
				}
			}
		})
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
