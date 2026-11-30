package chat_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/chat"
	"legnaris/backend/internal/platform/ratelimit"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	inserted  []chat.Message
	insertErr error

	fetched  map[string]chat.Message
	fetchErr error

	deleteMessage chat.Message
	deleteErr     error
	deletedID     string
	deletedBy     string
	deletedAt     time.Time
	deleteCalls   int

	history         []chat.Message
	historyMore     bool
	historyErr      error
	historyCampaign string
	historyJoinedAt time.Time
	historyBefore   *chat.Cursor
	historyLimit    int

	after         []chat.Message
	afterMore     bool
	afterErr      error
	afterCampaign string
	afterJoinedAt time.Time
	afterCursor   chat.Cursor
	afterLimit    int

	deletedAfter       []chat.Message
	deletedAfterMore   bool
	deletedAfterErr    error
	deletedCampaign    string
	deletedJoinedAt    time.Time
	deletedAfterCursor time.Time
	deletedAfterLimit  int
	deletedAfterCalls  int
}

func (s *fakeStore) Insert(_ context.Context, message chat.Message) error {
	if s.insertErr != nil {
		return s.insertErr
	}
	s.inserted = append(s.inserted, message)
	return nil
}

func (s *fakeStore) Fetch(_ context.Context, campaignID, messageID string) (chat.Message, error) {
	if s.fetchErr != nil {
		return chat.Message{}, s.fetchErr
	}
	message, ok := s.fetched[messageID]
	if !ok || message.CampaignID != campaignID {
		return chat.Message{}, chat.ErrMessageNotFound
	}
	return message, nil
}

func (s *fakeStore) Delete(_ context.Context, campaignID, messageID string, at time.Time, by string) (chat.Message, error) {
	s.deleteCalls++
	s.deletedID = campaignID + "/" + messageID
	s.deletedAt = at
	s.deletedBy = by
	if s.deleteErr != nil {
		return chat.Message{}, s.deleteErr
	}
	return s.deleteMessage, nil
}

func (s *fakeStore) History(_ context.Context, campaignID string, joinedAt time.Time, before *chat.Cursor, limit int) ([]chat.Message, bool, error) {
	s.historyCampaign = campaignID
	s.historyJoinedAt = joinedAt
	s.historyBefore = before
	s.historyLimit = limit
	return s.history, s.historyMore, s.historyErr
}

func (s *fakeStore) After(_ context.Context, campaignID string, joinedAt time.Time, after chat.Cursor, limit int) ([]chat.Message, bool, error) {
	s.afterCampaign = campaignID
	s.afterJoinedAt = joinedAt
	s.afterCursor = after
	s.afterLimit = limit
	return s.after, s.afterMore, s.afterErr
}

func (s *fakeStore) DeletedAfter(_ context.Context, campaignID string, joinedAt, after time.Time, limit int) ([]chat.Message, bool, error) {
	s.deletedAfterCalls++
	s.deletedCampaign = campaignID
	s.deletedJoinedAt = joinedAt
	s.deletedAfterCursor = after
	s.deletedAfterLimit = limit
	return s.deletedAfter, s.deletedAfterMore, s.deletedAfterErr
}

type fakeMembership struct {
	member chat.Member
	ok     bool
	err    error
}

func (m fakeMembership) Lookup(_ context.Context, _, _ string) (chat.Member, bool, error) {
	return m.member, m.ok, m.err
}

type fakeUsers struct {
	username string
	err      error
}

func (u fakeUsers) Username(_ context.Context, _ string) (string, error) {
	return u.username, u.err
}

func newService(store chat.Store, membership chat.Membership, users chat.UserLookup, now time.Time) *chat.Service {
	return chat.NewService(store, membership, users,
		chat.WithNow(func() time.Time { return now }),
		chat.WithIDGenerator(func() (string, error) { return "message-1", nil }),
	)
}

func member(joinedAt time.Time) fakeMembership {
	return fakeMembership{
		member: chat.Member{UserID: "user-1", Role: "gm", JoinedAt: joinedAt},
		ok:     true,
	}
}

