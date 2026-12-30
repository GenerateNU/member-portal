package handlers

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/linkpreview"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
)

func (h *handlers) registerProductPreview(api huma.API) {
	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "get-product-preview",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests/{requestId}/product-preview",
		Summary:     "The title, description and image of an order's product page",
		Description: "Empty when the store's website can't be previewed.",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound},
	}, capability.RequestFunds, capability.FinanceDashboard), h.getProductPreview)
}

type ProductPreviewOutput struct{ Body linkpreview.LinkPreview }

func (h *handlers) getProductPreview(ctx context.Context, in *FinanceRequestIDInput) (*ProductPreviewOutput, error) {
	request, err := h.getFinanceRequest(ctx, in)
	if err != nil {
		return nil, err
	}
	if request.Body.ProductURL == nil {
		return nil, huma.Error404NotFound("this request has no product link")
	}
	preview, err := h.linkPreviews.Fetch(ctx, *request.Body.ProductURL)
	if err != nil {
		slog.Warn("previewing product page", "request", request.Body.Number, "err", err)
	}
	return &ProductPreviewOutput{Body: preview}, nil
}
