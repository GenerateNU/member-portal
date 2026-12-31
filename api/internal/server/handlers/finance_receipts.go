package handlers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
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

type ReceiptFiles interface {
	CreateFolder(ctx context.Context, name string) (folderID string, err error)
	UploadFile(ctx context.Context, folderID, filename, contentType string, content []byte) (fileID string, err error)
	// DownloadFile returns fs.ErrNotExist when the file is gone.
	DownloadFile(ctx context.Context, fileID string) ([]byte, error)
	Trash(ctx context.Context, fileOrFolderID string) error
	FolderURL(folderID string) string
	PreviewURL(fileID string) string
}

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
		Errors:       []int{http.StatusNotFound, http.StatusConflict, http.StatusRequestEntityTooLarge, http.StatusBadGateway, http.StatusServiceUnavailable},
	}, capability.RequestFunds), h.uploadReceipt)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "download-receipt",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests/{requestId}/receipts/{receiptId}",
		Summary:     "A receipt's file",
		Tags:        []string{"Finance"},
		Responses:   binaryResponse(receiptContentTypes...),
		Errors:      []int{http.StatusNotFound, http.StatusBadGateway, http.StatusServiceUnavailable},
	}, capability.RequestFunds, capability.FinanceDashboard), h.downloadReceipt)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "delete-receipt",
		Method:      http.MethodDelete,
		Path:        "/api/finance/requests/{requestId}/receipts/{receiptId}",
		Summary:     "Remove a receipt from your own reimbursement before finance decides on it",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict, http.StatusServiceUnavailable},
	}, capability.RequestFunds), h.deleteReceipt)
}

type UploadReceiptInput struct {
	RequestID string `path:"requestId" format:"uuid" maxLength:"36"`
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
	if h.deps.ReceiptFiles == nil {
		return nil, errReceiptFilesNotSetUp
	}
	if err := h.deps.Store.CheckAcceptsReceipt(ctx, in.RequestID); err != nil {
		return nil, financeRequestError(err)
	}
	folderID, err := h.receiptsFolder(ctx, in.RequestID)
	if err != nil {
		return nil, err
	}
	filename := receiptFilename(file.Filename)
	fileID, err := h.deps.ReceiptFiles.UploadFile(ctx, folderID, filename, contentType, content)
	if err != nil {
		return nil, receiptFilesError("uploading receipt", in.RequestID, err)
	}
	movedToReview, err := h.deps.Store.AddReceipt(ctx, store.NewReceipt{
		RequestID: in.RequestID, Filename: filename, ContentType: contentType, SizeBytes: len(content), DriveFileID: fileID, UploaderID: me.ID,
	})
	if err != nil {
		h.trashReceiptFile(ctx, in.RequestID, fileID)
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

var errReceiptFilesNotSetUp = huma.Error503ServiceUnavailable("receipt storage isn't set up yet")

func receiptFilesError(action, requestID string, err error) error {
	slog.Error(action, "request", requestID, "err", err)
	return huma.Error502BadGateway("Google Drive didn't respond as expected. Try again in a moment")
}

func (h *handlers) receiptsFolder(ctx context.Context, requestID string) (folderID string, err error) {
	request, err := h.deps.Store.GetFinanceRequest(ctx, requestID)
	if err != nil {
		return "", financeRequestError(err)
	}
	if request.DriveFolderID != nil {
		return *request.DriveFolderID, nil
	}
	name := fmt.Sprintf("ERV-R - %s - %s", finance.TodayInBoston(), request.RequesterName)
	created, err := h.deps.ReceiptFiles.CreateFolder(ctx, name)
	if err != nil {
		return "", receiptFilesError("creating receipts folder", requestID, err)
	}
	kept, err := h.deps.Store.SaveDriveFolder(ctx, requestID, created)
	if err != nil || kept != created {
		h.trashReceiptFile(ctx, requestID, created)
	}
	return kept, err
}

func (h *handlers) trashReceiptFile(ctx context.Context, requestID, fileOrFolderID string) {
	if err := h.deps.ReceiptFiles.Trash(context.WithoutCancel(ctx), fileOrFolderID); err != nil {
		slog.Error("trashing receipt file", "request", requestID, "file", fileOrFolderID, "err", err)
	}
}

func (h *handlers) addReceiptLinks(request *store.FinanceRequestDetails) {
	if h.deps.ReceiptFiles == nil {
		return
	}
	if request.DriveFolderID != nil {
		request.ReceiptsFolderURL = h.deps.ReceiptFiles.FolderURL(*request.DriveFolderID)
	}
	for i := range request.Receipts {
		request.Receipts[i].PreviewURL = h.deps.ReceiptFiles.PreviewURL(request.Receipts[i].DriveFileID)
	}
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
	RequestID string `path:"requestId" format:"uuid" maxLength:"36"`
	ReceiptID string `path:"receiptId" format:"uuid" maxLength:"36"`
}

func (h *handlers) downloadReceipt(ctx context.Context, in *ReceiptInput) (*FileOutput, error) {
	if _, err := h.getFinanceRequest(ctx, &FinanceRequestIDInput{RequestID: in.RequestID}); err != nil {
		return nil, err
	}
	contentType, fileID, err := h.deps.Store.ReceiptFile(ctx, in.RequestID, in.ReceiptID)
	if err != nil {
		return nil, financeRequestError(err)
	}
	if h.deps.ReceiptFiles == nil {
		return nil, errReceiptFilesNotSetUp
	}
	content, err := h.deps.ReceiptFiles.DownloadFile(ctx, fileID)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, huma.Error404NotFound("this file is no longer in Google Drive")
	}
	if err != nil {
		return nil, receiptFilesError("downloading receipt", in.RequestID, err)
	}
	return &FileOutput{
		ContentType:        contentType,
		ContentDisposition: fmt.Sprintf(`inline; filename="receipt-%s"`, in.ReceiptID),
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
	if h.deps.ReceiptFiles == nil {
		return nil, errReceiptFilesNotSetUp
	}
	fileID, err := h.deps.Store.DeleteReceipt(ctx, in.RequestID, in.ReceiptID, me.ID)
	if err != nil {
		return nil, financeRequestError(err)
	}
	h.trashReceiptFile(ctx, in.RequestID, fileID)
	return h.financeRequestOutput(ctx, in.RequestID)
}