func TestService_Send(t *testing.T) {
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	joinedAt := now.Add(-time.Hour)

	t.Run("Happy path: a member message is stored with the author snapshot", func(t *testing.T) {
		store := &fakeStore{}
		service := newService(store, member(joinedAt), fakeUsers{username: "Aria"}, now)

		view, err := service.Send(context.Background(), chat.SendCommand{
			CampaignID: "campaign-1",
			UserID:     "user-1",
			ClientID:   "client-1",
			Text:       "hello",
		})

		require.NoError(t, err)
		require.Len(t, store.inserted, 1)
		assert.Equal(t, "message-1", store.inserted[0].ID)
		assert.Equal(t, "campaign-1", store.inserted[0].CampaignID)
		assert.Equal(t, "user-1", store.inserted[0].AuthorID)
		assert.Equal(t, "Aria", store.inserted[0].AuthorUsername)
		assert.Equal(t, "gm", store.inserted[0].AuthorRole)
		assert.Equal(t, "hello", store.inserted[0].Text)
		assert.Equal(t, now, store.inserted[0].CreatedAt)
		assert.Equal(t, "message-1", view.ID)
		assert.Equal(t, "Aria", view.Author.Username)
		assert.False(t, view.Deleted)
	})

	t.Run("Edge: a thousand runes are accepted", func(t *testing.T) {
		store := &fakeStore{}
		service := newService(store, member(joinedAt), fakeUsers{username: "Aria"}, now)
		_, err := service.Send(context.Background(), chat.SendCommand{
			CampaignID: "campaign-1",
			UserID:     "user-1",
			Text:       strings.Repeat("a", chat.MaxTextRunes),
		})
		assert.NoError(t, err)
	})

	t.Run("Error: a thousand and one runes are refused", func(t *testing.T) {
		service := newService(&fakeStore{}, member(joinedAt), fakeUsers{username: "Aria"}, now)
		_, err := service.Send(context.Background(), chat.SendCommand{
			CampaignID: "campaign-1",
			UserID:     "user-1",
			Text:       strings.Repeat("a", chat.MaxTextRunes+1),
		})
		assert.ErrorIs(t, err, chat.ErrMessageTooLong)
	})

	t.Run("Error: an empty or whitespace-only message is refused", func(t *testing.T) {
		service := newService(&fakeStore{}, member(joinedAt), fakeUsers{username: "Aria"}, now)
		for _, text := range []string{"", "   ", "\n\t"} {
			_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: text})
			assert.ErrorIs(t, err, chat.ErrMessageEmpty, "text %q", text)
		}
	})

	t.Run("Error: a non-member cannot send", func(t *testing.T) {
		service := newService(&fakeStore{}, fakeMembership{}, fakeUsers{username: "Aria"}, now)
		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})
		require.ErrorIs(t, err, chat.ErrCampaignNotFound)
	})

	t.Run("Error: a membership lookup failure is returned", func(t *testing.T) {
		service := newService(&fakeStore{}, fakeMembership{err: errors.New("db down")}, fakeUsers{username: "Aria"}, now)
		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})
		assert.Error(t, err)
	})

	t.Run("Error: a deleting author cannot send", func(t *testing.T) {
		service := newService(&fakeStore{}, member(joinedAt), fakeUsers{err: chat.ErrAuthorNotFound}, now)
		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})
		require.ErrorIs(t, err, chat.ErrForbidden)
	})

	t.Run("Error: an author lookup failure is returned", func(t *testing.T) {
		service := newService(&fakeStore{}, member(joinedAt), fakeUsers{err: errors.New("db down")}, now)
		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})
		assert.Error(t, err)
	})

	t.Run("Error: an empty author is refused", func(t *testing.T) {
		service := newService(&fakeStore{}, member(joinedAt), fakeUsers{username: "  "}, now)
		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})
		assert.ErrorIs(t, err, chat.ErrAuthorUnavailable)
	})

	t.Run("Error: a store insert failure is returned", func(t *testing.T) {
		service := newService(&fakeStore{insertErr: errors.New("db down")}, member(joinedAt), fakeUsers{username: "Aria"}, now)
		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})
		assert.Error(t, err)
	})
}

