package server

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humafiber"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/josh-torre/member-portal/api/internal/config"
	"github.com/josh-torre/member-portal/api/internal/server/handlers"
	"github.com/josh-torre/member-portal/api/internal/store"
)

type Deps struct {
	Config config.Config
	Store  *store.Store
}

func New(deps Deps) (*fiber.App, huma.API) {
	app := fiber.New(fiber.Config{AppName: Title})
	app.Use(recover.New())
	app.Use(logger.New())

	api := humafiber.New(app, openAPIConfig())
	handlers.Register(api, handlers.Deps{
		Config: deps.Config,
		Store:  deps.Store,
	})
	return app, api
}
