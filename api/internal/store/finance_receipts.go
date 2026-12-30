package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

var (
	ErrTooManyReceipts    = errors.New("this request already has the most receipts it can hold")
	ErrReceiptsNotAllowed = errors.New("orders don't take receipts")
)

type Receipt struct {
	ID          string    `json:"id" format:"uuid"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"contentType"`
	SizeBytes   int32     `json:"sizeBytes"`
	UploadedAt  time.Time `json:"uploadedAt"`
	DriveFileID string    `json:"-"`
	PreviewURL  string    `json:"previewUrl,omitempty" db:"-" doc:"Google Drive's embeddable viewer. Absent when files are stored locally."`
}

type NewReceipt struct {
	RequestID   string
	Filename    string
	ContentType string
	SizeBytes   int
	DriveFileID string
	UploaderID  string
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

func (s *Store) CheckAcceptsReceipt(ctx context.Context, requestID string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, err := lockFinanceRequest(ctx, tx, requestID)
		if err != nil {
			return err
		}
		return r.checkAcceptsReceipt()
	})
}

// SaveDriveFolder keeps the folder another upload already saved, and returns the one kept.
func (s *Store) SaveDriveFolder(ctx context.Context, requestID, folderID string) (keptFolderID string, err error) {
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

func (s *Store) DeleteReceipt(ctx context.Context, requestID, receiptID, actorID string) (driveFileID string, err error) {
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

func (s *Store) ReceiptFile(ctx context.Context, requestID, receiptID string) (contentType, driveFileID string, err error) {
	err = s.pool.QueryRow(ctx,
		`SELECT content_type, drive_file_id FROM finance_receipts WHERE id = $1 AND request_id = $2`, receiptID, requestID,
	).Scan(&contentType, &driveFileID)
	return contentType, driveFileID, err
}
