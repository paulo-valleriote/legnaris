package assistant_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMongoStoreSweep(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	require.NoError(t, store.Insert(ctx, queued(jobA, player)))
	created := queued(jobA, player).CreatedAt
	now := created.Add(time.Minute)

	t.Run("Happy path: a queued job is claimed for publishing once per lease", func(t *testing.T) {
		jobs, err := store.ClaimUnpublished(ctx, now, time.Minute, 5)
		require.NoError(t, err)
		require.Len(t, jobs, 1)

		jobs, err = store.ClaimUnpublished(ctx, now, time.Minute, 5)
		require.NoError(t, err)
		assert.Empty(t, jobs)

		require.NoError(t, store.ReschedulePublish(ctx, jobA, now))
		jobs, err = store.ClaimUnpublished(ctx, now, time.Minute, 5)
		require.NoError(t, err)
		require.Len(t, jobs, 1)
		assert.Equal(t, 1, jobs[0].PublishAttempts)

		oldest, found, err := store.OldestQueued(ctx)
		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, created, oldest)
	})

	t.Run("Edge: a running job is reaped only after its lease", func(t *testing.T) {
		_, claimed, err := store.ClaimQueued(ctx, jobA, now.Add(time.Hour))
		require.NoError(t, err)
		require.True(t, claimed)

		jobs, err := store.ClaimExpired(ctx, now, time.Minute, 5)
		require.NoError(t, err)
		assert.Empty(t, jobs)
		_, failed, err := store.FailExpired(ctx, jobA, now, "lease_expired")
		require.NoError(t, err)
		assert.False(t, failed)

		later := now.Add(2 * time.Hour)
		jobs, err = store.ClaimExpired(ctx, later, time.Minute, 5)
		require.NoError(t, err)
		require.Len(t, jobs, 1)
		require.NoError(t, store.RescheduleExpired(ctx, jobA, later))
		jobs, err = store.ClaimExpired(ctx, later, time.Minute, 5)
		require.NoError(t, err)
		require.Len(t, jobs, 1)
		assert.Equal(t, 1, jobs[0].ReapAttempts)

		before, failed, err := store.FailExpired(ctx, jobA, later, "lease_expired")
		require.NoError(t, err)
		require.True(t, failed)
		assert.Equal(t, player, before.UserID)

		_, found, err := store.OldestRunning(ctx)
		require.NoError(t, err)
		assert.False(t, found)
	})

	t.Run("Edge: a queued job past the publish cap fails once", func(t *testing.T) {
		require.NoError(t, store.Insert(ctx, queued(jobB, other)))

		_, failed, err := store.FailQueued(ctx, jobB, "publish_failed")
		require.NoError(t, err)
		require.True(t, failed)

		_, failed, err = store.FailQueued(ctx, jobB, "publish_failed")
		require.NoError(t, err)
		assert.False(t, failed)
	})
}

func TestMongoStoreSweepRefundIsAtomic(t *testing.T) {
	ctx := context.Background()
	mdb := dbtest.Database(t)
	require.NoError(t, db.EnsureIndexes(ctx, mdb))
	store := assistant.NewMongoStore(mdb)
	require.NoError(t, store.Insert(ctx, queued(jobA, player)))
	down := errors.New("refund down")

	err := db.NewTransactor(mdb.Client(), nil).WithTransaction(ctx, func(txCtx context.Context) error {
		if _, _, err := store.FailQueued(txCtx, jobA, "publish_failed"); err != nil {
			return err
		}
		return down
	})

	require.ErrorIs(t, err, down)
	job, err := store.FindOwned(ctx, player, jobA)
	require.NoError(t, err)
	assert.Equal(t, assistant.StatusQueued, job.Status)
}
