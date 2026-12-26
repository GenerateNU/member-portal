package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/branch"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/portal"
	"github.com/GenerateNU/member-portal/api/internal/role"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func (h *handlers) registerMe(api huma.API) {
	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID: "get-me",
		Method:      http.MethodGet,
		Path:        "/api/me",
		Summary:     "The signed-in user and their portal profile",
		Tags:        []string{"Auth"},
	}), h.me)

	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID:   "set-preferred-name",
		Method:        http.MethodPut,
		Path:          "/api/me/preferred-name",
		Summary:       "Set your preferred name",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusNoContent,
	}), h.setPreferredName)
}

type CurrentUser struct {
	ID            int64             `json:"id" doc:"This app's user id."`
	SupabaseID    string            `json:"supabaseId"`
	Email         string            `json:"email"`
	PreferredName string            `json:"preferredName,omitempty" doc:"Set by the user in this app."`
	Role          role.Role         `json:"role"`
	Branch        *branch.Branch    `json:"branch,omitempty" doc:"Absent until someone sets it."`
	Team          *store.Team       `json:"team,omitempty" doc:"Absent when the user is not on a team."`
	ExpiresAt     *time.Time        `json:"expiresAt,omitempty" doc:"When the account stops holding capabilities. Absent if it never expires."`
	Expired       bool              `json:"expired"`
	TestUser      bool              `json:"testUser" doc:"True when TEST_MODE is on and this is the built-in dev user."`
	Capabilities  []capability.Held `json:"capabilities" nullable:"false" doc:"What the user may do: their grants plus defaults, or nothing once the account has expired. A modifier is listed only while its capability is held."`
	Profile       *portal.Profile   `json:"profile,omitempty" doc:"The user's portal profile, from the portal's GET /users/me. Absent if they have not created one."`
}

type MeOutput struct{ Body CurrentUser }

var testProfile = portal.Profile{
	NUID:     "000000000",
	Email:    auth.TestModeUser.Email,
	FullName: "Dev User",
	Roles:    []string{"admin"},
}

func (h *handlers) me(ctx context.Context, _ *struct{}) (*MeOutput, error) {
	u, _ := auth.UserFromContext(ctx)
	out := CurrentUser{ID: u.ID, SupabaseID: u.SupabaseID, Email: u.Email, TestUser: u.IsTestUser}

	switch {
	case u.IsTestUser:
		p := testProfile
		out.Profile = &p
	case h.deps.Portal != nil:
		p, err := h.deps.Portal.ProfileForToken(ctx, u.Token)
		switch {
		case err == nil:
			out.Profile = p
		case errors.Is(err, portal.ErrNoProfile):
		default:
			slog.WarnContext(ctx, "fetching portal profile", "err", err)
			return nil, huma.Error502BadGateway("could not reach the Generate portal")
		}
	}

	if out.Profile != nil {
		err := h.deps.Store.SavePortalProfile(ctx, u.ID, out.Profile.NUID, out.Profile.FullName)
		if errors.Is(err, store.ErrNUIDTaken) {
			// Two accounts claiming one NUID needs a person to sort out; don't block sign-in over it.
			slog.WarnContext(ctx, "portal NUID already belongs to another user", "user", u.ID)
		} else if err != nil {
			return nil, err
		}
	}

	row, err := h.userByID(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	if row.PreferredName != nil {
		out.PreferredName = *row.PreferredName
	}
	out.Role, out.Branch, out.Team = row.Role, row.Branch, row.Team
	out.ExpiresAt, out.Expired = row.ExpiresAt, row.Expired && !u.IsTestUser

	set, err := h.deps.CapabilityLookup.CapabilitiesOf(ctx, u)
	if err != nil {
		return nil, err
	}
	out.Capabilities = set.Held()
	return &MeOutput{Body: out}, nil
}

type PreferredNameInput struct {
	Body struct {
		PreferredName string `json:"preferredName" maxLength:"100" doc:"Empty to clear it."`
	}
}

func (h *handlers) setPreferredName(ctx context.Context, in *PreferredNameInput) (*struct{}, error) {
	u, _ := auth.UserFromContext(ctx)
	return nil, h.deps.Store.SetPreferredName(ctx, u.ID, strings.TrimSpace(in.Body.PreferredName))
}
