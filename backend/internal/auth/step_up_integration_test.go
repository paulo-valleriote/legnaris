package auth_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/auth"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"
	"legnaris/backend/shared/idgen"
)

func newStepUpGrant(t *testing.T, hash, userID, action string, expires time.Time) *auth.StepUpGrant {
	t.Helper()
	id, err := idgen.New()
	require.NoError(t, err)
	return &auth.StepUpGrant{
		ID: id, TokenHash: hash, UserID: userID, Action: action,
		ExpiresAt: expires, CreatedAt: time.Now(),
	}
}

func TestIntegration_StepUpGrantStore(t *testing.T) {
	ctx := context.Background()
	mdb := dbtest.Database(t)
	require.NoError(t, db.EnsureIndexes(ctx, mdb))
	store := auth.NewStepUpGrantStore(mdb)
	now := time.Now()

	t.Run("Happy path: only one of two parallel consumptions wins", func(t *testing.T) {
		grant := newStepUpGrant(t, "parallel-hash", validUserID, auth.StepUpActionCancel, now.Add(time.Minute))
		require.NoError(t, store.Create(ctx, grant))

		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i := range errs {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				_, errs[index] = store.Consume(ctx, grant.TokenHash, validUserID, auth.StepUpActionCancel, now)
			}(i)
		}
		wg.Wait()
		var consumed, rejected int
		for _, err := range errs {
			switch {
			case err == nil:
				consumed++
			case errors.Is(err, auth.ErrStepUpGrantUnusable):
				rejected++
			default:
				t.Fatalf("unexpected error: %v", err)
			}
		}
		assert.Equal(t, 1, consumed)
		assert.Equal(t, 1, rejected)
	})

	t.Run("Error: a foreign action or user is not found", func(t *testing.T) {
		grant := newStepUpGrant(t, "foreign-hash", validUserID, auth.StepUpActionCancel, now.Add(time.Minute))
		require.NoError(t, store.Create(ctx, grant))

		_, err := store.Consume(ctx, grant.TokenHash, validUserID, auth.StepUpActionRefund, now)
		require.ErrorIs(t, err, auth.ErrStepUpGrantNotFound)
		_, err = store.Consume(ctx, grant.TokenHash, "01900000-0000-7000-8000-0000000000aa", auth.StepUpActionCancel, now)
		require.ErrorIs(t, err, auth.ErrStepUpGrantNotFound)
	})

	t.Run("Error: an expired grant is unusable", func(t *testing.T) {
		grant := newStepUpGrant(t, "expired-hash", validUserID, auth.StepUpActionRefund, now.Add(-time.Minute))
		require.NoError(t, store.Create(ctx, grant))

		_, err := store.Consume(ctx, grant.TokenHash, validUserID, auth.StepUpActionRefund, now)
		require.ErrorIs(t, err, auth.ErrStepUpGrantUnusable)
	})

	t.Run("Error: a used grant is unusable", func(t *testing.T) {
		grant := newStepUpGrant(t, "used-hash", validUserID, auth.StepUpActionCancel, now.Add(time.Minute))
		require.NoError(t, store.Create(ctx, grant))
		_, err := store.Consume(ctx, grant.TokenHash, validUserID, auth.StepUpActionCancel, now)
		require.NoError(t, err)

		_, err = store.Consume(ctx, grant.TokenHash, validUserID, auth.StepUpActionCancel, now)
		require.ErrorIs(t, err, auth.ErrStepUpGrantUnusable)
	})
}
