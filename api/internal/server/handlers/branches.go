package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func (h *handlers) registerBranches(api huma.API) {
	huma.Register(api, middleware.WithAuth(huma.Operation{
		OperationID: "list-branches",
		Method:      http.MethodGet,
		Path:        "/api/branches",
		Summary:     "Every branch, by name",
		Tags:        []string{"Branches"},
	}), h.listBranches)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "set-branch",
		Method:      http.MethodPut,
		Path:        "/api/users/{userId}/branch",
		Summary:     "Set or clear a user's branch",
		Description: "Changing it also takes them off their team, since a team belongs to one branch. " + outrankedNote,
		Tags:        []string{"Branches"},
		Errors:      []int{http.StatusNotFound, http.StatusUnprocessableEntity},
	}, capability.AccessAdmin, capability.ManageBranches), h.setBranch)
}

type BranchesOutput struct {
	Body []store.Branch `nullable:"false"`
}

func (h *handlers) listBranches(ctx context.Context, _ *struct{}) (*BranchesOutput, error) {
	branches, err := h.deps.Store.ListBranches(ctx)
	if err != nil {
		return nil, err
	}
	return &BranchesOutput{Body: branches}, nil
}

type BranchInput struct {
	UserIDInput
	Body struct {
		Branch *string `json:"branch,omitempty" doc:"A branch's id. Leave out to clear it."`
	}
}

func (h *handlers) setBranch(ctx context.Context, in *BranchInput) (*UserOutput, error) {
	if err := h.requireCanEdit(ctx, in.UserID); err != nil {
		return nil, err
	}
	ok, err := h.deps.Store.SetBranch(ctx, in.UserID, in.Body.Branch)
	if errors.Is(err, store.ErrUnknownBranch) {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	return h.updatedUser(ctx, in.UserID, ok, err)
}
