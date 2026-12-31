package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/email"
	"legnaris/backend/internal/email/outbox"
	"legnaris/backend/internal/feedback"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/json"

	"github.com/labstack/echo/v5"
)

const (
	feedbackMaxBody         = 16 << 10
	feedbackLifetimeMinutes = 7 * 24 * 60
)

type FeedbackSubmitter interface {
	Submit(ctx context.Context, userID string, cmd feedback.Command) error
}

type FeedbackController struct {
	service FeedbackSubmitter
}

func NewFeedbackController(service FeedbackSubmitter) *FeedbackController {
	return &FeedbackController{service: service}
}

type feedbackRequest struct {
	Category   string `json:"category"`
	Message    string `json:"message"`
	Page       string `json:"page"`
	AppVersion string `json:"app_version"`
}

func (fc *FeedbackController) Submit(c *echo.Context) error {
	userID, ok := auth.UserID(c)
	if !ok {
		return apperr.NewError(apperr.CodeUnauthorized, auth.MsgAuthorizationRequired, nil)
	}

	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, feedbackMaxBody)
	var body feedbackRequest
	if err := json.Decode(c, &body); err != nil {
		return decodeError(err)
	}

	if err := fc.service.Submit(c.Request().Context(), userID, feedback.Command{
		Category:   body.Category,
		Message:    body.Message,
		Page:       body.Page,
		AppVersion: body.AppVersion,
		Browser:    c.Request().UserAgent(),
	}); err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

type feedbackUsers interface {
	FetchByID(ctx context.Context, id string) (*user.User, error)
}

type feedbackNotifier struct {
	outbox outbox.Repository
	users  feedbackUsers
	admins []string
	now    func() time.Time
}

func (n feedbackNotifier) Notify(ctx context.Context, entry feedback.Entry) error {
	if len(n.admins) == 0 {
		return nil
	}
	now := n.now().UTC()
	sent, err := n.outbox.CountKindSince(ctx, outbox.KindFeedback, now.Truncate(24*time.Hour))
	if err != nil {
		return fmt.Errorf("count feedback notifications: %w", err)
	}
	if sent+len(n.admins) > feedback.DailyNotificationCap {
		return errors.New("daily feedback notification cap reached")
	}

	sender, err := n.users.FetchByID(ctx, entry.UserID)
	if err != nil {
		return fmt.Errorf("find feedback sender: %w", err)
	}

	var failures []error
	for _, adminID := range n.admins {
		if err := n.queue(ctx, adminID, sender, entry, now); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (n feedbackNotifier) queue(ctx context.Context, adminID string, sender *user.User, entry feedback.Entry, now time.Time) error {
	admin, err := n.users.FetchByID(ctx, adminID)
	if err != nil {
		return fmt.Errorf("find admin %s: %w", adminID, err)
	}
	purpose := string(email.PurposeFeedback)
	intent, err := outbox.NewIntent("", admin.Email, purpose, outbox.Payload{
		ExpiresInMinutes: feedbackLifetimeMinutes,
		Purpose:          purpose,
		Feedback: &email.Feedback{
			Category:       entry.Category,
			Message:        entry.Message,
			SenderEmail:    sender.Email,
			SenderUsername: sender.Username,
		},
	}, now)
	if err != nil {
		return err
	}
	intent.Kind = outbox.KindFeedback
	return n.outbox.Create(ctx, intent)
}
