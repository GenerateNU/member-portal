//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/GenerateNU/member-portal/api/internal/db"
	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func budgetFields(code string) store.BudgetFields {
	return store.BudgetFields{Code: code, MinimumRole: "member", LineItem: "Materials", IndexCode: "390255", Active: true}
}

func addBudget(t *testing.T, code string) (id string) {
	t.Helper()
	id, err := dataStore.CreateBudget(t.Context(), budgetFields(code))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func findBudget(t *testing.T, id string) store.Budget {
	t.Helper()
	budgets, err := dataStore.ListBudgets(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range budgets {
		if b.ID == id {
			return b
		}
	}
	t.Fatalf("no budget %s", id)
	return store.Budget{}
}

func orderFields(budgetID string) store.FinanceRequestFields {
	productURL, vendor, unitCostCents, quantity := "https://example.com/?a=1&b=@2", "Pololu", int64(1250), int32(4)
	return store.FinanceRequestFields{
		BudgetID: budgetID, Description: "Motor drivers", RequestedCents: 5000,
		ProductURL: &productURL, Vendor: &vendor, UnitCostCents: &unitCostCents, Quantity: &quantity,
	}
}

func reimbursementFields(budgetID string) store.FinanceRequestFields {
	purchasedOn, address := "2026-03-01", "360 Huntington Ave"
	return store.FinanceRequestFields{
		BudgetID: budgetID, Description: "Team dinner", RequestedCents: 6240, PurchasedOn: &purchasedOn, MailingAddress: &address, PreApproved: true,
	}
}

func addFinanceRequest(t *testing.T, kind finance.Kind, requesterID string, fields store.FinanceRequestFields) (id string) {
	t.Helper()
	id, err := dataStore.CreateFinanceRequest(t.Context(), store.NewFinanceRequest{Kind: kind, RequesterID: requesterID, FinanceRequestFields: fields}, false)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func getFinanceRequest(t *testing.T, id string) store.FinanceRequestDetails {
	t.Helper()
	details, err := dataStore.GetFinanceRequest(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return details
}

func describeEvents(events []store.FinanceRequestEvent) string {
	var descriptions []string
	for _, event := range events {
		descriptions = append(descriptions, event.Action+" "+string(event.Status))
	}
	return strings.Join(descriptions, ", ")
}

func newReceipt(requestID, uploaderID string) store.NewReceipt {
	return store.NewReceipt{RequestID: requestID, Filename: "receipt.png", ContentType: "image/png", SizeBytes: 1234, DriveFileID: "drive-file", UploaderID: uploaderID}
}

func TestBudgetUpdateSavesFalseAndEmptyValues(t *testing.T) {
	branch, team, allocated, nothingAllocated := "hardware", "Rovers", int64(5000), int64(0)
	complete := store.BudgetFields{
		Code: "STORE-UPDATE", BranchID: &branch, TeamName: &team, MinimumRole: "lead", LineItem: "Materials",
		IndexCode: "390255", Active: true, AllocatedCents: &allocated,
	}
	id, err := dataStore.CreateBudget(t.Context(), complete)
	if err != nil {
		t.Fatal(err)
	}
	created := findBudget(t, id)
	if !reflect.DeepEqual(created.BudgetFields, complete) || created.Branch != "Hardware" || created.Team != "Rovers" {
		t.Errorf("created budget = %+v, want %+v", created, complete)
	}
	cleared := store.BudgetFields{Code: "STORE-UPDATE", MinimumRole: "chief", LineItem: "Morale", IndexCode: "368429"}
	zeroAllocation := cleared
	zeroAllocation.AllocatedCents = &nothingAllocated
	for _, fields := range []store.BudgetFields{cleared, zeroAllocation} {
		if found, err := dataStore.UpdateBudget(t.Context(), id, fields); err != nil || !found {
			t.Fatalf("UpdateBudget = %t, %v", found, err)
		}
		if updated := findBudget(t, id); !reflect.DeepEqual(updated.BudgetFields, fields) || updated.Branch != "All branches" || updated.Team != "Chiefs" {
			t.Errorf("updated budget = %+v, want %+v", updated, fields)
		}
	}
}

func TestBudgetCanBeCreatedInactive(t *testing.T) {
	fields := budgetFields("STORE-INACTIVE")
	fields.Active = false
	id, err := dataStore.CreateBudget(t.Context(), fields)
	if err != nil {
		t.Fatal(err)
	}
	if findBudget(t, id).Active {
		t.Error("budget created inactive is active")
	}
	requesterID := addMember(t, "inactive-budget@generatenu.test")
	for _, canChargeAnyBudget := range []bool{false, true} {
		request := store.NewFinanceRequest{Kind: finance.Order, RequesterID: requesterID, FinanceRequestFields: orderFields(id)}
		if _, err := dataStore.CreateFinanceRequest(t.Context(), request, canChargeAnyBudget); !errors.Is(err, store.ErrBudgetNotChargeable) {
			t.Errorf("charging an inactive budget = %v, want ErrBudgetNotChargeable", err)
		}
	}
}

func TestBudgetSaveErrors(t *testing.T) {
	addBudget(t, "STORE-TAKEN")
	id := addBudget(t, "STORE-FREE")
	nowhere := "nowhere"
	unknownBranch := budgetFields("STORE-UNKNOWN-BRANCH")
	unknownBranch.BranchID = &nowhere
	for _, c := range []struct {
		fields store.BudgetFields
		want   error
	}{{budgetFields("STORE-TAKEN"), store.ErrBudgetCodeTaken}, {unknownBranch, store.ErrUnknownBranch}} {
		if _, err := dataStore.CreateBudget(t.Context(), c.fields); !errors.Is(err, c.want) {
			t.Errorf("CreateBudget = %v, want %v", err, c.want)
		}
		if _, err := dataStore.UpdateBudget(t.Context(), id, c.fields); !errors.Is(err, c.want) {
			t.Errorf("UpdateBudget = %v, want %v", err, c.want)
		}
	}
	if found, err := dataStore.UpdateBudget(t.Context(), unknownID, budgetFields("STORE-UNKNOWN")); found || err != nil {
		t.Errorf("updating an unknown budget = %t, %v, want false", found, err)
	}
}

func TestBudgetTotalsPreferFinalCost(t *testing.T) {
	budgetID := addBudget(t, "STORE-TOTALS")
	requesterID := addMember(t, "totals@generatenu.test")
	for _, c := range []struct {
		status     finance.Status
		finalCents any
	}{{finance.PendingReview, nil}, {finance.Approved, nil}, {finance.Ordered, 7000}, {finance.Arrived, 0}, {finance.Rejected, 900000}, {finance.Cancelled, nil}} {
		id := addFinanceRequest(t, finance.Order, requesterID, orderFields(budgetID))
		executeSQL(t, `UPDATE finance_requests SET status = $2, final_cents = $3 WHERE id = $1`, id, c.status, c.finalCents)
	}
	if b := findBudget(t, budgetID); b.PendingCents != 5000 || b.CommittedCents != 12000 {
		t.Errorf("pending = %d and committed = %d, want 5000 and 12000", b.PendingCents, b.CommittedCents)
	}
}

func TestFinanceSettingsCanBeEmptied(t *testing.T) {
	original, err := dataStore.FinanceSettings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := dataStore.SaveFinanceSettings(context.Background(), original); err != nil {
			t.Error(err)
		}
	})
	for _, want := range []store.FinanceSettings{{OrderNotice: "Fridays?", BudgetCodeGuide: "@guide"}, {OrderNotice: "Fridays?"}, {}} {
		if err := dataStore.SaveFinanceSettings(t.Context(), want); err != nil {
			t.Fatal(err)
		}
		if got, err := dataStore.FinanceSettings(t.Context()); err != nil || got != want {
			t.Errorf("settings = %+v, %v, want %+v", got, err, want)
		}
	}
	if count := countRows(t, `finance_settings`); count != 1 {
		t.Errorf("%d rows of settings, want 1", count)
	}
}

func TestFinanceRequestFieldsAreStored(t *testing.T) {
	budgetID := addBudget(t, "STORE-FIELDS")
	requesterID := addMember(t, "stored-fields@generatenu.test")
	executeSQL(t, `UPDATE users SET preferred_name = 'Ada', full_name = 'Ada Lovelace', nuid = '008800880' WHERE id = $1`, requesterID)

	order := getFinanceRequest(t, addFinanceRequest(t, finance.Order, requesterID, orderFields(budgetID)))
	if order.Kind != finance.Order || order.Status != finance.PendingReview || order.Description != "Motor drivers" || order.RequestedCents != 5000 ||
		textOrNone(order.ProductURL) != "https://example.com/?a=1&b=@2" || textOrNone(order.Vendor) != "Pololu" ||
		order.UnitCostCents == nil || *order.UnitCostCents != 1250 || order.Quantity == nil || *order.Quantity != 4 {
		t.Errorf("order = %+v, want the fields it was created with", order)
	}
	if order.FinalCents != nil || order.PurchasedOn != nil || order.PreApproved || order.ArchivedAt != nil || order.Voucher != nil || order.DriveFolderID != nil || order.CreatedAt.IsZero() {
		t.Errorf("order = %+v, want only a creation time besides its fields", order)
	}
	wantBudget := store.BudgetName{ID: budgetID, Code: "STORE-FIELDS", Branch: "All branches", Team: "All teams", LineItem: "Materials"}
	if order.RequesterID != requesterID || order.RequesterName != "Ada" || order.RequesterEmail != "stored-fields@generatenu.test" || order.Budget != wantBudget {
		t.Errorf("order = %+v, want its requester and budget %+v", order, wantBudget)
	}
	if encoded, err := json.Marshal(order.Receipts); err != nil || string(encoded) != "[]" {
		t.Errorf("receipts = %s, %v, want an empty list", encoded, err)
	}

	reimbursement := getFinanceRequest(t, addFinanceRequest(t, finance.Reimbursement, requesterID, reimbursementFields(budgetID)))
	if reimbursement.Status != finance.MissingReceipt || textOrNone(reimbursement.PurchasedOn) != "2026-03-01" || !reimbursement.PreApproved || reimbursement.ProductURL != nil || reimbursement.Quantity != nil {
		t.Errorf("reimbursement = %+v, want the fields it was created with", reimbursement)
	}
	wantVoucher := store.VoucherDetails{PayeeName: "Ada Lovelace", PayeeNUID: "008800880", MailingAddress: "360 Huntington Ave", IndexCode: "390255", AccountCode: finance.VoucherAccountCode}
	if reimbursement.Voucher == nil || *reimbursement.Voucher != wantVoucher {
		t.Errorf("voucher = %+v, want %+v", reimbursement.Voucher, wantVoucher)
	}
	if len(reimbursement.Events) != 1 {
		t.Fatalf("events = %+v, want one", reimbursement.Events)
	}
	if event := reimbursement.Events[0]; event.ID == "" || textOrNone(event.ActorName) != "Ada" || !event.OccurredAt.Equal(reimbursement.CreatedAt) || event.FinalCents != nil || event.Note != "" {
		t.Errorf("event = %+v, want the requester's, at the creation time", event)
	}
}

func TestEditingARequest(t *testing.T) {
	budgetID := addBudget(t, "STORE-EDIT")
	requesterID := addMember(t, "store-edit@generatenu.test")
	id := addFinanceRequest(t, finance.Reimbursement, requesterID, reimbursementFields(budgetID))
	edit := func(kind finance.Kind, fields store.FinanceRequestFields) error {
		return dataStore.EditFinanceRequest(t.Context(), store.FinanceRequestEdit{RequestID: id, Kind: kind, EditorID: requesterID, FinanceRequestFields: fields}, false)
	}
	checkEvents := func(when, want string) {
		t.Helper()
		if events := describeEvents(getFinanceRequest(t, id).Events); events != want {
			t.Errorf("events after %s = %s, want %s", when, events, want)
		}
	}

	unchanged := reimbursementFields(strings.ToUpper(budgetID))
	if err := edit(finance.Reimbursement, unchanged); err != nil {
		t.Fatal(err)
	}
	checkEvents("an edit without changes", "status missing_receipt")

	changed := reimbursementFields(budgetID)
	newDate, newAddress := "2026-02-28", ""
	changed.PreApproved, changed.PurchasedOn, changed.MailingAddress, changed.Description = false, &newDate, &newAddress, "Lunch"
	executeSQL(t, `UPDATE finance_budgets SET active = false WHERE id = $1`, budgetID)
	if err := edit(finance.Reimbursement, changed); err != nil {
		t.Fatal(err)
	}
	got := getFinanceRequest(t, id)
	if got.PreApproved || textOrNone(got.PurchasedOn) != newDate || got.Voucher.MailingAddress != "" || got.Description != "Lunch" || got.RequestedCents != 6240 {
		t.Errorf("request = %+v, want the edit saved", got)
	}
	checkEvents("an edit", "status missing_receipt, edited missing_receipt")

	inactive := budgetFields("STORE-EDIT-INACTIVE")
	inactive.Active = false
	inactiveID, err := dataStore.CreateBudget(t.Context(), inactive)
	if err != nil {
		t.Fatal(err)
	}
	if err := edit(finance.Reimbursement, reimbursementFields(inactiveID)); !errors.Is(err, store.ErrBudgetNotChargeable) {
		t.Errorf("moving to an inactive budget = %v, want ErrBudgetNotChargeable", err)
	}
	if err := edit(finance.Reimbursement, reimbursementFields(unknownID)); !errors.Is(err, store.ErrBudgetNotChargeable) {
		t.Errorf("moving to an unknown budget = %v, want ErrBudgetNotChargeable", err)
	}
	if err := edit(finance.Order, orderFields(budgetID)); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("editing a reimbursement as an order = %v, want ErrNotFound", err)
	}
	checkEvents("refused edits", "status missing_receipt, edited missing_receipt")
}

func TestEditingOneRequestLeavesOthersAlone(t *testing.T) {
	budgetID := addBudget(t, "STORE-EDIT-ONE")
	requesterID := addMember(t, "store-edit-one@generatenu.test")
	editedID := addFinanceRequest(t, finance.Order, requesterID, orderFields(budgetID))
	otherID := addFinanceRequest(t, finance.Order, requesterID, orderFields(budgetID))
	before := getFinanceRequest(t, otherID)
	changed := orderFields(budgetID)
	changed.Description = "Changed"
	if err := dataStore.EditFinanceRequest(t.Context(), store.FinanceRequestEdit{RequestID: editedID, Kind: finance.Order, EditorID: requesterID, FinanceRequestFields: changed}, false); err != nil {
		t.Fatal(err)
	}
	if err := dataStore.CancelFinanceRequest(t.Context(), editedID, requesterID); err != nil {
		t.Fatal(err)
	}
	if err := dataStore.SetFinanceRequestArchived(t.Context(), editedID, true, requesterID); err != nil {
		t.Fatal(err)
	}
	if after := getFinanceRequest(t, otherID); !reflect.DeepEqual(after, before) {
		t.Errorf("other request = %+v, want it unchanged from %+v", after, before)
	}
}

func TestReviewSavesAndClearsFinalCost(t *testing.T) {
	requesterID := addMember(t, "store-review@generatenu.test")
	id := addFinanceRequest(t, finance.Order, requesterID, orderFields(addBudget(t, "STORE-REVIEW")))
	free := int64(0)
	for _, finalCents := range []*int64{&free, nil} {
		seen := getFinanceRequest(t, id).Events
		if err := dataStore.ReviewFinanceRequest(t.Context(), id, store.FinanceReview{
			Status: finance.Approved, FinalCents: finalCents, Note: "What? @finance", ReviewerID: requesterID, LastSeenEventID: seen[len(seen)-1].ID,
		}); err != nil {
			t.Fatal(err)
		}
		got := getFinanceRequest(t, id)
		event := got.Events[len(got.Events)-1]
		if !reflect.DeepEqual(got.FinalCents, finalCents) || !reflect.DeepEqual(event.FinalCents, finalCents) || event.Note != "What? @finance" {
			t.Errorf("request = %+v with last event %+v, want final cost %v", got, event, finalCents)
		}
	}
}

func TestOnlyOneSimultaneousReviewIsSaved(t *testing.T) {
	requesterID := addMember(t, "review-race@generatenu.test")
	id := addFinanceRequest(t, finance.Order, requesterID, orderFields(addBudget(t, "STORE-REVIEW-RACE")))
	seenEventID := getFinanceRequest(t, id).Events[0].ID
	results := make([]error, 8)
	var reviews sync.WaitGroup
	for i := range results {
		reviews.Go(func() {
			results[i] = dataStore.ReviewFinanceRequest(context.Background(), id, store.FinanceReview{
				Status: finance.Approved, ReviewerID: requesterID, LastSeenEventID: seenEventID,
			})
		})
	}
	reviews.Wait()
	saved := 0
	for _, err := range results {
		if err == nil {
			saved++
		} else if !errors.Is(err, store.ErrRequestChanged) {
			t.Errorf("review = %v, want ErrRequestChanged", err)
		}
	}
	if saved != 1 {
		t.Errorf("%d reviews saved, want 1", saved)
	}
}

func TestReceiptLimitHoldsForSimultaneousUploads(t *testing.T) {
	requesterID := addMember(t, "receipt-race@generatenu.test")
	id := addFinanceRequest(t, finance.Reimbursement, requesterID, reimbursementFields(addBudget(t, "STORE-RECEIPT-RACE")))
	var (
		uploads       sync.WaitGroup
		mutex         sync.Mutex
		movedToReview int
	)
	for range finance.MaxReceipts + 5 {
		uploads.Go(func() {
			moved, err := dataStore.AddReceipt(context.Background(), newReceipt(id, requesterID))
			if err != nil && !errors.Is(err, store.ErrTooManyReceipts) {
				t.Error(err)
			}
			mutex.Lock()
			defer mutex.Unlock()
			if moved {
				movedToReview++
			}
		})
	}
	uploads.Wait()
	details := getFinanceRequest(t, id)
	if len(details.Receipts) != finance.MaxReceipts || movedToReview != 1 || details.Status != finance.InReview {
		t.Errorf("%d receipts, moved to review %d times, status %s, want %d, once, in review", len(details.Receipts), movedToReview, details.Status, finance.MaxReceipts)
	}
	if err := dataStore.CheckAcceptsReceipt(t.Context(), id); !errors.Is(err, store.ErrTooManyReceipts) {
		t.Errorf("CheckAcceptsReceipt = %v, want ErrTooManyReceipts", err)
	}
}

func TestReceiptLifecycle(t *testing.T) {
	requesterID := addMember(t, "receipt-lifecycle@generatenu.test")
	budgetID := addBudget(t, "STORE-RECEIPTS")
	id := addFinanceRequest(t, finance.Reimbursement, requesterID, reimbursementFields(budgetID))
	otherID := addFinanceRequest(t, finance.Reimbursement, requesterID, reimbursementFields(budgetID))
	if moved, err := dataStore.AddReceipt(t.Context(), newReceipt(id, requesterID)); err != nil || !moved {
		t.Fatalf("AddReceipt = %t, %v, want it moved to review", moved, err)
	}
	receipt := getFinanceRequest(t, id).Receipts[0]
	if receipt.ID == "" || receipt.Filename != "receipt.png" || receipt.ContentType != "image/png" || receipt.SizeBytes != 1234 || receipt.DriveFileID != "drive-file" || receipt.UploadedAt.IsZero() {
		t.Errorf("receipt = %+v, want what was uploaded", receipt)
	}
	if contentType, driveFileID, err := dataStore.ReceiptFile(t.Context(), id, receipt.ID); err != nil || contentType != "image/png" || driveFileID != "drive-file" {
		t.Errorf("ReceiptFile = %s, %s, %v", contentType, driveFileID, err)
	}

	if _, _, err := dataStore.ReceiptFile(t.Context(), otherID, receipt.ID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("reading through another request = %v, want ErrNotFound", err)
	}
	if _, err := dataStore.DeleteReceipt(t.Context(), otherID, receipt.ID, requesterID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("deleting through another request = %v, want ErrNotFound", err)
	}
	if events := describeEvents(getFinanceRequest(t, otherID).Events); events != "status missing_receipt" {
		t.Errorf("events of the other request = %s, want none added", events)
	}

	if driveFileID, err := dataStore.DeleteReceipt(t.Context(), id, receipt.ID, requesterID); err != nil || driveFileID != "drive-file" {
		t.Errorf("DeleteReceipt = %s, %v, want drive-file", driveFileID, err)
	}
	details := getFinanceRequest(t, id)
	want := "status missing_receipt, receipt_added missing_receipt, status in_review, receipt_removed in_review, status missing_receipt"
	if events := describeEvents(details.Events); events != want || details.Status != finance.MissingReceipt {
		t.Errorf("status %s with events %s, want missing_receipt with %s", details.Status, events, want)
	}

	orderID := addFinanceRequest(t, finance.Order, requesterID, orderFields(budgetID))
	if _, err := dataStore.AddReceipt(t.Context(), newReceipt(orderID, requesterID)); !errors.Is(err, store.ErrReceiptsNotAllowed) {
		t.Errorf("adding a receipt to an order = %v, want ErrReceiptsNotAllowed", err)
	}
}

func TestFailedFinanceChangeSavesNothing(t *testing.T) {
	requesterID := addMember(t, "finance-rollback@generatenu.test")
	budgetID := addBudget(t, "STORE-ROLLBACK")
	id := addFinanceRequest(t, finance.Reimbursement, requesterID, reimbursementFields(budgetID))
	before := getFinanceRequest(t, id)
	changed := reimbursementFields(budgetID)
	changed.Description = "Changed"
	for name, change := range map[string]func() error{
		"AddReceipt": func() error {
			_, err := dataStore.AddReceipt(t.Context(), newReceipt(id, unknownID))
			return err
		},
		"EditFinanceRequest": func() error {
			return dataStore.EditFinanceRequest(t.Context(), store.FinanceRequestEdit{RequestID: id, Kind: finance.Reimbursement, EditorID: unknownID, FinanceRequestFields: changed}, false)
		},
		"CancelFinanceRequest": func() error { return dataStore.CancelFinanceRequest(t.Context(), id, unknownID) },
		"ReviewFinanceRequest": func() error {
			return dataStore.ReviewFinanceRequest(t.Context(), id, store.FinanceReview{Status: finance.Rejected, ReviewerID: unknownID, LastSeenEventID: before.Events[0].ID})
		},
	} {
		if err := change(); err == nil {
			t.Errorf("%s by an unknown member succeeded", name)
		}
		if after := getFinanceRequest(t, id); !reflect.DeepEqual(after, before) {
			t.Errorf("after a failed %s: %+v, want %+v", name, after, before)
		}
	}
}

func TestUnknownFinanceRequestsAreNotFound(t *testing.T) {
	memberID := addMember(t, "unknown-request@generatenu.test")
	for name, use := range map[string]func() error{
		"GetFinanceRequest": func() error { _, err := dataStore.GetFinanceRequest(t.Context(), unknownID); return err },
		"SaveDriveFolder":   func() error { _, err := dataStore.SaveDriveFolder(t.Context(), unknownID, "folder"); return err },
		"AddReceipt":        func() error { _, err := dataStore.AddReceipt(t.Context(), newReceipt(unknownID, memberID)); return err },
		"DeleteReceipt": func() error {
			_, err := dataStore.DeleteReceipt(t.Context(), unknownID, unknownID, memberID)
			return err
		},
		"Check":   func() error { return dataStore.CheckAcceptsReceipt(t.Context(), unknownID) },
		"Cancel":  func() error { return dataStore.CancelFinanceRequest(t.Context(), unknownID, memberID) },
		"Archive": func() error { return dataStore.SetFinanceRequestArchived(t.Context(), unknownID, true, memberID) },
		"Review":  func() error { return dataStore.ReviewFinanceRequest(t.Context(), unknownID, store.FinanceReview{}) },
		"Edit": func() error {
			return dataStore.EditFinanceRequest(t.Context(), store.FinanceRequestEdit{RequestID: unknownID}, true)
		},
	} {
		if err := use(); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("%s = %v, want ErrNotFound", name, err)
		}
	}
}

