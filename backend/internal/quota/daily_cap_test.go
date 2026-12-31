package quota_test

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/quota"
	"legnaris/backend/shared/db/dbtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDailyCapReserve(t *testing.T) {
	expires := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name     string
		ctx      context.Context
		spent    int
		day      string
		limit    int
		wantUsed int
		wantOK   bool
		wantErr  error
	}{
		{name: "Happy path: a reservation under the limit is counted", spent: 1, day: dayOne, limit: 2, wantUsed: 2, wantOK: true},
		{name: "Edge: the limit is not passed", spent: 2, day: dayOne, limit: 2, wantUsed: 2},
		{name: "Edge: a zero limit refuses the first reservation", day: dayOne},
		{name: "Edge: the next day starts its own count", spent: 2, day: dayTwo, limit: 2, wantUsed: 1, wantOK: true},
		{name: "Error: a cancelled context reserves nothing", ctx: cancelled, day: dayOne, limit: 2, wantErr: context.Canceled},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dailyCap := quota.NewDailyCap(dbtest.Database(t).Collection("cap"))
			for range tc.spent {
				_, ok, err := dailyCap.Reserve(context.Background(), dayOne, tc.limit, expires)
				require.NoError(t, err)
				require.True(t, ok)
			}
			ctx := tc.ctx
			if ctx == nil {
				ctx = context.Background()
			}

			used, ok, err := dailyCap.Reserve(ctx, tc.day, tc.limit, expires)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantUsed, used)
		})
	}
}
