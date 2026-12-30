package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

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

func setFinanceRequestStatus(ctx context.Context, tx pgx.Tx, id string, status finance.Status) error {
	_, err := tx.Exec(ctx, `UPDATE finance_requests SET status = $2 WHERE id = $1`, id, status)
	return err
}

type FinanceReview struct {
	Status     finance.Status
	FinalCents *int64
	Note       string
	ReviewerID string

	LastSeenEventID string
}

func (s *Store) ReviewFinanceRequest(ctx context.Context, id string, review FinanceReview) error {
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

func (s *Store) CancelFinanceRequest(ctx context.Context, id, requesterID string) error {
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

func (s *Store) SetFinanceRequestArchived(ctx context.Context, id string, archived bool, actorID string) error {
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
