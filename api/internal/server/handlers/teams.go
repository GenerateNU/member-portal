package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/semester"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func (h *handlers) registerTeams(api huma.API) {
	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID: "list-teams",
		Method:      http.MethodGet,
		Path:        "/api/teams",
		Summary:     "Every team, newest semester first, then by name",
		Tags:        []string{"Teams"},
		Description: memberReadersNote,
		Errors:      []int{http.StatusForbidden},
	}), h.listTeams)

	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID:   "create-team",
		Method:        http.MethodPost,
		Path:          "/api/teams",
		Summary:       "Create a team",
		Description:   "Names are unique within a semester, ignoring case. " + chiefsOnlyNote,
		Tags:          []string{"Teams"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusForbidden, http.StatusConflict, http.StatusUnprocessableEntity},
	}), h.createTeam)

	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID: "set-team",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/team",
		Summary:     "Assign a user to a team, or remove them from it",
		Description: whoCanBeEditedNote + " " + chiefsOnlyNote,
		Tags:        []string{"Teams"},
		Errors:      []int{http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}), h.setTeam)
}

type TeamsOutput struct {
	Body []store.Team `nullable:"false"`
}

func (h *handlers) listTeams(ctx context.Context, _ *struct{}) (*TeamsOutput, error) {
	if _, err := h.requireCanViewMembers(ctx); err != nil {
		return nil, err
	}
	teams, err := h.deps.Store.ListTeams(ctx)
	if err != nil {
		return nil, err
	}
	return &TeamsOutput{Body: teams}, nil
}

type CreateTeamInput struct {
	Body struct {
		Name     string            `json:"name" minLength:"1" maxLength:"100"`
		Semester semester.Semester `json:"semester"`
		Year     int               `json:"year" minimum:"2000" maximum:"2100"`
	}
}

type TeamOutput struct{ Body store.Team }

func (h *handlers) createTeam(ctx context.Context, in *CreateTeamInput) (*TeamOutput, error) {
	if err := h.requireChiefOrAbove(ctx); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Body.Name)
	if name == "" {
		return nil, huma.Error422UnprocessableEntity("a team needs a name")
	}
	team, err := h.deps.Store.CreateTeam(ctx, name, in.Body.Semester, in.Body.Year)
	if errors.Is(err, store.ErrTeamNameTaken) {
		return nil, huma.Error409Conflict(err.Error())
	}
	if err != nil {
		return nil, err
	}
	return &TeamOutput{Body: team}, nil
}

type SetTeamInput struct {
	UserIDInput
	Body struct {
		TeamID *int64 `json:"teamId,omitempty" doc:"Leave out to remove them from their team."`
	}
}

func (h *handlers) setTeam(ctx context.Context, in *SetTeamInput) (*UserOutput, error) {
	if err := h.requireChiefOrAbove(ctx); err != nil {
		return nil, err
	}
	if err := h.requireCanEdit(ctx, in.UserID); err != nil {
		return nil, err
	}
	ok, err := h.deps.Store.SetTeam(ctx, in.UserID, in.Body.TeamID)
	if errors.Is(err, store.ErrTeamNotFound) {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	return h.updatedUser(ctx, in.UserID, ok, err)
}
