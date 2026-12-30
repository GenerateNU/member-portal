package handlers

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/server/middleware"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func (h *handlers) registerFinanceRequests(api huma.API) {
	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "get-new-request-form",
		Method:      http.MethodGet,
		Path:        "/api/finance/new-request-form",
		Summary:     "What the caller needs to fill in a new request",
		Tags:        []string{"Finance"},
	}, capability.RequestFunds), h.getNewRequestForm)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID:   "create-order",
		Method:        http.MethodPost,
		Path:          "/api/finance/orders",
		Summary:       "Request an order",
		Tags:          []string{"Finance"},
		DefaultStatus: http.StatusCreated,
	}, capability.RequestFunds), h.createOrder)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID:   "create-reimbursement",
		Method:        http.MethodPost,
		Path:          "/api/finance/reimbursements",
		Summary:       "Request a reimbursement",
		Description:   "It waits for a receipt before finance reviews it.",
		Tags:          []string{"Finance"},
		DefaultStatus: http.StatusCreated,
	}, capability.RequestFunds), h.createReimbursement)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "edit-order",
		Method:      http.MethodPut,
		Path:        "/api/finance/orders/{requestId}",
		Summary:     "Edit your own order before finance decides on it",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.RequestFunds), h.editOrder)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "edit-reimbursement",
		Method:      http.MethodPut,
		Path:        "/api/finance/reimbursements/{requestId}",
		Summary:     "Edit your own reimbursement before finance decides on it",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.RequestFunds), h.editReimbursement)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "list-finance-requests",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests",
		Summary:     "Orders and reimbursements, newest first, a page at a time",
		Description: "`scope=mine` lists the caller's own. `scope=orders` lists everyone's orders and needs view_all_orders. `scope=all` lists everything and needs finance_dashboard.",
		Tags:        []string{"Finance"},
	}, capability.RequestFunds, capability.FinanceDashboard), h.listFinanceRequests)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "count-finance-requests",
		Method:      http.MethodGet,
		Path:        "/api/finance/request-count",
		Summary:     "How many orders and reimbursements match, up to a limit",
		Tags:        []string{"Finance"},
	}, capability.FinanceDashboard), h.countFinanceRequests)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "export-finance-requests",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests.csv",
		Summary:     "Every matching order and reimbursement as CSV",
		Tags:        []string{"Finance"},
		Responses:   binaryResponse("text/csv"),
	}, capability.FinanceDashboard), h.exportFinanceRequests)

	huma.Register(api, middleware.WithAnyCapability(huma.Operation{
		OperationID: "get-finance-request",
		Method:      http.MethodGet,
		Path:        "/api/finance/requests/{requestId}",
		Summary:     "One request, with its history and receipts",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound},
	}, capability.RequestFunds, capability.FinanceDashboard), h.getFinanceRequest)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "cancel-finance-request",
		Method:      http.MethodPost,
		Path:        "/api/finance/requests/{requestId}/cancel",
		Summary:     "Cancel your own request before finance decides on it",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.RequestFunds), h.cancelFinanceRequest)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "review-finance-request",
		Method:      http.MethodPut,
		Path:        "/api/finance/requests/{requestId}/status",
		Summary:     "Change a request's status",
		Description: "Nobody can review their own request. Rejecting needs a note.",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.FinanceDashboard.WithModifier(capability.ManageClaims)), h.reviewFinanceRequest)

	huma.Register(api, middleware.WithCapability(huma.Operation{
		OperationID: "set-finance-request-archived",
		Method:      http.MethodPut,
		Path:        "/api/finance/requests/{requestId}/archived",
		Summary:     "Archive a finished request, or restore it",
		Description: "Archived requests are hidden from lists by default and still count against their budget. Requests are never deleted.",
		Tags:        []string{"Finance"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, capability.FinanceDashboard.WithModifier(capability.ManageClaims)), h.setFinanceRequestArchived)
}

func binaryResponse(contentTypes ...string) map[string]*huma.Response {
	content := map[string]*huma.MediaType{}
	for _, contentType := range contentTypes {
		content[contentType] = &huma.MediaType{Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}
	}
	return map[string]*huma.Response{"200": {Description: "OK", Content: content}}
}

type NewRequestForm struct {
	Budgets            []store.BudgetName `json:"budgets" nullable:"false" doc:"The budgets the caller can charge."`
	OrderNotice        string             `json:"orderNotice"`
	LastMailingAddress string             `json:"lastMailingAddress" doc:"From the caller's latest reimbursement."`
}

type NewRequestFormOutput struct{ Body NewRequestForm }

func (h *handlers) getNewRequestForm(ctx context.Context, _ *struct{}) (*NewRequestFormOutput, error) {
	canChargeAnyBudget, err := h.canChargeAnyBudget(ctx)
	if err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	budgets, err := h.deps.Store.ChargeableBudgets(ctx, store.BudgetCharger{MemberID: me.ID, CanChargeAnyBudget: canChargeAnyBudget})
	if err != nil {
		return nil, err
	}
	settings, err := h.deps.Store.FinanceSettings(ctx)
	if err != nil {
		return nil, err
	}
	address, err := h.deps.Store.LastMailingAddress(ctx, me.ID)
	if err != nil {
		return nil, err
	}
	return &NewRequestFormOutput{Body: NewRequestForm{
		Budgets: budgets, OrderNotice: settings.OrderNotice, LastMailingAddress: address,
	}}, nil
}

func (h *handlers) canChargeAnyBudget(ctx context.Context) (bool, error) {
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	return set.HasAny(capability.AccessAdmin, capability.FinanceDashboard), err
}

type OrderFields struct {
	BudgetID      int64  `json:"budgetId" minimum:"1"`
	ProductURL    string `json:"productUrl" maxLength:"2000"`
	Description   string `json:"description" minLength:"3" maxLength:"500"`
	Vendor        string `json:"vendor" minLength:"1" maxLength:"100"`
	UnitCostCents int64  `json:"unitCostCents" minimum:"1" maximum:"10000000"`
	Quantity      int32  `json:"quantity" minimum:"1" maximum:"10000"`
}

func (f OrderFields) validated() (store.FinanceRequestFields, error) {
	productURL, err := url.Parse(strings.TrimSpace(f.ProductURL))
	if err != nil || (productURL.Scheme != "https" && productURL.Scheme != "http") || productURL.Hostname() == "" || !hasValidPort(productURL) {
		return store.FinanceRequestFields{}, huma.Error422UnprocessableEntity("the product link must be a full web address, starting with https://")
	}
	link, vendor := productURL.String(), strings.TrimSpace(f.Vendor)
	if vendor == "" {
		return store.FinanceRequestFields{}, huma.Error422UnprocessableEntity("the vendor can't be blank")
	}
	description, err := validatedDescription(f.Description)
	return store.FinanceRequestFields{
		BudgetID:       f.BudgetID,
		Description:    description,
		RequestedCents: f.UnitCostCents * int64(f.Quantity),
		ProductURL:     &link,
		Vendor:         &vendor,
		UnitCostCents:  &f.UnitCostCents,
		Quantity:       &f.Quantity,
	}, err
}

func hasValidPort(address *url.URL) bool {
	if address.Port() == "" {
		return true
	}
	_, err := strconv.ParseUint(address.Port(), 10, 16)
	return err == nil
}

func validatedDescription(description string) (string, error) {
	description = strings.TrimSpace(description)
	if description == "" {
		return "", huma.Error422UnprocessableEntity("the description can't be blank")
	}
	return description, nil
}

type FinanceRequestOutput struct{ Body store.FinanceRequestDetails }

func (h *handlers) createOrder(ctx context.Context, in *struct{ Body OrderFields }) (*FinanceRequestOutput, error) {
	fields, err := in.Body.validated()
	if err != nil {
		return nil, err
	}
	created, err := h.createFinanceRequest(ctx, finance.Order, fields)
	if err != nil {
		return nil, err
	}
	h.tellFinanceAboutRequest(created.Body.FinanceRequest)
	return created, nil
}

type ReimbursementFields struct {
	BudgetID       int64  `json:"budgetId" minimum:"1"`
	Description    string `json:"description" minLength:"3" maxLength:"500"`
	TotalCents     int64  `json:"totalCents" minimum:"1" maximum:"10000000"`
	PurchasedOn    string `json:"purchasedOn" format:"date"`
	MailingAddress string `json:"mailingAddress" minLength:"5" maxLength:"500" doc:"Where the check is sent."`
	PreApproved    bool   `json:"preApproved"`
}

func (f ReimbursementFields) validated() (store.FinanceRequestFields, error) {
	if f.PurchasedOn > finance.TodayInBoston() {
		return store.FinanceRequestFields{}, huma.Error422UnprocessableEntity("the purchase date can't be in the future")
	}
	address := strings.TrimSpace(f.MailingAddress)
	if address == "" {
		return store.FinanceRequestFields{}, huma.Error422UnprocessableEntity("the mailing address can't be blank")
	}
	description, err := validatedDescription(f.Description)
	return store.FinanceRequestFields{
		BudgetID:       f.BudgetID,
		Description:    description,
		RequestedCents: f.TotalCents,
		PurchasedOn:    &f.PurchasedOn,
		MailingAddress: &address,
		PreApproved:    f.PreApproved,
	}, err
}

func (h *handlers) createReimbursement(ctx context.Context, in *struct{ Body ReimbursementFields }) (*FinanceRequestOutput, error) {
	fields, err := in.Body.validated()
	if err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	user, err := h.userByID(ctx, me.ID)
	if err != nil {
		return nil, err
	}
	if !me.IsTestUser && (user.NUID == nil || user.FullName == nil) {
		return nil, huma.Error422UnprocessableEntity("finish your Generate portal profile first: vouchers need your full name and NUID")
	}
	return h.createFinanceRequest(ctx, finance.Reimbursement, fields)
}

func (h *handlers) createFinanceRequest(ctx context.Context, kind finance.Kind, fields store.FinanceRequestFields) (*FinanceRequestOutput, error) {
	canChargeAnyBudget, err := h.canChargeAnyBudget(ctx)
	if err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	id, err := h.deps.Store.CreateFinanceRequest(ctx, store.NewFinanceRequest{
		Kind: kind, RequesterID: me.ID, FinanceRequestFields: fields,
	}, canChargeAnyBudget)
	if err != nil {
		return nil, financeRequestError(err)
	}
	return h.financeRequestOutput(ctx, id)
}

type EditOrderInput struct {
	RequestID int64 `path:"requestId" minimum:"1"`
	Body      OrderFields
}

func (h *handlers) editOrder(ctx context.Context, in *EditOrderInput) (*FinanceRequestOutput, error) {
	fields, err := in.Body.validated()
	if err != nil {
		return nil, err
	}
	return h.editFinanceRequest(ctx, in.RequestID, finance.Order, fields)
}

type EditReimbursementInput struct {
	RequestID int64 `path:"requestId" minimum:"1"`
	Body      ReimbursementFields
}

func (h *handlers) editReimbursement(ctx context.Context, in *EditReimbursementInput) (*FinanceRequestOutput, error) {
	fields, err := in.Body.validated()
	if err != nil {
		return nil, err
	}
	return h.editFinanceRequest(ctx, in.RequestID, finance.Reimbursement, fields)
}

func (h *handlers) editFinanceRequest(ctx context.Context, requestID int64, kind finance.Kind, fields store.FinanceRequestFields) (*FinanceRequestOutput, error) {
	me, err := h.requireRequester(ctx, requestID)
	if err != nil {
		return nil, err
	}
	canChargeAnyBudget, err := h.canChargeAnyBudget(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.deps.Store.EditFinanceRequest(ctx, store.FinanceRequestEdit{
		RequestID: requestID, Kind: kind, EditorID: me.ID, FinanceRequestFields: fields,
	}, canChargeAnyBudget); err != nil {
		return nil, financeRequestError(err)
	}
	return h.financeRequestOutput(ctx, requestID)
}

func (h *handlers) financeRequestOutput(ctx context.Context, id int64) (*FinanceRequestOutput, error) {
	details, err := h.deps.Store.GetFinanceRequest(ctx, id)
	if err != nil {
		return nil, financeRequestError(err)
	}
	h.addReceiptLinks(&details)
	return &FinanceRequestOutput{Body: details}, nil
}

func financeRequestError(err error) error {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return huma.Error404NotFound("request not found")
	case errors.Is(err, store.ErrStatusNotAllowed), errors.Is(err, store.ErrReceiptsNotAllowed), errors.Is(err, store.ErrTooManyReceipts),
		errors.Is(err, store.ErrBudgetNotChargeable):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, store.ErrRequestCancelled), errors.Is(err, store.ErrReceiptRequired), errors.Is(err, store.ErrNoLongerInReview),
		errors.Is(err, store.ErrRequestArchived), errors.Is(err, store.ErrRequestUnfinished),
		errors.Is(err, store.ErrRequestChanged):
		return huma.Error409Conflict(err.Error())
	}
	return err
}

