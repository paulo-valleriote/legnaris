package analytics_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"legnaris/backend/internal/analytics"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	eventID       = "0190a1b2-0000-7000-8000-0000000000a1"
	userID        = "0190a1b2-0000-7000-8000-000000000001"
	generationID  = "0190a1b2-0000-7000-8000-000000000002"
	occurredAt    = "2026-11-30T12:00:00Z"
	eventTemplate = "fifth_character_v1"
)

type fakeStore struct {
	inserted    bool
	insertedEv  analytics.Event
	insertCalls int
	insertErr   error
	anonymized  analytics.AnonymizeResult
	anonymEv    analytics.Event
	anonymUser  string
	anonymErr   error
}

func (s *fakeStore) Insert(_ context.Context, event analytics.Event) (bool, error) {
	s.insertCalls++
	s.insertedEv = event
	return s.inserted, s.insertErr
}

func (s *fakeStore) Anonymize(_ context.Context, userID string, event analytics.Event) (analytics.AnonymizeResult, error) {
	s.anonymUser = userID
	s.anonymEv = event
	return s.anonymized, s.anonymErr
}

type fakeObserver struct {
	stored      []string
	duplicates  int
	dead        []string
	anonymized  int64
	anonymCalls int
}

func (o *fakeObserver) EventStored(eventType, result string) {
	o.stored = append(o.stored, eventType+"/"+result)
}

func (o *fakeObserver) Duplicate() {
	o.duplicates++
}

func (o *fakeObserver) Dead(reason string) {
	o.dead = append(o.dead, reason)
}

func (o *fakeObserver) Anonymized(rows int64) {
	o.anonymCalls++
	o.anonymized += rows
}

func generationEvent(eventType string) []byte {
	data := map[string]any{
		"generation_id": generationID,
		"template_id":   eventTemplate,
		"kind":          "character",
		"attempts":      2,
		"latency_ms":    15,
	}
	body, _ := json.Marshal(map[string]any{
		"id":          eventID,
		"type":        eventType,
		"version":     1,
		"occurred_at": occurredAt,
		"actor_id":    userID,
		"aggregate": map[string]any{
			"type":    "generation",
			"id":      generationID,
			"version": 0,
		},
		"data": data,
	})
	return body
}

func userDeletedEvent() []byte {
	body, _ := json.Marshal(map[string]any{
		"id":          eventID,
		"type":        analytics.TypeUserDeleted,
		"version":     1,
		"occurred_at": occurredAt,
		"actor_id":    nil,
		"aggregate": map[string]any{
			"type":    analytics.AggregateTypeUser,
			"id":      userID,
			"version": 0,
		},
		"data": map[string]any{},
	})
	return body
}

