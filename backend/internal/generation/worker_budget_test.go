package generation_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/llm"
)

func TestWorkerProcess_ProviderCallBudget(t *testing.T) {
	t.Run("Error: a transport retry and two rejected outputs use the three calls and end as invalid_output", func(t *testing.T) {
		f := newWorkerFixture(t, 5)
		f.expectTemplate(t)
		f.expectClaim(dailyReservation)
		f.generateResponse(llm.Response{FinishReason: "stop"}, fmt.Errorf("%w: transient", llm.ErrTransient))
		f.generateResponse(llm.Response{Output: json.RawMessage(invalidOutput), FinishReason: "stop"}, nil)
		f.generateResponse(llm.Response{Output: json.RawMessage(invalidOutput), FinishReason: "stop"}, nil)
		f.expectTerminalTx(generation.ErrorCodeInvalidOutput, true, dailyReservation)
		f.expectDailyRefund()

		require.NoError(t, f.worker.Process(context.Background(), jobID))
	})

	t.Run("Happy path: a rejected output, a transport retry and then a valid output succeed within the three calls", func(t *testing.T) {
		f := newWorkerFixture(t, 5)
		f.expectTemplate(t)
		f.expectClaim(dailyReservation)
		f.generateResponse(llm.Response{Output: json.RawMessage(invalidOutput), FinishReason: "stop"}, nil)
		f.generateResponse(llm.Response{FinishReason: "stop"}, fmt.Errorf("%w: transient", llm.ErrTransient))
		f.generateResponse(llm.Response{Output: json.RawMessage(validOutput), FinishReason: "stop"}, nil)
		f.completeWith(true)

		require.NoError(t, f.worker.Process(context.Background(), jobID))
	})
}

func TestLeaseDurationCoversTheProviderBudget(t *testing.T) {
	t.Run("Happy path: the lease covers three provider calls, their backoffs and the settle time", func(t *testing.T) {
		assert.Equal(t, 61*time.Second, generation.LeaseDurationFor(10*time.Second))
	})
}

func TestWorkerProcess_RecordsThePromptVersionOfEachClaim(t *testing.T) {
	now := func() time.Time { return time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC) }
	promptVersion := mock.MatchedBy(func(v string) bool { return strings.HasPrefix(v, "v1+") })

	t.Run("Happy path: a claimed job records its prompt version before the first provider call", func(t *testing.T) {
		f := newUnrecordedWorkerFixtureWithNow(t, 5, now)
		f.expectTemplate(t)
		f.expectClaim(dailyReservation)
		f.consent.EXPECT().Gate(mock.Anything, userID).Return(nil).Once()
		f.jobs.EXPECT().RecordPrompt(mock.Anything, jobID, promptVersion).Return(nil).Once()
		f.generateResponse(llm.Response{Output: json.RawMessage(validOutput), FinishReason: "stop"}, nil)
		f.completeWith(true)

		require.NoError(t, f.worker.Process(context.Background(), jobID))
	})

	t.Run("Edge: a failed prompt record does not stop the job", func(t *testing.T) {
		f := newUnrecordedWorkerFixtureWithNow(t, 5, now)
		f.expectTemplate(t)
		f.expectClaim(dailyReservation)
		f.consent.EXPECT().Gate(mock.Anything, userID).Return(nil).Once()
		f.jobs.EXPECT().RecordPrompt(mock.Anything, jobID, promptVersion).Return(errors.New("store unavailable")).Once()
		f.generateResponse(llm.Response{Output: json.RawMessage(validOutput), FinishReason: "stop"}, nil)
		f.completeWith(true)

		require.NoError(t, f.worker.Process(context.Background(), jobID))
	})
}