type FinanceRequestFilters struct {
	Kind     finance.Kind     `query:"kind"`
	Status   []finance.Status `query:"status,explode" doc:"Any of these. Leave out for every status."`
	Branch   string           `query:"branch" maxLength:"100"`
	Q        string           `query:"q" maxLength:"100" doc:"Matches the number, description, vendor, budget, team or requester."`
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
		params.RequesterID = me.ID
	}
	requests, more, err := h.deps.Store.ListFinanceRequests(ctx, params)
	if err != nil {
		return nil, err
	}
	page := FinanceRequestsPage{Requests: requests}
	if more {
		page.NextBefore = &requests[len(requests)-1].ID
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

var orderViewers = []capability.Requirement{
	capability.FinanceDashboard, capability.RequestFunds.WithModifier(capability.ViewAllOrders),
}

type FileOutput struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	ContentTypeOptions string `header:"X-Content-Type-Options"`
	CacheControl       string `header:"Cache-Control"`
	Body               []byte
}

var exportedColumns = []struct {
	heading string
	cell    func(store.FinanceRequest) string
}{
	{"Number", func(r store.FinanceRequest) string { return r.Number }},
	{"Type", func(r store.FinanceRequest) string { return string(r.Kind) }},
	{"Status", func(r store.FinanceRequest) string { return string(r.Status) }},
	{"Submitted", func(r store.FinanceRequest) string { return formatTimestamp(r.CreatedAt) }},
	{"Requester", func(r store.FinanceRequest) string { return r.RequesterName }},
	{"Email", func(r store.FinanceRequest) string { return r.RequesterEmail }},
	{"Budget", func(r store.FinanceRequest) string { return r.Budget.Code }},
	{"Branch", func(r store.FinanceRequest) string { return r.Budget.Branch }},
	{"Team", func(r store.FinanceRequest) string { return r.Budget.Team }},
	{"Line item", func(r store.FinanceRequest) string { return r.Budget.LineItem }},
	{"Description", func(r store.FinanceRequest) string { return r.Description }},
	{"Vendor", func(r store.FinanceRequest) string { return valueOrEmpty(r.Vendor) }},
	{"Link", func(r store.FinanceRequest) string { return valueOrEmpty(r.ProductURL) }},
	{"Quantity", func(r store.FinanceRequest) string { return formatOrEmpty(r.Quantity, formatQuantity) }},
	{"Unit cost", func(r store.FinanceRequest) string { return formatOrEmpty(r.UnitCostCents, finance.FormatDollars) }},
	{"Requested", func(r store.FinanceRequest) string { return finance.FormatDollars(r.RequestedCents) }},
	{"Final", func(r store.FinanceRequest) string { return formatOrEmpty(r.FinalCents, finance.FormatDollars) }},
	{"Purchased on", func(r store.FinanceRequest) string { return valueOrEmpty(r.PurchasedOn) }},
	{"Archived", func(r store.FinanceRequest) string { return formatOrEmpty(r.ArchivedAt, formatTimestamp) }},
}

