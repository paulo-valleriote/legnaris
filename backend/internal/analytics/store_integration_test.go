package analytics_test

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/analytics"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestIntegration_MongoStore(t *testing.T) {
	database := dbtest.Database(t)
	ctx := context.Background()
	require.NoError(t, analytics.EnsureIndexes(ctx, database))

	store := analytics.NewMongoStore(database, db.NewTransactor(database.Client(), nil))
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	t.Run("Happy path: the same envelope id is inserted once", func(t *testing.T) {
		event := analytics.Event{
			ID: eventID, Type: analytics.TypeGenerationSucceeded, Version: 1,
			OccurredAt: now, ActorID: stringPtr(userID),
			Aggregate: analytics.Aggregate{Type: "generation", ID: stringPtr(generationID)},
			Data:      map[string]any{"generation_id": generationID}, ReceivedAt: now,
		}
		inserted, err := store.Insert(ctx, event)
		require.NoError(t, err)
		assert.True(t, inserted)

		inserted, err = store.Insert(ctx, event)
		require.NoError(t, err)
		assert.False(t, inserted)
	})

	t.Run("Happy path: user.deleted clears actor and user-shaped aggregate ids", func(t *testing.T) {
		quota := analytics.Event{
			ID: "0190a1b2-0000-7000-8000-0000000000b1", Type: analytics.TypeQuotaExhausted, Version: 1,
			OccurredAt: now, ActorID: stringPtr(userID),
			Aggregate: analytics.Aggregate{Type: analytics.AggregateTypeQuota, ID: stringPtr(userID)},
			Data:      map[string]any{"quota_kind": "generation_daily"}, ReceivedAt: now,
		}
		_, err := store.Insert(ctx, quota)
		require.NoError(t, err)

		deleted := analytics.Event{
			ID: "0190a1b2-0000-7000-8000-0000000000c1", Type: analytics.TypeUserDeleted, Version: 1,
			OccurredAt: now, ActorID: nil,
			Aggregate: analytics.Aggregate{Type: analytics.AggregateTypeUser, ID: nil},
			Data:      map[string]any{}, ReceivedAt: now,
		}
		result, err := store.Anonymize(ctx, userID, deleted)
		require.NoError(t, err)
		assert.Equal(t, int64(3), result.Updated)
		assert.False(t, result.Duplicate)

		result, err = store.Anonymize(ctx, userID, deleted)
		require.NoError(t, err)
		assert.Zero(t, result.Updated)
		assert.True(t, result.Duplicate)

		var stored struct {
			ActorID   *string `bson:"actor_id"`
			Aggregate struct {
				Type string  `bson:"type"`
				ID   *string `bson:"id"`
			} `bson:"aggregate"`
		}
		require.NoError(t, database.Collection(analytics.EventsCollection).
			FindOne(ctx, bson.D{{Key: "_id", Value: deleted.ID}}).Decode(&stored))
		assert.Nil(t, stored.ActorID)
		assert.Nil(t, stored.Aggregate.ID)
		assert.Equal(t, analytics.AggregateTypeUser, stored.Aggregate.Type)
	})

	t.Run("Happy path: the TTL and lookup indexes exist", func(t *testing.T) {
		cursor, err := database.Collection(analytics.EventsCollection).Indexes().List(ctx)
		require.NoError(t, err)
		var indexes []bson.M
		require.NoError(t, cursor.All(ctx, &indexes))
		byName := map[string]bson.M{}
		for _, index := range indexes {
			name, _ := index["name"].(string)
			byName[name] = index
		}
		ttl, ok := byName["occurred_at_ttl"]
		require.True(t, ok, "the TTL index must exist")
		assert.EqualValues(t, 365*24*60*60, ttl["expireAfterSeconds"])
		assert.Contains(t, byName, "type_occurred_at")
		assert.Contains(t, byName, "actor_id_occurred_at")
		assert.Contains(t, byName, "aggregate_occurred_at")
	})
}

func stringPtr(value string) *string {
	return &value
}
