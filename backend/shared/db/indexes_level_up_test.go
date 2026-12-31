package db_test

import (
	"context"
	"testing"

	"legnaris/backend/shared/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnsureIndexes_LevelUp(t *testing.T) {
	mdb := newIndexesTestDatabase(t)
	require.NoError(t, db.EnsureIndexes(context.Background(), mdb))

	tests := []struct {
		name       string
		collection string
		index      string
		unique     bool
		expires    bool
	}{
		{name: "Happy path: one open job per user", collection: "level_ups", index: "level_ups_active_user_id_unique", unique: true},
		{name: "Happy path: jobs are found by owner", collection: "level_ups", index: "level_ups_user_id"},
		{name: "Happy path: jobs expire", collection: "level_ups", index: "level_ups_expires_at_ttl", expires: true},
		{name: "Happy path: usage is unique per user and day", collection: "level_up_usage", index: "level_up_usage_user_day_unique", unique: true},
		{name: "Happy path: usage expires", collection: "level_up_usage", index: "level_up_usage_expires_at_ttl", expires: true},
		{name: "Happy path: the cap expires", collection: "level_up_cap", index: "level_up_cap_expires_at_ttl", expires: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cursor, err := mdb.Collection(tc.collection).Indexes().List(context.Background())
			require.NoError(t, err)
			var indexes []struct {
				Name               string `bson:"name"`
				Unique             bool   `bson:"unique"`
				ExpireAfterSeconds *int32 `bson:"expireAfterSeconds"`
			}
			require.NoError(t, cursor.All(context.Background(), &indexes))
			for _, index := range indexes {
				if index.Name != tc.index {
					continue
				}
				assert.Equal(t, tc.unique, index.Unique)
				if tc.expires {
					require.NotNil(t, index.ExpireAfterSeconds)
					assert.Zero(t, *index.ExpireAfterSeconds)
				}
				return
			}
			t.Fatalf("index %s is missing", tc.index)
		})
	}
}
