package handlers

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

var exportedColumns = []struct {
	heading string
	cell    func(store.FinanceRequest) string
}{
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
	headings := []string{"Member portal link"}
	for _, column := range exportedColumns {
		headings = append(headings, column.heading)
	}
	csvRows := [][]string{headings}
	for _, request := range requests {
		cells := []string{h.memberPortalRequestURL(request.ID)}
		for _, column := range exportedColumns {
			cells = append(cells, escapeSpreadsheetFormula(column.cell(request)))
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
