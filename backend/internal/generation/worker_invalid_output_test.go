package generation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/llm"
)

func TestWorkerProcess_InvalidOutputRetries(t *testing.T) {
	notJSON := fmt.Errorf("%w: output is not valid JSON", llm.ErrInvalidOutput)

	t.Run("Happy path: a response that is not JSON is retried and a valid one succeeds", func(t *testing.T) {
		f := newWorkerFixture(t, 5)
		f.expectTemplate(t)
		f.expectClaim(dailyReservation)
		f.generateResponse(llm.Response{Output: json.RawMessage(`hello`), FinishReason: "stop"}, notJSON)
		f.generateResponse(llm.Response{Output: json.RawMessage(validOutput), FinishReason: "stop"}, nil)
		f.completeWith(true)

		require.NoError(t, f.worker.Process(context.Background(), jobID))
	})

	t.Run("Edge: the non-JSON responses count toward the schema retry budget", func(t *testing.T) {
		f := newWorkerFixture(t, 5)
		f.expectTemplate(t)
		f.expectClaim(dailyReservation)
		for range generation.MaxSchemaRetries + 1 {
			f.generateResponse(llm.Response{Output: json.RawMessage(`hello`), FinishReason: "stop"}, notJSON)
		}
		f.expectTerminalTx(generation.ErrorCodeInvalidOutput, true, dailyReservation)
		f.expectDailyRefund()

		require.NoError(t, f.worker.Process(context.Background(), jobID))
	})

	t.Run("Error: non-JSON on every attempt fails the job as invalid_output and refunds the quota", func(t *testing.T) {
		f := newWorkerFixture(t, 5)
		f.expectTemplate(t)
		f.expectClaim(dailyReservation)
		f.generateResponse(llm.Response{Output: json.RawMessage(`{"name":`), FinishReason: "stop"}, notJSON)
		f.generateResponse(llm.Response{Output: json.RawMessage(`{"name":`), FinishReason: "stop"}, notJSON)
		f.generateResponse(llm.Response{Output: json.RawMessage(`{"name":`), FinishReason: "stop"}, notJSON)
		f.expectTerminalTx(generation.ErrorCodeInvalidOutput, true, dailyReservation)
		f.expectDailyRefund()

		require.NoError(t, f.worker.Process(context.Background(), jobID))
	})
}
