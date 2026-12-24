package generation_test

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/generation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func succeededStoreDoc(t *testing.T, s *generation.MongoStore, id, user string, created time.Time) {
	t.Helper()
	doc := queuedDoc(id, user, created)
	require.NoError(t, s.Insert(context.Background(), doc))
	_, _, err := s.ClaimQueued(context.Background(), id, created, time.Hour)
	require.NoError(t, err)
	ok, err := s.Complete(context.Background(), id, map[string]any{"name": "Brom"}, generation.Metadata{Seed: 1})
	require.NoError(t, err)
	require.True(t, ok)
}

func TestMongoStore_NewestNotFailedReturnsLatestByCreation(t *testing.T) {
	t.Run("Happy path: the newest document of the user that is not failed is returned", func(t *testing.T) {
		s, _ := newStore(t)
		succeededStoreDoc(t, s, jobA, userID, jobStart)
		require.NoError(t, s.Insert(context.Background(), queuedDoc(jobB, userID, jobStart.Add(time.Minute))))

		doc, found, err := s.NewestNotFailed(context.Background(), userID)
		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, jobB, doc.ID)
	})

	t.Run("Edge: a failed newest generation is skipped so an earlier succeeded draft is returned", func(t *testing.T) {
		s, _ := newStore(t)
		succeededStoreDoc(t, s, jobA, userID, jobStart)
		require.NoError(t, s.Insert(context.Background(), queuedDoc(jobB, userID, jobStart.Add(time.Minute))))
		_, failed, err := s.FailQueued(context.Background(), jobB, "provider_failed")
		require.NoError(t, err)
		require.True(t, failed)

		doc, found, err := s.NewestNotFailed(context.Background(), userID)
		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, jobA, doc.ID)
		assert.Equal(t, generation.StatusSucceeded, doc.Status)
	})

	t.Run("Edge: only failed generations find none", func(t *testing.T) {
		s, _ := newStore(t)
		require.NoError(t, s.Insert(context.Background(), queuedDoc(jobA, userID, jobStart)))
		_, _, err := s.FailQueued(context.Background(), jobA, "provider_failed")
		require.NoError(t, err)

		_, found, err := s.NewestNotFailed(context.Background(), userID)
		require.NoError(t, err)
		assert.False(t, found)
	})

	t.Run("Edge: a newer generation of another user is not returned", func(t *testing.T) {
		s, _ := newStore(t)
		succeededStoreDoc(t, s, jobA, userID, jobStart)
		require.NoError(t, s.Insert(context.Background(), queuedDoc(jobB, otherUser, jobStart.Add(time.Minute))))

		doc, found, err := s.NewestNotFailed(context.Background(), userID)
		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, jobA, doc.ID)
	})

	t.Run("Edge: a user without generations finds none", func(t *testing.T) {
		s, _ := newStore(t)
		_, found, err := s.NewestNotFailed(context.Background(), userID)
		require.NoError(t, err)
		assert.False(t, found)
	})

	t.Run("Edge: documents created at the same instant are ordered by id", func(t *testing.T) {
		s, _ := newStore(t)
		require.NoError(t, s.Insert(context.Background(), queuedDoc(jobA, userID, jobStart)))
		require.NoError(t, s.Insert(context.Background(), queuedDoc(jobB, userID, jobStart)))

		doc, found, err := s.NewestNotFailed(context.Background(), userID)
		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, jobB, doc.ID)
	})
}