func TestService_Delete(t *testing.T) {
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	joinedAt := now.Add(-time.Hour)
	author := chat.Message{ID: "m1", CampaignID: "campaign-1", AuthorID: "user-1", AuthorUsername: "Aria", AuthorRole: "player", Text: "hello", CreatedAt: now.Add(-time.Minute)}
	tombstone := author
	tombstone.Text = ""
	tombstone.Deleted = true
	tombstone.DeletedBy = "user-1"

	t.Run("Happy path: the author deletes their own message", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": author}, deleteMessage: tombstone}
		service := newService(store, member(joinedAt), fakeUsers{}, now)

		view, err := service.Delete(context.Background(), chat.DeleteCommand{CampaignID: "campaign-1", UserID: "user-1", MessageID: "m1"})

		require.NoError(t, err)
		assert.True(t, view.Deleted)
		assert.Empty(t, view.Text)
		assert.Equal(t, "campaign-1/m1", store.deletedID)
		assert.Equal(t, "user-1", store.deletedBy)
		assert.Equal(t, now, store.deletedAt)
	})

	t.Run("Happy path: a GM deletes another member's message", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": author}, deleteMessage: tombstone}
		gm := fakeMembership{member: chat.Member{UserID: "gm-1", Role: "gm", JoinedAt: joinedAt}, ok: true}
		service := newService(store, gm, fakeUsers{}, now)

		_, err := service.Delete(context.Background(), chat.DeleteCommand{CampaignID: "campaign-1", UserID: "gm-1", MessageID: "m1"})

		require.NoError(t, err)
		assert.Equal(t, 1, store.deleteCalls)
	})

	t.Run("Edge: a GM cannot delete a message before their entry milestone", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": author}}
		late := fakeMembership{member: chat.Member{UserID: "gm-1", Role: "gm", JoinedAt: now.Add(-30 * time.Second)}, ok: true}
		service := newService(store, late, fakeUsers{}, now)

		_, err := service.Delete(context.Background(), chat.DeleteCommand{CampaignID: "campaign-1", UserID: "gm-1", MessageID: "m1"})

		require.ErrorIs(t, err, chat.ErrMessageNotFound)
		assert.Zero(t, store.deleteCalls)
	})

	t.Run("Edge: a re-entered author cannot delete a message from before the new milestone", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": author}}
		rejoined := fakeMembership{member: chat.Member{UserID: "user-1", Role: "player", JoinedAt: now.Add(-30 * time.Second)}, ok: true}
		service := newService(store, rejoined, fakeUsers{}, now)

		_, err := service.Delete(context.Background(), chat.DeleteCommand{CampaignID: "campaign-1", UserID: "user-1", MessageID: "m1"})

		require.ErrorIs(t, err, chat.ErrMessageNotFound)
		assert.Zero(t, store.deleteCalls)
	})

	t.Run("Edge: a deleted author is Ex-member in the live tombstone", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": author}, deleteMessage: tombstone}
		service := newService(store, member(joinedAt), fakeUsers{err: chat.ErrAuthorNotFound}, now)

		view, err := service.Delete(context.Background(), chat.DeleteCommand{CampaignID: "campaign-1", UserID: "user-1", MessageID: "m1"})

		require.NoError(t, err)
		assert.Equal(t, "Ex-member", view.Author.Username)
		assert.True(t, view.Author.Deleted)
	})

	t.Run("Error: a player cannot delete another member's message", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": author}}
		player := fakeMembership{member: chat.Member{UserID: "player-2", Role: "player", JoinedAt: joinedAt}, ok: true}
		service := newService(store, player, fakeUsers{}, now)

		_, err := service.Delete(context.Background(), chat.DeleteCommand{CampaignID: "campaign-1", UserID: "player-2", MessageID: "m1"})

		require.ErrorIs(t, err, chat.ErrForbidden)
		assert.Zero(t, store.deleteCalls)
	})

	t.Run("Edge: an already deleted message is returned without another write", func(t *testing.T) {
		deleted := tombstone
		store := &fakeStore{fetched: map[string]chat.Message{"m1": deleted}}
		service := newService(store, member(joinedAt), fakeUsers{}, now)

		view, err := service.Delete(context.Background(), chat.DeleteCommand{CampaignID: "campaign-1", UserID: "user-1", MessageID: "m1"})

		require.NoError(t, err)
		assert.True(t, view.Deleted)
		assert.Zero(t, store.deleteCalls)
	})

	t.Run("Error: a non-member cannot delete", func(t *testing.T) {
		service := newService(&fakeStore{}, fakeMembership{}, fakeUsers{}, now)
		_, err := service.Delete(context.Background(), chat.DeleteCommand{CampaignID: "campaign-1", UserID: "user-1", MessageID: "m1"})
		require.ErrorIs(t, err, chat.ErrCampaignNotFound)
	})

	t.Run("Error: an unknown message is not found", func(t *testing.T) {
		service := newService(&fakeStore{}, member(joinedAt), fakeUsers{}, now)
		_, err := service.Delete(context.Background(), chat.DeleteCommand{CampaignID: "campaign-1", UserID: "user-1", MessageID: "missing"})
		require.ErrorIs(t, err, chat.ErrMessageNotFound)
	})
}

