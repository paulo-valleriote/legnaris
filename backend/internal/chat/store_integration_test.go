package chat_test

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/chat"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMongoStore_HistoryAndResume(t *testing.T) {
	ctx := context.Background()
	client := dbtest.Client(t)
	mdb := dbtest.Adopt(t, client, dbtest.NewDatabaseName(t))
	require.NoError(t, db.EnsureIndexes(ctx, mdb))
	store := chat.NewMongoStore(mdb)

	base := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	first := chat.Message{ID: "m1", CampaignID: "campaign-1", AuthorID: "user-1", AuthorUsername: "A", AuthorRole: "gm", Text: "before", CreatedAt: base}
	second := chat.Message{ID: "m2", CampaignID: "campaign-1", AuthorID: "user-2", AuthorUsername: "B", AuthorRole: "player", Text: "second", CreatedAt: base.Add(time.Minute)}
	third := chat.Message{ID: "m3", CampaignID: "campaign-1", AuthorID: "user-2", AuthorUsername: "B", AuthorRole: "player", Text: "third", CreatedAt: base.Add(2 * time.Minute)}
	for _, message := range []chat.Message{first, second, third} {
		require.NoError(t, store.Insert(ctx, message))
	}

	joinedAt := second.CreatedAt

	t.Run("Happy path: history starts at the entry milestone and pages backwards", func(t *testing.T) {
		latest, more, err := store.History(ctx, "campaign-1", joinedAt, nil, 1)
		require.NoError(t, err)
		require.Len(t, latest, 1)
		assert.Equal(t, "m3", latest[0].ID)
		assert.True(t, more)

		before := &chat.Cursor{CreatedAt: latest[0].CreatedAt, ID: latest[0].ID}
		older, more, err := store.History(ctx, "campaign-1", joinedAt, before, 1)
		require.NoError(t, err)
		require.Len(t, older, 1)
		assert.Equal(t, "m2", older[0].ID)
		assert.False(t, more)
	})

	t.Run("Happy path: resume returns only messages after the cursor", func(t *testing.T) {
		messages, more, err := store.After(ctx, "campaign-1", joinedAt, chat.Cursor{CreatedAt: second.CreatedAt, ID: second.ID}, 10)
		require.NoError(t, err)
		require.Len(t, messages, 1)
		assert.Equal(t, "m3", messages[0].ID)
		assert.False(t, more)
	})

	t.Run("Happy path: delete clears the text and marks the tombstone", func(t *testing.T) {
		message := third
		message.ID = "m5"
		message.CreatedAt = base.Add(4 * time.Minute)
		require.NoError(t, store.Insert(ctx, message))

		deletedAt := base.Add(5 * time.Minute)
		deleted, err := store.Delete(ctx, "campaign-1", message.ID, deletedAt, "user-1")
		require.NoError(t, err)
		assert.True(t, deleted.Deleted)
		assert.Empty(t, deleted.Text)
		assert.Equal(t, "user-1", deleted.DeletedBy)
		require.NotNil(t, deleted.DeletedAt)
		assert.Equal(t, deletedAt, *deleted.DeletedAt)
	})

	t.Run("Edge: a concurrent second delete keeps the first tombstone", func(t *testing.T) {
		message := third
		message.ID = "m6"
		message.CreatedAt = base.Add(6 * time.Minute)
		require.NoError(t, store.Insert(ctx, message))

		firstDeletedAt := base.Add(7 * time.Minute)
		_, err := store.Delete(ctx, "campaign-1", message.ID, firstDeletedAt, "user-1")
		require.NoError(t, err)
		deleted, err := store.Delete(ctx, "campaign-1", message.ID, base.Add(8*time.Minute), "user-2")
		require.NoError(t, err)
		assert.Equal(t, "user-1", deleted.DeletedBy)
		require.NotNil(t, deleted.DeletedAt)
		assert.Equal(t, firstDeletedAt, *deleted.DeletedAt)
	})

	t.Run("Edge: a deleted message remains fetchable as a tombstone", func(t *testing.T) {
		deleted := third
		deleted.ID = "m4"
		deleted.CreatedAt = base.Add(3 * time.Minute)
		deleted.Deleted = true
		require.NoError(t, store.Insert(ctx, deleted))

		stored, err := store.Fetch(ctx, "campaign-1", deleted.ID)
		require.NoError(t, err)
		assert.True(t, stored.Deleted)
	})

	t.Run("Error: an unknown message is not found", func(t *testing.T) {
		_, err := store.Fetch(ctx, "campaign-1", "missing")
		assert.ErrorIs(t, err, chat.ErrMessageNotFound)
	})
}

func TestMongoStore_DeleteByCampaignBatch(t *testing.T) {
	ctx := context.Background()
	client := dbtest.Client(t)
	mdb := dbtest.Adopt(t, client, dbtest.NewDatabaseName(t))
	require.NoError(t, db.EnsureIndexes(ctx, mdb))
	store := chat.NewMongoStore(mdb)

	base := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	for i := 1; i <= 5; i++ {
		require.NoError(t, store.Insert(ctx, chat.Message{
			ID: "m" + string(rune('0'+i)), CampaignID: "campaign-1", AuthorID: "user-1",
			AuthorUsername: "A", AuthorRole: "player", Text: "hello", CreatedAt: base.Add(time.Duration(i) * time.Minute),
		}))
	}
	require.NoError(t, store.Insert(ctx, chat.Message{
		ID: "foreign", CampaignID: "campaign-2", AuthorID: "user-2",
		AuthorUsername: "B", AuthorRole: "player", Text: "keep", CreatedAt: base,
	}))

	t.Run("Happy path: a campaign batch is capped and removed", func(t *testing.T) {
		deleted, err := store.DeleteByCampaignBatch(ctx, "campaign-1", 2)
		require.NoError(t, err)
		assert.Equal(t, 2, deleted)

		deleted, err = store.DeleteByCampaignBatch(ctx, "campaign-1", 10)
		require.NoError(t, err)
		assert.Equal(t, 3, deleted)

		deleted, err = store.DeleteByCampaignBatch(ctx, "campaign-1", 10)
		require.NoError(t, err)
		assert.Zero(t, deleted)
	})

	t.Run("Edge: another campaign is untouched", func(t *testing.T) {
		stored, err := store.Fetch(ctx, "campaign-2", "foreign")
		require.NoError(t, err)
		assert.Equal(t, "keep", stored.Text)
	})
}
