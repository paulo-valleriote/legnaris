package app

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/generation"
	"legnaris/backend/shared/env"

	"github.com/stretchr/testify/assert"
)

func TestAuthServiceConfig(t *testing.T) {
	now := auth.Clock(func() time.Time { return time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC) })

	t.Run("Happy path: the refresh TTL and clock reach the service configuration", func(t *testing.T) {
		cfg := authServiceConfig(env.Variables{AuthRefreshTTL: 2 * time.Hour}, now)

		assert.Equal(t, 2*time.Hour, cfg.RefreshTTL)
		assert.NotNil(t, cfg.Now)
	})

	t.Run("Happy path: an enabled disposable-address check installs the checker", func(t *testing.T) {
		cfg := authServiceConfig(env.Variables{AuthDisposableEmailCheck: true}, now)

		assert.NotNil(t, cfg.EmailChecker)
	})

	t.Run("Edge: a disabled disposable-address check leaves the checker nil", func(t *testing.T) {
		cfg := authServiceConfig(env.Variables{AuthDisposableEmailCheck: false}, now)

		assert.Nil(t, cfg.EmailChecker)
	})
}

func TestUnconfiguredPublisher_ReturnsTheGenerationSentinel(t *testing.T) {
	err := unconfiguredPublisher{}.Publish(context.Background(), generation.Message{})

	assert.ErrorIs(t, err, generation.ErrPublisherNotConfigured)
}

type silentLevelUpObserver struct{}

func (silentLevelUpObserver) LevelUpCapUsage(int, int) {}

func TestLevelUpModuleOptions(t *testing.T) {
	t.Run("Edge: no option leaves the publisher and observer unset", func(t *testing.T) {
		var options moduleOptions

		assert.Nil(t, options.levelUpPublisher)
		assert.Nil(t, options.levelUpObserver)
	})

	t.Run("Happy path: the level-up publisher and observer are kept apart from generation's", func(t *testing.T) {
		var options moduleOptions

		WithLevelUpPublisher(unconfiguredPublisher{})(&options)
		WithLevelUpObserver(silentLevelUpObserver{})(&options)

		assert.Equal(t, unconfiguredPublisher{}, options.levelUpPublisher)
		assert.Equal(t, silentLevelUpObserver{}, options.levelUpObserver)
		assert.Nil(t, options.generationPublisher)
		assert.Nil(t, options.capObserver)
	})
}