func TestService_History(t *testing.T) {
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	joinedAt := now.Add(-time.Hour)
	first := chat.Message{ID: "m1", CampaignID: "campaign-1", AuthorID: "user-2", AuthorUsername: "Borin", AuthorRole: "player", Text: "first", CreatedAt: joinedAt.Add(time.Minute)}

	t.Run("Happy path: the latest fifty after the entry milestone", func(t *testing.T) {
		store := &fakeStore{history: []chat.Message{first}, historyMore: true}
		service := newService(store, member(joinedAt), fakeUsers{}, now)

		page, err := service.History(context.Background(), chat.HistoryQuery{CampaignID: "campaign-1", UserID: "user-1"})

		require.NoError(t, err)
		assert.Equal(t, "campaign-1", store.historyCampaign)
		assert.Equal(t, joinedAt, store.historyJoinedAt)
		assert.Nil(t, store.historyBefore)
		assert.Equal(t, chat.HistoryLimit, store.historyLimit)
		require.Len(t, page.Messages, 1)
		assert.Equal(t, "first", page.Messages[0].Text)
		assert.True(t, page.HasMore)
	})

	t.Run("Edge: a before cursor is resolved from the store", func(t *testing.T) {
		cursor := chat.Message{ID: "m2", CampaignID: "campaign-1", CreatedAt: now.Add(-time.Minute)}
		store := &fakeStore{fetched: map[string]chat.Message{"m2": cursor}, history: []chat.Message{first}}
		service := newService(store, member(joinedAt), fakeUsers{}, now)

		_, err := service.History(context.Background(), chat.HistoryQuery{CampaignID: "campaign-1", UserID: "user-1", Before: "m2", Limit: 10})

		require.NoError(t, err)
		require.NotNil(t, store.historyBefore)
		assert.Equal(t, cursor.CreatedAt, store.historyBefore.CreatedAt)
		assert.Equal(t, "m2", store.historyBefore.ID)
		assert.Equal(t, 10, store.historyLimit)
	})

	t.Run("Edge: a deleted message is returned as a tombstone", func(t *testing.T) {
		deleted := first
		deleted.Deleted = true
		service := newService(&fakeStore{history: []chat.Message{deleted}}, member(joinedAt), fakeUsers{}, now)

		page, err := service.History(context.Background(), chat.HistoryQuery{CampaignID: "campaign-1", UserID: "user-1"})

		require.NoError(t, err)
		require.Len(t, page.Messages, 1)
		assert.True(t, page.Messages[0].Deleted)
		assert.Empty(t, page.Messages[0].Text)
	})

	t.Run("Edge: a deleted author is shown as Ex-member", func(t *testing.T) {
		gone := first
		gone.AuthorID = "gone"
		gone.AuthorUsername = "Old Name"
		service := newService(&fakeStore{history: []chat.Message{gone}}, member(joinedAt), fakeUsers{err: chat.ErrAuthorNotFound}, now)

		page, err := service.History(context.Background(), chat.HistoryQuery{CampaignID: "campaign-1", UserID: "user-1"})

		require.NoError(t, err)
		require.Len(t, page.Messages, 1)
		assert.Equal(t, "Ex-member", page.Messages[0].Author.Username)
		assert.True(t, page.Messages[0].Author.Deleted)
	})

	t.Run("Error: a cursor before the entry milestone is not found", func(t *testing.T) {
		cursor := chat.Message{ID: "m0", CampaignID: "campaign-1", CreatedAt: joinedAt.Add(-time.Minute)}
		store := &fakeStore{fetched: map[string]chat.Message{"m0": cursor}}
		service := newService(store, member(joinedAt), fakeUsers{}, now)

		_, err := service.History(context.Background(), chat.HistoryQuery{CampaignID: "campaign-1", UserID: "user-1", Before: "m0"})
		require.ErrorIs(t, err, chat.ErrMessageNotFound)
	})

	t.Run("Error: a missing before cursor is not found", func(t *testing.T) {
		service := newService(&fakeStore{}, member(joinedAt), fakeUsers{}, now)
		_, err := service.History(context.Background(), chat.HistoryQuery{CampaignID: "campaign-1", UserID: "user-1", Before: "missing"})
		require.ErrorIs(t, err, chat.ErrMessageNotFound)
	})

	t.Run("Error: a limit outside one to fifty is refused", func(t *testing.T) {
		service := newService(&fakeStore{}, member(joinedAt), fakeUsers{}, now)
		for _, limit := range []int{-1, chat.HistoryLimit + 1} {
			_, err := service.History(context.Background(), chat.HistoryQuery{CampaignID: "campaign-1", UserID: "user-1", Limit: limit})
			assert.ErrorIs(t, err, chat.ErrInvalidLimit)
		}
	})

	t.Run("Error: a non-member sees no history", func(t *testing.T) {
		service := newService(&fakeStore{}, fakeMembership{}, fakeUsers{}, now)
		_, err := service.History(context.Background(), chat.HistoryQuery{CampaignID: "campaign-1", UserID: "user-1"})
		require.ErrorIs(t, err, chat.ErrCampaignNotFound)
	})
}