func formatTimestamp(timestamp time.Time) string { return timestamp.Format(time.RFC3339) }

func formatQuantity(quantity int32) string { return strconv.Itoa(int(quantity)) }

func (h *handlers) exportFinanceRequests(ctx context.Context, in *struct{ FinanceRequestFilters }) (*FileOutput, error) {
	requests, _, err := h.deps.Store.ListFinanceRequests(ctx, in.params())
	if err != nil {
		return nil, err
	}
	var file bytes.Buffer
	headings := make([]string, len(exportedColumns))
	for i, column := range exportedColumns {
		headings[i] = column.heading
	}
	csvRows := [][]string{headings}
	for _, request := range requests {
		cells := make([]string, len(exportedColumns))
		for i, column := range exportedColumns {
			cells[i] = escapeSpreadsheetFormula(column.cell(request))
		}
		csvRows = append(csvRows, cells)
	}
	if err := csv.NewWriter(&file).WriteAll(csvRows); err != nil {
		return nil, err
	}
	return &FileOutput{
		ContentType:        "text/csv; charset=utf-8",
		ContentDisposition: fmt.Sprintf(`attachment; filename="finance-requests-%s.csv"`, finance.TodayInBoston()),
		ContentTypeOptions: "nosniff",
		Body:               file.Bytes(),
	}, nil
}

