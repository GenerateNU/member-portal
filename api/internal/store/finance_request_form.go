package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

var ErrBudgetNotChargeable = errors.New("you can't charge that budget")

func (s *Store) LastMailingAddress(ctx context.Context, userID string) (string, error) {
	var request storedFinanceRequest
	err := s.db.WithContext(ctx).Select("mailing_address").Where("requester_id = ? AND kind = ?", userID, finance.Reimbursement).
		Order("sequence_number DESC").Take(&request).Error
	if errors.Is(err, ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return *request.MailingAddress, nil
}

type NewFinanceRequest struct {
	Kind        finance.Kind
	RequesterID string
	FinanceRequestFields
}

type FinanceRequestFields struct {
	BudgetID       string
	Description    string
	RequestedCents int64
	ProductURL     *string
	Vendor         *string
	UnitCostCents  *int64
	Quantity       *int32
	PurchasedOn    *string
	MailingAddress *string
	PreApproved    bool
}

// storedFinanceRequest is for writing finance_requests, and reading single columns. PurchasedOn must be read as text.
type storedFinanceRequest struct {
	ID            string `gorm:"default:gen_random_uuid()"`
	Kind          finance.Kind
	Status        finance.Status
	RequesterID   string
	FinalCents    *int64
	ArchivedAt    *time.Time
	DriveFolderID *string
	FinanceRequestFields
}

func (storedFinanceRequest) TableName() string { return "finance_requests" }

func financeRequestByID(tx *gorm.DB, id string) *gorm.DB {
	return tx.Model(&storedFinanceRequest{}).Where("id = ?", id)
}

func requireBudget(tx *gorm.DB, budgetID string, condition clause.Expr) error {
	var count int64
	if err := tx.Table("finance_budgets b").Where("b.id = ?", budgetID).Where(condition).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrBudgetNotChargeable
	}
	return nil
}

func (s *Store) CreateFinanceRequest(ctx context.Context, n NewFinanceRequest, canChargeAnyBudget bool) (id string, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		charger := BudgetCharger{MemberID: n.RequesterID, CanChargeAnyBudget: canChargeAnyBudget}
		if err := requireBudget(tx, n.BudgetID, chargeableBudgetCondition(charger)); err != nil {
			return err
		}
		request := storedFinanceRequest{
			Kind: n.Kind, Status: n.Kind.InitialStatus(), RequesterID: n.RequesterID, FinanceRequestFields: n.FinanceRequestFields,
		}
		if err := tx.Create(&request).Error; err != nil {
			return err
		}
		id = request.ID
		return recordFinanceRequestEvent(tx, FinanceRequestEvent{
			RequestID: id, Action: statusChanged, Status: request.Status, ActorID: n.RequesterID,
		})
	})
	return id, err
}

type FinanceRequestEdit struct {
	RequestID string
	Kind      finance.Kind
	EditorID  string
	FinanceRequestFields
}

// EditFinanceRequest returns ErrBudgetNotChargeable when moving the request to a budget that can't be charged. Keeping
// its current budget is always allowed.
func (s *Store) EditFinanceRequest(ctx context.Context, edit FinanceRequestEdit, canChargeAnyBudget bool) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r, err := lockFinanceRequest(tx, edit.RequestID)
		switch {
		case err != nil:
			return err
		case r.kind != edit.Kind:
			return ErrNotFound
		case !r.status.AwaitingReview():
			return ErrNoLongerInReview
		}
		var isUnchanged bool
		if err := financeRequestByID(tx, edit.RequestID).Select(
			`(budget_id, description, requested_cents, product_url, vendor, unit_cost_cents, quantity, purchased_on,
					mailing_address, pre_approved)
				IS NOT DISTINCT FROM (?::uuid, ?::text, ?::bigint, ?::text, ?::text, ?::bigint, ?::integer,
					?::text::date, ?::text, ?::boolean)`,
			edit.BudgetID, edit.Description, edit.RequestedCents, edit.ProductURL,
			edit.Vendor, edit.UnitCostCents, edit.Quantity, edit.PurchasedOn, edit.MailingAddress,
			edit.PreApproved).Scan(&isUnchanged).Error; err != nil {
			return err
		}
		if isUnchanged {
			return nil
		}
		charger := BudgetCharger{MemberID: edit.EditorID, CanChargeAnyBudget: canChargeAnyBudget}
		if err := requireBudget(tx, edit.BudgetID, gorm.Expr("(b.id = (SELECT budget_id FROM finance_requests WHERE id = ?) OR ?)",
			edit.RequestID, chargeableBudgetCondition(charger))); err != nil {
			return err
		}
		// Without Select, GORM would skip false and nil fields.
		if err := financeRequestByID(tx, edit.RequestID).
			Select("budget_id", "description", "requested_cents", "product_url", "vendor", "unit_cost_cents", "quantity",
				"purchased_on", "mailing_address", "pre_approved").
			Updates(storedFinanceRequest{FinanceRequestFields: edit.FinanceRequestFields}).Error; err != nil {
			return err
		}
		return recordFinanceRequestEvent(tx, FinanceRequestEvent{
			RequestID: edit.RequestID, Action: requestEdited, Status: r.status, ActorID: edit.EditorID,
		})
	})
}
