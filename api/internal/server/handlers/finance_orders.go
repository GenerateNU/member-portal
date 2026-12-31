package handlers

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

type OrderFields struct {
	BudgetID      string `json:"budgetId" format:"uuid" maxLength:"36"`
	ProductURL    string `json:"productUrl" maxLength:"2000"`
	Description   string `json:"description" minLength:"3" maxLength:"500"`
	Vendor        string `json:"vendor" minLength:"1" maxLength:"100"`
	UnitCostCents int64  `json:"unitCostCents" minimum:"1" maximum:"10000000"`
	Quantity      int32  `json:"quantity" minimum:"1" maximum:"10000"`
}

func (f OrderFields) validated() (store.FinanceRequestFields, error) {
	productURL, err := validatedProductURL(f.ProductURL)
	if err != nil {
		return store.FinanceRequestFields{}, err
	}
	vendor, err := trimRequiredText("vendor", f.Vendor)
	if err != nil {
		return store.FinanceRequestFields{}, err
	}
	description, err := trimRequiredText("description", f.Description)
	if err != nil {
		return store.FinanceRequestFields{}, err
	}
	return store.FinanceRequestFields{
		BudgetID:       f.BudgetID,
		Description:    description,
		RequestedCents: f.UnitCostCents * int64(f.Quantity),
		ProductURL:     &productURL,
		Vendor:         &vendor,
		UnitCostCents:  &f.UnitCostCents,
		Quantity:       &f.Quantity,
	}, nil
}

func validatedProductURL(link string) (string, error) {
	address, err := url.Parse(strings.TrimSpace(link))
	if err != nil || (address.Scheme != "https" && address.Scheme != "http") || address.Hostname() == "" || !hasValidPort(address) {
		return "", huma.Error422UnprocessableEntity("the product link must be a full web address, starting with https://")
	}
	return address.String(), nil
}

func hasValidPort(address *url.URL) bool {
	if address.Port() == "" {
		return true
	}
	_, err := strconv.ParseUint(address.Port(), 10, 16)
	return err == nil
}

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

type EditOrderInput struct {
	RequestID string `path:"requestId" format:"uuid" maxLength:"36"`
	Body      OrderFields
}

func (h *handlers) editOrder(ctx context.Context, in *EditOrderInput) (*FinanceRequestOutput, error) {
	fields, err := in.Body.validated()
	if err != nil {
		return nil, err
	}
	return h.editFinanceRequest(ctx, in.RequestID, finance.Order, fields)
}
