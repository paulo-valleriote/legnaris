package assistant_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	player = "0196e4f2-6a1b-7c3d-8e4f-5a6b7c8d9e0f"
	other  = "0196e4f2-6a1b-7c3d-8e4f-5a6b7c8d9e10"
	jobA   = "0190a1b2-0000-7000-8000-0000000000a1"
	jobB   = "0190a1b2-0000-7000-8000-0000000000b2"
	today  = "2026-11-14"
)

var expires = time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

func newStore(t *testing.T) *assistant.MongoStore {
	t.Helper()
	mdb := dbtest.Database(t)
	require.NoError(t, db.EnsureIndexes(context.Background(), mdb))
	return assistant.NewMongoStore(mdb)
}

func queued(id, user string) assistant.Job {
	return assistant.Job{
		ID: id, UserID: user, SheetID: jobB, SheetVersion: 3, Locale: "en", Request: "protect my allies",
		Status: assistant.StatusQueued, ActiveUserID: user, DayUTC: today, CreatedAt: expires.Add(-time.Hour), ExpiresAt: expires,
	}
}

func reserve(t *testing.T, store *assistant.MongoStore, user string) assistant.Refusal {
	t.Helper()
	refusal, err := store.ReserveDaily(context.Background(), user, today, expires)
	require.NoError(t, err)
	return refusal
}

func TestMongoStoreJobs(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	require.NoError(t, store.Insert(ctx, queued(jobA, player)))

	t.Run("Happy path: an open job is found for its player only", func(t *testing.T) {
		open, err := store.HasOpen(ctx, player)
		require.NoError(t, err)
		assert.True(t, open)

		open, err = store.HasOpen(ctx, other)
		require.NoError(t, err)
		assert.False(t, open)
	})

	t.Run("Edge: a second open job of the same player is refused", func(t *testing.T) {
		require.ErrorIs(t, store.Insert(ctx, queued(jobB, player)), assistant.ErrActiveExists)
	})

	t.Run("Edge: another player is not blocked", func(t *testing.T) {
		require.NoError(t, store.Insert(ctx, queued(jobB, other)))
	})

	t.Run("Edge: closed jobs of one player do not block each other", func(t *testing.T) {
		for _, id := range []string{"0190a1b2-0000-7000-8000-0000000000c3", "0190a1b2-0000-7000-8000-0000000000d4"} {
			closed := queued(id, player)
			closed.Status, closed.ActiveUserID = assistant.StatusSucceeded, ""

			require.NoError(t, store.Insert(ctx, closed))
		}
	})

	t.Run("Happy path: the owner reads the stored job", func(t *testing.T) {
		job, err := store.FindOwned(ctx, player, jobA)

		require.NoError(t, err)
		assert.Equal(t, queued(jobA, player), job)
	})

	t.Run("Error: the job of another player is not found", func(t *testing.T) {
		_, err := store.FindOwned(ctx, other, jobA)

		require.ErrorIs(t, err, assistant.ErrNotFound)
	})
}

func TestMongoStoreReserveDaily(t *testing.T) {
	ctx := context.Background()

	t.Run("Edge: the sixth request is refused and another player still has theirs", func(t *testing.T) {
		store := newStore(t)
		for range assistant.DailyRequests {
			require.Equal(t, assistant.Allowed, reserve(t, store, player))
		}

		assert.Equal(t, assistant.RequestsExhausted, reserve(t, store, player))
		assert.Equal(t, assistant.Allowed, reserve(t, store, other))
	})

	t.Run("Edge: refunds return requests but never a started job", func(t *testing.T) {
		store := newStore(t)
		for range assistant.DailyStarts {
			require.Equal(t, assistant.Allowed, reserve(t, store, player))
			require.NoError(t, store.RefundDaily(ctx, player, today))
		}

		assert.Equal(t, assistant.StartsExhausted, reserve(t, store, player))
	})

	t.Run("Edge: a refund with nothing reserved does not grant an extra request", func(t *testing.T) {
		store := newStore(t)
		require.NoError(t, store.RefundDaily(ctx, player, today))
		require.Equal(t, assistant.Allowed, reserve(t, store, player))
		require.NoError(t, store.RefundDaily(ctx, player, today))
		require.NoError(t, store.RefundDaily(ctx, player, today))
		for range assistant.DailyRequests {
			require.Equal(t, assistant.Allowed, reserve(t, store, player))
		}

		assert.Equal(t, assistant.RequestsExhausted, reserve(t, store, player))
	})

	t.Run("Edge: concurrent reservations never pass the daily requests", func(t *testing.T) {
		store := newStore(t)
		var allowed atomic.Int32
		var group sync.WaitGroup
		for range 3 * assistant.DailyRequests {
			group.Go(func() {
				refusal, err := store.ReserveDaily(ctx, player, today, expires)
				if assert.NoError(t, err) && refusal == assistant.Allowed {
					allowed.Add(1)
				}
			})
		}
		group.Wait()

		assert.EqualValues(t, assistant.DailyRequests, allowed.Load())
	})
}

