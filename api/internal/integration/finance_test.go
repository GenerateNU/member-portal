//go:build integration

package integration

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

const pngBytes = "\x89PNG\r\n\x1a\n receipt"

type financeRequest struct {
	ID             int64
	Number         string
	Status         string
	RequestedCents int64
	FinalCents     *int64
	Events         []struct {
		ID                   int64
		Action, Status, Note string
	}
	Receipts []struct {
		ID          int64
		ContentType string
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
	request(t, signInFinanceReviewer(t), http.MethodPost, "/api/finance/budgets",
		fmt.Sprintf(`{"code":%q,"branch":"Test","team":"Test","lineItem":"Materials","indexCode":"390255","restricted":false,"active":true,"allocatedCents":100000}`, code),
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

func reviewBody(seen financeRequest, fields string) string {
	if !strings.Contains(fields, `"finalCents"`) {
		fields += `,"finalCents":null`
	}
	return fmt.Sprintf(`{%s,"lastSeenEventId":%d}`, fields, seen.Events[len(seen.Events)-1].ID)
}

func review(t *testing.T, email string, id int64, fields string, wantStatus int, out any) {
	t.Helper()
	var current financeRequest
	request(t, email, http.MethodGet, requestPath(id, ""), "", http.StatusOK, &current)
	request(t, email, http.MethodPut, requestPath(id, "/status"), reviewBody(current, fields), wantStatus, out)
}

func uploadReceipt(t *testing.T, email string, requestID int64, content string) (status int) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreatePart(map[string][]string{
		"Content-Disposition": {`form-data; name="file"; filename="receipt.png"`},
		"Content-Type":        {"image/png"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, content); err != nil {
		t.Fatal(err)
	}
	form.Close()
	req := httptest.NewRequest(http.MethodPost, requestPath(requestID, "/receipts"), &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+email)
	res, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

func TestOrderFromRequestToArrival(t *testing.T) {
	const email = "order@generatenu.test"
	signIn(t, email)
	finance := signInFinanceReviewer(t)
	b := createBudget(t, "TEST-ORDER")

	var order financeRequest
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://www.pololu.com/product/1"), http.StatusCreated, &order)
	if order.Status != "pending_review" || order.RequestedCents != 5000 || order.Number != fmt.Sprintf("ORD-%d", order.ID) {
		t.Fatalf("order = %+v, want ORD-%d pending review for 5000 cents", order, order.ID)
	}
	if got := budgetByCode(t, b.Code); got.PendingCents != 5000 || got.CommittedCents != 0 {
		t.Errorf("budget before approval = %+v, want 5000 pending", got)
	}

	review(t, email, order.ID, `"status":"approved"`, http.StatusForbidden, nil)
	review(t, finance, order.ID, `"status":"paid"`, http.StatusUnprocessableEntity, nil)
	review(t, finance, order.ID, `"status":"rejected"`, http.StatusUnprocessableEntity, nil)
	review(t, finance, order.ID, `"status":"ordered","finalCents":5712`, http.StatusOK, nil)
	review(t, finance, order.ID, `"status":"arrived","finalCents":5712,"note":"On the shelf"`, http.StatusOK, nil)
	request(t, email, http.MethodPost, requestPath(order.ID, "/cancel"), "", http.StatusConflict, nil)

	request(t, email, http.MethodGet, requestPath(order.ID, ""), "", http.StatusOK, &order)
	if order.Status != "arrived" || order.FinalCents == nil || *order.FinalCents != 5712 || len(order.Events) != 3 || order.Events[2].Note != "On the shelf" {
		t.Errorf("order = %+v, want arrived at 5712 cents with three events", order)
	}
	if got := budgetByCode(t, b.Code); got.CommittedCents != 5712 || got.PendingCents != 0 {
		t.Errorf("budget after arrival = %+v, want 5712 committed", got)
	}
}

func TestReviewClearsFinalCost(t *testing.T) {
	const email = "clear-final-cost@generatenu.test"
	signIn(t, email)
	finance := signInFinanceReviewer(t)
	b := createBudget(t, "TEST-CLEAR-COST")
	var created, order financeRequest
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://example.com"), http.StatusCreated, &created)
	review(t, finance, created.ID, `"status":"approved","finalCents":500000`, http.StatusOK, nil)
	review(t, finance, created.ID, `"status":"approved","finalCents":null`, http.StatusOK, &order)
	if order.FinalCents != nil {
		t.Errorf("final cost after clearing = %d, want none", *order.FinalCents)
	}
	if got := budgetByCode(t, b.Code); got.CommittedCents != 5000 {
		t.Errorf("committed after clearing = %d, want the requested 5000", got.CommittedCents)
	}
}

func TestReviewFromOutdatedPageIsRefused(t *testing.T) {
	const email = "outdated-review@generatenu.test"
	signIn(t, email)
	finance := signInFinanceReviewer(t)
	b := createBudget(t, "TEST-OUTDATED")
	var seen, order financeRequest
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://example.com"), http.StatusCreated, &seen)
	statusPath := requestPath(seen.ID, "/status")
	request(t, finance, http.MethodPut, statusPath, reviewBody(seen, `"status":"rejected","note":"Too expensive"`), http.StatusOK, nil)
	request(t, finance, http.MethodPut, statusPath, reviewBody(seen, `"status":"approved"`), http.StatusConflict, nil)
	request(t, email, http.MethodGet, requestPath(seen.ID, ""), "", http.StatusOK, &order)
	if order.Status != "rejected" {
		t.Errorf("status = %s, want rejected", order.Status)
	}
}

func TestReimbursementNeedsReceipt(t *testing.T) {
	const email = "reimbursement@generatenu.test"
	finance := signInFinanceReviewer(t)
	signIn(t, email)
	b := createBudget(t, "TEST-REIMBURSEMENT")
	request(t, email, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2026-01-02"), http.StatusUnprocessableEntity, nil)
	signInWithProfile(t, email, "001234567")
	request(t, email, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2999-01-01"), http.StatusUnprocessableEntity, nil)

	var r financeRequest
	request(t, email, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2026-01-02"), http.StatusCreated, &r)
	if r.Status != "missing_receipt" || r.Voucher == nil || r.Voucher.PayeeNUID != "001234567" || r.Voucher.IndexCode != "390255" {
		t.Fatalf("reimbursement = %+v, want missing_receipt with voucher details", r)
	}
	review(t, finance, r.ID, `"status":"approved"`, http.StatusConflict, nil)

	if status := uploadReceipt(t, email, r.ID, "<script>alert(1)</script>"); status != http.StatusUnprocessableEntity {
		t.Errorf("uploading HTML named .png = %d, want 422", status)
	}
	if status := uploadReceipt(t, finance, r.ID, pngBytes); status != http.StatusNotFound {
		t.Errorf("uploading to someone else's request = %d, want 404", status)
	}
	if status := uploadReceipt(t, email, r.ID, pngBytes+strings.Repeat("x", 4<<20+500<<10)); status != http.StatusOK {
		t.Errorf("uploading 4.5 MB = %d, want 200", status)
	}
	request(t, email, http.MethodGet, requestPath(r.ID, ""), "", http.StatusOK, &r)
	if r.Status != "in_review" || len(r.Receipts) != 1 || r.Receipts[0].ContentType != "image/png" {
		t.Fatalf("after upload = %+v, want in_review with one PNG", r)
	}

	receiptPath := requestPath(r.ID, fmt.Sprintf("/receipts/%d", r.Receipts[0].ID))
	request(t, finance, http.MethodGet, receiptPath, "", http.StatusOK, nil)
	if got := countStoredReceipts(t, r.ID); got != 1 {
		t.Errorf("%d files stored after one accepted upload, want 1", got)
	}
	request(t, email, http.MethodDelete, receiptPath, "", http.StatusOK, &r)
	if r.Status != "missing_receipt" || len(r.Receipts) != 0 {
		t.Errorf("after deleting the only receipt = %+v, want missing_receipt", r)
	}
	if got := countStoredReceipts(t, r.ID); got != 0 {
		t.Errorf("%d files stored after deleting the receipt, want 0", got)
	}
	uploadReceipt(t, email, r.ID, pngBytes)
	if got := countStoredReceipts(t, r.ID); got != 1 {
		t.Errorf("%d files in the request's folder after uploading again, want 1", got)
	}
	review(t, finance, r.ID, `"status":"paid"`, http.StatusOK, &r)
	request(t, email, http.MethodDelete, requestPath(r.ID, fmt.Sprintf("/receipts/%d", r.Receipts[0].ID)), "", http.StatusConflict, nil)
	if status := uploadReceipt(t, email, r.ID, pngBytes); status != http.StatusConflict {
		t.Errorf("uploading to a paid request = %d, want 409", status)
	}
	if err := os.RemoveAll(receiptsDir); err != nil {
		t.Fatal(err)
	}
	request(t, finance, http.MethodGet, requestPath(r.ID, fmt.Sprintf("/receipts/%d", r.Receipts[0].ID)), "", http.StatusNotFound, nil)
}

func countStoredReceipts(t *testing.T, requestID int64) int {
	t.Helper()
	var folderID string
	if err := database.Pool.QueryRow(t.Context(), `SELECT drive_folder_id FROM finance_requests WHERE id = $1`, requestID).Scan(&folderID); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(filepath.Join(receiptsDir, folderID))
	if err != nil {
		t.Fatal(err)
	}
	return len(files)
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
	request(t, other, http.MethodPost, requestPath(order.ID, "/cancel"), "", http.StatusNotFound, nil)
	request(t, other, http.MethodGet, "/api/finance/requests?scope=orders", "", http.StatusForbidden, nil)
	request(t, other, http.MethodGet, "/api/finance/requests?scope=all", "", http.StatusForbidden, nil)
	request(t, other, http.MethodGet, "/api/finance/requests.csv", "", http.StatusForbidden, nil)
	request(t, other, http.MethodGet, "/api/finance/budgets", "", http.StatusForbidden, nil)

	request(t, adminEmail, http.MethodPut, userPath(otherID, "/capabilities/request_funds"), `{"modifiers":["view_all_orders"]}`, http.StatusOK, nil)
	request(t, other, http.MethodGet, requestPath(order.ID, ""), "", http.StatusOK, nil)
	request(t, other, http.MethodGet, requestPath(reimbursement.ID, ""), "", http.StatusNotFound, nil)
	var page struct{ Requests []financeRequest }
	request(t, other, http.MethodGet, "/api/finance/requests?scope=orders&kind=reimbursement&branch=Test", "", http.StatusOK, &page)
	for _, r := range page.Requests {
		if !strings.HasPrefix(r.Number, "ORD-") {
			t.Errorf("scope=orders listed %s", r.Number)
		}
	}
	request(t, owner, http.MethodGet, "/api/finance/requests?status=missing_receipt&status=in_review", "", http.StatusOK, &page)
	if len(page.Requests) != 1 || page.Requests[0].ID != reimbursement.ID {
		t.Errorf("own requests missing a receipt or in review = %+v, want only %d", page.Requests, reimbursement.ID)
	}
	request(t, signInFinanceReviewer(t), http.MethodGet, "/api/finance/requests?scope=all&q="+strings.ToLower(order.Number), "", http.StatusOK, &page)
	if len(page.Requests) != 1 || page.Requests[0].ID != order.ID {
		t.Errorf("search by number = %+v, want only %d", page.Requests, order.ID)
	}
}

func TestNobodyReviewsTheirOwnRequest(t *testing.T) {
	finance := signInFinanceReviewer(t)
	var order financeRequest
	request(t, finance, http.MethodPost, "/api/finance/orders", orderBody(createBudget(t, "TEST-SELF").ID, "https://example.com"), http.StatusCreated, &order)
	review(t, finance, order.ID, `"status":"approved"`, http.StatusForbidden, nil)
	request(t, finance, http.MethodPost, requestPath(order.ID, "/cancel"), "", http.StatusOK, &order)
	if order.Status != "cancelled" {
		t.Errorf("status = %s, want cancelled", order.Status)
	}
}

func TestOrderRejectsBadLinksAndBudgets(t *testing.T) {
	const email = "bad-order@generatenu.test"
	id := signIn(t, email).ID
	restricted := budgetByCode(t, "MG-DR-50")
	open := createBudget(t, "TEST-BAD")
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(open.ID, "javascript:alert(1)"), http.StatusUnprocessableEntity, nil)
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(restricted.ID, "https://example.com"), http.StatusUnprocessableEntity, nil)

	request(t, adminEmail, http.MethodPut, userPath(id, "/capabilities/request_funds"), `{"modifiers":["use_restricted_budgets"]}`, http.StatusOK, nil)
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(restricted.ID, "https://example.com"), http.StatusCreated, nil)

	request(t, adminEmail, http.MethodPut, userPath(id, "/expiry"), `{"expiresAt":"2020-01-01T00:00:00Z"}`, http.StatusOK, nil)
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(open.ID, "https://example.com"), http.StatusForbidden, nil)
}

func TestBudgetCodesAreUnique(t *testing.T) {
	finance := signInFinanceReviewer(t)
	b := createBudget(t, "TEST-UNIQUE")
	body := `{"code":"SW-SW-01","branch":"Test","team":"Test","lineItem":"Materials","indexCode":"390255","restricted":false,"active":true,"allocatedCents":null}`
	request(t, finance, http.MethodPut, fmt.Sprintf("/api/finance/budgets/%d", b.ID), body, http.StatusConflict, nil)
}

func TestFinanceSettings(t *testing.T) {
	finance := signInFinanceReviewer(t)
	request(t, finance, http.MethodPut, "/api/finance/settings", `{"orderNotice":"Orders go out on Fridays","voucherSupervisor":"Pat","spendingSince":"2026-01-01"}`, http.StatusNoContent, nil)
	var options struct{ OrderNotice string }
	request(t, finance, http.MethodGet, "/api/finance/new-request-form", "", http.StatusOK, &options)
	if options.OrderNotice != "Orders go out on Fridays" {
		t.Errorf("orderNotice = %q", options.OrderNotice)
	}
}

func TestFinishedRequestsAreArchivedNotDeleted(t *testing.T) {
	const email = "archive@generatenu.test"
	signIn(t, email)
	finance := signInFinanceReviewer(t)
	b := createBudget(t, "TEST-ARCHIVE")
	var order financeRequest
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://example.com"), http.StatusCreated, &order)
	archivedPath := requestPath(order.ID, "/archived")
	request(t, finance, http.MethodPut, archivedPath, `{"archived":true}`, http.StatusConflict, nil)
	review(t, finance, order.ID, `"status":"arrived"`, http.StatusOK, nil)
	request(t, email, http.MethodPut, archivedPath, `{"archived":true}`, http.StatusForbidden, nil)
	request(t, finance, http.MethodPut, archivedPath, `{"archived":true}`, http.StatusOK, &order)
	review(t, finance, order.ID, `"status":"approved"`, http.StatusConflict, nil)

	countListed := func(query string) int {
		t.Helper()
		var page struct{ Requests []financeRequest }
		request(t, email, http.MethodGet, "/api/finance/requests"+query, "", http.StatusOK, &page)
		return len(page.Requests)
	}
	for query, want := range map[string]int{"": 0, "?archived=only": 1, "?archived=include": 1} {
		if got := countListed(query); got != want {
			t.Errorf("archived order listed %d times with %q, want %d", got, query, want)
		}
	}
	if got := budgetByCode(t, b.Code); got.CommittedCents != 5000 {
		t.Errorf("committed after archiving = %d, want 5000", got.CommittedCents)
	}

	request(t, finance, http.MethodPut, archivedPath, `{"archived":false}`, http.StatusOK, &order)
	if countListed("") != 1 || countListed("?archived=only") != 0 {
		t.Error("restored order is still treated as archived")
	}
	if last := order.Events[len(order.Events)-1]; last.Action != "restored" || last.Status != "arrived" {
		t.Errorf("last event = %+v, want restored while arrived", last)
	}

	for _, statement := range []string{"DELETE FROM finance_requests", "TRUNCATE finance_requests CASCADE"} {
		if _, err := database.Pool.Exec(t.Context(), statement); err == nil || !strings.Contains(err.Error(), "never deleted") {
			t.Errorf("%s = %v, want refusal", statement, err)
		}
	}
}
