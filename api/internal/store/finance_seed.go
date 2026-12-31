package store

import (
	"context"

	"gorm.io/gorm/clause"

	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/role"
)

func (s *Store) seedTestFinanceRequests(ctx context.Context) error {
	db := s.db.WithContext(ctx)
	var requestCount int64
	if err := db.Model(&storedFinanceRequest{}).Count(&requestCount).Error; err != nil || requestCount > 0 {
		return err
	}
	hardware, cicadaHealth, software, infra := "hardware", "Cicada Health", "software", "Infra"
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&[]Budget{
		{BudgetFields: BudgetFields{
			Code: "HW-CD-01", BranchID: &hardware, TeamName: &cicadaHealth, MinimumRole: role.Member, LineItem: "Project Materials", IndexCode: "390255", Active: true,
		}},
		{BudgetFields: BudgetFields{
			Code: "SW-IF-02", BranchID: &software, TeamName: &infra, MinimumRole: role.Member, LineItem: "Morale", IndexCode: "368429", Active: true,
		}},
	}).Error; err != nil {
		return err
	}
	var (
		requester                     User
		materialsBudget, moraleBudget Budget
	)
	if err := db.Select("id").Take(&requester, "email = ?", "ada@generatenu.test").Error; err != nil {
		return err
	}
	if err := db.Select("id").Take(&materialsBudget, "code = ?", "HW-CD-01").Error; err != nil {
		return err
	}
	if err := db.Select("id").Take(&moraleBudget, "code = ?", "SW-IF-02").Error; err != nil {
		return err
	}
	productURL, vendor, unitCostCents, quantity := "https://www.adafruit.com/product/4062", "Adafruit", int64(1995), int32(2)
	if _, err := s.CreateFinanceRequest(ctx, NewFinanceRequest{
		Kind: finance.Order, RequesterID: requester.ID, BudgetID: materialsBudget.ID, Description: "Feather microcontroller boards",
		RequestedCents: unitCostCents * int64(quantity), ProductURL: &productURL, Vendor: &vendor, UnitCostCents: &unitCostCents, Quantity: &quantity,
	}, true); err != nil {
		return err
	}
	purchasedOn, address := finance.TodayInBoston(), "360 Huntington Ave, Boston, MA 02115"
	_, err := s.CreateFinanceRequest(ctx, NewFinanceRequest{
		Kind: finance.Reimbursement, RequesterID: requester.ID, BudgetID: moraleBudget.ID, Description: "Pizza for team dinner",
		RequestedCents: 6240, PurchasedOn: &purchasedOn, MailingAddress: &address,
	}, true)
	return err
}
