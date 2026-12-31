package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

type ReimbursementFields struct {
	BudgetID       string `json:"budgetId" format:"uuid" maxLength:"36"`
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
	mailingAddress, err := trimRequiredText("mailing address", f.MailingAddress)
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
		RequestedCents: f.TotalCents,
		PurchasedOn:    &f.PurchasedOn,
		MailingAddress: &mailingAddress,
		PreApproved:    f.PreApproved,
	}, nil
}

func (h *handlers) createReimbursement(ctx context.Context, in *struct{ Body ReimbursementFields }) (*FinanceRequestOutput, error) {
	fields, err := in.Body.validated()
	if err != nil {
		return nil, err
	}
	if err := h.requireVoucherProfile(ctx); err != nil {
		return nil, err
	}
	return h.createFinanceRequest(ctx, finance.Reimbursement, fields)
}

type EditReimbursementInput struct {
	RequestID string `path:"requestId" format:"uuid" maxLength:"36"`
	Body      ReimbursementFields
}

func (h *handlers) editReimbursement(ctx context.Context, in *EditReimbursementInput) (*FinanceRequestOutput, error) {
	fields, err := in.Body.validated()
	if err != nil {
		return nil, err
	}
	return h.editFinanceRequest(ctx, in.RequestID, finance.Reimbursement, fields)
}

func (h *handlers) requireVoucherProfile(ctx context.Context) error {
	me, _ := auth.UserFromContext(ctx)
	user, err := h.userByID(ctx, me.ID)
	if err != nil {
		return err
	}
	if !me.IsTestUser && (user.NUID == nil || user.FullName == nil) {
		return huma.Error422UnprocessableEntity("finish your Generate portal profile first: vouchers need your full name and NUID")
	}
	return nil
}