func TestFirstDriveFolderIsKept(t *testing.T) {
	requesterID := addMember(t, "drive-folder@generatenu.test")
	id := addFinanceRequest(t, finance.Reimbursement, requesterID, reimbursementFields(addBudget(t, "STORE-FOLDER")))
	for _, folderID := range []string{"first", "second"} {
		if kept, err := dataStore.SaveDriveFolder(t.Context(), id, folderID); err != nil || kept != "first" {
			t.Errorf("SaveDriveFolder(%s) = %s, %v, want first", folderID, kept, err)
		}
	}
	if folderID := getFinanceRequest(t, id).DriveFolderID; textOrNone(folderID) != "first" {
		t.Errorf("stored folder = %s, want first", textOrNone(folderID))
	}
}

func TestLastMailingAddressIsFromTheNewestReimbursement(t *testing.T) {
	requesterID := addMember(t, "last-address@generatenu.test")
	budgetID := addBudget(t, "STORE-ADDRESS")
	check := func(want string) {
		t.Helper()
		if address, err := dataStore.LastMailingAddress(t.Context(), requesterID); err != nil || address != want {
			t.Errorf("address = %q, %v, want %q", address, err, want)
		}
	}
	addFinanceRequest(t, finance.Order, requesterID, orderFields(budgetID))
	check("")
	for _, address := range []string{"First St", "Second St"} {
		fields := reimbursementFields(budgetID)
		fields.MailingAddress = &address
		addFinanceRequest(t, finance.Reimbursement, requesterID, fields)
		check(address)
	}
	addFinanceRequest(t, finance.Order, requesterID, orderFields(budgetID))
	check("Second St")
}

