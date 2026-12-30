package finance

import (
	"fmt"
	"slices"
	"time"
	_ "time/tzdata"

	"github.com/danielgtaylor/huma/v2"
)

const VoucherAccountCode = "73325"

type Kind string

const (
	Order         Kind = "order"
	Reimbursement Kind = "reimbursement"
)

func (Kind) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Enum: []any{string(Order), string(Reimbursement)}}
}

type Status string

const (
	PendingReview  Status = "pending_review"
	MissingReceipt Status = "missing_receipt"
	InReview       Status = "in_review"
	Approved       Status = "approved"
	Ordered        Status = "ordered"
	Arrived        Status = "arrived"
	Paid           Status = "paid"
	Rejected       Status = "rejected"
	Cancelled      Status = "cancelled"
)

var (
	allStatuses = []Status{PendingReview, MissingReceipt, InReview, Approved, Ordered, Arrived, Paid, Rejected, Cancelled}

	AwaitingReviewStatuses = []Status{PendingReview, MissingReceipt, InReview}
	CommittedStatuses      = []Status{Approved, Ordered, Arrived, Paid}
)

func (Status) Schema(huma.Registry) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeString}
	for _, status := range allStatuses {
		s.Enum = append(s.Enum, string(status))
	}
	return s
}

func (s Status) AwaitingReview() bool { return slices.Contains(AwaitingReviewStatuses, s) }

func (k Kind) InitialStatus() Status {
	if k == Order {
		return PendingReview
	}
	return MissingReceipt
}

func RequestNumber(k Kind, id int64) string {
	if k == Order {
		return fmt.Sprintf("ORD-%d", id)
	}
	return fmt.Sprintf("RMB-%d", id)
}

func TodayInBoston() string {
	boston, err := time.LoadLocation("America/New_York")
	if err != nil {
		boston = time.UTC
	}
	return time.Now().In(boston).Format(time.DateOnly)
}
