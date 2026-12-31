package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/role"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

// memberEditors can each change something about a member.
var memberEditors = []capability.Requirement{
	capability.AccessAdmin, capability.GrantAnyCapability, capability.EditAccountExpiry, capability.EditRoles,
	capability.ManageBranches, capability.ManageTeams,
}

func (h *handlers) registerUsers(api huma.API) {
	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID: "list-users",
		Method:      http.MethodGet,
		Path:        "/api/users",
		Summary:     "Users who have signed in, with their grants, a page at a time",
		Description: "Ordered by name. With `q`, substring matches come first, then the closest fuzzy matches. " + activeAccountNote + " " + memberManagersNote,
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusForbidden},
	}), h.listUsers)

	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID: "get-user",
		Method:      http.MethodGet,
		Path:        "/api/users/{userId}",
		Summary:     "One user, with their grants and what they hold",
		Description: activeAccountNote + " " + memberManagersNote,
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusForbidden, http.StatusNotFound},
	}), h.getUser)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "set-account-expiry",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/expiry",
		Summary:     "Set or clear when a user's account expires",
		Description: "An expired account can still sign in but holds no capabilities. Its grants are kept, and count again if the expiry is cleared or moved later. " + whoseExpiryIsFixedNote + " " + whoCanBeEditedNote,
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound, http.StatusUnprocessableEntity},
	}, capability.AccessAdmin, capability.EditAccountExpiry), h.setAccountExpiry)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "set-role",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/role",
		Summary:     "Set a user's role",
		Description: "Executive directors hold access_admin through their role; other roles grant no capabilities, but they rank people. " + whoCanBeEditedNote + " Nor can you give anyone a role above yours.",
		Tags:        []string{"Access"},
		Errors:      []int{http.StatusNotFound},
	}, capability.AccessAdmin, capability.EditRoles), h.setRole)
}

type ListUsersInput struct {
	Q      string `query:"q" maxLength:"100" doc:"Search by preferred or full name (not email or NUID). Matching is fuzzy, so small typos still find people."`
	Offset int    `query:"offset" minimum:"0" default:"0" doc:"How many users to skip: the previous page's nextOffset."`
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20" doc:"Page size."`

	ActiveOnly bool `query:"activeOnly" default:"false" doc:"Leave out expired accounts."`
}

type UsersPage struct {
	Users      []store.User `json:"users" nullable:"false"`
	NextOffset *int         `json:"nextOffset,omitempty" doc:"Pass as offset for the next page. Absent on the last page."`
}

type UsersOutput struct {
	Body UsersPage
}

func (h *handlers) listUsers(ctx context.Context, in *ListUsersInput) (*UsersOutput, error) {
	if err := h.requireActiveAccount(ctx); err != nil {
		return nil, err
	}
	held, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return nil, err
	}
	users, more, err := h.deps.Store.ListUsers(ctx, store.ListUsersParams{
		Query: in.Q, Offset: in.Offset, Limit: in.Limit,
		ActiveOnly: in.ActiveOnly, NeverExpireEmails: h.deps.Config.AlwaysAdminEmails,
	})
	if err != nil {
		return nil, err
	}
	for i, u := range users {
		users[i] = h.exemptAlwaysAdminFromExpiry(u)
		if !held.HasAny(memberEditors...) {
			users[i] = withoutManagerFields(users[i])
		}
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
	UserID string `path:"userId" format:"uuid" maxLength:"36"`
}

type UserWithCapabilitiesOutput struct{ Body UserWithCapabilities }

func (h *handlers) getUser(ctx context.Context, in *UserIDInput) (*UserWithCapabilitiesOutput, error) {
	// Expired accounts can't view anyone.
	if err := h.requireActiveAccount(ctx); err != nil {
		return nil, err
	}
	held, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return nil, err
	}
	out, err := h.userWithCapabilities(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	// Hide the NUID, Supabase ID and grants from callers who can't edit members.
	if !held.HasAny(memberEditors...) {
		out.Body.User = withoutManagerFields(out.Body.User)
	}
	return out, nil
}

// withoutManagerFields drops what only those who manage members see.
func withoutManagerFields(u store.User) store.User {
	u.SupabaseID, u.NUID, u.Grants = "", nil, []store.Grant{}
	return u
}

func (h *handlers) userByID(ctx context.Context, id string) (store.User, error) {
	u, err := h.deps.Store.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.User{}, errUserNotFound()
	}
	if err != nil {
		return store.User{}, err
	}
	return h.exemptAlwaysAdminFromExpiry(u), nil
}

func (h *handlers) exemptAlwaysAdminFromExpiry(u store.User) store.User {
	if u.Email != nil && h.deps.CapabilityLookup.IsAlwaysAdmin(*u.Email) {
		u.AlwaysAdmin, u.ExpiresAt, u.Expired = true, nil, false
	}
	return u
}

func (h *handlers) userWithCapabilities(ctx context.Context, id string) (*UserWithCapabilitiesOutput, error) {
	u, err := h.userByID(ctx, id)
	if err != nil {
		return nil, err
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
	held := h.deps.CapabilityLookup.CapabilitiesFromGrants(grants, u.Role, u.Expired, email, isTestUser).Held()
	return &UserWithCapabilitiesOutput{Body: UserWithCapabilities{User: u, Capabilities: held}}, nil
}

type ExpiryInput struct {
	UserIDInput
	Body struct {
		ExpiresAt *time.Time `json:"expiresAt" required:"true" nullable:"true" doc:"null: the account never expires. A time in the past expires it now."`
	}
}

type UserOutput struct{ Body store.User }

const whoseExpiryIsFixedNote = "Nobody can change their own expiry, and accounts listed in ALWAYS_ADMIN_EMAILS can't be given one."

func (h *handlers) setAccountExpiry(ctx context.Context, in *ExpiryInput) (*UserOutput, error) {
	target, err := h.userByID(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	if target.ID == me.ID {
		return nil, huma.Error403Forbidden("you can't change your own account expiry")
	}
	if err := h.requireCanEdit(ctx, target.ID); err != nil {
		return nil, err
	}
	if target.AlwaysAdmin && in.Body.ExpiresAt != nil {
		return nil, huma.Error422UnprocessableEntity("accounts listed in ALWAYS_ADMIN_EMAILS never expire")
	}
	ok, err := h.deps.Store.SetExpiry(ctx, in.UserID, in.Body.ExpiresAt)
	return h.updatedUser(ctx, in.UserID, ok, err)
}

// updatedUser turns the result of a store update into the response: the user as they are now.
func (h *handlers) updatedUser(ctx context.Context, id string, found bool, err error) (*UserOutput, error) {
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errUserNotFound()
	}
	u, err := h.userByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &UserOutput{Body: u}, nil
}

type RoleInput struct {
	UserIDInput
	Body struct {
		Role role.Role `json:"role"`
	}
}

func (h *handlers) setRole(ctx context.Context, in *RoleInput) (*UserOutput, error) {
	if err := h.requireCanEdit(ctx, in.UserID); err != nil {
		return nil, err
	}
	if err := h.requireRole(ctx, in.Body.Role, "you can't give someone a role that ranks above yours"); err != nil {
		return nil, err
	}
	ok, err := h.deps.Store.SetRole(ctx, in.UserID, in.Body.Role)
	return h.updatedUser(ctx, in.UserID, ok, err)
}

func errUserNotFound() error { return huma.Error404NotFound("user not found") }

func (h *handlers) requireUserExists(ctx context.Context, id string) error {
	ok, err := h.deps.Store.UserExists(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return errUserNotFound()
	}
	return nil
}
