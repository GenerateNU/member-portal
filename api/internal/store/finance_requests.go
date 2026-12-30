package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/role"
)

var (
	ErrBudgetNotChargeable = errors.New("you can't charge that budget")
)

type FinanceRequest struct {
	ID             int64          `json:"id"`
	Number         string         `json:"number" doc:"Shown to people, such as ORD-42 or RMB-43."`
	Kind           finance.Kind   `json:"kind"`
	Status         finance.Status `json:"status"`
	Description    string         `json:"description"`
	RequestedCents int64          `json:"requestedCents"`
	FinalCents     *int64         `json:"finalCents,omitempty" doc:"What it really cost, once finance records it."`
	ProductURL     *string        `json:"productUrl,omitempty"`
	Vendor         *string        `json:"vendor,omitempty"`
	UnitCostCents  *int64         `json:"unitCostCents,omitempty"`
	Quantity       *int32         `json:"quantity,omitempty"`
	PurchasedOn    *string        `json:"purchasedOn,omitempty" format:"date"`
	PreApproved    bool           `json:"preApproved"`
	CreatedAt      time.Time      `json:"createdAt"`
	ArchivedAt     *time.Time     `json:"archivedAt,omitempty"`
	RequesterID    int64          `json:"requesterId"`
	RequesterName  string         `json:"requesterName"`
	RequesterEmail string         `json:"requesterEmail"`
	Budget         BudgetName     `json:"budget"`
}

const financeRequestColumns = `r.id, r.kind, r.status, r.description, r.requested_cents, r.final_cents,
	r.product_url, r.vendor, r.unit_cost_cents, r.quantity, r.purchased_on::text, r.pre_approved, r.created_at, r.archived_at,
	r.requester_id, coalesce(users.preferred_name, users.full_name, users.email, ''), coalesce(users.email, ''),
	b.id, b.code, ` + budgetBranchLabel + `, ` + budgetTeamLabel + `, b.line_item`

const financeRequestTables = `finance_requests r
	JOIN users ON users.id = r.requester_id
	JOIN (` + budgetTables + `) ON b.id = r.budget_id`

func (r *FinanceRequest) scanTargets() []any {
	return []any{&r.ID, &r.Kind, &r.Status, &r.Description, &r.RequestedCents, &r.FinalCents,
		&r.ProductURL, &r.Vendor, &r.UnitCostCents, &r.Quantity, &r.PurchasedOn, &r.PreApproved, &r.CreatedAt, &r.ArchivedAt,
		&r.RequesterID, &r.RequesterName, &r.RequesterEmail,
		&r.Budget.ID, &r.Budget.Code, &r.Budget.Branch, &r.Budget.Team, &r.Budget.LineItem}
}

type FinanceRequestEvent struct {
	ID         int64          `json:"id"`
	Action     string         `json:"action" enum:"status,archived,restored,edited"`
	Status     finance.Status `json:"status"`
	FinalCents *int64         `json:"finalCents,omitempty"`
	Note       string         `json:"note,omitempty"`
	ActorName  *string        `json:"actorName,omitempty"`
	OccurredAt time.Time      `json:"occurredAt"`
}

type VoucherDetails struct {
	PayeeName      string `json:"payeeName"`
	PayeeNUID      string `json:"payeeNuid"`
	MailingAddress string `json:"mailingAddress"`
	IndexCode      string `json:"indexCode"`
	AccountCode    string `json:"accountCode"`
}

type FinanceRequestDetails struct {
	FinanceRequest
	Events  []FinanceRequestEvent `json:"events" nullable:"false" doc:"Oldest first."`
	Voucher *VoucherDetails       `json:"voucher,omitempty" doc:"Reimbursements only."`
}

func (s *Store) GetFinanceRequest(ctx context.Context, id int64) (FinanceRequestDetails, error) {
	var d FinanceRequestDetails
	voucher := VoucherDetails{AccountCode: finance.VoucherAccountCode}
	err := s.pool.QueryRow(ctx,
		`SELECT `+financeRequestColumns+`, coalesce(users.full_name, users.email, ''), coalesce(users.nuid, ''),
			coalesce(r.mailing_address, ''), b.index_code
		 FROM `+financeRequestTables+` WHERE r.id = $1`, id,
	).Scan(append(d.scanTargets(), &voucher.PayeeName, &voucher.PayeeNUID, &voucher.MailingAddress,
		&voucher.IndexCode)...)
	if err != nil {
		return d, err
	}
	d.Number = finance.RequestNumber(d.Kind, d.ID)
	if d.Kind == finance.Reimbursement {
		d.Voucher = &voucher
	}

	rows, err := s.pool.Query(ctx,
		`SELECT e.id, e.action, e.status, e.final_cents, e.note, coalesce(users.preferred_name, users.full_name, users.email), e.occurred_at
		 FROM finance_request_events e LEFT JOIN users ON users.id = e.actor_id WHERE e.request_id = $1 ORDER BY e.id`, id)
	if err != nil {
		return d, err
	}
	d.Events, err = pgx.CollectRows(rows, pgx.RowToStructByPos[FinanceRequestEvent])
	return d, err
}

func (s *Store) LastMailingAddress(ctx context.Context, userID int64) (string, error) {
	var address string
	err := s.pool.QueryRow(ctx,
		`SELECT mailing_address FROM finance_requests WHERE requester_id = $1 AND kind = 'reimbursement' ORDER BY id DESC LIMIT 1`,
		userID).Scan(&address)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return address, err
}

type NewFinanceRequest struct {
	Kind        finance.Kind
	RequesterID int64
	FinanceRequestFields
}

type FinanceRequestFields struct {
	BudgetID       int64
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

func (s *Store) CreateFinanceRequest(ctx context.Context, n NewFinanceRequest, canChargeAnyBudget bool) (id int64, err error) {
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

const (
	statusChanged = "status"
)

type newFinanceRequestEvent struct {
	requestID  int64
	action     string
	status     finance.Status
	finalCents *int64
	note       string
	actorID    int64
}

func recordFinanceRequestEvent(ctx context.Context, tx pgx.Tx, event newFinanceRequestEvent) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO finance_request_events (request_id, action, status, final_cents, note, actor_id) VALUES ($1, $2, $3, $4, $5, $6)`,
		event.requestID, event.action, event.status, event.finalCents, event.note, event.actorID)
	return err
}
