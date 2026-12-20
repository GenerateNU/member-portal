package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humafiber"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/josh-torre/member-portal/api/internal/access"
	"github.com/josh-torre/member-portal/api/internal/auth"
	"github.com/josh-torre/member-portal/api/internal/config"
	"github.com/josh-torre/member-portal/api/internal/portal"
	"github.com/josh-torre/member-portal/api/internal/store"
)

const (
	Title   = "Member Portal API"
	Version = "0.1.0"

	bearerAuth = "bearer"
)

type Deps struct {
	Config config.Config
	Store  *store.Store
	Auth   auth.Authenticator
	Portal *portal.Client
}

func New(deps Deps) (*fiber.App, huma.API) {
	app := fiber.New(fiber.Config{AppName: Title})
	app.Use(recover.New())
	app.Use(logger.New())

	cfg := huma.DefaultConfig(Title, Version)
	cfg.Info.Description = "Backend for the Generate member portal. Sign in with your portal.generatenu.com account."
	cfg.OpenAPIPath = "/api/openapi"
	cfg.DocsPath = "/api/docs"
	cfg.SchemasPath = "/api/schemas"
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		bearerAuth: {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
			Description:  "Supabase access token from signing in with a portal.generatenu.com account.",
		},
	}

	api := humafiber.New(app, cfg)
	h := &handlers{deps: deps}
	api.UseMiddleware(h.authMiddleware(api))
	h.register(api)
	return app, api
}

func (h *handlers) authMiddleware(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		op := ctx.Operation()
		if !requiresAuth(op) {
			next(ctx)
			return
		}
		if h.deps.Auth == nil || h.deps.Store == nil {
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "authentication is not configured")
			return
		}
		user, err := h.deps.Auth.Authenticate(ctx.Context(), ctx.Header("Authorization"))
		if err != nil {
			ctx.SetHeader("WWW-Authenticate", `Bearer realm="api"`)
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "authentication required")
			return
		}
		if user.ID, err = h.deps.Store.EnsureUser(ctx.Context(), user.SupabaseID, user.Email); err != nil {
			slog.ErrorContext(ctx.Context(), "ensuring user row", "err", err)
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "could not load your account")
			return
		}

		ctxWithUser := auth.WithUser(ctx.Context(), user)
		if reqs, ok := op.Metadata[capabilityKey].([]access.Requirement); ok {
			set, err := h.capabilities(ctx.Context(), user)
			if err != nil {
				slog.ErrorContext(ctx.Context(), "loading capabilities", "err", err)
				_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "could not load your capabilities")
				return
			}
			if !set.HasAny(reqs...) {
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, "you need "+describe(reqs))
				return
			}
			ctxWithUser = context.WithValue(ctxWithUser, setKey{}, set)
		}
		next(huma.WithContext(ctx, ctxWithUser))
	}
}

type setKey struct{}

func (h *handlers) callerCapabilities(ctx context.Context) (access.Set, error) {
	if set, ok := ctx.Value(setKey{}).(access.Set); ok {
		return set, nil
	}
	u, _ := auth.FromContext(ctx)
	return h.capabilities(ctx, u)
}

func (h *handlers) capabilities(ctx context.Context, u *auth.User) (access.Set, error) {
	grants, expired, err := h.deps.Store.Grants(ctx, u.ID)
	if err != nil {
		return access.Set{}, err
	}
	return h.resolve(grants, expired, u.Email, u.TestUser), nil
}

func (h *handlers) resolve(grants []access.Grant, expired bool, email string, testUser bool) access.Set {
	var set access.Set
	if !expired || testUser {
		set = access.Resolve(grants)
	}
	if testUser || slices.Contains(h.deps.Config.BootstrapAdmins, strings.ToLower(email)) {
		set = set.With(access.AccessAdmin)
	}
	return set
}

func requiresAuth(op *huma.Operation) bool {
	for _, req := range op.Security {
		if _, ok := req[bearerAuth]; ok {
			return true
		}
	}
	return false
}

var secured = []map[string][]string{{bearerAuth: {}}}

func withAuth(op huma.Operation) huma.Operation {
	op.Security = secured
	op.Errors = appendUnique(op.Errors, http.StatusUnauthorized)
	return op
}

const capabilityKey = "capability"

func withCapability(op huma.Operation, r access.Requirement) huma.Operation {
	return withAnyCapability(op, r)
}

func withAnyCapability(op huma.Operation, reqs ...access.Requirement) huma.Operation {
	for _, r := range reqs {
		if p := r.Permission(); !access.Valid(p.Capability, p.Modifier) {
			panic(fmt.Sprintf("withCapability: %q/%q is not in the catalog", p.Capability, p.Modifier))
		}
	}
	op = withAuth(op)
	if op.Metadata == nil {
		op.Metadata = map[string]any{}
	}
	op.Metadata[capabilityKey] = reqs
	op.Description = strings.TrimSpace(op.Description + "\n\nRequires " + describe(reqs) + ".")
	op.Errors = appendUnique(op.Errors, http.StatusForbidden)
	return op
}

func (h *handlers) requireCapability(ctx context.Context, r access.Requirement) error {
	return h.requireAnyCapability(ctx, r)
}

func (h *handlers) requireAnyCapability(ctx context.Context, reqs ...access.Requirement) error {
	set, err := h.callerCapabilities(ctx)
	if err != nil {
		return err
	}
	if !set.HasAny(reqs...) {
		return huma.Error403Forbidden("you need " + describe(reqs))
	}
	return nil
}

func describe(reqs []access.Requirement) string {
	parts := make([]string, len(reqs))
	for i, r := range reqs {
		parts[i] = r.Permission().String()
	}
	return strings.Join(parts, " or ")
}

func appendUnique(codes []int, code int) []int {
	if slices.Contains(codes, code) {
		return codes
	}
	return append(codes, code)
}