func TestService_Process(t *testing.T) {
	fixed := time.Date(2026, 11, 30, 12, 0, 1, 0, time.UTC)
	now := func() time.Time { return fixed }

	t.Run("Happy path: a generation event is stored with its envelope", func(t *testing.T) {
		store := &fakeStore{inserted: true}
		observer := &fakeObserver{}
		service := analytics.NewService(store, observer, now)

		require.NoError(t, service.Process(context.Background(), generationEvent(analytics.TypeGenerationSucceeded)))

		assert.Equal(t, 1, store.insertCalls)
		assert.Equal(t, eventID, store.insertedEv.ID)
		assert.Equal(t, analytics.TypeGenerationSucceeded, store.insertedEv.Type)
		assert.Equal(t, 1, store.insertedEv.Version)
		assert.Equal(t, fixed, store.insertedEv.ReceivedAt)
		assert.Equal(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC), store.insertedEv.OccurredAt)
		require.NotNil(t, store.insertedEv.ActorID)
		assert.Equal(t, userID, *store.insertedEv.ActorID)
		require.NotNil(t, store.insertedEv.Aggregate.ID)
		assert.Equal(t, generationID, *store.insertedEv.Aggregate.ID)
		assert.Equal(t, "generation", store.insertedEv.Aggregate.Type)
		assert.Equal(t, int64(0), store.insertedEv.Aggregate.Version)
		assert.Equal(t, []string{analytics.TypeGenerationSucceeded + "/stored"}, observer.stored)
		assert.Empty(t, observer.dead)
	})

	t.Run("Happy path: a duplicate envelope is counted and acknowledged", func(t *testing.T) {
		store := &fakeStore{inserted: false}
		observer := &fakeObserver{}
		service := analytics.NewService(store, observer, now)

		require.NoError(t, service.Process(context.Background(), generationEvent(analytics.TypeGenerationFailed)))

		assert.Equal(t, []string{analytics.TypeGenerationFailed + "/duplicate"}, observer.stored)
		assert.Equal(t, 1, observer.duplicates)
	})

	t.Run("Happy path: user.deleted anonymizes and stores a tombstone", func(t *testing.T) {
		store := &fakeStore{anonymized: analytics.AnonymizeResult{Updated: 3}}
		observer := &fakeObserver{}
		service := analytics.NewService(store, observer, now)

		require.NoError(t, service.Process(context.Background(), userDeletedEvent()))

		assert.Equal(t, userID, store.anonymUser)
		assert.Equal(t, analytics.TypeUserDeleted, store.anonymEv.Type)
		assert.Nil(t, store.anonymEv.ActorID)
		assert.Nil(t, store.anonymEv.Aggregate.ID)
		assert.Equal(t, int64(3), observer.anonymized)
		assert.Equal(t, 1, observer.anonymCalls)
		assert.Equal(t, []string{analytics.TypeUserDeleted + "/stored"}, observer.stored)
	})

	t.Run("Edge: a repeated user.deleted is a duplicate and still idempotent", func(t *testing.T) {
		store := &fakeStore{anonymized: analytics.AnonymizeResult{Duplicate: true}}
		observer := &fakeObserver{}
		service := analytics.NewService(store, observer, now)

		require.NoError(t, service.Process(context.Background(), userDeletedEvent()))

		assert.Equal(t, []string{analytics.TypeUserDeleted + "/duplicate"}, observer.stored)
		assert.Equal(t, 1, observer.duplicates)
		assert.Zero(t, observer.anonymCalls)
	})

	t.Run("Error: malformed JSON is an invalid event and never reaches the store", func(t *testing.T) {
		store := &fakeStore{}
		service := analytics.NewService(store, &fakeObserver{}, now)

		err := service.Process(context.Background(), []byte(`not json`))

		require.ErrorIs(t, err, analytics.ErrInvalidEvent)
		assert.Zero(t, store.insertCalls)
	})

	t.Run("Error: a known type with a bad aggregate id is invalid", func(t *testing.T) {
		service := analytics.NewService(&fakeStore{}, &fakeObserver{}, now)
		body := []byte(`{"id":"` + eventID + `","type":"quota.exhausted","version":1,"occurred_at":"` + occurredAt + `","actor_id":null,"aggregate":{"type":"quota","id":"nope","version":0},"data":{}}`)

		err := service.Process(context.Background(), body)

		require.ErrorIs(t, err, analytics.ErrInvalidEvent)
	})

	t.Run("Edge: an unbound generation type is sent to the dead-letter path", func(t *testing.T) {
		store := &fakeStore{}
		service := analytics.NewService(store, &fakeObserver{}, now)

		err := service.Process(context.Background(), generationEvent("generation.rejected"))

		require.ErrorIs(t, err, analytics.ErrUnknownType)
		assert.Zero(t, store.insertCalls)
	})

	t.Run("Error: a store failure is returned for retry", func(t *testing.T) {
		store := &fakeStore{insertErr: errors.New("mongo down")}
		service := analytics.NewService(store, &fakeObserver{}, now)

		err := service.Process(context.Background(), generationEvent(analytics.TypeGenerationAccepted))

		require.Error(t, err)
		require.NotErrorIs(t, err, analytics.ErrInvalidEvent)
		assert.NotErrorIs(t, err, analytics.ErrUnknownType)
	})
}

func TestNoOpObserver(t *testing.T) {
	observer := analytics.NoOpObserver{}
	observer.EventStored("type", "stored")
	observer.Duplicate()
	observer.Dead("reason")
	observer.Anonymized(2)
}
