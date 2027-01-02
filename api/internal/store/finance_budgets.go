package store

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/role"
)

var ErrBudgetCodeTaken = errors.New("another budget has this code")

const (
	budgetBranchLabel = `coalesce(budget_branches.name, 'All branches')`
	budgetTeamLabel   = `coalesce(b.team_name, CASE b.minimum_role
		WHEN 'member' THEN 'All teams' WHEN 'lead' THEN 'Leads' WHEN 'chief' THEN 'Chiefs'
		WHEN 'director' THEN 'Directors' ELSE 'Executive Directors' END)`
	joinBudgetBranches = `LEFT JOIN branches budget_branches ON budget_branches.id = b.branch_id`
)

type BudgetCharger struct {
	MemberID           string
	CanChargeAnyBudget bool
}

// chargeableBudgetCondition applies to the finance_budgets row named b. Chiefs and directors can charge every team in
// their branch. A budget's team matches a team of that name from any semester.
func chargeableBudgetCondition(charger BudgetCharger) clause.Expr {
	if charger.CanChargeAnyBudget {
		return gorm.Expr("b.active")
	}
	rankOf := func(roleExpression string) string {
		return `array_position(` + textArraySQL(role.Ranked) + `, ` + roleExpression + `)`
	}
	hasMinimumRole := rankOf(`member.role`) + ` >= ` + rankOf(`b.minimum_role`)
	isOnBudgetTeam := `(b.team_name IS NULL OR lower(b.team_name) = lower(teams.name))`
	canChargeEveryTeam := rankOf(`member.role`) + ` >= ` + rankOf(`'`+string(role.Chief)+`'`)
	budgetBranchAllowsMember := `(b.branch_id = member.branch AND (` + isOnBudgetTeam + ` OR ` + canChargeEveryTeam + `))`
	return gorm.Expr(`(b.active AND EXISTS (
		SELECT 1 FROM users member LEFT JOIN teams ON teams.id = member.team_id
		WHERE member.id = ? AND `+hasMinimumRole+` AND (b.branch_id IS NULL OR `+budgetBranchAllowsMember+`)))`, charger.MemberID)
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
	ID string `json:"id" format:"uuid" gorm:"default:gen_random_uuid()"`
	BudgetFields
	Branch         string `json:"branch" gorm:"->" doc:"The branch's name, or All branches."`
	Team           string `json:"team" gorm:"->" doc:"The team's name, or who can charge it when it has no team, such as Chiefs."`
	CommittedCents int64  `json:"committedCents" gorm:"->" doc:"Approved, ordered, arrived and paid requests."`
	PendingCents   int64  `json:"pendingCents" gorm:"->" doc:"Requests still awaiting review."`
}

func (Budget) TableName() string { return "finance_budgets" }

func (s *Store) ChargeableBudgets(ctx context.Context, charger BudgetCharger) (budgets []BudgetName, err error) {
	err = s.db.WithContext(ctx).Table("finance_budgets b").Joins(joinBudgetBranches).
		Select("b.id, b.code, " + budgetBranchLabel + " AS branch, " + budgetTeamLabel + " AS team, b.line_item").
		Where(chargeableBudgetCondition(charger)).
		Order("branch, team, b.line_item, b.code").
		Find(&budgets).Error
	return budgets, err
}

func (s *Store) ListBudgets(ctx context.Context) (budgets []Budget, err error) {
	const totalWithStatuses = "coalesce(sum(coalesce(r.final_cents, r.requested_cents)) FILTER (WHERE r.status IN ?), 0)::bigint"
	err = s.db.WithContext(ctx).Table("finance_budgets b").Joins(joinBudgetBranches).
		Joins("LEFT JOIN finance_requests r ON r.budget_id = b.id").
		Select("b.*, "+budgetBranchLabel+" AS branch, "+budgetTeamLabel+" AS team, "+
			totalWithStatuses+" AS committed_cents, "+totalWithStatuses+" AS pending_cents",
			finance.CommittedStatuses, finance.AwaitingReviewStatuses).
		Group("b.id, budget_branches.id").
		Order("b.active DESC, branch, team, b.line_item, b.code").
		Find(&budgets).Error
	return budgets, err
}

func (s *Store) CreateBudget(ctx context.Context, f BudgetFields) (id string, err error) {
	budget := Budget{BudgetFields: f}
	err = s.db.WithContext(ctx).Create(&budget).Error
	return budget.ID, budgetSaveError(err)
}

func (s *Store) UpdateBudget(ctx context.Context, id string, f BudgetFields) (bool, error) {
	// Without Select, GORM would skip false and nil fields.
	found, err := changedOneRow(s.db.WithContext(ctx).Model(&Budget{}).Where("id = ?", id).
		Select("code", "branch_id", "team_name", "minimum_role", "line_item", "index_code", "active", "allocated_cents").
		Updates(Budget{BudgetFields: f}))
	return found, budgetSaveError(err)
}

func budgetSaveError(err error) error {
	switch {
	case isUniqueViolation(err):
		return ErrBudgetCodeTaken
	case violatesConstraint(err, "finance_budgets_branch_known"):
		return ErrUnknownBranch
	}
	return err
}

type FinanceSettings struct {
	OrderNotice     string `json:"orderNotice" maxLength:"500" doc:"Shown to everyone requesting an order, such as when orders are placed."`
	BudgetCodeGuide string `json:"budgetCodeGuide" maxLength:"2000" doc:"Shown to finance beside the budgets: what the parts of a budget code and the index codes mean."`
}

func (FinanceSettings) TableName() string { return "finance_settings" }

func (s *Store) FinanceSettings(ctx context.Context) (settings FinanceSettings, err error) {
	err = s.db.WithContext(ctx).Take(&settings).Error
	return settings, err
}

func (s *Store) SaveFinanceSettings(ctx context.Context, f FinanceSettings) error {
	return s.db.WithContext(ctx).Model(&FinanceSettings{}).Where("id = true").
		Updates(map[string]any{"order_notice": f.OrderNotice, "budget_code_guide": f.BudgetCodeGuide}).Error
}