func TestMongoStore_DiscardSucceeded(t *testing.T) {
	t.Run("Happy path: a succeeded draft keeps its row with discarded_at and loses values and concept", func(t *testing.T) {
		s, mdb := newStore(t)
		succeededStoreDoc(t, s, jobA, userID, jobStart)
		discardedAt := jobStart.Add(time.Minute)

		ok, err := s.Discard(context.Background(), userID, jobA, discardedAt)
		require.NoError(t, err)
		assert.True(t, ok)

		raw := readRaw(t, mdb, jobA)
		assert.Equal(t, discardedAt.UTC(), raw["discarded_at"].(bson.DateTime).Time().UTC())
		assert.NotContains(t, raw, "values")
		assert.NotContains(t, raw, "concept")
		assert.Equal(t, "succeeded", raw["status"])
	})

	t.Run("Edge: a repeat discard matches nothing", func(t *testing.T) {
		s, _ := newStore(t)
		succeededStoreDoc(t, s, jobA, userID, jobStart)
		_, err := s.Discard(context.Background(), userID, jobA, jobStart)
		require.NoError(t, err)

		ok, err := s.Discard(context.Background(), userID, jobA, jobStart)
		require.NoError(t, err)
		assert.False(t, ok)
	})

	t.Run("Error: a foreign owner, a running job or an unknown id matches nothing", func(t *testing.T) {
		s, _ := newStore(t)
		succeededStoreDoc(t, s, jobA, userID, jobStart)
		require.NoError(t, s.Insert(context.Background(), queuedDoc(jobB, userID, jobStart)))

		for _, tc := range []struct{ user, id string }{{otherUserID, jobA}, {userID, jobB}, {userID, jobC}} {
			ok, err := s.Discard(context.Background(), tc.user, tc.id, jobStart)
			require.NoError(t, err)
			assert.False(t, ok)
		}
	})

	t.Run("Edge: a discarded draft reads as not found and cannot be accepted", func(t *testing.T) {
		s, _ := newStore(t)
		succeededStoreDoc(t, s, jobA, userID, jobStart)
		_, err := s.Discard(context.Background(), userID, jobA, jobStart)
		require.NoError(t, err)

		_, err = s.FindOwned(context.Background(), userID, jobA)
		require.ErrorIs(t, err, generation.ErrNotFound)
		marked, err := s.MarkAccepted(context.Background(), userID, jobA, jobC)
		require.NoError(t, err)
		assert.False(t, marked)
	})

	t.Run("Edge: a discarded draft stays the newest document of its user", func(t *testing.T) {
		s, _ := newStore(t)
		succeededStoreDoc(t, s, jobA, userID, jobStart)
		succeededStoreDoc(t, s, jobB, userID, jobStart.Add(time.Minute))
		_, err := s.Discard(context.Background(), userID, jobB, jobStart.Add(2*time.Minute))
		require.NoError(t, err)

		doc, found, err := s.NewestNotFailed(context.Background(), userID)
		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, jobB, doc.ID)
		assert.NotNil(t, doc.DiscardedAt)
	})
}

func TestMongoStore_FinishedAtRecorded(t *testing.T) {
	t.Run("Happy path: a completed job stores finished_at", func(t *testing.T) {
		s, mdb := newStore(t)
		require.NoError(t, s.Insert(context.Background(), queuedDoc(jobA, userID, jobStart)))
		_, _, err := s.ClaimQueued(context.Background(), jobA, jobStart, time.Hour)
		require.NoError(t, err)
		finished := jobStart.Add(time.Second)

		ok, err := s.Complete(context.Background(), jobA, map[string]any{"name": "Brom"}, generation.Metadata{FinishedAt: finished})
		require.NoError(t, err)
		require.True(t, ok)

		raw := readRaw(t, mdb, jobA)
		assert.Equal(t, finished.UTC(), raw["finished_at"].(bson.DateTime).Time().UTC())
	})

	t.Run("Edge: a document written before finished_at existed reads without it", func(t *testing.T) {
		s, _ := newStore(t)
		succeededStoreDoc(t, s, jobA, userID, jobStart)

		doc, err := s.FindOwned(context.Background(), userID, jobA)
		require.NoError(t, err)
		assert.Nil(t, doc.FinishedAt)
	})

	t.Run("Happy path: a failed job stores finished_at", func(t *testing.T) {
		s, mdb := newStore(t)
		runningDocFor(t, s, jobA, userID, jobStart.Add(time.Hour))
		finished := jobStart.Add(time.Second)

		_, failed, err := s.FailRunning(context.Background(), jobA, generation.ErrorCodeProviderFailed, generation.Metadata{FinishedAt: finished})
		require.NoError(t, err)
		require.True(t, failed)

		raw := readRaw(t, mdb, jobA)
		assert.Equal(t, finished.UTC(), raw["finished_at"].(bson.DateTime).Time().UTC())
	})
}
