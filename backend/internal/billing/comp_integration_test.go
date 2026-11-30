package billing_test

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/billing"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMongoStore_CompLifecycle(t *testing.T) {
	ctx := context.Background()
	client := dbtest.Client(t)
	mdb := dbtest.Adopt(t, client, dbtest.NewDatabaseName(t))
	require.NoError(t, db.EnsureIndexes(ctx, mdb))
	store := billing.NewMongoStore(mdb)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	comp := billing.Subscription{
		ID:               "01900000-0000-7000-8000-00000000d001",
		UserID:           "01900000-0000-7000-8000-00000000d002",
		PlanID:           "paid",
		Provider:         billing.ProviderComp,
		Status:           billing.StatusActive,
		CurrentPeriodEnd: ptr(now.Add(-time.Minute)),
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	require.NoError(t, store.InsertComp(ctx, comp))

	t.Run("Happy path: the live comp is found and the latest comp is returned", func(t *testing.T) {
		live, found, err := store.FindLive(ctx, comp.UserID)
		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, comp.ID, live.ID)

		latest, found, err := store.LatestComp(ctx, comp.UserID)
		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, comp.ID, latest.ID)
	})

	t.Run("Happy path: the expired comp is claimed and canceled", func(t *testing.T) {
		claimed, err := store.ClaimExpiredComps(ctx, now, time.Minute, 10)
		require.NoError(t, err)
		require.Len(t, claimed, 1)
		assert.Equal(t, comp.ID, claimed[0].ID)
		assert.Equal(t, 1, claimed[0].CompExpiryAttempts)

		canceled, err := store.CancelExpiredComp(ctx, comp.ID, now)
		require.NoError(t, err)
		assert.True(t, canceled)

		_, found, err := store.FindLive(ctx, comp.UserID)
		require.NoError(t, err)
		assert.False(t, found)
	})

	t.Run("Edge: canceling an already canceled comp matches nothing", func(t *testing.T) {
		canceled, err := store.CancelComp(ctx, comp.ID, now)
		require.NoError(t, err)
		assert.False(t, canceled)
	})
}

func ptr(value time.Time) *time.Time {
	return &value
}
