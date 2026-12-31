//go:build integration

package integration

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

const pngBytes = "\x89PNG\r\n\x1a\n receipt"

type financeRequest struct {
	ID             string
	Kind           string
	Status         string
	RequestedCents int64
	FinalCents     *int64
	Events         []struct {
		ID                   string
		Action, Status, Note string
	}
	Receipts []struct {
		ID          string
		ContentType string
	}
	Voucher *struct{ PayeeName, PayeeNUID, IndexCode string }
}

type budget struct {
	ID                                           string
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

func orderBody(budgetID string, productURL string) string {
	return fmt.Sprintf(`{"budgetId":%q,"productUrl":%q,"description":"Motor drivers","vendor":"Pololu","unitCostCents":1250,"quantity":4}`, budgetID, productURL)
}

func reimbursementBody(budgetID string, purchasedOn string) string {
	return fmt.Sprintf(`{"budgetId":%q,"description":"Team dinner","totalCents":5000,"purchasedOn":%q,"mailingAddress":"360 Huntington Ave, Boston","preApproved":false}`, budgetID, purchasedOn)
}

func requestPath(id string, suffix string) string {
	return fmt.Sprintf("/api/finance/requests/%s%s", id, suffix)
}

func reviewBody(seen financeRequest, fields string) string {
	if !strings.Contains(fields, `"finalCents"`) {
		fields += `,"finalCents":null`
	}
	return fmt.Sprintf(`{%s,"lastSeenEventId":%q}`, fields, seen.Events[len(seen.Events)-1].ID)
}

func review(t *testing.T, email string, id string, fields string, wantStatus int, out any) {
	t.Helper()
	var current financeRequest
	request(t, email, http.MethodGet, requestPath(id, ""), "", http.StatusOK, &current)
	request(t, email, http.MethodPut, requestPath(id, "/status"), reviewBody(current, fields), wantStatus, out)
}

func uploadReceipt(t *testing.T, email string, requestID string, content string) (status int) {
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
	if order.Status != "pending_review" || order.RequestedCents != 5000 {
		t.Fatalf("order = %+v, want it pending review for 5000 cents", order)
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

func TestReviewIsRefusedAfterReceiptsChange(t *testing.T) {
	const email = "swapped-receipt@generatenu.test"
	signInWithProfile(t, email, "001234570")
	finance := signInFinanceReviewer(t)
	b := createBudget(t, "TEST-SWAPPED-RECEIPT")
	var created, seen, current financeRequest
	request(t, email, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2026-01-02"), http.StatusCreated, &created)
	uploadReceipt(t, email, created.ID, pngBytes)
	request(t, finance, http.MethodGet, requestPath(created.ID, ""), "", http.StatusOK, &seen)

	checkOutdatedApprovalIsRefused := func(wantLastAction string) {
		t.Helper()
		request(t, finance, http.MethodPut, requestPath(seen.ID, "/status"), reviewBody(seen, `"status":"approved"`), http.StatusConflict, nil)
		request(t, finance, http.MethodGet, requestPath(seen.ID, ""), "", http.StatusOK, &current)
		if last := current.Events[len(current.Events)-1]; last.Action != wantLastAction || current.Status != "in_review" {
			t.Errorf("after changing receipts = %+v, want in_review with a last event of %s", current, wantLastAction)
		}
		seen = current
	}
	firstReceiptID := seen.Receipts[0].ID
	uploadReceipt(t, email, seen.ID, pngBytes)
	checkOutdatedApprovalIsRefused("receipt_added")
	request(t, email, http.MethodDelete, requestPath(seen.ID, fmt.Sprintf("/receipts/%s", firstReceiptID)), "", http.StatusOK, nil)
	checkOutdatedApprovalIsRefused("receipt_removed")
	request(t, finance, http.MethodPut, requestPath(seen.ID, "/status"), reviewBody(seen, `"status":"approved"`), http.StatusOK, nil)
}

func TestRequesterEditsUntilApproval(t *testing.T) {
	const email, other = "edit@generatenu.test", "edit-other@generatenu.test"
	signInWithProfile(t, email, "001234569")
	signIn(t, other)
	finance := signInFinanceReviewer(t)
	b, newBudget := createBudget(t, "TEST-EDIT"), createBudget(t, "TEST-EDIT-NEW")
	directorsOnly := createBudgetWithMinimumRole(t, "TEST-EDIT-DIRECTORS", "director")

	var seen, order, reimbursement financeRequest
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://example.com"), http.StatusCreated, &seen)
	orderPath := fmt.Sprintf("/api/finance/orders/%s", seen.ID)
	edited := strings.Replace(orderBody(newBudget.ID, "https://example.com/2"), `"quantity":4`, `"quantity":2`, 1)
	request(t, other, http.MethodPut, orderPath, edited, http.StatusNotFound, nil)
	request(t, finance, http.MethodPut, orderPath, edited, http.StatusNotFound, nil)
	request(t, email, http.MethodPut, orderPath, orderBody(b.ID, "javascript:alert(1)"), http.StatusUnprocessableEntity, nil)
	request(t, email, http.MethodPut, orderPath, orderBody(directorsOnly.ID, "https://example.com"), http.StatusUnprocessableEntity, nil)
	request(t, email, http.MethodPut, fmt.Sprintf("/api/finance/reimbursements/%s", seen.ID), reimbursementBody(b.ID, "2026-01-02"), http.StatusNotFound, nil)

	request(t, email, http.MethodPut, orderPath, edited, http.StatusOK, &order)
	if last := order.Events[len(order.Events)-1]; order.RequestedCents != 2500 || order.Status != "pending_review" || last.Action != "edited" {
		t.Errorf("edited order = %+v, want 2500 cents pending review with an edited event", order)
	}
	if before, after := budgetByCode(t, b.Code), budgetByCode(t, newBudget.Code); before.PendingCents != 0 || after.PendingCents != 2500 {
		t.Errorf("pending = %d on the old budget and %d on the new one, want 0 and 2500", before.PendingCents, after.PendingCents)
	}

	if _, err := database.Pool.Exec(t.Context(), `UPDATE finance_budgets SET active = false WHERE id = $1`, newBudget.ID); err != nil {
		t.Fatal(err)
	}
	eventCount := len(order.Events)
	request(t, email, http.MethodPut, orderPath, edited, http.StatusOK, &order)
	if len(order.Events) != eventCount {
		t.Errorf("saving an order without changes added %d events, want none", len(order.Events)-eventCount)
	}
	request(t, email, http.MethodPut, orderPath, strings.Replace(edited, "Motor drivers", "Stepper drivers", 1), http.StatusOK, &order)
	if len(order.Events) != eventCount+1 {
		t.Errorf("editing an order on its closed budget left %d events, want %d", len(order.Events), eventCount+1)
	}

	request(t, finance, http.MethodPut, requestPath(order.ID, "/status"), reviewBody(seen, `"status":"approved"`), http.StatusConflict, nil)
	review(t, finance, order.ID, `"status":"approved"`, http.StatusOK, nil)
	request(t, email, http.MethodPut, orderPath, edited, http.StatusConflict, nil)

	request(t, email, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2026-01-02"), http.StatusCreated, &reimbursement)
	reimbursementPath := fmt.Sprintf("/api/finance/reimbursements/%s", reimbursement.ID)
	request(t, email, http.MethodPut, reimbursementPath, reimbursementBody(b.ID, "2999-01-01"), http.StatusUnprocessableEntity, nil)
	request(t, email, http.MethodPut, reimbursementPath, strings.Replace(reimbursementBody(b.ID, "2026-01-03"), "5000", "4200", 1), http.StatusOK, &reimbursement)
	if reimbursement.RequestedCents != 4200 || reimbursement.Status != "missing_receipt" {
		t.Errorf("edited reimbursement = %+v, want 4200 cents still missing a receipt", reimbursement)
	}
	eventCount = len(reimbursement.Events)
	request(t, email, http.MethodPut, reimbursementPath, strings.Replace(reimbursementBody(b.ID, "2026-01-03"), "5000", "4200", 1), http.StatusOK, &reimbursement)
	if len(reimbursement.Events) != eventCount {
		t.Errorf("saving a reimbursement without changes added %d events, want none", len(reimbursement.Events)-eventCount)
	}
}

func TestReimbursementNeedsReceipt(t *testing.T) {
	const email = "reimbursement@generatenu.test"
	finance := signInFinanceReviewer(t)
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

	receiptPath := requestPath(r.ID, fmt.Sprintf("/receipts/%s", r.Receipts[0].ID))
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
	request(t, email, http.MethodDelete, requestPath(r.ID, fmt.Sprintf("/receipts/%s", r.Receipts[0].ID)), "", http.StatusConflict, nil)
	if status := uploadReceipt(t, email, r.ID, pngBytes); status != http.StatusConflict {
		t.Errorf("uploading to a paid request = %d, want 409", status)
	}
	if err := os.RemoveAll(receiptsDir); err != nil {
		t.Fatal(err)
	}
	request(t, finance, http.MethodGet, requestPath(r.ID, fmt.Sprintf("/receipts/%s", r.Receipts[0].ID)), "", http.StatusNotFound, nil)
}

func countStoredReceipts(t *testing.T, requestID string) int {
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
	request(t, other, http.MethodGet, "/api/finance/request-count", "", http.StatusForbidden, nil)
	request(t, other, http.MethodGet, "/api/finance/budgets", "", http.StatusForbidden, nil)

	request(t, adminEmail, http.MethodPut, userPath(otherID, "/capabilities/request_funds"), `{"modifiers":["view_all_orders"]}`, http.StatusOK, nil)
	request(t, other, http.MethodGet, requestPath(order.ID, ""), "", http.StatusOK, nil)
	request(t, other, http.MethodGet, requestPath(reimbursement.ID, ""), "", http.StatusNotFound, nil)
	var page struct{ Requests []financeRequest }
	request(t, other, http.MethodGet, "/api/finance/requests?scope=orders&kind=reimbursement&branch=All+branches", "", http.StatusOK, &page)
	for _, r := range page.Requests {
		if r.Kind != "order" {
			t.Errorf("scope=orders listed %s %s", r.Kind, r.ID)
		}
	}
	request(t, owner, http.MethodGet, "/api/finance/requests?status=missing_receipt&status=in_review", "", http.StatusOK, &page)
	if len(page.Requests) != 1 || page.Requests[0].ID != reimbursement.ID {
		t.Errorf("own requests missing a receipt or in review = %+v, want only %s", page.Requests, reimbursement.ID)
	}
	request(t, signInFinanceReviewer(t), http.MethodGet, "/api/finance/requests?scope=all&kind=order&q=test-private", "", http.StatusOK, &page)
	if len(page.Requests) != 1 || page.Requests[0].ID != order.ID {
		t.Errorf("search by budget = %+v, want only %s", page.Requests, order.ID)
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
	request(t, finance, http.MethodPut, fmt.Sprintf("/api/finance/budgets/%s", b.ID), body, http.StatusConflict, nil)
}

func TestExportFinanceRequestsAsCSV(t *testing.T) {
	finance := signInFinanceReviewer(t)
	b := createBudget(t, "TEST-EXPORT")
	email := "export-requester@generatenu.test"
	signInWithProfile(t, email, "000000077")
	var order, reimbursement financeRequest
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://example.com/driver"), http.StatusCreated, &order)
	request(t, email, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(b.ID, "2026-01-15"), http.StatusCreated, &reimbursement)

	req := httptest.NewRequest(http.MethodGet, "/api/finance/requests.csv?q=TEST-EXPORT", nil)
	req.Header.Set("Authorization", "Bearer "+finance)
	res, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	exported, err := csv.NewReader(res.Body).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(exported) != 3 {
		t.Fatalf("exported %d lines, want a heading and 2 requests", len(exported))
	}
	for i, want := range []map[string]string{
		{"Member portal link": memberPortalURL + "/requests/" + reimbursement.ID, "Vendor": "", "Quantity": "", "Unit cost": "", "Requested": "50.00", "Final": "", "Purchased on": "2026-01-15", "Archived": ""},
		{"Member portal link": memberPortalURL + "/requests/" + order.ID, "Vendor": "Pololu", "Quantity": "4", "Unit cost": "12.50", "Requested": "50.00", "Final": "", "Purchased on": "", "Archived": ""},
	} {
		for heading, cell := range want {
			if got := exported[i+1][slices.Index(exported[0], heading)]; got != cell {
				t.Errorf("%s: %s = %q, want %q", want["Member portal link"], heading, got, cell)
			}
		}
	}
}

func TestFinanceRequestsArePagedNewestFirst(t *testing.T) {
	b := createBudget(t, "TEST-PAGING")
	email := "paging-requester@generatenu.test"
	signIn(t, email)
	var newestFirst []string
	for range 5 {
		var order financeRequest
		request(t, email, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://example.com"), http.StatusCreated, &order)
		newestFirst = append([]string{order.ID}, newestFirst...)
	}
	var listed []string
	for before := ""; ; {
		var page struct {
			Requests   []financeRequest
			NextBefore *int64
		}
		request(t, email, http.MethodGet, "/api/finance/requests?limit=2"+before, "", http.StatusOK, &page)
		for _, r := range page.Requests {
			listed = append(listed, r.ID)
		}
		if page.NextBefore == nil {
			break
		}
		before = fmt.Sprintf("&before=%d", *page.NextBefore)
	}
	if !slices.Equal(listed, newestFirst) {
		t.Errorf("listed %v, want %v", listed, newestFirst)
	}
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

func TestCountingFinanceRequestsStopsAtLimit(t *testing.T) {
	const email = "count@generatenu.test"
	signIn(t, email)
	finance := signInFinanceReviewer(t)
	b := createBudget(t, "TEST-COUNT")
	var order financeRequest
	request(t, email, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://example.com"), http.StatusCreated, &order)

	type requestCount struct {
		Count int
		More  bool
	}
	checkCount := func(status string, want requestCount) {
		t.Helper()
		var got requestCount
		request(t, finance, http.MethodGet, "/api/finance/request-count?kind=order&q=TEST-COUNT&status="+status, "", http.StatusOK, &got)
		if got != want {
			t.Errorf("count of %s = %+v, want %+v", status, got, want)
		}
	}
	addCopies := func(copies int) {
		t.Helper()
		if _, err := database.Pool.Exec(t.Context(), `
			INSERT INTO finance_requests (kind, status, requester_id, budget_id, description, requested_cents, product_url, vendor, unit_cost_cents, quantity)
			SELECT kind, status, requester_id, budget_id, description, requested_cents, product_url, vendor, unit_cost_cents, quantity
			FROM finance_requests, generate_series(1, $2) WHERE id = $1`, order.ID, copies); err != nil {
			t.Fatal(err)
		}
	}
	checkCount("approved", requestCount{})
	checkCount("pending_review", requestCount{Count: 1})
	addCopies(98)
	checkCount("pending_review", requestCount{Count: 99})
	addCopies(1)
	checkCount("pending_review", requestCount{Count: 99, More: true})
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

func TestMembersChargeOnlyBudgetsAtOrBelowTheirPlaceInTheOrgChart(t *testing.T) {
	for _, team := range []struct{ name, branch, semester string }{
		{"Rovers", "hardware", "spring"}, {"Rovers", "hardware", "fall"}, {"Drones", "hardware", "fall"}, {"Rovers", "software", "fall"},
	} {
		request(t, adminEmail, http.MethodPost, "/api/teams",
			fmt.Sprintf(`{"name":%q,"branch":%q,"semester":%q,"year":2026}`, team.name, team.branch, team.semester), http.StatusCreated, nil)
	}
	budgetIDs := map[string]string{}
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
		var created struct{ ID string }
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
			var own financeRequest
			request(t, email, http.MethodPost, "/api/finance/orders", orderBody(budgetIDs["ACCESS-ALL"], "https://example.com"), http.StatusCreated, &own)
			for code, budgetID := range budgetIDs {
				createStatus, editStatus := http.StatusUnprocessableEntity, http.StatusUnprocessableEntity
				allowed := slices.Contains(c.want, code)
				if allowed {
					createStatus, editStatus = http.StatusCreated, http.StatusOK
				}
				if listed := slices.ContainsFunc(form.Budgets, func(b budget) bool { return b.ID == budgetID }); listed != allowed {
					t.Errorf("%s listed = %t, want %t", code, listed, allowed)
				}
				body := orderBody(budgetID, "https://example.com")
				request(t, email, http.MethodPost, "/api/finance/orders", body, createStatus, nil)
				request(t, email, http.MethodPut, fmt.Sprintf("/api/finance/orders/%s", own.ID), body, editStatus, nil)
				request(t, email, http.MethodPut, fmt.Sprintf("/api/finance/orders/%s", own.ID),
					orderBody(budgetIDs["ACCESS-ALL"], "https://example.com"), http.StatusOK, nil)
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
