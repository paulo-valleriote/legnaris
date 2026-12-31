package feedback_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/feedback"
	"legnaris/backend/internal/feedback/mocks"
	"legnaris/backend/internal/platform/ratelimit"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/idgen"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func fixedNow() time.Time { return time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC) }

func newService(t *testing.T) (*feedback.Service, *mocks.MockStore, *mocks.MockNotifier) {
	t.Helper()
	store := mocks.NewMockStore(t)
	notifier := mocks.NewMockNotifier(t)
	service := feedback.NewService(store, notifier, ratelimit.New(feedback.SubmissionsPerHour, time.Hour, fixedNow), logger.NewLogger(slog.LevelError), fixedNow)
	return service, store, notifier
}

func requireCode(t *testing.T, err error, code apperr.Code) *apperr.Error {
	t.Helper()
	var appErr *apperr.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, code, appErr.Code)
	return appErr
}

func TestService_SubmitRefusesInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		cmd  feedback.Command
	}{
		{name: "Edge: empty category", cmd: feedback.Command{Message: "hi"}},
		{name: "Edge: unknown category", cmd: feedback.Command{Category: "praise", Message: "hi"}},
		{name: "Edge: empty message", cmd: feedback.Command{Category: "bug"}},
		{name: "Edge: blank message", cmd: feedback.Command{Category: "bug", Message: " \n\t "}},
		{name: "Edge: one rune over the limit", cmd: feedback.Command{Category: "bug", Message: strings.Repeat("\u00e9", 2001)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, _, _ := newService(t)
			_ = requireCode(t, service.Submit(context.Background(), "user", tt.cmd), apperr.CodeInvalidRequest)
		})
	}
}

func TestService_SubmitStores(t *testing.T) {
	tests := []struct {
		name     string
		cmd      feedback.Command
		wantPage string
	}{
		{name: "Happy path: a plain route", cmd: feedback.Command{Category: "bug", Message: " broken ", Page: "/sheets", AppVersion: "2026-12-31", Browser: "agent"}, wantPage: "/sheets"},
		{name: "Edge: message at the limit", cmd: feedback.Command{Category: "idea", Message: strings.Repeat("\u00e9", 2000)}},
		{name: "Edge: entity ids and query are dropped", cmd: feedback.Command{Category: "question", Message: "why", Page: "/campaigns/0190b2f4-1111-7000-8000-000000000001/sheets/0190b2f4-1111-7000-8000-000000000002?x=1#y"}, wantPage: "/campaigns/:id/sheets/:id"},
		{name: "Edge: an invite code is dropped", cmd: feedback.Command{Category: "bug", Message: "x", Page: "/join/SECRET"}, wantPage: "/join/:code"},
		{name: "Edge: an external address is dropped", cmd: feedback.Command{Category: "bug", Message: "x", Page: "https://example.com"}},
		{name: "Edge: a protocol-relative address is dropped", cmd: feedback.Command{Category: "bug", Message: "x", Page: "//example.com"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, store, notifier := newService(t)
			var stored feedback.Entry
			store.EXPECT().Insert(mock.Anything, mock.Anything).Run(func(_ context.Context, entry feedback.Entry) { stored = entry }).Return(nil)
			notifier.EXPECT().Notify(mock.Anything, mock.Anything).Return(nil)

			require.NoError(t, service.Submit(context.Background(), "user", tt.cmd))

			require.NoError(t, idgen.Validate(stored.ID))
			assert.Equal(t, "user", stored.UserID)
			assert.Equal(t, tt.cmd.Category, stored.Category)
			assert.Equal(t, tt.cmd.AppVersion, stored.AppVersion)
			assert.Equal(t, tt.cmd.Browser, stored.Browser)
			assert.Equal(t, strings.TrimSpace(tt.cmd.Message), stored.Message)
			assert.Equal(t, tt.wantPage, stored.Page)
			assert.Equal(t, fixedNow(), stored.CreatedAt)
		})
	}
}

func TestService_SubmitFailures(t *testing.T) {
	valid := feedback.Command{Category: "bug", Message: "broken"}

	t.Run("Error: a store failure is returned and nothing is notified", func(t *testing.T) {
		service, store, _ := newService(t)
		boom := errors.New("boom")
		store.EXPECT().Insert(mock.Anything, mock.Anything).Return(boom)
		require.ErrorIs(t, service.Submit(context.Background(), "user", valid), boom)
	})

	t.Run("Edge: a notification failure does not fail a stored submission", func(t *testing.T) {
		service, store, notifier := newService(t)
		store.EXPECT().Insert(mock.Anything, mock.Anything).Return(nil)
		notifier.EXPECT().Notify(mock.Anything, mock.Anything).Return(errors.New("cap"))
		require.NoError(t, service.Submit(context.Background(), "user", valid))
	})

	t.Run("Edge: a client that disconnects does not cancel the notification", func(t *testing.T) {
		service, store, notifier := newService(t)
		ctx, cancel := context.WithCancel(context.Background())
		store.EXPECT().Insert(mock.Anything, mock.Anything).Run(func(context.Context, feedback.Entry) { cancel() }).Return(nil)
		notifier.EXPECT().Notify(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, _ feedback.Entry) error {
			assert.NoError(t, ctx.Err())
			return nil
		})
		require.NoError(t, service.Submit(ctx, "user", valid))
		require.ErrorIs(t, ctx.Err(), context.Canceled)
	})

	t.Run("Error: the sixth submission within an hour is refused", func(t *testing.T) {
		service, store, notifier := newService(t)
		store.EXPECT().Insert(mock.Anything, mock.Anything).Return(nil).Times(6)
		notifier.EXPECT().Notify(mock.Anything, mock.Anything).Return(nil).Times(6)
		require.Equal(t, 5, feedback.SubmissionsPerHour)
		for range feedback.SubmissionsPerHour {
			require.NoError(t, service.Submit(context.Background(), "user", valid))
		}
		limited := requireCode(t, service.Submit(context.Background(), "user", valid), apperr.CodeRateLimited)
		assert.Positive(t, limited.RetryAfter)
		require.NoError(t, service.Submit(context.Background(), "other", valid), "the limit is per user")
	})
}