func TestService_Resume(t *testing.T) {
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	joinedAt := now.Add(-time.Hour)
	cursor := chat.Message{ID: "m1", CampaignID: "campaign-1", CreatedAt: now.Add(-time.Minute)}
	next := chat.Message{ID: "m2", CampaignID: "campaign-1", Text: "next", CreatedAt: now}

	t.Run("Happy path: messages after the last received id", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": cursor}, after: []chat.Message{next}, afterMore: true}
		service := newService(store, member(joinedAt), fakeUsers{}, now)

		page, err := service.Resume(context.Background(), chat.ResumeQuery{CampaignID: "campaign-1", UserID: "user-1", After: "m1"})

		require.NoError(t, err)
		assert.Equal(t, "campaign-1", store.afterCampaign)
		assert.Equal(t, joinedAt, store.afterJoinedAt)
		assert.Equal(t, cursor.CreatedAt, store.afterCursor.CreatedAt)
		assert.Equal(t, "m1", store.afterCursor.ID)
		assert.Equal(t, chat.ResumeLimit, store.afterLimit)
		require.Len(t, page.Messages, 1)
		assert.Equal(t, "next", page.Messages[0].Text)
		assert.True(t, page.HasMore)
	})

	t.Run("Error: an empty cursor is refused", func(t *testing.T) {
		service := newService(&fakeStore{}, member(joinedAt), fakeUsers{}, now)
		_, err := service.Resume(context.Background(), chat.ResumeQuery{CampaignID: "campaign-1", UserID: "user-1"})
		assert.ErrorIs(t, err, chat.ErrInvalidCursor)
	})

	t.Run("Edge: a cursor before the entry milestone is not found", func(t *testing.T) {
		old := chat.Message{ID: "m0", CampaignID: "campaign-1", CreatedAt: joinedAt.Add(-time.Minute)}
		store := &fakeStore{fetched: map[string]chat.Message{"m0": old}}
		service := newService(store, member(joinedAt), fakeUsers{}, now)

		_, err := service.Resume(context.Background(), chat.ResumeQuery{CampaignID: "campaign-1", UserID: "user-1", After: "m0"})
		require.ErrorIs(t, err, chat.ErrMessageNotFound)
	})

	t.Run("Error: a limit above one hundred is refused", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": cursor}}
		service := newService(store, member(joinedAt), fakeUsers{}, now)

		_, err := service.Resume(context.Background(), chat.ResumeQuery{CampaignID: "campaign-1", UserID: "user-1", After: "m1", Limit: chat.ResumeLimit + 1})
		assert.ErrorIs(t, err, chat.ErrInvalidLimit)
	})
}

