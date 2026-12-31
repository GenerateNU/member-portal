package handlers

import (
	"context"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

type FinanceRequestFilters struct {
	Kind     finance.Kind     `query:"kind"`
	Status   []finance.Status `query:"status,explode" doc:"Any of these. Leave out for every status."`
	Branch   string           `query:"branch" maxLength:"100"`
	Q        string           `query:"q" maxLength:"100" doc:"Matches the description, vendor, budget, team or requester."`
	Archived string           `query:"archived" enum:"hide,only,include" default:"hide"`
}

func (f FinanceRequestFilters) params() store.ListFinanceRequestsParams {
	return store.ListFinanceRequestsParams{Kind: f.Kind, Statuses: f.Status, Branch: f.Branch, Search: f.Q, Archived: store.ArchivedFilter(f.Archived)}
}

type ListFinanceRequestsInput struct {
	FinanceRequestFilters
	Scope  string `query:"scope" enum:"mine,orders,all" default:"mine"`
	Before int64  `query:"before" minimum:"1" doc:"The previous page's nextBefore. Leave out for the newest."`
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"25"`
}

type FinanceRequestsPage struct {
	Requests   []store.FinanceRequest `json:"requests" nullable:"false"`
	NextBefore *int64                 `json:"nextBefore,omitempty" doc:"Pass as before for the next page. Absent on the last page."`
}

type FinanceRequestsOutput struct{ Body FinanceRequestsPage }

func (h *handlers) listFinanceRequests(ctx context.Context, in *ListFinanceRequestsInput) (*FinanceRequestsOutput, error) {
	params := in.params()
	params.Before, params.Limit = in.Before, in.Limit
	switch in.Scope {
	case "all":
		if err := h.requireCapability(ctx, capability.FinanceDashboard); err != nil {
			return nil, err
		}
	case "orders":
		if err := h.requireAnyCapability(ctx, orderViewers...); err != nil {
			return nil, err
		}
		params.Kind = finance.Order
	default:
		me, _ := auth.UserFromContext(ctx)
		params.RequesterID = &me.ID
	}
	requests, more, err := h.deps.Store.ListFinanceRequests(ctx, params)
	if err != nil {
		return nil, err
	}
	page := FinanceRequestsPage{Requests: requests}
	if more {
		page.NextBefore = &requests[len(requests)-1].SequenceNumber
	}
	return &FinanceRequestsOutput{Body: page}, nil
}

type FinanceRequestCount struct {
	Count int  `json:"count"`
	More  bool `json:"more" doc:"Counting stopped at count, and more requests match."`
}

type FinanceRequestCountOutput struct{ Body FinanceRequestCount }

func (h *handlers) countFinanceRequests(ctx context.Context, in *struct{ FinanceRequestFilters }) (*FinanceRequestCountOutput, error) {
	count, more, err := h.deps.Store.CountFinanceRequests(ctx, in.params())
	if err != nil {
		return nil, err
	}
	return &FinanceRequestCountOutput{Body: FinanceRequestCount{Count: count, More: more}}, nil
}
