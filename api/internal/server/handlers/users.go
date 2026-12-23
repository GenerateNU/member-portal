package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/josh-torre/member-portal/api/internal/auth"
	"github.com/josh-torre/member-portal/api/internal/capability"
	"github.com/josh-torre/member-portal/api/internal/role"
	"github.com/josh-torre/member-portal/api/internal/server/middleware"
	"github.com/josh-torre/member-portal/api/internal/store"
)

var memberViewers = []capability.Requirement{
	capability.AccessAdmin, capability.GrantAnyCapability, capability.EditAccountExpiry, capability.EditRoles,
}

func (h *handlers) registerUsers(api huma.API) {
	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "list-users",
		Method:      http.MethodGet,
		Path:        "/api/users",
		Summary:     "Users who have signed in, with their grants, a page at a time",
		Description: "Ordered by name. With `q`, substring matches come first, then the closest fuzzy matches.",
		Tags:        []string{"Access"},
	}, memberViewers...), h.listUsers)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "get-user",
		Method:      http.MethodGet,
		Path:        "/api/users/{userId}",
		Summary:     "One user, with their grants and what they hold",
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound},
	}, memberViewers...), h.getUser)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "set-account-expiry",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/expiry",
		Summary:     "Set or clear when a user's account expires",
		Description: "An expired account can still sign in but holds no capabilities. Its grants are kept, and count again if the expiry is cleared or moved later. " + adminsNeverExpireNote,
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound, http.StatusUnprocessableEntity},
	}, capability.AccessAdmin, capability.EditAccountExpiry), h.setAccountExpiry)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "set-role",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/role",
		Summary:     "Set a user's role",
		Description: "A role is a title only: it grants no capabilities.",
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound},
	}, capability.AccessAdmin, capability.EditRoles), h.setRole)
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

type UserWithCapabilities struct {
	store.User
	Capabilities []capability.Held `json:"capabilities" nullable:"false" doc:"What the user holds right now: their grants plus defaults, or nothing once the account has expired."`
}

type UserIDInput struct {
	UserID int64 `path:"userId" minimum:"1"`
}

type UserWithCapabilitiesOutput struct{ Body UserWithCapabilities }

func (h *handlers) getUser(ctx context.Context, in *UserIDInput) (*UserWithCapabilitiesOutput, error) {
	d, err := h.userWithCapabilities(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	return &UserWithCapabilitiesOutput{Body: d}, nil
}

func (h *handlers) userWithCapabilities(ctx context.Context, id int64) (UserWithCapabilities, error) {
	u, err := h.deps.Store.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return UserWithCapabilities{}, huma.Error404NotFound("user not found")
	}
	if err != nil {
		return UserWithCapabilities{}, err
	}
	grants := make([]capability.Permission, len(u.Grants))
	for i, g := range u.Grants {
		grants[i] = capability.Permission{Capability: g.Capability, Modifier: g.Modifier}
	}
	var email string
	if u.Email != nil {
		email = *u.Email
	}
	isTestUser := h.deps.Config.TestMode && u.SupabaseID == auth.TestModeUser.SupabaseID
	return UserWithCapabilities{User: u, Capabilities: h.deps.CapabilityLookup.CapabilitiesFromGrants(grants, u.Expired, email, isTestUser).Held()}, nil
}

type ExpiryInput struct {
	UserID int64 `path:"userId" minimum:"1"`
	Body   struct {
		ExpiresAt *time.Time `json:"expiresAt" required:"true" nullable:"true" doc:"null: the account never expires. A time in the past expires it now."`
	}
}

type UserOutput struct{ Body store.User }

const adminsNeverExpireNote = "Accounts holding access_admin or grant_any_capability never expire: they can't be given an expiry, and granting either capability clears one."

func (h *handlers) setAccountExpiry(ctx context.Context, in *ExpiryInput) (*UserOutput, error) {
	if in.Body.ExpiresAt != nil {
		grants, _, err := h.deps.Store.Grants(ctx, in.UserID)
		if err != nil {
			return nil, err
		}
		if capability.GrantsIncludeAdmin(grants) {
			return nil, huma.Error422UnprocessableEntity("admin accounts never expire: revoke access_admin and grant_any_capability first")
		}
	}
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

type RoleInput struct {
	UserID int64 `path:"userId" minimum:"1"`
	Body   struct {
		Role role.Role `json:"role"`
	}
}

func (h *handlers) setRole(ctx context.Context, in *RoleInput) (*UserOutput, error) {
	ok, err := h.deps.Store.SetRole(ctx, in.UserID, in.Body.Role)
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

func (h *handlers) requireUserExists(ctx context.Context, id int64) error {
	ok, err := h.deps.Store.UserExists(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return huma.Error404NotFound("user not found")
	}
	return nil
}
