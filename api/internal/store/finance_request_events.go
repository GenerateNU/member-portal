package store

import (
	"time"

	"gorm.io/gorm"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

type FinanceRequestEvent struct {
	ID         string         `json:"id" format:"uuid" gorm:"default:gen_random_uuid()"`
	RequestID  string         `json:"-"`
	Action     string         `json:"action" enum:"status,archived,restored,edited,receipt_added,receipt_removed"`
	Status     finance.Status `json:"status"`
	FinalCents *int64         `json:"finalCents,omitempty"`
	Note       string         `json:"note,omitempty"`
	ActorName  *string        `json:"actorName,omitempty" gorm:"->"`
	ActorID    string         `json:"-"`
	OccurredAt time.Time      `json:"occurredAt" gorm:"default:now()"`
}

const (
	statusChanged   = "status"
	requestArchived = "archived"
	requestRestored = "restored"
	requestEdited   = "edited"
	receiptAdded    = "receipt_added"
	receiptRemoved  = "receipt_removed"
)

func recordFinanceRequestEvent(tx *gorm.DB, event FinanceRequestEvent) error {
	return tx.Create(&event).Error
}
