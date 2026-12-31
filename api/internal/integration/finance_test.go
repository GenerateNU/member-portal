//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
)

type financeRequest struct {
	ID             int64
	Status         string
	RequestedCents int64
	FinalCents     *int64
	Events         []struct {
		ID                   int64
		Action, Status, Note string
	}
	Voucher *struct{ PayeeName, PayeeNUID, IndexCode string }
}

type budget struct {
	ID                                           int64
	Code                                         string
	CommittedCents, PendingCents, AllocatedCents int64
}

func signInWithProfile(t *testing.T, email, nuid string) member {
	t.Helper()
	me := signIn(t, email)
	if _, err := database.Pool.Exec(t.Context(), `UPDATE users SET nuid = $2, full_name = 'Test Payee' WHERE id = $1`, me.ID, nuid); err != nil {
		t.Fatal(err)
	}
	return me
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
	return createBudgetWithMinimumRole(t, code, "member")
}

func createBudgetWithMinimumRole(t *testing.T, code, minimumRole string) budget {
	t.Helper()
	request(t, signInFinanceReviewer(t), http.MethodPost, "/api/finance/budgets",
		fmt.Sprintf(`{"code":%q,"branchId":null,"teamName":null,"minimumRole":%q,"lineItem":"Materials","indexCode":"390255","active":true,"allocatedCents":100000}`, code, minimumRole),
		http.StatusCreated, nil)
	return budgetByCode(t, code)
}

func orderBody(budgetID int64, productURL string) string {
	return fmt.Sprintf(`{"budgetId":%d,"productUrl":%q,"description":"Motor drivers","vendor":"Pololu","unitCostCents":1250,"quantity":4}`, budgetID, productURL)
}

func reimbursementBody(budgetID int64, purchasedOn string) string {
	return fmt.Sprintf(`{"budgetId":%d,"description":"Team dinner","totalCents":5000,"purchasedOn":%q,"mailingAddress":"360 Huntington Ave, Boston","preApproved":false}`, budgetID, purchasedOn)
}

func requestPath(id int64, suffix string) string {
	return fmt.Sprintf("/api/finance/requests/%d%s", id, suffix)
}

func TestReimbursementNeedsProfileAndPastDate(t *testing.T) {
	const email = "reimbursement@generatenu.test"
	signIn(t, email)
	b := createBudget(t, "TEST-REIMBURSEMENT")
	request(t, email, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2026-01-02"), http.StatusUnprocessableEntity, nil)
	signInWithProfile(t, email, "007654321")
	request(t, email, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2999-01-01"), http.StatusUnprocessableEntity, nil)

	var r financeRequest
	request(t, email, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2026-01-02"), http.StatusCreated, &r)
	if r.Status != "missing_receipt" || r.Voucher == nil || r.Voucher.PayeeNUID != "007654321" || r.Voucher.IndexCode != "390255" {
		t.Fatalf("reimbursement = %+v, want missing_receipt with voucher details", r)
	}
}

func TestFinanceRequestsArePrivate(t *testing.T) {
	const owner, other = "private-owner@generatenu.test", "private-other@generatenu.test"
	signInWithProfile(t, owner, "001234568")
	otherID := signIn(t, other).ID
	b := createBudget(t, "TEST-PRIVATE")
	var order, reimbursement financeRequest
	request(t, owner, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://example.com"), http.StatusCreated, &order)
	request(t, owner, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2026-01-02"), http.StatusCreated, &reimbursement)

	request(t, other, http.MethodGet, requestPath(order.ID, ""), "", http.StatusNotFound, nil)
	request(t, other, http.MethodGet, "/api/finance/budgets", "", http.StatusForbidden, nil)

	request(t, adminEmail, http.MethodPut, userPath(otherID, "/capabilities/request_funds"), `{"modifiers":["view_all_orders"]}`, http.StatusOK, nil)
	request(t, other, http.MethodGet, requestPath(order.ID, ""), "", http.StatusOK, nil)
	request(t, other, http.MethodGet, requestPath(reimbursement.ID, ""), "", http.StatusNotFound, nil)
}

func TestOrderRejectsBadLinksAndBudgets(t *testing.T) {
	const email = "bad-order@generatenu.test"
	id := signIn(t, email).ID
	directorsOnly := createBudgetWithMinimumRole(t, "TEST-BAD-DIRECTORS", "director")
	open := createBudget(t, "TEST-BAD")
	for _, badLink := range []string{"javascript:alert(1)", "https://a:99999/", "https://:443/"} {
		request(t, email, http.MethodPost, "/api/finance/orders", orderBody(open.ID, badLink), http.StatusUnprocessableEntity, nil)
	}
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(directorsOnly.ID, "https://example.com"), http.StatusUnprocessableEntity, nil)

	request(t, adminEmail, http.MethodPut, userPath(id, "/role"), `{"role":"director"}`, http.StatusOK, nil)
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(directorsOnly.ID, "https://example.com"), http.StatusCreated, nil)

	request(t, adminEmail, http.MethodPut, userPath(id, "/expiry"), `{"expiresAt":"2020-01-01T00:00:00Z"}`, http.StatusOK, nil)
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(open.ID, "https://example.com"), http.StatusForbidden, nil)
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
				wantStatus := http.StatusUnprocessableEntity
				allowed := slices.Contains(c.want, code)
				if allowed {
					wantStatus = http.StatusCreated
				}
				if listed := slices.ContainsFunc(form.Budgets, func(b budget) bool { return b.ID == budgetID }); listed != allowed {
					t.Errorf("%s listed = %t, want %t", code, listed, allowed)
				}
				request(t, email, http.MethodPost, "/api/finance/orders", orderBody(budgetID, "https://example.com"), wantStatus, nil)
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
