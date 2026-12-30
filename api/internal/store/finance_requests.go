package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/role"
)

var (
	ErrStatusNotAllowed    = errors.New("this kind of request can't have that status")
	ErrRequestCancelled    = errors.New("the requester cancelled this request")
	ErrReceiptRequired     = errors.New("this request has no receipt yet")
	ErrNoLongerInReview    = errors.New("this request is no longer awaiting review")
	ErrTooManyReceipts     = errors.New("this request already has the most receipts it can hold")
	ErrRequestArchived     = errors.New("this request is archived: restore it first")
	ErrRequestUnfinished   = errors.New("only finished requests can be archived")
	ErrReceiptsNotAllowed  = errors.New("orders don't take receipts")
	ErrBudgetNotChargeable = errors.New("you can't charge that budget")
	ErrRequestChanged      = errors.New("this request changed since you opened it: check the changes and review it again")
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

type ArchivedFilter string

const (
	HideArchived    ArchivedFilter = "hide"
	OnlyArchived    ArchivedFilter = "only"
	IncludeArchived ArchivedFilter = "include"
)

type ListFinanceRequestsParams struct {
	RequesterID int64
	Kind        finance.Kind
	Statuses    []finance.Status
	Branch      string
	Search      string
	Archived    ArchivedFilter
	Before      int64
	Limit       int
}

const (
	requestNumberExpression = `CASE r.kind WHEN 'order' THEN 'ORD-' ELSE 'RMB-' END || r.id`
	searchedRequestText     = `concat_ws(' ', ` + requestNumberExpression + `, r.description, r.vendor, b.code, ` + budgetTeamLabel + `,
		users.preferred_name, users.full_name, users.email)`

	matchesRequester = `($1 = 0 OR r.requester_id = $1)`
	matchesKind      = `($2 = '' OR r.kind = $2)`
	matchesStatuses  = `(cardinality($3::text[]) = 0 OR r.status = ANY($3))`
	matchesBranch    = `($4 = '' OR ` + budgetBranchLabel + ` = $4)`
	matchesSearch    = `($5 = '' OR ` + searchedRequestText + ` ILIKE '%' || $5 || '%')`
	matchesArchived  = `($6 = 'include' OR (r.archived_at IS NOT NULL) = ($6 = 'only'))`

	financeRequestsMatchingFilters = financeRequestTables + `
		WHERE ` + matchesRequester + ` AND ` + matchesKind + ` AND ` + matchesStatuses + `
			AND ` + matchesBranch + ` AND ` + matchesSearch + ` AND ` + matchesArchived
)

func (p ListFinanceRequestsParams) filterArgs() []any {
	return []any{p.RequesterID, string(p.Kind), statusNames(p.Statuses), p.Branch, escapeLike(strings.TrimSpace(p.Search)), string(p.Archived)}
}

const maxCountedFinanceRequests = 99

func (s *Store) CountFinanceRequests(ctx context.Context, p ListFinanceRequestsParams) (count int, more bool, err error) {
	err = s.pool.QueryRow(ctx,
		`SELECT count(*) FROM (SELECT 1 FROM `+financeRequestsMatchingFilters+` LIMIT $7) AS counted`,
		append(p.filterArgs(), maxCountedFinanceRequests+1)...).Scan(&count)
	return min(count, maxCountedFinanceRequests), count > maxCountedFinanceRequests, err
}

func (s *Store) ListFinanceRequests(ctx context.Context, p ListFinanceRequestsParams) (requests []FinanceRequest, more bool, err error) {
	var limit *int
	if p.Limit > 0 {
		fetched := p.Limit + 1
		limit = &fetched
	}
	rows, err := s.pool.Query(ctx,
		`SELECT `+financeRequestColumns+` FROM `+financeRequestsMatchingFilters+`
			AND ($7 = 0 OR r.id < $7)
		 ORDER BY r.id DESC LIMIT $8`,
		append(p.filterArgs(), p.Before, limit)...)
	if err != nil {
		return nil, false, err
	}
	requests, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (FinanceRequest, error) {
		var r FinanceRequest
		err := row.Scan(r.scanTargets()...)
		r.Number = finance.RequestNumber(r.Kind, r.ID)
		return r, err
	})
	if err == nil && p.Limit > 0 {
		requests, more = splitPage(requests, p.Limit)
	}
	return requests, more, err
}

type FinanceRequestEvent struct {
	ID         int64          `json:"id"`
	Action     string         `json:"action" enum:"status,archived,restored,edited,receipt_added,receipt_removed"`
	Status     finance.Status `json:"status"`
	FinalCents *int64         `json:"finalCents,omitempty"`
	Note       string         `json:"note,omitempty"`
	ActorName  *string        `json:"actorName,omitempty"`
	OccurredAt time.Time      `json:"occurredAt"`
}

