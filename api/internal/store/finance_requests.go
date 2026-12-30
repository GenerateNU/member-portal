package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

type FinanceRequest struct {
	ID             string         `json:"id" format:"uuid"`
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
	RequesterID    string         `json:"requesterId" format:"uuid"`
	RequesterName  string         `json:"requesterName"`
	RequesterEmail string         `json:"requesterEmail"`
	Budget         BudgetName     `json:"budget"`

	SequenceNumber int64 `json:"-"`
}

const financeRequestColumns = `r.id, r.sequence_number, r.kind, r.status, r.description, r.requested_cents, r.final_cents,
	r.product_url, r.vendor, r.unit_cost_cents, r.quantity, r.purchased_on::text, r.pre_approved, r.created_at, r.archived_at,
	r.requester_id, coalesce(users.preferred_name, users.full_name, users.email, ''), coalesce(users.email, ''),
	b.id, b.code, ` + budgetBranchLabel + `, ` + budgetTeamLabel + `, b.line_item`

const financeRequestTables = `finance_requests r
	JOIN users ON users.id = r.requester_id
	JOIN (` + budgetTables + `) ON b.id = r.budget_id`

func (r *FinanceRequest) scanTargets() []any {
	return []any{&r.ID, &r.SequenceNumber, &r.Kind, &r.Status, &r.Description, &r.RequestedCents, &r.FinalCents,
		&r.ProductURL, &r.Vendor, &r.UnitCostCents, &r.Quantity, &r.PurchasedOn, &r.PreApproved, &r.CreatedAt, &r.ArchivedAt,
		&r.RequesterID, &r.RequesterName, &r.RequesterEmail,
		&r.Budget.ID, &r.Budget.Code, &r.Budget.Branch, &r.Budget.Team, &r.Budget.LineItem}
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
	Events   []FinanceRequestEvent `json:"events" nullable:"false" doc:"Oldest first."`
	Receipts []Receipt             `json:"receipts" nullable:"false"`
	Voucher  *VoucherDetails       `json:"voucher,omitempty" doc:"Reimbursements only."`

	DriveFolderID     *string `json:"-"`
	ReceiptsFolderURL string  `json:"receiptsFolderUrl,omitempty" doc:"The Google Drive folder. Absent until the first receipt."`
}

func (s *Store) GetFinanceRequest(ctx context.Context, id string) (FinanceRequestDetails, error) {
	var d FinanceRequestDetails
	voucher := VoucherDetails{AccountCode: finance.VoucherAccountCode}
	err := s.pool.QueryRow(ctx,
		`SELECT `+financeRequestColumns+`, coalesce(users.full_name, users.email, ''), coalesce(users.nuid, ''),
			coalesce(r.mailing_address, ''), b.index_code, r.drive_folder_id
		 FROM `+financeRequestTables+` WHERE r.id = $1`, id,
	).Scan(append(d.scanTargets(), &voucher.PayeeName, &voucher.PayeeNUID, &voucher.MailingAddress,
		&voucher.IndexCode, &d.DriveFolderID)...)
	if err != nil {
		return d, err
	}
	if d.Kind == finance.Reimbursement {
		d.Voucher = &voucher
	}

	rows, err := s.pool.Query(ctx,
		`SELECT e.id, e.action, e.status, e.final_cents, e.note, coalesce(users.preferred_name, users.full_name, users.email), e.occurred_at
		 FROM finance_request_events e LEFT JOIN users ON users.id = e.actor_id WHERE e.request_id = $1 ORDER BY e.sequence_number`, id)
	if err != nil {
		return d, err
	}
	if d.Events, err = pgx.CollectRows(rows, pgx.RowToStructByPos[FinanceRequestEvent]); err != nil {
		return d, err
	}
	rows, err = s.pool.Query(ctx,
		`SELECT id, filename, content_type, size_bytes, uploaded_at, drive_file_id FROM finance_receipts WHERE request_id = $1 ORDER BY uploaded_at, id`, id)
	if err != nil {
		return d, err
	}
	d.Receipts, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Receipt])
	return d, err
}
