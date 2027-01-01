// Package devtools lets TEST_MODE requests act as different accounts, for the frontend's Dev button.
//
// To remove it, delete this package, its block in cmd/api/main.go,
// frontend/src/devtools, and the DevTools lines in frontend/src/main.tsx.
package devtools

import (
	"context"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/portal"
	"github.com/GenerateNU/member-portal/api/internal/server"
)

const portalPath = "/api/dev/portal"

// NewApp is server.New with the test accounts seeded and available to sign in as.
func NewApp(ctx context.Context, pool *pgxpool.Pool, deps server.Deps) (*fiber.App, error) {
	if err := seedAccounts(ctx, pool); err != nil {
		return nil, fmt.Errorf("seeding dev accounts: %w", err)
	}
	if err := seedOrgChart(ctx, pool); err != nil {
		return nil, fmt.Errorf("seeding sample org chart: %w", err)
	}
	deps.Auth = authenticator{}
	// The real portal doesn't know these accounts, so the API asks itself for their profiles.
	deps.Portal = portal.NewClient("http://localhost:" + deps.Config.Port + portalPath)

	app, _ := server.New(deps)
	app.Get("/api/dev/accounts", listAccounts)
	app.Get(portalPath+"/users/me", portalProfile)
	return app, nil
}

// authenticator takes an account's email as the bearer token. Without one, the request is the usual dev user.
type authenticator struct{ auth.TestModeAuthenticator }

func (d authenticator) Authenticate(ctx context.Context, authorization string) (*auth.User, error) {
	email, ok := strings.CutPrefix(authorization, "Bearer ")
	if !ok || email == auth.TestModeUser.Email {
		return d.TestModeAuthenticator.Authenticate(ctx, authorization)
	}
	a, ok := findAccount(email)
	if !ok {
		return nil, auth.ErrInvalidToken
	}
	return &auth.User{SupabaseID: a.supabaseID, Email: a.email, Token: a.email}, nil
}

type accountSummary struct {
	Email       string `json:"email"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func listAccounts(c fiber.Ctx) error {
	out := []accountSummary{{auth.TestModeUser.Email, "Dev User", "Default, always access admin"}}
	for _, a := range accounts {
		out = append(out, accountSummary{a.email, a.name, a.description})
	}
	return c.JSON(out)
}

func portalProfile(c fiber.Ctx) error {
	a, ok := findAccount(strings.TrimPrefix(c.Get("Authorization"), "Bearer "))
	if !ok || a.nuid == "" {
		return c.SendStatus(fiber.StatusNotFound)
	}
	return c.JSON(portal.Profile{NUID: a.nuid, Email: a.email, FullName: a.name, Roles: []string{}})
}
