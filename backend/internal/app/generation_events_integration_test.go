package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/llmconsent"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/quota"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type appEventSink struct {
	mu   sync.Mutex
	seen []events.Event
}

func (s *appEventSink) Publish(ev events.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen = append(s.seen, ev)
}

func (s *appEventSink) all() []events.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]events.Event(nil), s.seen...)
}

func (s *appEventSink) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seen = nil
}

func TestIntegration_GenerationQuotaExhaustedPublishesEvent(t *testing.T) {
	sink := &appEventSink{}
	h, mdb, _ := newIntegrationStackWithPublisher(t, map[string]string{"GENERATION_ENABLED": "true"}, sink)
	token, userID := newAuthUser(t, h, mdb, "quota-event@example.com", "quotaevent")
	sink.reset()

	ctx := context.Background()
	_, err := mdb.Collection("users").UpdateOne(ctx,
		bson.M{"_id": userID},
		bson.M{"$set": bson.M{
			"plan":                plan.IDPaid,
			"llm_consent_at":      time.Now(),
			"llm_consent_version": llmconsent.Version,
		}},
	)
	require.NoError(t, err)

	day := time.Now().UTC().Format("2006-01-02")
	_, err = mdb.Collection(quota.UsageCollection).UpdateOne(ctx,
		bson.M{"user_id": userID, "day_utc": day},
		bson.M{"$set": bson.M{"count": quota.PaidDailyLimit, "expires_at": time.Now().Add(48 * time.Hour)}},
		options.UpdateOne().SetUpsert(true),
	)
	require.NoError(t, err)

	rec := doAuthRequest(t, h, token, http.MethodPost, "/generations",
		`{"template_id":"fifth_character_v1","kind":"character","concept":"A ranger from the northern road"}`)
	require.Equal(t, http.StatusTooManyRequests, rec.Code, rec.Body.String())

	seen := sink.all()
	require.Len(t, seen, 1)
	ev := seen[0]
	assert.Equal(t, "quota.exhausted", ev.Type)
	require.NotNil(t, ev.ActorID)
	assert.Equal(t, userID, *ev.ActorID)
	assert.Equal(t, "quota", ev.AggregateType)
	assert.Equal(t, userID, ev.AggregateID)
	assert.Equal(t, int64(0), ev.AggregateVersion)

	raw, err := json.Marshal(ev.Data)
	require.NoError(t, err)
	var data map[string]any
	require.NoError(t, json.Unmarshal(raw, &data))
	assert.Equal(t, map[string]any{"quota_kind": "generation_daily", "day": day}, data)
}

func TestIntegration_ConsentRevokeRemovesLevelUps(t *testing.T) {
	h, mdb, _ := newIntegrationStackWithPublisher(t, nil, &appEventSink{})
	token, userID := newAuthUser(t, h, mdb, "level-up-revoke@example.com", "levelrevoke")
	ctx := context.Background()

	jobs := mdb.Collection(assistant.JobsCollection)
	_, err := jobs.InsertOne(ctx, bson.M{"_id": "level-up-1", "user_id": userID, "status": "queued", "day_utc": "2026-11-14"})
	require.NoError(t, err)

	rec := doAuthRequest(t, h, token, http.MethodDelete, "/me/llm-consent", "")
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())

	left, err := jobs.CountDocuments(ctx, bson.M{"user_id": userID})
	require.NoError(t, err)
	assert.Zero(t, left, "Happy path: withdrawing consent removes the stored level-ups")
}
