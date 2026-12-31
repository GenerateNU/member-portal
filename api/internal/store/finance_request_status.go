package store

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

var (
	ErrStatusNotAllowed  = errors.New("this kind of request can't have that status")
	ErrRequestCancelled  = errors.New("the requester cancelled this request")
	ErrReceiptRequired   = errors.New("this request has no receipt yet")
	ErrNoLongerInReview  = errors.New("this request is no longer awaiting review")
	ErrRequestArchived   = errors.New("this request is archived: restore it first")
	ErrRequestUnfinished = errors.New("only finished requests can be archived")
	ErrRequestChanged    = errors.New("this request changed since you opened it: check the changes and review it again")
)

func setFinanceRequestStatus(tx *gorm.DB, id string, status finance.Status) error {
	return financeRequestByID(tx, id).Update("status", status).Error
}

type FinanceReview struct {
	Status     finance.Status
	FinalCents *int64
	Note       string
	ReviewerID string

	LastSeenEventID string
}

func (s *Store) ReviewFinanceRequest(ctx context.Context, id string, review FinanceReview) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r, err := lockFinanceRequest(tx, id)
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
		if err := financeRequestByID(tx, id).Updates(map[string]any{"status": review.Status, "final_cents": review.FinalCents}).Error; err != nil {
			return err
		}
		return recordFinanceRequestEvent(tx, FinanceRequestEvent{
			RequestID: id, Action: statusChanged, Status: review.Status, FinalCents: review.FinalCents, Note: review.Note, ActorID: review.ReviewerID,
		})
	})
}

func (s *Store) CancelFinanceRequest(ctx context.Context, id, requesterID string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r, err := lockFinanceRequest(tx, id)
		if err != nil {
			return err
		}
		if !r.status.AwaitingReview() {
			return ErrNoLongerInReview
		}
		if err := setFinanceRequestStatus(tx, id, finance.Cancelled); err != nil {
			return err
		}
		return recordFinanceRequestEvent(tx, FinanceRequestEvent{
			RequestID: id, Action: statusChanged, Status: finance.Cancelled, ActorID: requesterID,
		})
	})
}

func (s *Store) SetFinanceRequestArchived(ctx context.Context, id string, archived bool, actorID string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		r, err := lockFinanceRequest(tx, id)
		switch {
		case err != nil:
			return err
		case r.archived == archived:
			return nil
		case archived && !r.status.Finished():
			return ErrRequestUnfinished
		}
		action, archivedAt := requestRestored, gorm.Expr("NULL")
		if archived {
			action, archivedAt = requestArchived, gorm.Expr("now()")
		}
		if err := financeRequestByID(tx, id).Update("archived_at", archivedAt).Error; err != nil {
			return err
		}
		return recordFinanceRequestEvent(tx, FinanceRequestEvent{
			RequestID: id, Action: action, Status: r.status, ActorID: actorID,
		})
	})
}