type Receipt struct {
	ID          int64     `json:"id"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"contentType"`
	SizeBytes   int32     `json:"sizeBytes"`
	UploadedAt  time.Time `json:"uploadedAt"`
	DriveFileID string    `json:"-"`
	PreviewURL  string    `json:"previewUrl,omitempty" db:"-" doc:"Google Drive's embeddable viewer. Absent when files are stored locally."`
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

func (s *Store) GetFinanceRequest(ctx context.Context, id int64) (FinanceRequestDetails, error) {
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
	if d.Events, err = pgx.CollectRows(rows, pgx.RowToStructByPos[FinanceRequestEvent]); err != nil {
		return d, err
	}
	rows, err = s.pool.Query(ctx,
		`SELECT id, filename, content_type, size_bytes, uploaded_at, drive_file_id FROM finance_receipts WHERE request_id = $1 ORDER BY id`, id)
	if err != nil {
		return d, err
	}
	d.Receipts, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Receipt])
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

type FinanceRequestEdit struct {
	RequestID int64
	Kind      finance.Kind
	EditorID  int64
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
				IS NOT DISTINCT FROM ($2::bigint, $3::text, $4::bigint, $5::text, $6::text, $7::bigint, $8::integer,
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

const (
	statusChanged   = "status"
	requestArchived = "archived"
	requestRestored = "restored"
	requestEdited   = "edited"
	receiptAdded    = "receipt_added"
	receiptRemoved  = "receipt_removed"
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

type lockedFinanceRequest struct {
	kind     finance.Kind
	status   finance.Status
	archived bool
	receipts int

	lastEventID int64
}

func lockFinanceRequest(ctx context.Context, tx pgx.Tx, id int64) (r lockedFinanceRequest, err error) {
	if err = tx.QueryRow(ctx, `SELECT kind, status, archived_at IS NOT NULL FROM finance_requests WHERE id = $1 FOR UPDATE`, id).
		Scan(&r.kind, &r.status, &r.archived); err != nil {
		return r, err
	}
	// A separate statement, so it sees receipts and events committed while waiting for the lock.
	err = tx.QueryRow(ctx,
		`SELECT (SELECT count(*) FROM finance_receipts WHERE request_id = $1),
			(SELECT coalesce(max(id), 0) FROM finance_request_events WHERE request_id = $1)`, id,
	).Scan(&r.receipts, &r.lastEventID)
	return r, err
}

func setFinanceRequestStatus(ctx context.Context, tx pgx.Tx, id int64, status finance.Status) error {
	_, err := tx.Exec(ctx, `UPDATE finance_requests SET status = $2 WHERE id = $1`, id, status)
	return err
}

type FinanceReview struct {
	Status     finance.Status
	FinalCents *int64
	Note       string
	ReviewerID int64

	LastSeenEventID int64
}

func (s *Store) ReviewFinanceRequest(ctx context.Context, id int64, review FinanceReview) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := lockFinanceRequest(ctx, tx, id)
		switch {
		case err != nil:
			return err
		case r.archived:
			return ErrRequestArchived
		case r.status == finance.Cancelled:
			return ErrRequestCancelled
		case r.lastEventID != review.LastSeenEventID:
			return ErrRequestChanged
		case !r.kind.FinanceCanSetStatus(review.Status):
			return ErrStatusNotAllowed
		case r.kind == finance.Reimbursement && review.Status.RequiresReceipt() && r.receipts == 0:
			return ErrReceiptRequired
		}
		if _, err := tx.Exec(ctx,
			`UPDATE finance_requests SET status = $2, final_cents = $3 WHERE id = $1`,
			id, review.Status, review.FinalCents); err != nil {
			return err
		}
		return recordFinanceRequestEvent(ctx, tx, newFinanceRequestEvent{
			requestID: id, action: statusChanged, status: review.Status, finalCents: review.FinalCents, note: review.Note, actorID: review.ReviewerID,
		})
	})
}

func (s *Store) CancelFinanceRequest(ctx context.Context, id, requesterID int64) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := lockFinanceRequest(ctx, tx, id)
		if err != nil {
			return err
		}
		if !r.status.AwaitingReview() {
			return ErrNoLongerInReview
		}
		if err := setFinanceRequestStatus(ctx, tx, id, finance.Cancelled); err != nil {
			return err
		}
		return recordFinanceRequestEvent(ctx, tx, newFinanceRequestEvent{
			requestID: id, action: statusChanged, status: finance.Cancelled, actorID: requesterID,
		})
	})
}