func TestFinanceRequestFilters(t *testing.T) {
	requesterID := addMember(t, "filters@generatenu.test")
	branch := "games"
	gamesBudget := budgetFields("STORE-FILTER-GAMES")
	gamesBudget.BranchID = &branch
	gamesBudgetID, err := dataStore.CreateBudget(t.Context(), gamesBudget)
	if err != nil {
		t.Fatal(err)
	}
	openBudgetID := addBudget(t, "STORE-FILTER-OPEN")
	addRequest := func(kind finance.Kind, fields store.FinanceRequestFields, description string) string {
		t.Helper()
		fields.Description = description
		id, err := dataStore.CreateFinanceRequest(t.Context(), store.NewFinanceRequest{Kind: kind, RequesterID: requesterID, FinanceRequestFields: fields}, true)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	addRequest(finance.Order, orderFields(openBudgetID), "100% cotton")
	addRequest(finance.Order, orderFields(gamesBudgetID), "100 dice?")
	addRequest(finance.Reimbursement, reimbursementFields(openBudgetID), "snack_bar @noon")
	archivedID := addRequest(finance.Order, orderFields(openBudgetID), "old order")
	executeSQL(t, `UPDATE finance_requests SET status = 'arrived', archived_at = now() WHERE id = $1`, archivedID)

	for _, c := range []struct {
		name   string
		params store.ListFinanceRequestsParams
		want   string
	}{
		{"no filters", store.ListFinanceRequestsParams{Archived: store.HideArchived}, "snack_bar @noon|100 dice?|100% cotton"},
		{"only archived", store.ListFinanceRequestsParams{Archived: store.OnlyArchived}, "old order"},
		{"with archived", store.ListFinanceRequestsParams{Archived: store.IncludeArchived}, "old order|snack_bar @noon|100 dice?|100% cotton"},
		{"kind", store.ListFinanceRequestsParams{Archived: store.HideArchived, Kind: finance.Reimbursement}, "snack_bar @noon"},
		{"one status", store.ListFinanceRequestsParams{Archived: store.IncludeArchived, Statuses: []finance.Status{finance.Arrived}}, "old order"},
		{"two statuses", store.ListFinanceRequestsParams{Archived: store.IncludeArchived, Statuses: []finance.Status{finance.Arrived, finance.MissingReceipt}}, "old order|snack_bar @noon"},
		{"branch", store.ListFinanceRequestsParams{Archived: store.HideArchived, Branch: "Games"}, "100 dice?"},
		{"all branches", store.ListFinanceRequestsParams{Archived: store.HideArchived, Branch: "All branches"}, "snack_bar @noon|100% cotton"},
		{"percent sign", store.ListFinanceRequestsParams{Archived: store.HideArchived, Search: " 100% "}, "100% cotton"},
		{"underscore", store.ListFinanceRequestsParams{Archived: store.HideArchived, Search: "K_B"}, "snack_bar @noon"},
		{"question mark", store.ListFinanceRequestsParams{Archived: store.HideArchived, Search: "dice?"}, "100 dice?"},
		{"at sign", store.ListFinanceRequestsParams{Archived: store.HideArchived, Search: "@noon"}, "snack_bar @noon"},
		{"budget code", store.ListFinanceRequestsParams{Archived: store.HideArchived, Search: "filter-games"}, "100 dice?"},
		{"nothing", store.ListFinanceRequestsParams{Archived: store.HideArchived, Search: "no such thing"}, ""},
	} {
		c.params.RequesterID = &requesterID
		requests, more, err := dataStore.ListFinanceRequests(t.Context(), c.params)
		if err != nil || more || requests == nil {
			t.Fatalf("%s: requests = %v, more = %t, err = %v", c.name, requests, more, err)
		}
		var descriptions []string
		for _, request := range requests {
			descriptions = append(descriptions, request.Description)
		}
		if got := strings.Join(descriptions, "|"); got != c.want {
			t.Errorf("%s listed %s, want %s", c.name, got, c.want)
		}
		if count, more, err := dataStore.CountFinanceRequests(t.Context(), c.params); err != nil || more || count != len(requests) {
			t.Errorf("%s counted %d, %t, %v, want %d", c.name, count, more, err, len(requests))
		}
	}

	params := store.ListFinanceRequestsParams{RequesterID: &requesterID, Archived: store.IncludeArchived, Limit: 3}
	first, more, err := dataStore.ListFinanceRequests(t.Context(), params)
	if err != nil || len(first) != 3 || !more {
		t.Fatalf("first page = %d requests, %t, %v, want 3 with more", len(first), more, err)
	}
	params.Before = first[2].SequenceNumber
	if second, more, err := dataStore.ListFinanceRequests(t.Context(), params); err != nil || len(second) != 1 || more || second[0].Description != "100% cotton" {
		t.Errorf("second page = %+v, %t, %v, want only the oldest", second, more, err)
	}
}

func openEmptyDatabase(t *testing.T, name string) *db.DB {
	t.Helper()
	executeSQL(t, `CREATE DATABASE `+name)
	connection := database.Pool.Config().ConnConfig
	opened, err := db.Connect(t.Context(), fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		connection.User, connection.Password, connection.Host, connection.Port, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(opened.Close)
	if err := opened.ApplyPendingMigrations(t.Context()); err != nil {
		t.Fatal(err)
	}
	return opened
}
