package handlers

import (
	"context"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func (h *handlers) cancelFinanceRequest(ctx context.Context, in *FinanceRequestIDInput) (*FinanceRequestOutput, error) {
	me, err := h.requireRequester(ctx, in.RequestID)
	if err != nil {
		return nil, err
	}
	if err := h.deps.Store.CancelFinanceRequest(ctx, in.RequestID, me.ID); err != nil {
		return nil, financeRequestError(err)
	}
	return h.financeRequestOutput(ctx, in.RequestID)
}

type ReviewFinanceRequestInput struct {
	RequestID string `path:"requestId" format:"uuid" maxLength:"36"`
	Body      struct {
		Status     finance.Status `json:"status"`
		FinalCents *int64         `json:"finalCents" required:"true" nullable:"true" minimum:"0" maximum:"100000000000" doc:"What it really cost. null: not recorded, which clears any recorded amount."`
		Note       string         `json:"note,omitempty" maxLength:"1000" doc:"Shown to the requester."`

		LastSeenEventID string `json:"lastSeenEventId" format:"uuid" maxLength:"36" doc:"The newest event the reviewer was shown. The review is refused if the request has changed since."`
	}
}

func (h *handlers) reviewFinanceRequest(ctx context.Context, in *ReviewFinanceRequestInput) (*FinanceRequestOutput, error) {
	before, err := h.financeRequestOutput(ctx, in.RequestID)
	if err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	if before.Body.RequesterID == me.ID {
		return nil, huma.Error403Forbidden("you can't review your own request")
	}
	note := strings.TrimSpace(in.Body.Note)
	if in.Body.Status == finance.Rejected && note == "" {
		return nil, huma.Error422UnprocessableEntity("say why it was rejected")
	}
	err = h.deps.Store.ReviewFinanceRequest(ctx, in.RequestID, store.FinanceReview{
		Status: in.Body.Status, FinalCents: in.Body.FinalCents, Note: note, ReviewerID: me.ID,
		LastSeenEventID: in.Body.LastSeenEventID,
	})
	if err != nil {
		return nil, financeRequestError(err)
	}
	after, err := h.financeRequestOutput(ctx, in.RequestID)
	if err != nil {
		return nil, err
	}
	if before.Body.Status != in.Body.Status || note != "" {
		h.tellRequesterAboutReview(after.Body.FinanceRequest, in.Body.Status, note)
	}
	return after, nil
}

type SetFinanceRequestArchivedInput struct {
	RequestID string `path:"requestId" format:"uuid" maxLength:"36"`
	Body      struct {
		Archived bool `json:"archived"`
	}
}

func (h *handlers) setFinanceRequestArchived(ctx context.Context, in *SetFinanceRequestArchivedInput) (*FinanceRequestOutput, error) {
	me, _ := auth.UserFromContext(ctx)
	if err := h.deps.Store.SetFinanceRequestArchived(ctx, in.RequestID, in.Body.Archived, me.ID); err != nil {
		return nil, financeRequestError(err)
	}
	return h.financeRequestOutput(ctx, in.RequestID)
}
