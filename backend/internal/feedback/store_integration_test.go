package feedback_test

import (
	"context"
	"testing"

	"legnaris/backend/internal/feedback"
	"legnaris/backend/shared/db/dbtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestMongoStore_Insert(t *testing.T) {
	mdb := dbtest.Database(t)
	store := feedback.NewMongoStore(mdb)
	entry := feedback.Entry{ID: "id", UserID: "user", Category: "bug", Message: "broken", CreatedAt: fixedNow()}

	t.Run("Happy path: the entry is stored", func(t *testing.T) {
		require.NoError(t, store.Insert(context.Background(), entry))
		var stored feedback.Entry
		require.NoError(t, mdb.Collection("feedback").FindOne(context.Background(), bson.D{{Key: "_id", Value: "id"}}).Decode(&stored))
		assert.Equal(t, entry.Message, stored.Message)
	})

	t.Run("Error: a repeated id is refused", func(t *testing.T) {
		require.Error(t, store.Insert(context.Background(), entry))
	})
}
