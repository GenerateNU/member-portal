package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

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
