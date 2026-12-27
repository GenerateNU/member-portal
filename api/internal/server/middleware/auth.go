package middleware

import (
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func Auth(api huma.API, authn auth.Authenticator, st *store.Store, capabilityLookup *capability.CapabilityLookup) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		op := ctx.Operation()
		if !requiresAuth(op) {
			next(ctx)
			return
		}
		if authn == nil || st == nil {
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "authentication is not configured")
			return
		}
		user, err := authn.Authenticate(ctx.Context(), ctx.Header("Authorization"))
		if err != nil {
			ctx.SetHeader("WWW-Authenticate", `Bearer realm="api"`)
			_ = huma.WriteErr(api, ctx, http.StatusUnauthorized, "authentication required")
			return
		}
		if user.ID, err = st.EnsureUser(ctx.Context(), user.SupabaseID, user.Email); err != nil {
			slog.ErrorContext(ctx.Context(), "ensuring user row", "err", err)
			_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "could not load your account")
			return
		}

		ctxWithUser := auth.WithUser(ctx.Context(), user)
		if reqs, ok := capabilityRequirements(op); ok {
			set, err := capabilityLookup.CapabilitiesOf(ctx.Context(), user)
			if err != nil {
				slog.ErrorContext(ctx.Context(), "loading capabilities", "err", err)
				_ = huma.WriteErr(api, ctx, http.StatusInternalServerError, "could not load your capabilities")
				return
			}
			if !set.HasAny(reqs...) {
				message, details := MissingCapability("", reqs...)
				_ = huma.WriteErr(api, ctx, http.StatusForbidden, message, details...)
				return
			}
			ctxWithUser = capability.WithCallerCapabilities(ctxWithUser, set)
		}
		next(huma.WithContext(ctx, ctxWithUser))
	}
}