func TestMongoStoreReserveCap(t *testing.T) {
	tests := []struct {
		name     string
		limit    int
		before   int
		wantUsed int
		wantOK   bool
	}{
		{name: "Happy path: a reservation under the limit is counted", limit: 2, before: 1, wantUsed: 2, wantOK: true},
		{name: "Edge: the limit is not passed", limit: 2, before: 2, wantUsed: 2},
		{name: "Edge: a zero limit refuses the first reservation", limit: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newStore(t)
			for range tc.before {
				_, _, err := store.ReserveCap(context.Background(), today, tc.limit, expires)
				require.NoError(t, err)
			}

			used, ok, err := store.ReserveCap(context.Background(), today, tc.limit, expires)

			require.NoError(t, err)
			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantUsed, used)
		})
	}
}

func TestMongoStoreCancelledContext(t *testing.T) {
	store := newStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	t.Run("Error: every operation reports the failure and no domain answer", func(t *testing.T) {
		err := store.Insert(ctx, queued(jobA, player))
		require.ErrorIs(t, err, context.Canceled)
		require.NotErrorIs(t, err, assistant.ErrActiveExists)
		_, err = store.FindOwned(ctx, player, jobA)
		require.ErrorIs(t, err, context.Canceled)
		require.NotErrorIs(t, err, assistant.ErrNotFound)
		_, err = store.ReserveDaily(ctx, player, today, expires)
		require.ErrorIs(t, err, context.Canceled)
		require.ErrorIs(t, store.RefundDaily(ctx, player, today), context.Canceled)
		_, _, err = store.ReserveCap(ctx, today, 1, expires)
		require.ErrorIs(t, err, context.Canceled)
	})
}

func TestMongoStoreCountersAreItsOwn(t *testing.T) {
	ctx := context.Background()
	mdb := dbtest.Database(t)
	require.NoError(t, db.EnsureIndexes(ctx, mdb))
	store := assistant.NewMongoStore(mdb)
	require.Equal(t, assistant.Allowed, reserve(t, store, player))
	_, _, err := store.ReserveCap(ctx, today, 1, expires)
	require.NoError(t, err)

	tests := []struct {
		name       string
		collection string
		rows       int64
	}{
		{name: "Happy path: the user allowance is stored apart", collection: "level_up_usage", rows: 1},
		{name: "Happy path: the global cap is stored apart", collection: "level_up_cap", rows: 1},
		{name: "Edge: the generation quota is untouched", collection: "generation_usage"},
		{name: "Edge: the generation cap is untouched", collection: "generation_cap"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := mdb.Collection(tc.collection).CountDocuments(ctx, bson.D{})

			require.NoError(t, err)
			assert.Equal(t, tc.rows, rows)
		})
	}
}

