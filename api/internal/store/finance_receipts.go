package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

var (
	ErrTooManyReceipts    = errors.New("this request already has the most receipts it can hold")
	ErrReceiptsNotAllowed = errors.New("orders don't take receipts")
)

type Receipt struct {
	ID          string    `json:"id" format:"uuid" gorm:"default:gen_random_uuid()"`
	RequestID   string    `json:"-"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"contentType"`
	SizeBytes   int32     `json:"sizeBytes"`
	UploadedAt  time.Time `json:"uploadedAt" gorm:"default:now()"`
	DriveFileID string    `json:"-"`
	PreviewURL  string    `json:"previewUrl,omitempty" gorm:"-" doc:"Google Drive's embeddable viewer. Absent when files are stored locally."`
}

func (Receipt) TableName() string { return "finance_receipts" }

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
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r, err := lockFinanceRequest(tx, requestID)
		if err != nil {
			return err
		}
		return r.checkAcceptsReceipt()
	})
}

// SaveDriveFolder keeps the folder another upload already saved, and returns the one kept.
func (s *Store) SaveDriveFolder(ctx context.Context, requestID, folderID string) (keptFolderID string, err error) {
	var request storedFinanceRequest
	updated := s.db.WithContext(ctx).Model(&request).Clauses(clause.Returning{Columns: []clause.Column{{Name: "drive_folder_id"}}}).
		Where("id = ?", requestID).Update("drive_folder_id", gorm.Expr("coalesce(drive_folder_id, ?)", folderID))
	if updated.Error != nil {
		return "", updated.Error
	}
	if updated.RowsAffected == 0 {
		return "", ErrNotFound
	}
	return *request.DriveFolderID, nil
}

func (s *Store) AddReceipt(ctx context.Context, n NewReceipt) (movedToReview bool, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r, err := lockFinanceRequest(tx, n.RequestID)
		if err != nil {
			return err
		}
		if err := r.checkAcceptsReceipt(); err != nil {
			return err
		}
		if err := tx.Create(&Receipt{
			RequestID: n.RequestID, Filename: n.Filename, ContentType: n.ContentType, SizeBytes: int32(n.SizeBytes), DriveFileID: n.DriveFileID,
		}).Error; err != nil {
			return err
		}
		if err := recordFinanceRequestEvent(tx, FinanceRequestEvent{
			RequestID: n.RequestID, Action: receiptAdded, Status: r.status, ActorID: n.UploaderID,
		}); err != nil {
			return err
		}
		if r.status != finance.MissingReceipt {
			return nil
		}
		movedToReview = true
		if err := setFinanceRequestStatus(tx, n.RequestID, finance.InReview); err != nil {
			return err
		}
		return recordFinanceRequestEvent(tx, FinanceRequestEvent{
			RequestID: n.RequestID, Action: statusChanged, Status: finance.InReview, ActorID: n.UploaderID,
		})
	})
	return movedToReview, err
}

func (s *Store) DeleteReceipt(ctx context.Context, requestID, receiptID, actorID string) (driveFileID string, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r, err := lockFinanceRequest(tx, requestID)
		if err != nil {
			return err
		}
		if !r.status.AwaitingReview() {
			return ErrNoLongerInReview
		}
		var receipt Receipt
		deleted := tx.Clauses(clause.Returning{Columns: []clause.Column{{Name: "drive_file_id"}}}).
			Where("id = ? AND request_id = ?", receiptID, requestID).Delete(&receipt)
		if deleted.Error != nil {
			return deleted.Error
		}
		if deleted.RowsAffected == 0 {
			return ErrNotFound
		}
		driveFileID = receipt.DriveFileID
		if err := recordFinanceRequestEvent(tx, FinanceRequestEvent{
			RequestID: requestID, Action: receiptRemoved, Status: r.status, ActorID: actorID,
		}); err != nil {
			return err
		}
		if r.receipts > 1 || r.status == finance.MissingReceipt {
			return nil
		}
		if err := setFinanceRequestStatus(tx, requestID, finance.MissingReceipt); err != nil {
			return err
		}
		return recordFinanceRequestEvent(tx, FinanceRequestEvent{
			RequestID: requestID, Action: statusChanged, Status: finance.MissingReceipt, ActorID: actorID,
		})
	})
	return driveFileID, err
}

func (s *Store) ReceiptFile(ctx context.Context, requestID, receiptID string) (contentType, driveFileID string, err error) {
	var receipt Receipt
	err = s.db.WithContext(ctx).Select("content_type", "drive_file_id").
		Take(&receipt, "id = ? AND request_id = ?", receiptID, requestID).Error
	return receipt.ContentType, receipt.DriveFileID, err
}
