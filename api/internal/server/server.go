package server

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humafiber"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/config"
	"github.com/GenerateNU/member-portal/api/internal/portal"
	"github.com/GenerateNU/member-portal/api/internal/server/handlers"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/slack"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

type Deps struct {
	Config       config.Config
	Store        *store.Store
	Auth         auth.Authenticator
	Portal       *portal.Client
	Slack        *slack.Client
	ReceiptFiles handlers.ReceiptFiles
}

func New(deps Deps) (*fiber.App, huma.API) {
	app := fiber.New(fiber.Config{AppName: Title, BodyLimit: handlers.MaxReceiptUploadBytes})
	app.Use(recover.New())
	app.Use(logger.New())

	api := humafiber.New(app, openAPIConfig())
	capabilityLookup := capability.NewCapabilityLookup(deps.Store, deps.Config.AlwaysAdminEmails)
	api.UseMiddleware(middleware.Auth(api, deps.Auth, deps.Store, capabilityLookup))
	handlers.Register(api, handlers.Deps{
		Config:           deps.Config,
		Store:            deps.Store,
		Portal:           deps.Portal,
		Slack:            deps.Slack,
		ReceiptFiles:     deps.ReceiptFiles,
		CapabilityLookup: capabilityLookup,
	})
	return app, api
}
