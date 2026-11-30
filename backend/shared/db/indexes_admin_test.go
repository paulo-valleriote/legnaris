package db_test

import (
	"context"
	"testing"

	"legnaris/backend/shared/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnsureIndexes_AdminAudit(t *testing.T) {
	mdb := newIndexesTestDatabase(t)
	require.NoError(t, db.EnsureIndexes(context.Background(), mdb))

	indexes := listIndexes(t, mdb, "admin_audit")

	t.Run("Happy path: the audit is indexed by creation time, target and actor", func(t *testing.T) {
		for name := range map[string][]string{
			"admin_audit_created_at":                {"created_at"},
			"admin_audit_target_user_id_created_at": {"target_user_id", "created_at"},
			"admin_audit_actor_user_id_created_at":  {"actor_user_id", "created_at"},
		} {
			_, ok := indexes[name]
			require.True(t, ok, "the admin audit index %s must exist, got %v", name, indexes)
		}
		assert.Equal(t, []string{"target_user_id", "created_at"}, indexKeys(t, mdb, "admin_audit", "admin_audit_target_user_id_created_at"))
		assert.Equal(t, []string{"actor_user_id", "created_at"}, indexKeys(t, mdb, "admin_audit", "admin_audit_actor_user_id_created_at"))
	})

	t.Run("Edge: ensuring the admin indexes twice is idempotent", func(t *testing.T) {
		require.NoError(t, db.EnsureIndexes(context.Background(), mdb))
	})
}
