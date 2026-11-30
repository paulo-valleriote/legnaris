package env

import (
	"testing"

	"legnaris/backend/shared/idgen"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminUserIDs(t *testing.T) {
	first, err := idgen.New()
	require.NoError(t, err)
	second, err := idgen.New()
	require.NoError(t, err)

	t.Run("Happy path: a comma-separated list is parsed and trimmed", func(t *testing.T) {
		t.Setenv("ADMIN_USER_IDS", " "+first+" , "+second+" ")

		cfg := newTestEnv()

		require.NoError(t, cfg.Validate())
		assert.Equal(t, []string{first, second}, cfg.Variables.AdminUserIDs)
	})

	t.Run("Happy path: an empty list disables the admin surface", func(t *testing.T) {
		t.Setenv("ADMIN_USER_IDS", "")

		cfg := newTestEnv()

		require.NoError(t, cfg.Validate())
		assert.Empty(t, cfg.Variables.AdminUserIDs)
	})

	t.Run("Error: a malformed id fails boot", func(t *testing.T) {
		t.Setenv("ADMIN_USER_IDS", first+",not-a-user-id")

		cfg := newTestEnv()

		err := cfg.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "ADMIN_USER_IDS")
		assert.Contains(t, err.Error(), "not-a-user-id")
	})

	t.Run("Error: a duplicate id fails boot", func(t *testing.T) {
		t.Setenv("ADMIN_USER_IDS", first+","+first)

		cfg := newTestEnv()

		err := cfg.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "listed twice")
	})

	t.Run("Error: a non-v7 id fails boot", func(t *testing.T) {
		t.Setenv("ADMIN_USER_IDS", "0190d2c4-0000-4000-8000-000000000000")

		cfg := newTestEnv()

		err := cfg.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "ADMIN_USER_IDS")
	})
}