func formatOrEmpty[T any](value *T, format func(T) string) string {
	if value == nil {
		return ""
	}
	return format(*value)
}

func valueOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func escapeSpreadsheetFormula(cell string) string {
	if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
		return "'" + cell
	}
	return cell
}

type FinanceRequestIDInput struct {
	RequestID int64 `path:"requestId" minimum:"1"`
}

func (h *handlers) getFinanceRequest(ctx context.Context, in *FinanceRequestIDInput) (*FinanceRequestOutput, error) {
	out, err := h.financeRequestOutput(ctx, in.RequestID)
	if err != nil {
		return nil, err
	}
	me, _ := auth.UserFromContext(ctx)
	set, err := h.deps.CapabilityLookup.CallerCapabilities(ctx)
	if err != nil {
		return nil, err
	}
	canView := out.Body.RequesterID == me.ID || set.Has(capability.FinanceDashboard) ||
		(out.Body.Kind == finance.Order && set.HasAny(orderViewers...))
	if !canView {
		return nil, huma.Error404NotFound("request not found")
	}
	return out, nil
}

func (h *handlers) requireRequester(ctx context.Context, requestID int64) (*auth.User, error) {
	me, _ := auth.UserFromContext(ctx)
	details, err := h.deps.Store.GetFinanceRequest(ctx, requestID)
	if err != nil {
		return nil, financeRequestError(err)
	}
	if details.RequesterID != me.ID {
		return nil, huma.Error404NotFound("request not found")
	}
	return me, nil
}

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
	RequestID int64 `path:"requestId" minimum:"1"`
	Body      struct {
		Status     finance.Status `json:"status"`
		FinalCents *int64         `json:"finalCents" required:"true" nullable:"true" minimum:"0" maximum:"100000000000" doc:"What it really cost. null: not recorded, which clears any recorded amount."`
		Note       string         `json:"note,omitempty" maxLength:"1000" doc:"Shown to the requester."`

		LastSeenEventID int64 `json:"lastSeenEventId" minimum:"1" doc:"The newest event the reviewer was shown. The review is refused if the request has changed since."`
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
	RequestID int64 `path:"requestId" minimum:"1"`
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
