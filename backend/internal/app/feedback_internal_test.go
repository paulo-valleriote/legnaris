package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"legnaris/backend/internal/email/outbox"
	outboxmocks "legnaris/backend/internal/email/outbox/mocks"
	"legnaris/backend/internal/feedback"
	"legnaris/backend/internal/user"
	usermocks "legnaris/backend/internal/user/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestFeedbackNotifier(t *testing.T) {
	now := time.Date(2026, 12, 31, 15, 30, 0, 0, time.UTC)
	midnight := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	entry := feedback.Entry{UserID: "sender", Category: "bug", Message: "broken"}

	newNotifier := func(t *testing.T, admins ...string) (feedbackNotifier, *outboxmocks.MockRepository, *usermocks.MockRepository) {
		t.Helper()
		repo := outboxmocks.NewMockRepository(t)
		users := usermocks.NewMockRepository(t)
		return feedbackNotifier{outbox: repo, users: users, admins: admins, now: func() time.Time { return now }}, repo, users
	}

	t.Run("Happy path: one notification is queued per admin", func(t *testing.T) {
		notifier, repo, users := newNotifier(t, "a", "b")
		repo.EXPECT().CountKindSince(mock.Anything, outbox.KindFeedback, midnight).Return(0, nil)
		users.EXPECT().FetchByID(mock.Anything, "sender").Return(&user.User{Email: "s@example.com", Username: "sam"}, nil)
		users.EXPECT().FetchByID(mock.Anything, "a").Return(&user.User{Email: "a@example.com"}, nil)
		users.EXPECT().FetchByID(mock.Anything, "b").Return(&user.User{Email: "b@example.com"}, nil)
		var queued []outbox.Intent
		repo.EXPECT().Create(mock.Anything, mock.Anything).Run(func(_ context.Context, intent outbox.Intent) { queued = append(queued, intent) }).Return(nil).Twice()

		require.NoError(t, notifier.Notify(context.Background(), entry))

		require.Len(t, queued, 2)
		assert.Equal(t, "a@example.com", queued[0].To)
		assert.Equal(t, outbox.KindFeedback, queued[0].Kind)
		assert.Equal(t, "feedback_received", queued[0].Payload.Purpose)
		assert.Positive(t, queued[0].Payload.ExpiresInMinutes)
		require.NotNil(t, queued[0].Payload.Feedback)
		assert.Equal(t, "s@example.com", queued[0].Payload.Feedback.SenderEmail)
		assert.Equal(t, "broken", queued[0].Payload.Feedback.Message)
	})

	t.Run("Edge: no admin configured queues nothing", func(t *testing.T) {
		notifier, _, _ := newNotifier(t)
		require.NoError(t, notifier.Notify(context.Background(), entry))
	})

	t.Run("Edge: the daily cap stops notifications", func(t *testing.T) {
		notifier, repo, _ := newNotifier(t, "a")
		repo.EXPECT().CountKindSince(mock.Anything, outbox.KindFeedback, midnight).Return(feedback.DailyNotificationCap, nil)
		require.Error(t, notifier.Notify(context.Background(), entry))
	})

	t.Run("Edge: a fan-out that would pass the cap is not started", func(t *testing.T) {
		notifier, repo, _ := newNotifier(t, "a", "b")
		repo.EXPECT().CountKindSince(mock.Anything, outbox.KindFeedback, midnight).Return(feedback.DailyNotificationCap-1, nil)
		require.Error(t, notifier.Notify(context.Background(), entry))
	})

	t.Run("Error: a missing admin does not stop the others", func(t *testing.T) {
		notifier, repo, users := newNotifier(t, "gone", "b")
		repo.EXPECT().CountKindSince(mock.Anything, mock.Anything, mock.Anything).Return(0, nil)
		users.EXPECT().FetchByID(mock.Anything, "sender").Return(&user.User{}, nil)
		users.EXPECT().FetchByID(mock.Anything, "gone").Return(nil, user.ErrUserNotFound)
		users.EXPECT().FetchByID(mock.Anything, "b").Return(&user.User{Email: "b@example.com"}, nil)
		repo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Once()
		require.ErrorIs(t, notifier.Notify(context.Background(), entry), user.ErrUserNotFound)
	})

	t.Run("Error: a count failure queues nothing", func(t *testing.T) {
		notifier, repo, _ := newNotifier(t, "a")
		boom := errors.New("boom")
		repo.EXPECT().CountKindSince(mock.Anything, mock.Anything, mock.Anything).Return(0, boom)
		require.ErrorIs(t, notifier.Notify(context.Background(), entry), boom)
	})
}