func TestMongoStoreRemoveByUserID(t *testing.T) {
	day := "2026-11-14"
	expires := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		statuses     []assistant.Status
		reserve      int
		wantRequests int
		wantStarts   int
	}{
		{name: "Edge: a user with no job is left untouched", reserve: 1, wantRequests: 1, wantStarts: 1},
		{name: "Edge: finished jobs are removed without a refund", statuses: []assistant.Status{assistant.StatusSucceeded, assistant.StatusFailed}, reserve: 2, wantRequests: 2, wantStarts: 2},
		{name: "Edge: a queued job is refunded but its start stays counted", statuses: []assistant.Status{assistant.StatusQueued}, reserve: 1, wantRequests: 0, wantStarts: 1},
		{name: "Happy path: a running job is refunded once and every job is removed", statuses: []assistant.Status{assistant.StatusRunning, assistant.StatusSucceeded}, reserve: 2, wantRequests: 1, wantStarts: 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mdb := dbtest.Database(t)
			store := assistant.NewMongoStore(mdb)
			ctx := context.Background()
			for range tc.reserve {
				refusal, err := store.ReserveDaily(ctx, "user-1", day, expires)
				require.NoError(t, err)
				require.Equal(t, assistant.Allowed, refusal)
			}
			for i, status := range tc.statuses {
				job := assistant.Job{ID: fmt.Sprintf("job-%d", i), UserID: "user-1", Status: status, DayUTC: day, ExpiresAt: expires}
				require.NoError(t, store.Insert(ctx, job))
			}
			require.NoError(t, store.Insert(ctx, assistant.Job{ID: "other", UserID: "user-2", Status: assistant.StatusQueued, DayUTC: day, ExpiresAt: expires}))

			require.NoError(t, store.RemoveByUserID(ctx, "user-1"))
			require.NoError(t, store.RemoveByUserID(ctx, "user-1"), "a second removal must be a no-op")

			left, err := mdb.Collection(assistant.JobsCollection).CountDocuments(ctx, bson.D{})
			require.NoError(t, err)
			assert.Equal(t, int64(1), left, "only the other user's job stays")

			var usage struct {
				Requests int `bson:"requests"`
				Starts   int `bson:"starts"`
			}
			require.NoError(t, mdb.Collection(assistant.UsageCollection).FindOne(ctx, bson.D{{Key: "user_id", Value: "user-1"}}).Decode(&usage))
			assert.Equal(t, tc.wantRequests, usage.Requests)
			assert.Equal(t, tc.wantStarts, usage.Starts)
		})
	}
}

func TestMongoStoreDailyUsage(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)

	t.Run("Edge: a day without a row reads as unused", func(t *testing.T) {
		usage, err := store.DailyUsage(ctx, player, today)
		require.NoError(t, err)
		assert.Equal(t, assistant.Usage{}, usage)
	})

	require.Equal(t, assistant.Allowed, reserve(t, store, player))
	require.Equal(t, assistant.Allowed, reserve(t, store, other))

	t.Run("Happy path: a reservation is read back", func(t *testing.T) {
		usage, err := store.DailyUsage(ctx, player, today)
		require.NoError(t, err)
		assert.Equal(t, assistant.Usage{Requests: 1, Starts: 1}, usage)
	})

	t.Run("Happy path: deleting the day resets only that player, and again is a no-op", func(t *testing.T) {
		require.NoError(t, store.DeleteDaily(ctx, player, today))
		require.NoError(t, store.DeleteDaily(ctx, player, today))

		usage, err := store.DailyUsage(ctx, player, today)
		require.NoError(t, err)
		assert.Equal(t, assistant.Usage{}, usage)

		usage, err = store.DailyUsage(ctx, other, today)
		require.NoError(t, err)
		assert.Equal(t, assistant.Usage{Requests: 1, Starts: 1}, usage)
	})

	t.Run("Error: a cancelled context reports the failure", func(t *testing.T) {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		_, err := store.DailyUsage(cancelled, player, today)
		require.ErrorIs(t, err, context.Canceled)
		require.ErrorIs(t, store.DeleteDaily(cancelled, player, today), context.Canceled)
	})
}

func TestMongoStoreResultRoundTrip(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	job := queued(jobA, player)
	job.Status, job.Step, job.ErrorCode, job.ActiveUserID = assistant.StatusSucceeded, assistant.StepChecking, "SOME_CODE", ""
	job.Result = &assistant.Result{Class: "Barbarian", From: 2, Advice: []assistant.Advice{{
		ChoiceID: "skills", Suggested: []string{"athletics"},
		Options: []assistant.Reason{{OptionID: "athletics", Text: "because", PassageID: "p1"}},
	}}}
	require.NoError(t, store.Insert(ctx, job))

	stored, err := store.FindOwned(ctx, player, jobA)

	require.NoError(t, err)
	assert.Equal(t, job.Step, stored.Step)
	assert.Equal(t, job.ErrorCode, stored.ErrorCode)
	assert.Equal(t, job.Result, stored.Result)
}
