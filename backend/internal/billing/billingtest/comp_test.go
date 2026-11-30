package billingtest_test

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/billing/billingtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompLedgerHelpers(t *testing.T) {
	ledger := billingtest.NewLedger()

	t.Run("Happy path: the comp helpers are inert by default", func(t *testing.T) {
		subs, err := ledger.ClaimExpiredComps(context.Background(), time.Now(), time.Minute, 10)
		require.NoError(t, err)
		assert.Empty(t, subs)

		canceled, err := ledger.CancelExpiredComp(context.Background(), "comp-1", time.Now())
		require.NoError(t, err)
		assert.False(t, canceled)

		oldest, found, err := ledger.OldestCompExpiry(context.Background())
		require.NoError(t, err)
		assert.False(t, found)
		assert.True(t, oldest.IsZero())
	})
}
