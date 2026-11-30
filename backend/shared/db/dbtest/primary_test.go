package dbtest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWaitForPrimary(t *testing.T) {
	t.Run("Happy path: a writable primary returns on the first probe", func(t *testing.T) {
		calls := 0
		probe := func(context.Context) (bool, error) {
			calls++
			return true, nil
		}

		err := waitForPrimary(context.Background(), probe, time.Second, time.Millisecond)

		require.NoError(t, err)
		assert.Equal(t, 1, calls)
	})

	t.Run("Edge: a primary that appears late is awaited", func(t *testing.T) {
		calls := 0
		probe := func(context.Context) (bool, error) {
			calls++
			return calls >= 3, nil
		}

		err := waitForPrimary(context.Background(), probe, time.Second, time.Millisecond)

		require.NoError(t, err)
		assert.Equal(t, 3, calls)
	})

	t.Run("Edge: a non-primary answer keeps waiting", func(t *testing.T) {
		calls := 0
		probe := func(context.Context) (bool, error) {
			calls++
			return calls >= 2, nil
		}

		err := waitForPrimary(context.Background(), probe, time.Second, time.Millisecond)

		require.NoError(t, err)
		assert.GreaterOrEqual(t, calls, 2)
	})

	t.Run("Error: no primary before the deadline fails explicitly", func(t *testing.T) {
		probe := func(context.Context) (bool, error) {
			return false, nil
		}

		err := waitForPrimary(context.Background(), probe, 20*time.Millisecond, time.Millisecond)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "writable mongo primary")
		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("Error: the last probe error is reported when the deadline expires", func(t *testing.T) {
		boom := errors.New("no primary in the topology")
		probe := func(context.Context) (bool, error) {
			return false, boom
		}

		err := waitForPrimary(context.Background(), probe, 20*time.Millisecond, time.Millisecond)

		require.Error(t, err)
		assert.ErrorIs(t, err, boom)
	})

	t.Run("Error: an expired parent context stops the wait", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		probe := func(context.Context) (bool, error) {
			return false, nil
		}

		err := waitForPrimary(ctx, probe, time.Second, time.Millisecond)

		require.Error(t, err)
		assert.ErrorIs(t, err, context.Canceled)
	})
}
