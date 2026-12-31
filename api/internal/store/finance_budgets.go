package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/role"
)

var ErrBudgetCodeTaken = errors.New("another budget has this code")

const (
	budgetBranchLabel = `coalesce(budget_branches.name, 'All branches')`
	budgetTeamLabel   = `coalesce(b.team_name, CASE b.minimum_role
		WHEN 'member' THEN 'All teams' WHEN 'lead' THEN 'Leads' WHEN 'chief' THEN 'Chiefs'
		WHEN 'director' THEN 'Directors' ELSE 'Executive Directors' END)`
	budgetTables = `finance_budgets b LEFT JOIN branches budget_branches ON budget_branches.id = b.branch_id`
)

type BudgetCharger struct {
	MemberID           string
	CanChargeAnyBudget bool
}

// chargeableBudgetCondition takes the placeholders of a BudgetCharger's fields and of role.Ranked. Chiefs and directors
// can charge every team in their branch. A budget's team matches a team of that name from any semester.
func chargeableBudgetCondition(memberID, canChargeAnyBudget, rankedRoles string) string {
	rankOf := func(roleExpression string) string {
		return `array_position(` + rankedRoles + `::text[], ` + roleExpression + `)`
	}
	hasMinimumRole := rankOf(`member.role`) + ` >= ` + rankOf(`b.minimum_role`)
	isOnBudgetTeam := `(b.team_name IS NULL OR lower(b.team_name) = lower(teams.name))`
	canChargeEveryTeam := rankOf(`member.role`) + ` >= ` + rankOf(`'`+string(role.Chief)+`'`)
	budgetBranchAllowsMember := `(b.branch_id = member.branch AND (` + isOnBudgetTeam + ` OR ` + canChargeEveryTeam + `))`
	memberCanCharge := `EXISTS (
		SELECT 1 FROM users member LEFT JOIN teams ON teams.id = member.team_id
		WHERE member.id = ` + memberID + ` AND ` + hasMinimumRole + ` AND (b.branch_id IS NULL OR ` + budgetBranchAllowsMember + `))`
	return `(b.active AND (` + canChargeAnyBudget + `::boolean OR ` + memberCanCharge + `))`
}

type BudgetName struct {
	ID       string `json:"id" format:"uuid"`
	Code     string `json:"code"`
	Branch   string `json:"branch" doc:"The branch's name, or All branches."`
	Team     string `json:"team" doc:"The team's name, or who can charge it when it has no team, such as Chiefs."`
	LineItem string `json:"lineItem"`
}

type BudgetFields struct {
	Code           string    `json:"code" minLength:"1" maxLength:"40"`
	BranchID       *string   `json:"branchId" required:"true" nullable:"true" doc:"Only members of this branch can charge it. null: every branch can."`
	TeamName       *string   `json:"teamName" required:"true" nullable:"true" maxLength:"100" doc:"Below chief, only members of the branch's team with this name can charge it, whatever its semester. null: every team can."`
	MinimumRole    role.Role `json:"minimumRole" doc:"The lowest role that can charge it."`
	LineItem       string    `json:"lineItem" minLength:"1" maxLength:"100"`
	IndexCode      string    `json:"indexCode" minLength:"1" maxLength:"40" doc:"University index code printed on expense vouchers."`
	Active         bool      `json:"active" doc:"Inactive budgets can't be charged, but keep their requests."`
	AllocatedCents *int64    `json:"allocatedCents" required:"true" nullable:"true" minimum:"0" maximum:"10000000000" doc:"null: no allocation is tracked."`
}

type Budget struct {
	ID string `json:"id" format:"uuid"`
	BudgetFields
	Branch         string `json:"branch" doc:"The branch's name, or All branches."`
	Team           string `json:"team" doc:"The team's name, or who can charge it when it has no team, such as Chiefs."`
	CommittedCents int64  `json:"committedCents" doc:"Approved, ordered, arrived and paid requests."`
	PendingCents   int64  `json:"pendingCents" doc:"Requests still awaiting review."`
}

