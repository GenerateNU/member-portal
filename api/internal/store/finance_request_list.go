package store

import (
	"context"
	"strings"

	"gorm.io/gorm"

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

const searchedRequestText = `concat_ws(' ', r.description, r.vendor, b.code, ` + budgetTeamLabel + `,
	users.preferred_name, users.full_name, users.email)`

func (s *Store) financeRequestsMatchingFilters(ctx context.Context, p ListFinanceRequestsParams) *gorm.DB {
	query := financeRequestsWithBudgets(s.db.WithContext(ctx))
	if p.RequesterID != nil {
		query = query.Where("r.requester_id = ?", *p.RequesterID)
	}
	if p.Kind != "" {
		query = query.Where("r.kind = ?", p.Kind)
	}
	if len(p.Statuses) > 0 {
		query = query.Where("r.status IN ?", p.Statuses)
	}
	if p.Branch != "" {
		query = query.Where(budgetBranchLabel+" = ?", p.Branch)
	}
	if search := strings.TrimSpace(p.Search); search != "" {
		query = query.Where(searchedRequestText+" ILIKE ?", "%"+escapeLike(search)+"%")
	}
	switch p.Archived {
	case IncludeArchived:
	case OnlyArchived:
		query = query.Where("r.archived_at IS NOT NULL")
	default:
		query = query.Where("r.archived_at IS NULL")
	}
	return query
}

const maxCountedFinanceRequests = 99

func (s *Store) CountFinanceRequests(ctx context.Context, p ListFinanceRequestsParams) (count int, more bool, err error) {
	var counted int64
	err = s.db.WithContext(ctx).
		Table("(?) AS counted", s.financeRequestsMatchingFilters(ctx, p).Select("1").Limit(maxCountedFinanceRequests+1)).
		Count(&counted).Error
	return min(int(counted), maxCountedFinanceRequests), counted > maxCountedFinanceRequests, err
}

func (s *Store) ListFinanceRequests(ctx context.Context, p ListFinanceRequestsParams) (requests []FinanceRequest, more bool, err error) {
	query := s.financeRequestsMatchingFilters(ctx, p).Select(financeRequestColumns).Order("r.sequence_number DESC")
	if p.Before != 0 {
		query = query.Where("r.sequence_number < ?", p.Before)
	}
	if p.Limit > 0 {
		query = query.Limit(p.Limit + 1)
	}
	if err := query.Find(&requests).Error; err != nil {
		return nil, false, err
	}
	if p.Limit > 0 {
		requests, more = splitPage(requests, p.Limit)
	}
	return requests, more, nil
}