func (s *Store) SetFinanceRequestArchived(ctx context.Context, id int64, archived bool, actorID int64) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := lockFinanceRequest(ctx, tx, id)
		switch {
		case err != nil:
			return err
		case r.archived == archived:
			return nil
		case archived && !r.status.Finished():
			return ErrRequestUnfinished
		}
		action := requestRestored
		if archived {
			action = requestArchived
		}
		if _, err := tx.Exec(ctx,
			`UPDATE finance_requests SET archived_at = CASE WHEN $2 THEN now() END WHERE id = $1`, id, archived); err != nil {
			return err
		}
		return recordFinanceRequestEvent(ctx, tx, newFinanceRequestEvent{
			requestID: id, action: action, status: r.status, actorID: actorID,
		})
	})
}

type NewReceipt struct {
	RequestID   int64
	Filename    string
	ContentType string
	SizeBytes   int
	DriveFileID string
	UploaderID  int64
}

func (r lockedFinanceRequest) checkAcceptsReceipt() error {
	switch {
	case r.kind != finance.Reimbursement:
		return ErrReceiptsNotAllowed
	case !r.status.AwaitingReview():
		return ErrNoLongerInReview
	case r.receipts >= finance.MaxReceipts:
		return ErrTooManyReceipts
	}
	return nil
}

func (s *Store) CheckAcceptsReceipt(ctx context.Context, requestID int64) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := lockFinanceRequest(ctx, tx, requestID)
		if err != nil {
			return err
		}
		return r.checkAcceptsReceipt()
	})
}

// SaveDriveFolder keeps the folder another upload already saved, and returns the one kept.
func (s *Store) SaveDriveFolder(ctx context.Context, requestID int64, folderID string) (keptFolderID string, err error) {
	err = s.pool.QueryRow(ctx,
		`UPDATE finance_requests SET drive_folder_id = coalesce(drive_folder_id, $2) WHERE id = $1 RETURNING drive_folder_id`,
		requestID, folderID).Scan(&keptFolderID)
	return keptFolderID, err
}

func (s *Store) AddReceipt(ctx context.Context, n NewReceipt) (movedToReview bool, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := lockFinanceRequest(ctx, tx, n.RequestID)
		if err != nil {
			return err
		}
		if err := r.checkAcceptsReceipt(); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO finance_receipts (request_id, filename, content_type, size_bytes, drive_file_id) VALUES ($1, $2, $3, $4, $5)`,
			n.RequestID, n.Filename, n.ContentType, n.SizeBytes, n.DriveFileID); err != nil {
			return err
		}
		if err := recordFinanceRequestEvent(ctx, tx, newFinanceRequestEvent{
			requestID: n.RequestID, action: receiptAdded, status: r.status, actorID: n.UploaderID,
		}); err != nil {
			return err
		}
		if r.status != finance.MissingReceipt {
			return nil
		}
		movedToReview = true
		if err := setFinanceRequestStatus(ctx, tx, n.RequestID, finance.InReview); err != nil {
			return err
		}
		return recordFinanceRequestEvent(ctx, tx, newFinanceRequestEvent{
			requestID: n.RequestID, action: statusChanged, status: finance.InReview, actorID: n.UploaderID,
		})
	})
	return movedToReview, err
}

func (s *Store) DeleteReceipt(ctx context.Context, requestID, receiptID, actorID int64) (driveFileID string, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := lockFinanceRequest(ctx, tx, requestID)
		if err != nil {
			return err
		}
		if !r.status.AwaitingReview() {
			return ErrNoLongerInReview
		}
		if err := tx.QueryRow(ctx,
			`DELETE FROM finance_receipts WHERE id = $1 AND request_id = $2 RETURNING drive_file_id`, receiptID, requestID,
		).Scan(&driveFileID); err != nil {
			return err
		}
		if err := recordFinanceRequestEvent(ctx, tx, newFinanceRequestEvent{
			requestID: requestID, action: receiptRemoved, status: r.status, actorID: actorID,
		}); err != nil {
			return err
		}
		if r.receipts > 1 || r.status == finance.MissingReceipt {
			return nil
		}
		if err := setFinanceRequestStatus(ctx, tx, requestID, finance.MissingReceipt); err != nil {
			return err
		}
		return recordFinanceRequestEvent(ctx, tx, newFinanceRequestEvent{
			requestID: requestID, action: statusChanged, status: finance.MissingReceipt, actorID: actorID,
		})
	})
	return driveFileID, err
}

func (s *Store) ReceiptFile(ctx context.Context, requestID, receiptID int64) (contentType, driveFileID string, err error) {
	err = s.pool.QueryRow(ctx,
		`SELECT content_type, drive_file_id FROM finance_receipts WHERE id = $1 AND request_id = $2`, receiptID, requestID,
	).Scan(&contentType, &driveFileID)
	return contentType, driveFileID, err
}
