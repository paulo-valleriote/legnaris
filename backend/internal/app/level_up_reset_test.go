package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordingResets struct {
	calls               []string
	quotaErr, deleteErr error
}

func (r *recordingResets) ResetDaily(_ context.Context, userID string) error {
	r.calls = append(r.calls, "quota "+userID)
	return r.quotaErr
}

func (r *recordingResets) DeleteDaily(_ context.Context, userID, dayUTC string) error {
	r.calls = append(r.calls, "level-up "+userID+" "+dayUTC)
	return r.deleteErr
}

func TestQuotaAndLevelUpResetter(t *testing.T) {
	broken := errors.New("broken")
	now := func() time.Time { return time.Date(2026, 11, 14, 23, 0, 0, 0, time.FixedZone("UTC-3", -3*60*60)) }
	tests := []struct {
		name  string
		given recordingResets
		calls []string
		err   error
	}{
		{name: "Happy path: both counters of the UTC day are reset", calls: []string{"quota u1", "level-up u1 2026-11-15"}},
		{name: "Error: a quota failure stops before the level-up counter", given: recordingResets{quotaErr: broken}, calls: []string{"quota u1"}, err: broken},
		{name: "Error: a level-up failure is returned", given: recordingResets{deleteErr: broken}, calls: []string{"quota u1", "level-up u1 2026-11-15"}, err: broken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resets := tc.given

			err := quotaAndLevelUpResetter{quota: &resets, levelUp: &resets, now: now}.ResetDaily(t.Context(), "u1")

			require.ErrorIs(t, err, tc.err)
			assert.Equal(t, tc.calls, resets.calls)
		})
	}
}