func (s *Store) ChargeableBudgets(ctx context.Context, charger BudgetCharger) ([]BudgetName, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT b.id, b.code, `+budgetBranchLabel+` AS branch_label, `+budgetTeamLabel+` AS team_label, b.line_item
		 FROM `+budgetTables+` WHERE `+chargeableBudgetCondition("$1", "$2", "$3")+`
		 ORDER BY branch_label, team_label, b.line_item, b.code`,
		charger.MemberID, charger.CanChargeAnyBudget, role.Ranked)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[BudgetName])
}

func (s *Store) ListBudgets(ctx context.Context) ([]Budget, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT b.id, b.code, b.branch_id, b.team_name, b.minimum_role, b.line_item, b.index_code, b.active, b.allocated_cents,
			`+budgetBranchLabel+` AS branch_label, `+budgetTeamLabel+` AS team_label,
			coalesce(sum(coalesce(r.final_cents, r.requested_cents)) FILTER (WHERE r.status = ANY($1)), 0)::bigint,
			coalesce(sum(coalesce(r.final_cents, r.requested_cents)) FILTER (WHERE r.status = ANY($2)), 0)::bigint
		 FROM `+budgetTables+`
		 LEFT JOIN finance_requests r ON r.budget_id = b.id
		 GROUP BY b.id, budget_branches.id ORDER BY b.active DESC, branch_label, team_label, b.line_item, b.code`,
		statusNames(finance.CommittedStatuses), statusNames(finance.AwaitingReviewStatuses))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Budget, error) {
		var b Budget
		return b, row.Scan(&b.ID, &b.Code, &b.BranchID, &b.TeamName, &b.MinimumRole, &b.LineItem, &b.IndexCode, &b.Active,
			&b.AllocatedCents, &b.Branch, &b.Team, &b.CommittedCents, &b.PendingCents)
	})
}

func (s *Store) CreateBudget(ctx context.Context, f BudgetFields) (id string, err error) {
	err = s.pool.QueryRow(ctx,
		`INSERT INTO finance_budgets (code, branch_id, team_name, minimum_role, line_item, index_code, active, allocated_cents)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		f.Code, f.BranchID, f.TeamName, f.MinimumRole, f.LineItem, f.IndexCode, f.Active, f.AllocatedCents).Scan(&id)
	return id, budgetSaveError(err)
}

func (s *Store) UpdateBudget(ctx context.Context, id string, f BudgetFields) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE finance_budgets SET code = $2, branch_id = $3, team_name = $4, minimum_role = $5, line_item = $6,
			index_code = $7, active = $8, allocated_cents = $9 WHERE id = $1`,
		id, f.Code, f.BranchID, f.TeamName, f.MinimumRole, f.LineItem, f.IndexCode, f.Active, f.AllocatedCents)
	return tag.RowsAffected() == 1, budgetSaveError(err)
}

func budgetSaveError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return ErrBudgetCodeTaken
	} else if ok && pgErr.ConstraintName == "finance_budgets_branch_known" {
		return ErrUnknownBranch
	}
	return err
}

type FinanceSettings struct {
	OrderNotice     string `json:"orderNotice" maxLength:"500" doc:"Shown to everyone requesting an order, such as when orders are placed."`
	BudgetCodeGuide string `json:"budgetCodeGuide" maxLength:"2000" doc:"Shown to finance beside the budgets: what the parts of a budget code and the index codes mean."`
}

func (s *Store) FinanceSettings(ctx context.Context) (FinanceSettings, error) {
	var f FinanceSettings
	err := s.pool.QueryRow(ctx, `SELECT order_notice, budget_code_guide FROM finance_settings`).Scan(&f.OrderNotice, &f.BudgetCodeGuide)
	return f, err
}

func (s *Store) SaveFinanceSettings(ctx context.Context, f FinanceSettings) error {
	_, err := s.pool.Exec(ctx, `UPDATE finance_settings SET order_notice = $1, budget_code_guide = $2`, f.OrderNotice, f.BudgetCodeGuide)
	return err
}

func statusNames(statuses []finance.Status) []string {
	names := make([]string, len(statuses))
	for i, status := range statuses {
		names[i] = string(status)
	}
	return names
}
