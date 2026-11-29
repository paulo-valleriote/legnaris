package env_test

import (
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"legnaris/backend/shared/env"
	"legnaris/backend/shared/logger"
)

func TestEnv_StepUpFlag(t *testing.T) {
	t.Run("Error: production refuses a disabled step-up", func(t *testing.T) {
		t.Setenv("STEPUP_ENABLED", "false")
		t.Setenv("APP_ENV", "production")
		err := env.NewEnv(logger.NewLogger(slog.LevelError)).Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "STEPUP_ENABLED")
	})

	t.Run("Error: staging refuses a disabled step-up", func(t *testing.T) {
		t.Setenv("STEPUP_ENABLED", "false")
		t.Setenv("APP_ENV", "staging")
		err := env.NewEnv(logger.NewLogger(slog.LevelError)).Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "STEPUP_ENABLED")
	})

	t.Run("Happy path: development accepts a disabled step-up", func(t *testing.T) {
		t.Setenv("STEPUP_ENABLED", "false")
		t.Setenv("APP_ENV", "development")
		err := env.NewEnv(logger.NewLogger(slog.LevelError)).Validate()
		if err != nil {
			assert.NotContains(t, err.Error(), "STEPUP_ENABLED")
		}
	})

	t.Run("Happy path: the flag defaults to enabled", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		vars := env.NewEnv(logger.NewLogger(slog.LevelError)).Variables
		assert.True(t, vars.StepUpEnabled)
	})
}

var _ = strings.Contains
