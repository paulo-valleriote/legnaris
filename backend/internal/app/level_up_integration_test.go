package app_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"legnaris/backend/internal/admin"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestIntegration_LevelUpCounterAndQuotaReset(t *testing.T) {
	h, mdb, modules := newIntegrationStack(t, nil)
	token, userID := newAuthUser(t, h, mdb, "level-up@example.com", "levelup")
	ctx := context.Background()

	_, err := mdb.Collection("users").UpdateOne(ctx, bson.M{"_id": userID}, bson.M{"$set": bson.M{"plan": plan.IDPaid}})
	require.NoError(t, err)
	day := time.Now().UTC().Format(time.DateOnly)
	refusal, err := assistant.NewMongoStore(mdb).ReserveDaily(ctx, userID, day, time.Now().Add(48*time.Hour))
	require.NoError(t, err)
	require.Equal(t, assistant.Allowed, refusal)

	used := func(t *testing.T) float64 {
		rec := doAuthRequest(t, h, token, http.MethodGet, "/me/plan", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		counter, ok := dataOf(t, rec)["level_ups"].(map[string]any)
		require.True(t, ok, rec.Body.String())
		count, ok := counter["used"].(float64)
		require.True(t, ok, rec.Body.String())
		return count
	}

	t.Run("Happy path: the paid plan reports the level-up requests of the day", func(t *testing.T) {
		assert.InDelta(t, 1, used(t), 1e-9)
	})

	t.Run("Happy path: the admin quota reset clears the level-up counter too", func(t *testing.T) {
		_, err := modules.Admin.Service.ResetQuota(ctx, admin.ResetQuotaCommand{
			ActorUserID: userID, TargetUserID: userID, Reason: "support request",
		})
		require.NoError(t, err)

		assert.InDelta(t, 0, used(t), 1e-9)
	})
}
