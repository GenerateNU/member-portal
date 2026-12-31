package store

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

type ArchivedFilter string

const (
	HideArchived    ArchivedFilter = "hide"
	OnlyArchived    ArchivedFilter = "only"
	IncludeArchived ArchivedFilter = "include"
)

type ListFinanceRequestsParams struct {
	RequesterID *string
	Kind        finance.Kind
	Statuses    []finance.Status
	Branch      string
	Search      string
	Archived    ArchivedFilter
	Before      int64
	Limit       int
}

const (
	searchedRequestText = `concat_ws(' ', r.description, r.vendor, b.code, ` + budgetTeamLabel + `,
		users.preferred_name, users.full_name, users.email)`

	matchesRequester = `($1::uuid IS NULL OR r.requester_id = $1)`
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
			AND ($7 = 0 OR r.sequence_number < $7)
		 ORDER BY r.sequence_number DESC LIMIT $8`,
		append(p.filterArgs(), p.Before, limit)...)
	if err != nil {
		return nil, false, err
	}
	requests, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (FinanceRequest, error) {
		var r FinanceRequest
		err := row.Scan(r.scanTargets()...)
		return r, err
	})
	if err == nil && p.Limit > 0 {
		requests, more = splitPage(requests, p.Limit)
	}
	return requests, more, err
}
