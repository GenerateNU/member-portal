package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

var ErrBudgetCodeTaken = errors.New("another budget has this code")

type BudgetName struct {
	ID       int64  `json:"id"`
	Code     string `json:"code"`
	Branch   string `json:"branch"`
	Team     string `json:"team"`
	LineItem string `json:"lineItem"`
}

type BudgetFields struct {
	Code           string `json:"code" minLength:"1" maxLength:"40"`
	Branch         string `json:"branch" minLength:"1" maxLength:"100"`
	Team           string `json:"team" minLength:"1" maxLength:"100"`
	LineItem       string `json:"lineItem" minLength:"1" maxLength:"100"`
	IndexCode      string `json:"indexCode" minLength:"1" maxLength:"40" doc:"University index code printed on expense vouchers."`
	Restricted     bool   `json:"restricted" doc:"Only finance and members with use_restricted_budgets can charge it."`
	Active         bool   `json:"active" doc:"Inactive budgets can't be charged, but keep their requests."`
	AllocatedCents *int64 `json:"allocatedCents" required:"true" nullable:"true" minimum:"0" maximum:"10000000000" doc:"null: no allocation is tracked."`
}

type Budget struct {
	ID int64 `json:"id"`
	BudgetFields
	CommittedCents int64 `json:"committedCents" doc:"Approved, ordered, arrived and paid requests since spendingSince."`
	PendingCents   int64 `json:"pendingCents" doc:"Requests still awaiting review since spendingSince."`
}

func (s *Store) ChargeableBudgets(ctx context.Context, includeRestricted bool) ([]BudgetName, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, code, branch, team, line_item FROM finance_budgets
		 WHERE active AND ($1 OR NOT restricted) ORDER BY branch, team, line_item, code`, includeRestricted)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[BudgetName])
}

func (s *Store) ListBudgets(ctx context.Context) ([]Budget, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT b.id, b.code, b.branch, b.team, b.line_item, b.index_code, b.restricted, b.active, b.allocated_cents,
			coalesce(sum(coalesce(r.final_cents, r.requested_cents)) FILTER (WHERE r.status = ANY($1)), 0)::bigint,
			coalesce(sum(coalesce(r.final_cents, r.requested_cents)) FILTER (WHERE r.status = ANY($2)), 0)::bigint
		 FROM finance_budgets b
		 CROSS JOIN finance_settings settings
		 LEFT JOIN finance_requests r ON r.budget_id = b.id
			AND r.created_at >= settings.spending_since::timestamp AT TIME ZONE 'America/New_York'
		 GROUP BY b.id ORDER BY b.active DESC, b.branch, b.team, b.line_item, b.code`,
		statusNames(finance.CommittedStatuses), statusNames(finance.AwaitingReviewStatuses))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Budget, error) {
		var b Budget
		return b, row.Scan(&b.ID, &b.Code, &b.Branch, &b.Team, &b.LineItem, &b.IndexCode, &b.Restricted, &b.Active,
			&b.AllocatedCents, &b.CommittedCents, &b.PendingCents)
	})
}

func (s *Store) CreateBudget(ctx context.Context, f BudgetFields) (id int64, err error) {
	err = s.pool.QueryRow(ctx,
		`INSERT INTO finance_budgets (code, branch, team, line_item, index_code, restricted, active, allocated_cents)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		f.Code, f.Branch, f.Team, f.LineItem, f.IndexCode, f.Restricted, f.Active, f.AllocatedCents).Scan(&id)
	return id, budgetCodeError(err)
}

func (s *Store) UpdateBudget(ctx context.Context, id int64, f BudgetFields) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE finance_budgets SET code = $2, branch = $3, team = $4, line_item = $5, index_code = $6,
			restricted = $7, active = $8, allocated_cents = $9 WHERE id = $1`,
		id, f.Code, f.Branch, f.Team, f.LineItem, f.IndexCode, f.Restricted, f.Active, f.AllocatedCents)
	return tag.RowsAffected() == 1, budgetCodeError(err)
}

func budgetCodeError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return ErrBudgetCodeTaken
	}
	return err
}

type FinanceSettings struct {
	OrderNotice       string `json:"orderNotice" maxLength:"500" doc:"Shown to everyone requesting an order, such as when orders are placed."`
	VoucherSupervisor string `json:"voucherSupervisor" maxLength:"200" doc:"Printed on expense vouchers."`
	SpendingSince     string `json:"spendingSince" format:"date" doc:"Budget totals count requests submitted from this date on."`
}

func (s *Store) FinanceSettings(ctx context.Context) (FinanceSettings, error) {
	var f FinanceSettings
	err := s.pool.QueryRow(ctx, `SELECT order_notice, voucher_supervisor, spending_since::text FROM finance_settings`).
		Scan(&f.OrderNotice, &f.VoucherSupervisor, &f.SpendingSince)
	return f, err
}

func (s *Store) SaveFinanceSettings(ctx context.Context, f FinanceSettings) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE finance_settings SET order_notice = $1, voucher_supervisor = $2, spending_since = $3::text::date`,
		f.OrderNotice, f.VoucherSupervisor, f.SpendingSince)
	return err
}

func statusNames(statuses []finance.Status) []string {
	names := make([]string, len(statuses))
	for i, status := range statuses {
		names[i] = string(status)
	}
	return names
}
