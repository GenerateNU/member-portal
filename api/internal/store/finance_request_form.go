package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/role"
)

var ErrBudgetNotChargeable = errors.New("you can't charge that budget")

func (s *Store) LastMailingAddress(ctx context.Context, userID string) (string, error) {
	var address string
	err := s.pool.QueryRow(ctx,
		`SELECT mailing_address FROM finance_requests WHERE requester_id = $1 AND kind = 'reimbursement' ORDER BY sequence_number DESC LIMIT 1`,
		userID).Scan(&address)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return address, err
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

func (s *Store) CreateFinanceRequest(ctx context.Context, n NewFinanceRequest, canChargeAnyBudget bool) (id string, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		status := n.Kind.InitialStatus()
		err := tx.QueryRow(ctx,
			`INSERT INTO finance_requests (kind, status, requester_id, budget_id, description, requested_cents,
				product_url, vendor, unit_cost_cents, quantity, purchased_on, mailing_address, pre_approved)
			 SELECT $1, $2, $3, b.id, $5, $6, $7, $8, $9, $10, $11::text::date, $12, $13
			 FROM finance_budgets b WHERE b.id = $4 AND `+chargeableBudgetCondition("$3", "$14", "$15")+`
			 RETURNING id`,
			n.Kind, status, n.RequesterID, n.BudgetID, n.Description, n.RequestedCents,
			n.ProductURL, n.Vendor, n.UnitCostCents, n.Quantity, n.PurchasedOn, n.MailingAddress, n.PreApproved,
			canChargeAnyBudget, role.Ranked).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrBudgetNotChargeable
		}
		if err != nil {
			return err
		}
		return recordFinanceRequestEvent(ctx, tx, newFinanceRequestEvent{
			requestID: id, action: statusChanged, status: status, actorID: n.RequesterID,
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
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := lockFinanceRequest(ctx, tx, edit.RequestID)
		switch {
		case err != nil:
			return err
		case r.kind != edit.Kind:
			return pgx.ErrNoRows
		case !r.status.AwaitingReview():
			return ErrNoLongerInReview
		}
		var isUnchanged bool
		if err := tx.QueryRow(ctx,
			`SELECT (budget_id, description, requested_cents, product_url, vendor, unit_cost_cents, quantity, purchased_on,
					mailing_address, pre_approved)
				IS NOT DISTINCT FROM ($2::uuid, $3::text, $4::bigint, $5::text, $6::text, $7::bigint, $8::integer,
					$9::text::date, $10::text, $11::boolean)
			 FROM finance_requests WHERE id = $1`,
			edit.RequestID, edit.BudgetID, edit.Description, edit.RequestedCents, edit.ProductURL,
			edit.Vendor, edit.UnitCostCents, edit.Quantity, edit.PurchasedOn, edit.MailingAddress,
			edit.PreApproved).Scan(&isUnchanged); err != nil {
			return err
		}
		if isUnchanged {
			return nil
		}
		updated, err := tx.Exec(ctx,
			`UPDATE finance_requests r SET budget_id = b.id, description = $3, requested_cents = $4, product_url = $5,
				vendor = $6, unit_cost_cents = $7, quantity = $8, purchased_on = $9::text::date, mailing_address = $10,
				pre_approved = $11
			 FROM finance_budgets b
			 WHERE r.id = $1 AND b.id = $2 AND (b.id = r.budget_id OR `+chargeableBudgetCondition("$13", "$12", "$14")+`)`,
			edit.RequestID, edit.BudgetID, edit.Description, edit.RequestedCents, edit.ProductURL,
			edit.Vendor, edit.UnitCostCents, edit.Quantity, edit.PurchasedOn, edit.MailingAddress,
			edit.PreApproved, canChargeAnyBudget, edit.EditorID, role.Ranked)
		if err != nil {
			return err
		}
		if updated.RowsAffected() == 0 {
			return ErrBudgetNotChargeable
		}
		return recordFinanceRequestEvent(ctx, tx, newFinanceRequestEvent{
			requestID: edit.RequestID, action: requestEdited, status: r.status, actorID: edit.EditorID,
		})
	})
}