type fakeLimiter struct {
	allowed    bool
	retryAfter time.Duration
	now        time.Time
	key        string
	calls      int
}

func (l *fakeLimiter) Now() time.Time {
	return l.now
}

func (l *fakeLimiter) Allow(key string, _ time.Time) (bool, time.Duration) {
	l.calls++
	l.key = key
	return l.allowed, l.retryAfter
}

func newLimitedService(store chat.Store, membership chat.Membership, users chat.UserLookup, now time.Time, limiter ratelimit.Allower) *chat.Service {
	return chat.NewService(store, membership, users,
		chat.WithNow(func() time.Time { return now }),
		chat.WithIDGenerator(func() (string, error) { return "message-1", nil }),
		chat.WithRateLimiter(limiter),
	)
}

func TestService_SendRateLimit(t *testing.T) {
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	joinedAt := now.Add(-time.Hour)

	t.Run("Happy path: the limiter key is the campaign and user", func(t *testing.T) {
		store := &fakeStore{}
		limiter := &fakeLimiter{allowed: true, now: now}
		service := newLimitedService(store, member(joinedAt), fakeUsers{username: "Aria"}, now, limiter)

		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})

		require.NoError(t, err)
		assert.Equal(t, "campaign-1:user-1", limiter.key)
		assert.Equal(t, 1, limiter.calls)
		require.Len(t, store.inserted, 1)
	})

	t.Run("Error: a refused send keeps the message out of the store", func(t *testing.T) {
		store := &fakeStore{}
		limiter := &fakeLimiter{allowed: false, retryAfter: 7 * time.Second, now: now}
		service := newLimitedService(store, member(joinedAt), fakeUsers{username: "Aria"}, now, limiter)

		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})

		var rateErr *chat.RateLimitedError
		require.ErrorAs(t, err, &rateErr)
		assert.Equal(t, 7*time.Second, rateErr.RetryAfter)
		assert.Empty(t, store.inserted)
	})

	t.Run("Edge: an invalid text does not consume a limiter slot", func(t *testing.T) {
		limiter := &fakeLimiter{allowed: true, now: now}
		service := newLimitedService(&fakeStore{}, member(joinedAt), fakeUsers{username: "Aria"}, now, limiter)

		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: " "})

		require.ErrorIs(t, err, chat.ErrMessageEmpty)
		assert.Zero(t, limiter.calls)
	})
}

func TestService_RateLimitTenPerThirtySeconds(t *testing.T) {
	now := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	joinedAt := now.Add(-time.Hour)
	limiter := ratelimit.New(10, 30*time.Second, func() time.Time { return now })
	service := newLimitedService(&fakeStore{}, member(joinedAt), fakeUsers{username: "Aria"}, now, limiter)

	for i := 0; i < 10; i++ {
		_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})
		require.NoError(t, err, "message %d", i+1)
	}

	_, err := service.Send(context.Background(), chat.SendCommand{CampaignID: "campaign-1", UserID: "user-1", Text: "hello"})
	var rateErr *chat.RateLimitedError
	require.ErrorAs(t, err, &rateErr)
	assert.Equal(t, 30*time.Second, rateErr.RetryAfter)
}

