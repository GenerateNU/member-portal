package handlers

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/josh-torre/member-portal/api/internal/config"
	"github.com/josh-torre/member-portal/api/internal/store"
)

type Deps struct {
	Config config.Config
	Store  *store.Store
}

type handlers struct{ deps Deps }

func Register(api huma.API, deps Deps) {
	h := &handlers{deps: deps}
	h.registerSystem(api)
}
