package db_test

import (
	"context"
	"testing"

	"legnaris/backend/shared/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnsureIndexes_Campaigns(t *testing.T) {
	mdb := newIndexesTestDatabase(t)
	require.NoError(t, db.EnsureIndexes(context.Background(), mdb))

	campaigns := listIndexes(t, mdb, "campaigns")

	t.Run("Happy path: campaigns are indexed by member user and status", func(t *testing.T) {
		_, ok := campaigns["campaigns_members_user_id_status"]
		require.True(t, ok, "the member lookup index must exist, got %v", campaigns)
	})

	t.Run("Happy path: invite codes are unique across campaigns", func(t *testing.T) {
		_, ok := campaigns["campaigns_invite_code_unique"]
		require.True(t, ok, "the invite code index must exist, got %v", campaigns)
	})

	t.Run("Edge: ensuring the campaign indexes twice is idempotent", func(t *testing.T) {
		require.NoError(t, db.EnsureIndexes(context.Background(), mdb))
	})
}

func TestEnsureIndexes_ChatMessages(t *testing.T) {
	mdb := newIndexesTestDatabase(t)
	require.NoError(t, db.EnsureIndexes(context.Background(), mdb))

	chatMessages := listIndexes(t, mdb, "campaign_chat_messages")

	t.Run("Happy path: campaign chat history and resume have a compound index", func(t *testing.T) {
		_, ok := chatMessages["campaign_chat_messages_campaign_created"]
		require.True(t, ok, "the chat history index must exist, got %v", chatMessages)
	})

	t.Run("Happy path: deleted messages are indexed by campaign and deletion instant", func(t *testing.T) {
		idx, ok := chatMessages["campaign_chat_messages_campaign_deleted"]
		require.True(t, ok, "the deleted-message index must exist, got %v", chatMessages)
		_, hasFilter := idx["partialFilterExpression"]
		assert.True(t, hasFilter, "the deleted-message index must be partial on deleted: true")
		assert.Equal(t, []string{"campaign_id", "deleted_at"}, indexKeys(t, mdb, "campaign_chat_messages", "campaign_chat_messages_campaign_deleted"))
	})

	t.Run("Edge: ensuring the chat index twice is idempotent", func(t *testing.T) {
		require.NoError(t, db.EnsureIndexes(context.Background(), mdb))
	})
}
