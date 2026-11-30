package chat

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDeletedAfter(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	joinedAt := now.Add(-time.Hour)

	t.Run("Happy path: a valid instant is kept", func(t *testing.T) {
		value := now.Add(-10 * time.Minute)
		parsed, err := parseDeletedAfter(value.Format(time.RFC3339Nano), joinedAt, now)

		require.NoError(t, err)
		require.NotNil(t, parsed)
		assert.True(t, parsed.Equal(value))
	})

	t.Run("Happy path: absent keeps the previous behavior", func(t *testing.T) {
		parsed, err := parseDeletedAfter("", joinedAt, now)

		require.NoError(t, err)
		assert.Nil(t, parsed)
	})

	t.Run("Edge: a future instant is clamped to now", func(t *testing.T) {
		parsed, err := parseDeletedAfter(now.Add(time.Hour).Format(time.RFC3339Nano), joinedAt, now)

		require.NoError(t, err)
		require.NotNil(t, parsed)
		assert.True(t, parsed.Equal(now))
	})

	t.Run("Edge: an instant before the entry milestone is clamped to it", func(t *testing.T) {
		parsed, err := parseDeletedAfter(joinedAt.Add(-time.Hour).Format(time.RFC3339Nano), joinedAt, now)

		require.NoError(t, err)
		require.NotNil(t, parsed)
		assert.True(t, parsed.Equal(joinedAt))
	})

	t.Run("Error: a malformed instant is refused", func(t *testing.T) {
		_, err := parseDeletedAfter("yesterday", joinedAt, now)

		require.ErrorIs(t, err, ErrInvalidDeletedAfter)
	})
}

func TestBuildResumePage(t *testing.T) {
	base := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	deletedAt := base.Add(10 * time.Minute)
	otherDeletedAt := base.Add(20 * time.Minute)

	t.Run("Happy path: new messages and tombstones are ordered by created_at and id", func(t *testing.T) {
		tombstone := Message{ID: "m2", CreatedAt: base.Add(2 * time.Minute), Deleted: true, DeletedAt: &deletedAt}
		later := Message{ID: "m3", CreatedAt: base.Add(3 * time.Minute)}
		earlier := Message{ID: "m1", CreatedAt: base.Add(time.Minute)}

		page, afterCursor, cursor, newCut, deletedCut := buildResumePage([]Message{later, earlier}, []Message{tombstone}, 10)

		require.Len(t, page, 3)
		assert.Equal(t, "m1", page[0].ID)
		assert.Equal(t, "m2", page[1].ID)
		assert.Equal(t, "m3", page[2].ID)
		assert.Equal(t, "m3", afterCursor)
		require.NotNil(t, cursor)
		assert.True(t, cursor.Equal(deletedAt))
		assert.False(t, newCut)
		assert.False(t, deletedCut)
	})

	t.Run("Edge: the same id in both streams is sent once as a tombstone", func(t *testing.T) {
		plain := Message{ID: "m1", CreatedAt: base, Text: "still here"}
		tombstone := Message{ID: "m1", CreatedAt: base, Deleted: true, DeletedAt: &deletedAt}

		page, afterCursor, cursor, _, _ := buildResumePage([]Message{plain}, []Message{tombstone}, 10)

		require.Len(t, page, 1)
		assert.True(t, page[0].Deleted)
		assert.Empty(t, page[0].Text)
		assert.Equal(t, "m1", afterCursor)
		require.NotNil(t, cursor)
		assert.True(t, cursor.Equal(deletedAt))
	})

	t.Run("Edge: a deleted message from the new stream still advances the after cursor", func(t *testing.T) {
		deletedNew := Message{ID: "m1", CreatedAt: base, Deleted: true, DeletedAt: &deletedAt}

		page, afterCursor, _, _, _ := buildResumePage([]Message{deletedNew}, nil, 10)

		require.Len(t, page, 1)
		assert.Equal(t, "m1", afterCursor)
	})

	t.Run("Edge: a cut tombstone is never skipped by a later deleted cursor", func(t *testing.T) {
		olderDeletion := Message{ID: "m1", CreatedAt: base, Deleted: true, DeletedAt: ptrTime(base.Add(90 * time.Minute))}
		laterDeletion := Message{ID: "m2", CreatedAt: base.Add(time.Hour), Deleted: true, DeletedAt: ptrTime(base.Add(2 * time.Hour))}

		page, afterCursor, cursor, _, deletedCut := buildResumePage(nil, []Message{laterDeletion, olderDeletion}, 1)

		require.Len(t, page, 1)
		assert.Equal(t, "m1", page[0].ID)
		assert.Empty(t, afterCursor)
		require.NotNil(t, cursor)
		assert.True(t, cursor.Equal(base.Add(90*time.Minute)))
		assert.True(t, deletedCut)

		next, _, nextCursor, _, _ := buildResumePage(nil, []Message{laterDeletion}, 1)
		require.Len(t, next, 1)
		assert.Equal(t, "m2", next[0].ID)
		require.NotNil(t, nextCursor)
		assert.True(t, nextCursor.Equal(base.Add(2*time.Hour)))
	})

	t.Run("Edge: the page limit reserves room for both streams and reports the cuts", func(t *testing.T) {
		messages := []Message{
			{ID: "m1", CreatedAt: base},
			{ID: "m2", CreatedAt: base.Add(time.Minute)},
			{ID: "m3", CreatedAt: base.Add(2 * time.Minute)},
		}
		tombstones := []Message{
			{ID: "m0", CreatedAt: base.Add(-time.Minute), Deleted: true, DeletedAt: &deletedAt},
			{ID: "m4", CreatedAt: base.Add(3 * time.Minute), Deleted: true, DeletedAt: &otherDeletedAt},
		}

		page, afterCursor, cursor, newCut, deletedCut := buildResumePage(messages, tombstones, 3)

		require.Len(t, page, 3)
		assert.Equal(t, "m0", page[0].ID)
		assert.Equal(t, "m1", page[1].ID)
		assert.Equal(t, "m2", page[2].ID)
		assert.Equal(t, "m2", afterCursor)
		require.NotNil(t, cursor)
		assert.True(t, cursor.Equal(deletedAt))
		assert.True(t, newCut)
		assert.True(t, deletedCut)
	})

	t.Run("Edge: the deleted cursor carries the greatest deletion instant included", func(t *testing.T) {
		tombstones := []Message{
			{ID: "m1", CreatedAt: base, Deleted: true, DeletedAt: &deletedAt},
			{ID: "m2", CreatedAt: base.Add(time.Minute), Deleted: true, DeletedAt: &otherDeletedAt},
		}

		_, afterCursor, cursor, _, _ := buildResumePage(nil, tombstones, 10)

		assert.Empty(t, afterCursor)
		require.NotNil(t, cursor)
		assert.True(t, cursor.Equal(otherDeletedAt))
	})

	t.Run("Edge: an empty stream leaves both cursors empty", func(t *testing.T) {
		page, afterCursor, cursor, newCut, deletedCut := buildResumePage(nil, nil, 10)

		assert.Empty(t, page)
		assert.Empty(t, afterCursor)
		assert.Nil(t, cursor)
		assert.False(t, newCut)
		assert.False(t, deletedCut)
	})
}

func ptrTime(value time.Time) *time.Time {
	return &value
}
