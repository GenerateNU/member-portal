package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/GenerateNU/member-portal/api/internal/finance"
	"github.com/GenerateNU/member-portal/api/internal/slack"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

func (h *handlers) tellFinanceAboutRequest(r store.FinanceRequest) {
	text := fmt.Sprintf("New %s %s from %s: %s\n$%s from %s (%s, %s)", r.Kind, h.slackRequestLink(r),
		slack.Escape(r.RequesterName), slack.Escape(r.Description), finance.FormatDollars(r.RequestedCents),
		slack.Escape(r.Budget.Code), slack.Escape(r.Budget.Team), slack.Escape(r.Budget.LineItem))
	channel := h.deps.Config.SlackFinanceChannelID
	if channel == "" {
		return
	}
	h.sendToSlack(r.Number, func(ctx context.Context) error { return h.deps.Slack.PostMessage(ctx, channel, text) })
}

func (h *handlers) tellRequesterAboutReview(r store.FinanceRequest, status finance.Status, note string) {
	text := fmt.Sprintf("Your %s %s (%s) is now *%s*.", r.Kind, h.slackRequestLink(r), slack.Escape(r.Description), status.Label())
	if status == finance.MissingReceipt {
		text += " Please upload a receipt so finance can review it."
	}
	if note != "" {
		text += "\n> " + slack.Escape(note)
	}
	if r.RequesterEmail == "" {
		return
	}
	h.sendToSlack(r.Number, func(ctx context.Context) error { return h.deps.Slack.DirectMessage(ctx, r.RequesterEmail, text) })
}

func (h *handlers) slackRequestLink(r store.FinanceRequest) string {
	if h.deps.Config.MemberPortalURL == "" {
		return r.Number
	}
	return fmt.Sprintf("<%s/requests/%d|%s>", h.deps.Config.MemberPortalURL, r.ID, r.Number)
}

// Sent in the background: Slack being slow or down must not hold up a request that is already saved.
func (h *handlers) sendToSlack(requestNumber string, send func(context.Context) error) {
	if h.deps.Slack == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := send(ctx); err != nil {
			slog.Error("sending Slack message", "request", requestNumber, "err", err)
		}
	}()
}
