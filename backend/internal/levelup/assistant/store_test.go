package assistant_test

import (
	"context"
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

func TestLevelUpIndexes(t *testing.T) {
	mdb := dbtest.Database(t)
	require.NoError(t, db.EnsureIndexes(context.Background(), mdb))

	tests := []struct {
		name       string
		collection string
		index      string
		unique     bool
		expires    bool
	}{
		{name: "Happy path: one open job per user", collection: "level_ups", index: "level_ups_active_user_id_unique", unique: true},
		{name: "Happy path: jobs are found by owner", collection: "level_ups", index: "level_ups_user_id"},
		{name: "Happy path: jobs expire", collection: "level_ups", index: "level_ups_expires_at_ttl", expires: true},
		{name: "Happy path: usage is unique per user and day", collection: "level_up_usage", index: "level_up_usage_user_day_unique", unique: true},
		{name: "Happy path: usage expires", collection: "level_up_usage", index: "level_up_usage_expires_at_ttl", expires: true},
		{name: "Happy path: the cap expires", collection: "level_up_cap", index: "level_up_cap_expires_at_ttl", expires: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cursor, err := mdb.Collection(tc.collection).Indexes().List(context.Background())
			require.NoError(t, err)
			var indexes []struct {
				Name               string `bson:"name"`
				Unique             bool   `bson:"unique"`
				ExpireAfterSeconds *int32 `bson:"expireAfterSeconds"`
			}
			require.NoError(t, cursor.All(context.Background(), &indexes))
			for _, index := range indexes {
				if index.Name != tc.index {
					continue
				}
				assert.Equal(t, tc.unique, index.Unique)
				if tc.expires {
					require.NotNil(t, index.ExpireAfterSeconds)
					assert.Zero(t, *index.ExpireAfterSeconds)
				}
				return
			}
			t.Fatalf("index %s is missing", tc.index)
		})
	}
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