func TestService_ResumeDeletedAfter(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	joinedAt := now.Add(-time.Hour)
	cursor := chat.Message{ID: "m1", CampaignID: "campaign-1", AuthorID: "user-1", CreatedAt: now.Add(-30 * time.Minute)}
	deletedAt := now.Add(-10 * time.Minute)
	tombstone := chat.Message{ID: "m0", CampaignID: "campaign-1", AuthorID: "user-1", CreatedAt: now.Add(-40 * time.Minute), Deleted: true, DeletedAt: &deletedAt}
	next := chat.Message{ID: "m2", CampaignID: "campaign-1", AuthorID: "user-1", Text: "next", CreatedAt: now.Add(-5 * time.Minute)}

	t.Run("Happy path: tombstones from the interval join the page without their text", func(t *testing.T) {
		store := &fakeStore{
			fetched:      map[string]chat.Message{"m1": cursor},
			after:        []chat.Message{next},
			deletedAfter: []chat.Message{tombstone},
		}
		service := newService(store, member(joinedAt), fakeUsers{username: "Aria"}, now)

		page, err := service.Resume(context.Background(), chat.ResumeQuery{
			CampaignID: "campaign-1", UserID: "user-1", After: "m1",
			DeletedAfter: now.Add(-20 * time.Minute).Format(time.RFC3339),
		})

		require.NoError(t, err)
		assert.Equal(t, 1, store.deletedAfterCalls)
		assert.Equal(t, "campaign-1", store.deletedCampaign)
		assert.Equal(t, joinedAt, store.deletedJoinedAt)
		assert.True(t, store.deletedAfterCursor.Equal(now.Add(-20*time.Minute)))
		assert.Equal(t, chat.ResumeLimit, store.deletedAfterLimit)
		require.Len(t, page.Messages, 2)
		assert.Equal(t, "m0", page.Messages[0].ID)
		assert.True(t, page.Messages[0].Deleted)
		assert.Empty(t, page.Messages[0].Text)
		assert.Equal(t, "m2", page.Messages[1].ID)
		require.NotNil(t, page.DeletedCursor)
		assert.True(t, page.DeletedCursor.Equal(deletedAt))
		assert.Equal(t, "m2", page.AfterCursor)
		assert.True(t, page.SyncedAt.Equal(now))
	})

	t.Run("Happy path: absent deleted_after keeps the previous behavior", func(t *testing.T) {
		store := &fakeStore{
			fetched: map[string]chat.Message{"m1": cursor},
			after:   []chat.Message{next},
		}
		service := newService(store, member(joinedAt), fakeUsers{username: "Aria"}, now)

		page, err := service.Resume(context.Background(), chat.ResumeQuery{
			CampaignID: "campaign-1", UserID: "user-1", After: "m1",
		})

		require.NoError(t, err)
		assert.Zero(t, store.deletedAfterCalls, "no deleted_after means no tombstone scan")
		require.Len(t, page.Messages, 1)
		assert.Nil(t, page.DeletedCursor)
		assert.False(t, page.DeletedHasMore)
		assert.True(t, page.SyncedAt.Equal(now))
	})

	t.Run("Edge: a future deleted_after is clamped to the sync instant", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": cursor}}
		service := newService(store, member(joinedAt), fakeUsers{username: "Aria"}, now)

		_, err := service.Resume(context.Background(), chat.ResumeQuery{
			CampaignID: "campaign-1", UserID: "user-1", After: "m1",
			DeletedAfter: now.Add(time.Hour).Format(time.RFC3339),
		})

		require.NoError(t, err)
		assert.True(t, store.deletedAfterCursor.Equal(now))
	})

	t.Run("Edge: a deleted_after before the entry milestone is clamped to it", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": cursor}}
		service := newService(store, member(joinedAt), fakeUsers{username: "Aria"}, now)

		_, err := service.Resume(context.Background(), chat.ResumeQuery{
			CampaignID: "campaign-1", UserID: "user-1", After: "m1",
			DeletedAfter: joinedAt.Add(-time.Hour).Format(time.RFC3339),
		})

		require.NoError(t, err)
		assert.True(t, store.deletedAfterCursor.Equal(joinedAt))
	})

	t.Run("Error: a malformed deleted_after is refused", func(t *testing.T) {
		store := &fakeStore{fetched: map[string]chat.Message{"m1": cursor}}
		service := newService(store, member(joinedAt), fakeUsers{username: "Aria"}, now)

		_, err := service.Resume(context.Background(), chat.ResumeQuery{
			CampaignID: "campaign-1", UserID: "user-1", After: "m1", DeletedAfter: "yesterday",
		})

		require.ErrorIs(t, err, chat.ErrInvalidDeletedAfter)
		assert.Zero(t, store.deletedAfterCalls)
	})
}
