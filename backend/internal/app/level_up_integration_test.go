package app_test

import (
	"context"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"legnaris/backend/internal/admin"
	"legnaris/backend/internal/app"
	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/events"
	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/llmconsent"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/env"
	"legnaris/backend/shared/logger"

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

type recordingLevelUp struct {
	published []string
	used      []int
}

func (r *recordingLevelUp) Publish(_ context.Context, msg generation.Message) error {
	r.published = append(r.published, msg.ID)
	return nil
}

func (r *recordingLevelUp) LevelUpCapUsage(used, _ int) { r.used = append(r.used, used) }

func TestIntegration_LevelUpCreatePublishesTheStoredJob(t *testing.T) {
	h, mdb, _ := newIntegrationStack(t, map[string]string{"LEVEL_UP_ENABLED": "true"})
	token, userID := newAuthUser(t, h, mdb, "level-up-queue@example.com", "levelupqueue")
	ctx := context.Background()

	_, err := mdb.Collection("users").UpdateOne(ctx, bson.M{"_id": userID}, bson.M{"$set": bson.M{"plan": plan.IDPaid}})
	require.NoError(t, err)
	consent := doAuthRequest(t, h, token, http.MethodPut, "/me/llm-consent", `{"version":"`+llmconsent.Version+`"}`)
	require.Equal(t, http.StatusNoContent, consent.Code, consent.Body.String())
	created := doAuthRequest(t, h, token, http.MethodPost, "/sheets",
		`{"template_id":"fifth_character_v1","kind":"character","sheet_name":"Hero"}`)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	sheetID, ok := dataOf(t, created)["id"].(string)
	require.True(t, ok, created.Body.String())
	updated, err := mdb.Collection("sheets").UpdateOne(ctx, bson.M{"_id": sheetID}, bson.M{"$set": bson.M{
		"data.identity.class": "Barbarian", "data.identity.level": 2, "data.identity.species": "Human",
	}})
	require.NoError(t, err)
	require.EqualValues(t, 1, updated.ModifiedCount)

	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	require.NoError(t, err)
	recorder := &recordingLevelUp{}
	modules, err := app.NewModules(&db.Database{Client: mdb.Client()}, registry, env.NewEnv(logger.NewLogger(slog.LevelError)),
		auth.NewNopObserver(), auth.NewNopChallengeObserver(), events.NoOp{},
		app.WithLevelUpPublisher(recorder), app.WithLevelUpObserver(recorder))
	require.NoError(t, err)

	job, err := modules.LevelUp.Service.Create(ctx, assistant.CreateCommand{UserID: userID, SheetID: sheetID, Locale: "en"})

	require.NoError(t, err)
	assert.Equal(t, []string{job.JobID}, recorder.published)
	assert.Equal(t, []int{1}, recorder.used)
}
