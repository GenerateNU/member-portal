package store

import (
	"context"
	"time"

	"gorm.io/gorm"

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
	Budget         BudgetName     `json:"budget" gorm:"embedded;embeddedPrefix:budget_"`

	SequenceNumber int64 `json:"-"`
}

const financeRequestColumns = `r.id, r.sequence_number, r.kind, r.status, r.description, r.requested_cents, r.final_cents,
	r.product_url, r.vendor, r.unit_cost_cents, r.quantity, r.purchased_on::text AS purchased_on, r.pre_approved, r.created_at, r.archived_at,
	r.requester_id, coalesce(users.preferred_name, users.full_name, users.email, '') AS requester_name,
	coalesce(users.email, '') AS requester_email,
	b.id AS budget_id, b.code AS budget_code, ` + budgetBranchLabel + ` AS budget_branch, ` + budgetTeamLabel + ` AS budget_team,
	b.line_item AS budget_line_item`

func financeRequestsWithBudgets(tx *gorm.DB) *gorm.DB {
	return tx.Table("finance_requests r").
		Joins("JOIN users ON users.id = r.requester_id").
		Joins("JOIN finance_budgets b ON b.id = r.budget_id").
		Joins(joinBudgetBranches)
}

type VoucherDetails struct {
	PayeeName      string `json:"payeeName"`
	PayeeNUID      string `json:"payeeNuid" gorm:"column:payee_nuid"`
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
	var row struct {
		FinanceRequest
		VoucherDetails
		DriveFolderID *string
	}
	db := s.db.WithContext(ctx)
	err := financeRequestsWithBudgets(db).
		Select(financeRequestColumns+`, coalesce(users.full_name, users.email, '') AS payee_name, coalesce(users.nuid, '') AS payee_nuid,
			coalesce(r.mailing_address, '') AS mailing_address, b.index_code, r.drive_folder_id`).
		Take(&row, "r.id = ?", id).Error
	if err != nil {
		return d, err
	}
	d.FinanceRequest, d.DriveFolderID = row.FinanceRequest, row.DriveFolderID
	if d.Kind == finance.Reimbursement {
		row.AccountCode = finance.VoucherAccountCode
		d.Voucher = &row.VoucherDetails
	}

	err = db.Table("finance_request_events e").
		Select("e.id, e.action, e.status, e.final_cents, e.note, coalesce(users.preferred_name, users.full_name, users.email) AS actor_name, e.occurred_at").
		Joins("LEFT JOIN users ON users.id = e.actor_id").
		Where("e.request_id = ?", id).Order("e.sequence_number").Find(&d.Events).Error
	if err != nil {
		return d, err
	}
	err = db.Where("request_id = ?", id).Order("uploaded_at, id").Find(&d.Receipts).Error
	return d, err
}
