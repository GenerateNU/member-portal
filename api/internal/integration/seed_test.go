//go:build integration

package integration

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/GenerateNU/member-portal/api/internal/config"
	"github.com/GenerateNU/member-portal/api/internal/devtools"
	"github.com/GenerateNU/member-portal/api/internal/server"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func TestSeedingDevelopmentDataTwiceAddsItOnce(t *testing.T) {
	seeded := openEmptyDatabase(t, "seeded")
	seededStore := store.New(seeded.Gorm)
	var devApp *fiber.App
	for range 2 {
		if err := seededStore.SeedTestUsers(t.Context()); err != nil {
			t.Fatal(err)
		}
		var err error
		if devApp, err = devtools.NewApp(t.Context(), seeded.Gorm, server.Deps{Config: config.Config{TestMode: true}, Store: seededStore}); err != nil {
			t.Fatal(err)
		}
		for tableAndCondition, want := range map[string]int{
			`users`:                           61,
			`teams`:                           6,
			`users WHERE team_id IS NOT NULL`: 38,
			`users WHERE nuid IS NULL AND full_name IS NULL`: 1,
			`users WHERE expires_at < now()`:                 2,
			`users WHERE role = 'executive_director'`:        2,
			`finance_requests`:                               2,
			`finance_request_events`:                         2,
			`finance_budgets WHERE active`:                   2,
			`capability_grants WHERE granted_by_kind <> 'system' OR granted_by IS NOT NULL`:                                                                                      0,
			`capability_grants g WHERE NOT EXISTS (SELECT 1 FROM capability_grant_events e WHERE (e.user_id, e.capability, e.modifier) = (g.user_id, g.capability, g.modifier))`: 0,
		} {
			var count int
			if err := seeded.Pool.QueryRow(t.Context(), `SELECT count(*) FROM `+tableAndCondition).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != want {
				t.Errorf("%d %s, want %d", count, tableAndCondition, want)
			}
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/finance/requests", nil)
	req.Header.Set("Authorization", "Bearer ada@generatenu.test")
	res, err := devApp.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Errorf("dev account listing its requests = %d, want 200", res.StatusCode)
	}
}
