package store

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

type lockedFinanceRequest struct {
	kind     finance.Kind
	status   finance.Status
	archived bool
	receipts int64

	lastEventID string
}

func lockFinanceRequest(tx *gorm.DB, id string) (lockedFinanceRequest, error) {
	var request storedFinanceRequest
	if err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).Select("kind", "status", "archived_at").
		Take(&request, "id = ?", id).Error; err != nil {
		return lockedFinanceRequest{}, err
	}
	locked := lockedFinanceRequest{kind: request.Kind, status: request.Status, archived: request.ArchivedAt != nil}
	// Separate statements, so they see receipts and events committed while waiting for the lock.
	if err := tx.Model(&Receipt{}).Where("request_id = ?", id).Count(&locked.receipts).Error; err != nil {
		return locked, err
	}
	var lastEvent FinanceRequestEvent
	err := tx.Select("id").Where("request_id = ?", id).Order("sequence_number DESC").Limit(1).Find(&lastEvent).Error
	locked.lastEventID = lastEvent.ID
	return locked, err
}
