package dbtest

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessState(t *testing.T) {
	t.Run("Happy path: one establishment serves every caller", func(t *testing.T) {
		calls := 0
		var state processState[int]
		establish := func(context.Context) (int, error) {
			calls++
			return 42, nil
		}

		first, err := state.get(context.Background(), establish)
		require.NoError(t, err)
		second, err := state.get(context.Background(), establish)
		require.NoError(t, err)

		assert.Equal(t, 42, first)
		assert.Equal(t, 42, second)
		assert.Equal(t, 1, calls)
	})

	t.Run("Happy path: concurrent callers share one establishment", func(t *testing.T) {
		var calls atomic.Int32
		var state processState[int]
		establish := func(context.Context) (int, error) {
			calls.Add(1)
			time.Sleep(10 * time.Millisecond)
			return 7, nil
		}

		var wg sync.WaitGroup
		results := make([]int, 5)
		errs := make([]error, 5)
		for index := range results {
			wg.Add(1)
			go func() {
				defer wg.Done()
				results[index], errs[index] = state.get(context.Background(), establish)
			}()
		}
		wg.Wait()

		for _, err := range errs {
			require.NoError(t, err)
		}
		assert.Equal(t, int32(1), calls.Load())
		assert.Equal(t, []int{7, 7, 7, 7, 7}, results)
	})

	t.Run("Error: a real failure is memorized and later callers fail fast", func(t *testing.T) {
		calls := 0
		boom := errors.New("mongo is down")
		var state processState[int]
		establish := func(context.Context) (int, error) {
			calls++
			return 0, boom
		}

		first, err := state.get(context.Background(), establish)
		require.ErrorIs(t, err, boom)
		second, err := state.get(context.Background(), establish)
		require.ErrorIs(t, err, boom)

		assert.Zero(t, first)
		assert.Zero(t, second)
		assert.Equal(t, 1, calls)
	})

	t.Run("Error: a caller cancellation does not poison the process", func(t *testing.T) {
		calls := 0
		var state processState[int]
		establish := func(ctx context.Context) (int, error) {
			calls++
			if calls == 1 {
				return 0, ctx.Err()
			}
			return 9, nil
		}

		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := state.get(canceled, establish)
		require.ErrorIs(t, err, context.Canceled)

		value, err := state.get(context.Background(), establish)
		require.NoError(t, err)
		assert.Equal(t, 9, value)
		assert.Equal(t, 2, calls)
	})

	t.Run("Error: an internal deadline is memorized", func(t *testing.T) {
		calls := 0
		var state processState[int]
		establish := func(context.Context) (int, error) {
			calls++
			return 0, context.DeadlineExceeded
		}

		_, err := state.get(context.Background(), establish)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		_, err = state.get(context.Background(), establish)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Equal(t, 1, calls)
	})
}
