package feedback

import (
	"context"
	"fmt"
	"strings"
	"time"

	"legnaris/backend/internal/platform/ratelimit"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/idgen"
	"legnaris/backend/shared/logger"
)

type Service struct {
	store    Store
	notifier Notifier
	limiter  ratelimit.Allower
	logger   logger.StructuredLogger
	now      func() time.Time
}

func NewService(store Store, notifier Notifier, limiter ratelimit.Allower, log logger.StructuredLogger, now func() time.Time) *Service {
	return &Service{store: store, notifier: notifier, limiter: limiter, logger: log, now: now}
}

func (s *Service) Submit(ctx context.Context, userID string, cmd Command) error {
	message := strings.TrimSpace(cmd.Message)
	if !validCategory(cmd.Category) {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgCategory, nil)
	}
	if !validMessage(message) {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgMessage, nil)
	}
	if allowed, retryAfter := s.limiter.Allow(userID, s.limiter.Now()); !allowed {
		limited := apperr.NewError(apperr.CodeRateLimited, MsgRateLimited, nil)
		limited.RetryAfter = retryAfter
		return limited
	}

	id, err := idgen.New()
	if err != nil {
		return fmt.Errorf("generate feedback id: %w", err)
	}
	entry := Entry{
		ID:         id,
		UserID:     userID,
		Category:   cmd.Category,
		Message:    message,
		Page:       routeOf(cmd.Page),
		AppVersion: truncate(cmd.AppVersion, maxVersionRunes),
		Browser:    truncate(cmd.Browser, maxBrowserRunes),
		CreatedAt:  s.now().UTC(),
	}
	if err := s.store.Insert(ctx, entry); err != nil {
		return fmt.Errorf("store feedback: %w", err)
	}

	if err := s.notifier.Notify(context.WithoutCancel(ctx), entry); err != nil {
		s.logger.Error(ctx, "feedback notification not queued",
			logger.Attribute{Key: "feedback_id", Value: entry.ID},
			logger.Attribute{Key: "error", Value: err.Error()},
		)
	}
	return nil
}
