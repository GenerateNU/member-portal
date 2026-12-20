package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/josh-torre/member-portal/api/internal/access"
	"github.com/josh-torre/member-portal/api/internal/auth"
	"github.com/josh-torre/member-portal/api/internal/portal"
	"github.com/josh-torre/member-portal/api/internal/store"
)

type handlers struct{ deps Deps }

func (h *handlers) register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-health",
		Method:      http.MethodGet,
		Path:        "/api/health",
		Summary:     "Health check",
		Tags:        []string{"System"},
	}, h.health)

	huma.Register(api, huma.Operation{
		OperationID: "get-auth-config",
		Method:      http.MethodGet,
		Path:        "/api/auth/config",
		Summary:     "How the frontend should sign users in",
		Tags:        []string{"Auth"},
	}, h.authConfig)

	huma.Register(api, withAuth(huma.Operation{
		OperationID: "get-me",
		Method:      http.MethodGet,
		Path:        "/api/me",
		Summary:     "The signed-in user and their portal profile",
		Tags:        []string{"Auth"},
	}), h.me)

	huma.Register(api, withAuth(huma.Operation{
		OperationID:   "set-preferred-name",
		Method:        http.MethodPut,
		Path:          "/api/me/preferred-name",
		Summary:       "Set your preferred name",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusNoContent,
	}), h.setPreferredName)

	huma.Register(api, withAuth(huma.Operation{
		OperationID: "list-capabilities",
		Method:      http.MethodGet,
		Path:        "/api/capabilities",
		Summary:     "Every capability and its modifiers",
		Tags:        []string{"Access"},
	}), h.listCapabilities)

	huma.Register(api, withAnyCapability(huma.Operation{
		OperationID: "list-users",
		Method:      http.MethodGet,
		Path:        "/api/users",
		Summary:     "Users who have signed in, with their grants, a page at a time",
		Description: "Ordered by name. With `q`, substring matches come first, then the closest fuzzy matches.",
		Tags:        []string{"Access"},
	}, access.AccessAdmin, access.EditCapabilities), h.listUsers)

	huma.Register(api, withAnyCapability(huma.Operation{
		OperationID: "get-user",
		Method:      http.MethodGet,
		Path:        "/api/users/{userId}",
		Summary:     "One user, with their grants and what they hold",
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound},
	}, access.AccessAdmin, access.EditCapabilities), h.getUser)

	huma.Register(api, withCapability(huma.Operation{
		OperationID: "set-account-expiry",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/expiry",
		Summary:     "Set or clear when a user's account expires",
		Description: "An expired account can still sign in but holds no capabilities. Its grants are kept, and count again if the expiry is cleared or moved later.",
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound},
	}, access.AccessAdmin), h.setAccountExpiry)

	huma.Register(api, withAnyCapability(huma.Operation{
		OperationID: "grant-capability",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/grants",
		Summary:     "Grant a capability or one of its modifiers",
		Description: "Granting something the user already has changes nothing. A modifier can only be granted to a user who already holds its capability. " + grantableNote,
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound, http.StatusUnprocessableEntity},
	}, access.AccessAdmin, access.EditCapabilities), h.grantCapability)

	huma.Register(api, withAnyCapability(huma.Operation{
		OperationID: "set-capability",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/capabilities/{capability}",
		Summary:     "Grant a capability with exactly these modifiers",
		Description: "Grants the capability if the user lacks it, then grants or revokes its modifiers so the ones you may grant match `modifiers`. Modifiers you may not grant are left as they are. " + grantableNote,
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound, http.StatusUnprocessableEntity},
	}, access.AccessAdmin, access.EditCapabilities), h.setCapability)

	huma.Register(api, withAnyCapability(huma.Operation{
		OperationID:   "revoke-capability",
		Method:        http.MethodDelete,
		Path:          "/api/users/{userId}/grants",
		Summary:       "Revoke a capability or one of its modifiers",
		Description:   "Revoking a capability also revokes its modifiers. " + grantableNote,
		Tags:          []string{"Access"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, access.AccessAdmin, access.EditCapabilities), h.revokeCapability)
}

type Health struct {
	Status   string `json:"status" enum:"ok,degraded"`
	Database string `json:"database" enum:"ok,unavailable"`
	TestMode bool   `json:"testMode"`
}

type HealthOutput struct{ Body Health }

func (h *handlers) health(ctx context.Context, _ *struct{}) (*HealthOutput, error) {
	out := Health{Status: "ok", Database: "ok", TestMode: h.deps.Config.TestMode}
	if h.deps.Store == nil || h.deps.Store.Ping(ctx) != nil {
		out.Status, out.Database = "degraded", "unavailable"
	}
	return &HealthOutput{Body: out}, nil
}

type AuthConfig struct {
	TestMode               bool   `json:"testMode" doc:"When true, the API signs every request in as a dev user and the frontend skips its login screen."`
	SupabaseURL            string `json:"supabaseUrl" doc:"Supabase project behind portal.generatenu.com."`
	SupabasePublishableKey string `json:"supabasePublishableKey"`
	PortalURL              string `json:"portalUrl" doc:"Where users create accounts and reset passwords."`
}

type AuthConfigOutput struct{ Body AuthConfig }

func (h *handlers) authConfig(_ context.Context, _ *struct{}) (*AuthConfigOutput, error) {
	c := h.deps.Config
	return &AuthConfigOutput{Body: AuthConfig{
		TestMode:               c.TestMode,
		SupabaseURL:            c.SupabaseURL,
		SupabasePublishableKey: c.SupabasePublishableKey,
		PortalURL:              c.PortalURL,
	}}, nil
}

type CurrentUser struct {
	ID            int64           `json:"id" doc:"This app's user id."`
	SupabaseID    string          `json:"supabaseId"`
	Email         string          `json:"email"`
	PreferredName string          `json:"preferredName,omitempty" doc:"Set by the user in this app."`
	ExpiresAt     *time.Time      `json:"expiresAt,omitempty" doc:"When the account stops holding capabilities. Absent if it never expires."`
	Expired       bool            `json:"expired"`
	TestUser      bool            `json:"testUser" doc:"True when TEST_MODE is on and this is the built-in dev user."`
	Capabilities  []access.Held   `json:"capabilities" nullable:"false" doc:"What the user may do: their grants plus defaults, or nothing once the account has expired. A modifier is listed only while its capability is held."`
	Grantable     []access.Held   `json:"grantable" nullable:"false" doc:"What the user may grant to or revoke from others: everything with access_admin, what they hold with edit_capabilities, otherwise nothing."`
	Profile       *portal.Profile `json:"profile,omitempty" doc:"The user's portal profile, from the portal's GET /users/me. Absent if they have not created one."`
}

type MeOutput struct{ Body CurrentUser }

var testProfile = portal.Profile{
	NUID:     "000000000",
	Email:    auth.TestUser.Email,
	FullName: "Dev User",
	Roles:    []string{"admin"},
}

func (h *handlers) me(ctx context.Context, _ *struct{}) (*MeOutput, error) {
	u, _ := auth.FromContext(ctx)
	out := CurrentUser{ID: u.ID, SupabaseID: u.SupabaseID, Email: u.Email, TestUser: u.TestUser}

	switch {
	case u.TestUser:
		p := testProfile
		out.Profile = &p
	case h.deps.Portal != nil:
		p, err := h.deps.Portal.Me(ctx, u.Token)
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
		err := h.deps.Store.SyncProfile(ctx, u.ID, out.Profile.NUID, out.Profile.FullName)
		if errors.Is(err, store.ErrNUIDTaken) {
			// Two accounts claiming one NUID needs a person to sort out; don't block sign-in over it.
			slog.WarnContext(ctx, "portal NUID already belongs to another user", "user", u.ID)
		} else if err != nil {
			return nil, err
		}
	}

	row, err := h.deps.Store.GetUser(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	if row.PreferredName != nil {
		out.PreferredName = *row.PreferredName
	}
	out.ExpiresAt, out.Expired = row.ExpiresAt, row.Expired && !u.TestUser

	set, err := h.capabilities(ctx, u)
	if err != nil {
		return nil, err
	}
	out.Capabilities = set.List()
	out.Grantable = set.Grantable().List()
	return &MeOutput{Body: out}, nil
}

type PreferredNameInput struct {
	Body struct {
		PreferredName string `json:"preferredName" maxLength:"100" doc:"Empty to clear it."`
	}
}

func (h *handlers) setPreferredName(ctx context.Context, in *PreferredNameInput) (*struct{}, error) {
	u, _ := auth.FromContext(ctx)
	return nil, h.deps.Store.SetPreferredName(ctx, u.ID, strings.TrimSpace(in.Body.PreferredName))
}

type CapabilitiesOutput struct {
	Body []access.Def `nullable:"false"`
}

func (h *handlers) listCapabilities(context.Context, *struct{}) (*CapabilitiesOutput, error) {
	return &CapabilitiesOutput{Body: access.Catalog}, nil
}

type ListUsersInput struct {
	Q      string `query:"q" maxLength:"100" doc:"Search by preferred or full name (not email or NUID). Matching is fuzzy, so small typos still find people."`
	Offset int    `query:"offset" minimum:"0" default:"0" doc:"How many users to skip: the previous page's nextOffset."`
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20" doc:"Page size."`
}

type UsersPage struct {
	Users      []store.User `json:"users" nullable:"false"`
	NextOffset *int         `json:"nextOffset,omitempty" doc:"Pass as offset for the next page. Absent on the last page."`
}

type UsersOutput struct {
	Body UsersPage
}

func (h *handlers) listUsers(ctx context.Context, in *ListUsersInput) (*UsersOutput, error) {
	users, more, err := h.deps.Store.ListUsers(ctx, store.ListUsersParams{Query: in.Q, Offset: in.Offset, Limit: in.Limit})
	if err != nil {
		return nil, err
	}
	page := UsersPage{Users: users}
	if page.Users == nil {
		page.Users = []store.User{}
	}
	if more {
		next := in.Offset + len(users)
		page.NextOffset = &next
	}
	return &UsersOutput{Body: page}, nil
}

const grantableNote = "Holders of edit_capabilities may only grant or revoke capabilities and modifiers they hold themselves; access_admin may grant or revoke anything."

type UserDetail struct {
	store.User
	Capabilities []access.Held `json:"capabilities" nullable:"false" doc:"What the user holds right now: their grants plus defaults, or nothing once the account has expired."`
}

type UserIDInput struct {
	UserID int64 `path:"userId" minimum:"1"`
}

type UserDetailOutput struct{ Body UserDetail }

func (h *handlers) getUser(ctx context.Context, in *UserIDInput) (*UserDetailOutput, error) {
	d, err := h.userDetail(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &UserDetailOutput{Body: d}, nil
}

func (h *handlers) userDetail(ctx context.Context, id int64) (UserDetail, error) {
	u, err := h.deps.Store.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return UserDetail{}, huma.Error404NotFound("user not found")
	}
	if err != nil {
		return UserDetail{}, err
	}
	grants := make([]access.Grant, len(u.Grants))
	for i, g := range u.Grants {
		grants[i] = access.Grant{Capability: g.Capability, Modifier: g.Modifier}
	}
	var email string
	if u.Email != nil {
		email = *u.Email
	}
	testUser := h.deps.Config.TestMode && u.SupabaseID == auth.TestUser.SupabaseID
	return UserDetail{User: u, Capabilities: h.resolve(grants, u.Expired, email, testUser).List()}, nil
}

func (h *handlers) requireGrantable(ctx context.Context, c access.Capability, m access.Modifier) error {
	set, err := h.callerCapabilities(ctx)
	if err != nil {
		return err
	}
	if !set.Grantable().Has(c.With(m)) {
		return huma.Error403Forbidden(fmt.Sprintf("you can only grant or revoke what you hold yourself, and you do not hold %s", c.With(m)))
	}
	return nil
}

type SetCapabilityInput struct {
	UserID     int64             `path:"userId" minimum:"1"`
	Capability access.Capability `path:"capability"`
	Body       struct {
		Modifiers []access.Modifier `json:"modifiers" nullable:"false" doc:"The modifiers of the capability the user should hold. Empty for the capability alone."`
	}
}

func (h *handlers) setCapability(ctx context.Context, in *SetCapabilityInput) (*UserDetailOutput, error) {
	c, want := in.Capability, in.Body.Modifiers
	for _, m := range want {
		if !access.Valid(c, m) {
			return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("%s is not a modifier of %s", m, c))
		}
	}
	set, err := h.callerCapabilities(ctx)
	if err != nil {
		return nil, err
	}
	managed, ok := set.Grantable().Modifiers(c)
	if !ok {
		return nil, h.requireGrantable(ctx, c, "")
	}
	for _, m := range want {
		if !slices.Contains(managed, m) {
			return nil, h.requireGrantable(ctx, c, m)
		}
	}
	if err := h.requireUser(ctx, in.UserID); err != nil {
		return nil, err
	}

	me, _ := auth.FromContext(ctx)
	if err := h.deps.Store.SetCapability(ctx, in.UserID, c, want, managed, me.ID); err != nil {
		return nil, err
	}
	d, err := h.userDetail(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &UserDetailOutput{Body: d}, nil
}

type GrantRequest struct {
	Capability access.Capability `json:"capability"`
	Modifier   access.Modifier   `json:"modifier,omitempty" doc:"Leave out to grant the capability itself."`
}

type GrantInput struct {
	UserID int64 `path:"userId" minimum:"1"`
	Body   GrantRequest
}

type GrantOutput struct{ Body store.Grant }

func (h *handlers) grantCapability(ctx context.Context, in *GrantInput) (*GrantOutput, error) {
	req := in.Body
	if !access.Valid(req.Capability, req.Modifier) {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("%s is not a modifier of %s", req.Modifier, req.Capability))
	}
	if err := h.requireGrantable(ctx, req.Capability, req.Modifier); err != nil {
		return nil, err
	}
	if err := h.requireUser(ctx, in.UserID); err != nil {
		return nil, err
	}
	if req.Modifier != "" {
		grants, _, err := h.deps.Store.Grants(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		if !access.Resolve(grants).Has(req.Capability) {
			return nil, huma.Error422UnprocessableEntity(
				fmt.Sprintf("grant %s before its modifier %s", req.Capability, req.Modifier))
		}
	}

	me, _ := auth.FromContext(ctx)
	g, err := h.deps.Store.PutGrant(ctx, in.UserID, req.Capability, req.Modifier, me.ID)
	if err != nil {
		return nil, err
	}
	return &GrantOutput{Body: g}, nil
}

type ExpiryInput struct {
	UserID int64 `path:"userId" minimum:"1"`
	Body   struct {
		ExpiresAt *time.Time `json:"expiresAt" required:"true" nullable:"true" doc:"null: the account never expires. A time in the past expires it now."`
	}
}

type UserOutput struct{ Body store.User }

func (h *handlers) setAccountExpiry(ctx context.Context, in *ExpiryInput) (*UserOutput, error) {
	ok, err := h.deps.Store.SetExpiry(ctx, in.UserID, in.Body.ExpiresAt)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, huma.Error404NotFound("user not found")
	}
	u, err := h.deps.Store.GetUser(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &UserOutput{Body: u}, nil
}

type RevokeInput struct {
	UserID     int64             `path:"userId" minimum:"1"`
	Capability access.Capability `query:"capability" required:"true"`
	Modifier   access.Modifier   `query:"modifier" doc:"Leave out to revoke the capability and all its modifiers."`
}

func (h *handlers) revokeCapability(ctx context.Context, in *RevokeInput) (*struct{}, error) {
	if err := h.requireGrantable(ctx, in.Capability, in.Modifier); err != nil {
		return nil, err
	}
	if err := h.requireUser(ctx, in.UserID); err != nil {
		return nil, err
	}
	ok, err := h.deps.Store.DeleteGrant(ctx, in.UserID, in.Capability, in.Modifier)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, huma.Error404NotFound("the user does not have that grant")
	}
	return nil, nil
}

func (h *handlers) requireUser(ctx context.Context, id int64) error {
	ok, err := h.deps.Store.UserExists(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return huma.Error404NotFound("user not found")
	}
	return nil
}
