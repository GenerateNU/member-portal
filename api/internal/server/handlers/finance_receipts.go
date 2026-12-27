package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

const MaxReceiptUploadBytes = finance.MaxReceiptBytes + 64<<10

var receiptContentTypes = []string{"image/jpeg", "image/png", "image/webp", "application/pdf"}

func (h *handlers) registerFinanceReceipts(api huma.API) {
	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID:  "upload-receipt",
		Method:       http.MethodPost,
		Path:         "/api/finance/requests/{requestId}/receipts",
		Summary:      "Add a receipt to your own reimbursement",
		Description:  "A JPEG, PNG, WebP or PDF of up to 5 MB. The first one sends the request to finance for review.",
		Tags:         []string{"Finance"},
		MaxBodyBytes: MaxReceiptUploadBytes,
		Errors:       []int{http.StatusNotFound, http.StatusConflict, http.StatusRequestEntityTooLarge},
	}, capability.RequestFunds), h.uploadReceipt)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "download-receipt",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests/{requestId}/receipts/{receiptId}",
		Summary:     "A receipt's file",
		Tags:        []string{"Finance"},
		Responses:   binaryResponse(receiptContentTypes...),
		Errors:      []int{http.StatusNotFound},
	}, capability.RequestFunds, capability.FinanceDashboard), h.downloadReceipt)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "delete-receipt",
		Method:      http.MethodDelete,
		Path:        "/api/finance/requests/{requestId}/receipts/{receiptId}",
		Summary:     "Remove a receipt from your own reimbursement before finance decides on it",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.RequestFunds), h.deleteReceipt)
}

type UploadReceiptInput struct {
	RequestID int64 `path:"requestId" minimum:"1"`
	RawBody   huma.MultipartFormFiles[struct {
		File huma.FormFile `form:"file" contentType:"image/jpeg,image/png,image/webp,application/pdf" required:"true"`
	}]
}

func (h *handlers) uploadReceipt(ctx context.Context, in *UploadReceiptInput) (*FinanceRequestOutput, error) {
	me, err := h.requireRequester(ctx, in.RequestID)
	if err != nil {
		return nil, err
	}
	file := in.RawBody.Data().File
	defer file.Close()
	if file.Size > finance.MaxReceiptBytes {
		return nil, huma.Error413RequestEntityTooLarge("receipts can be up to 5 MB")
	}
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	contentType := http.DetectContentType(content)
	if !slices.Contains(receiptContentTypes, contentType) {
		return nil, huma.Error422UnprocessableEntity("receipts must be a JPEG, PNG, WebP or PDF")
	}
	movedToReview, err := h.deps.Store.AddReceipt(ctx, store.NewReceipt{
		RequestID: in.RequestID, Filename: receiptFilename(file.Filename), ContentType: contentType, Content: content, UploaderID: me.ID,
	})
	if err != nil {
		return nil, financeRequestError(err)
	}
	out, err := h.financeRequestOutput(ctx, in.RequestID)
	if err != nil {
		return nil, err
	}
	if movedToReview {
		h.tellFinanceAboutRequest(out.Body.FinanceRequest)
	}
	return out, nil
}

func receiptFilename(uploaded string) string {
	name := []rune(strings.ToValidUTF8(strings.ReplaceAll(filepath.Base(uploaded), "\x00", ""), ""))
	if len(name) > 150 {
		name = name[len(name)-150:]
	}
	if len(name) == 0 {
		return "receipt"
	}
	return string(name)
}

type ReceiptInput struct {
	RequestID int64 `path:"requestId" minimum:"1"`
	ReceiptID int64 `path:"receiptId" minimum:"1"`
}

func (h *handlers) downloadReceipt(ctx context.Context, in *ReceiptInput) (*FileOutput, error) {
	if _, err := h.getFinanceRequest(ctx, &FinanceRequestIDInput{RequestID: in.RequestID}); err != nil {
		return nil, err
	}
	contentType, content, err := h.deps.Store.ReceiptContent(ctx, in.RequestID, in.ReceiptID)
	if err != nil {
		return nil, financeRequestError(err)
	}
	return &FileOutput{
		ContentType:        contentType,
		ContentDisposition: fmt.Sprintf(`inline; filename="receipt-%d"`, in.ReceiptID),
		ContentTypeOptions: "nosniff",
		CacheControl:       "private, no-store",
		Body:               content,
	}, nil
}

func (h *handlers) deleteReceipt(ctx context.Context, in *ReceiptInput) (*FinanceRequestOutput, error) {
	me, err := h.requireRequester(ctx, in.RequestID)
	if err != nil {
		return nil, err
	}
	if err := h.deps.Store.DeleteReceipt(ctx, in.RequestID, in.ReceiptID, me.ID); err != nil {
		return nil, financeRequestError(err)
	}
	return h.financeRequestOutput(ctx, in.RequestID)
}
