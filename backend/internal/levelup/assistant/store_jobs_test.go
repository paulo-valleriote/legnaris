package assistant_test

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/levelup/assistant"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMongoStoreRun(t *testing.T) {
	ctx := context.Background()
	store := newStore(t)
	require.NoError(t, store.Insert(ctx, queued(jobA, player)))
	require.NoError(t, store.Insert(ctx, queued(jobB, other)))
	cost := 0.002
	lease := time.Date(2029, 1, 1, 0, 0, 0, 0, time.UTC)
	spend := assistant.Spend{Calls: 2, PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15, CostUSD: &cost}

	t.Run("Happy path: a queued job is claimed once", func(t *testing.T) {
		job, claimed, err := store.ClaimQueued(ctx, jobA, lease)
		require.NoError(t, err)
		require.True(t, claimed)
		assert.Equal(t, assistant.StatusRunning, job.Status)
		assert.Equal(t, assistant.StepReadingSheet, job.Step)
		assert.Equal(t, lease, job.LeaseUntil)

		_, claimed, err = store.ClaimQueued(ctx, jobA, lease)
		require.NoError(t, err)
		assert.False(t, claimed)
	})

	t.Run("Happy path: the result and the spend close the job", func(t *testing.T) {
		require.NoError(t, store.SetStep(ctx, jobA, assistant.StepChecking))
		done := assistant.Completion{
			Result:       assistant.Result{Class: "Cleric", From: 3, Advice: []assistant.Advice{{ChoiceID: "feat", Options: []assistant.Reason{}}}},
			SheetVersion: 9, Spend: spend,
		}

		landed, err := store.Complete(ctx, jobA, done)
		require.NoError(t, err)
		require.True(t, landed)

		job, err := store.FindOwned(ctx, player, jobA)
		require.NoError(t, err)
		assert.Equal(t, assistant.StatusSucceeded, job.Status)
		assert.Equal(t, assistant.StepChecking, job.Step)
		assert.Equal(t, 9, job.SheetVersion)
		assert.Equal(t, 10, job.PromptTokens)
		assert.Equal(t, 5, job.CompletionTokens)
		assert.Equal(t, 15, job.TotalTokens)
		require.NotNil(t, job.CostUSD)
		assert.InDelta(t, 0.002, *job.CostUSD, 1e-9)
		assert.Empty(t, job.ActiveUserID)
		assert.True(t, job.LeaseUntil.IsZero())
		require.NotNil(t, job.Result)
		assert.NotNil(t, job.Result.Advice[0].Options)
	})

	t.Run("Edge: a closed job is neither completed nor failed again", func(t *testing.T) {
		landed, err := store.Complete(ctx, jobA, assistant.Completion{})
		require.NoError(t, err)
		assert.False(t, landed)

		_, failed, err := store.FailRunning(ctx, jobA, "provider_failed", spend)
		require.NoError(t, err)
		assert.False(t, failed)
	})

	t.Run("Error: a failed job keeps its code and an unknown cost stays unknown", func(t *testing.T) {
		_, claimed, err := store.ClaimQueued(ctx, jobB, lease)
		require.NoError(t, err)
		require.True(t, claimed)

		before, failed, err := store.FailRunning(ctx, jobB, "provider_failed", assistant.Spend{TotalTokens: 3})
		require.NoError(t, err)
		require.True(t, failed)
		assert.Equal(t, today, before.DayUTC)
		assert.Equal(t, other, before.UserID)

		job, err := store.FindOwned(ctx, other, jobB)
		require.NoError(t, err)
		assert.Equal(t, assistant.StatusFailed, job.Status)
		assert.Equal(t, "provider_failed", job.ErrorCode)
		assert.Nil(t, job.CostUSD)
		assert.Empty(t, job.ActiveUserID)
	})
}
