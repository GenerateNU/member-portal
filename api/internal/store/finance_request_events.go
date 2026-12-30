package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

type FinanceRequestEvent struct {
	ID         string         `json:"id" format:"uuid"`
	Action     string         `json:"action" enum:"status,archived,restored,edited,receipt_added,receipt_removed"`
	Status     finance.Status `json:"status"`
	FinalCents *int64         `json:"finalCents,omitempty"`
	Note       string         `json:"note,omitempty"`
	ActorName  *string        `json:"actorName,omitempty"`
	OccurredAt time.Time      `json:"occurredAt"`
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
	requestID  string
	action     string
	status     finance.Status
	finalCents *int64
	note       string
	actorID    string
}

func recordFinanceRequestEvent(ctx context.Context, tx pgx.Tx, event newFinanceRequestEvent) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO finance_request_events (request_id, action, status, final_cents, note, actor_id) VALUES ($1, $2, $3, $4, $5, $6)`,
		event.requestID, event.action, event.status, event.finalCents, event.note, event.actorID)
	return err
}
