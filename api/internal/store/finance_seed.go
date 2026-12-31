package store

import (
	"context"

	"github.com/GenerateNU/member-portal/api/internal/finance"
)

func (s *Store) seedTestFinanceRequests(ctx context.Context) error {
	var hasRequests bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM finance_requests)`).Scan(&hasRequests); err != nil || hasRequests {
		return err
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO finance_budgets (code, branch_id, team_name, minimum_role, line_item, index_code) VALUES
			('HW-CD-01', 'hardware', 'Cicada Health', 'member', 'Project Materials', '390255'),
			('SW-IF-02', 'software', 'Infra', 'member', 'Morale', '368429')
		 ON CONFLICT (code) DO NOTHING`,
	); err != nil {
		return err
	}
	var requesterID, materialsBudgetID, moraleBudgetID string
	if err := s.pool.QueryRow(ctx,
		`SELECT (SELECT id FROM users WHERE email = 'ada@generatenu.test'),
			(SELECT id FROM finance_budgets WHERE code = 'HW-CD-01'),
			(SELECT id FROM finance_budgets WHERE code = 'SW-IF-02')`,
	).Scan(&requesterID, &materialsBudgetID, &moraleBudgetID); err != nil {
		return err
	}
	productURL, vendor, unitCostCents, quantity := "https://www.adafruit.com/product/4062", "Adafruit", int64(1995), int32(2)
	if _, err := s.CreateFinanceRequest(ctx, NewFinanceRequest{
		Kind: finance.Order, RequesterID: requesterID, BudgetID: materialsBudgetID, Description: "Feather microcontroller boards",
		RequestedCents: unitCostCents * int64(quantity), ProductURL: &productURL, Vendor: &vendor, UnitCostCents: &unitCostCents, Quantity: &quantity,
	}, true); err != nil {
		return err
	}
	purchasedOn, address := finance.TodayInBoston(), "360 Huntington Ave, Boston, MA 02115"
	_, err := s.CreateFinanceRequest(ctx, NewFinanceRequest{
		Kind: finance.Reimbursement, RequesterID: requesterID, BudgetID: moraleBudgetID, Description: "Pizza for team dinner",
		RequestedCents: 6240, PurchasedOn: &purchasedOn, MailingAddress: &address,
	}, true)
	return err
}
