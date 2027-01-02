package main

import (
	"context"
	"testing"

	generationamqp "legnaris/backend/internal/generation/amqp"
	"legnaris/backend/internal/llm/openrouter"
	"legnaris/backend/internal/platform/metrics"
	"legnaris/backend/shared/env"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func levelUpEnv() env.Env {
	cfg := testEnv()
	cfg.Variables.LevelUpEnabled = true
	return cfg
}

func TestRun_LevelUpOffNeverBuildsTheConsumer(t *testing.T) {
	p := &probe{}
	broker := newFakeBroker(t)
	broker.MockRepublisher.EXPECT().PublishTo(mock.Anything, mock.Anything, mock.Anything).Maybe()
	built := false
	deps := p.deps(broker, nil)
	deps.newLevelUp = func(env.Env, *metrics.Metrics) (generationRunner, func(), error) {
		built = true
		return newFakeGeneration(), func() {}, nil
	}
	cfg := testEnv()
	cfg.Variables.LevelUpEnabled = false

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.NoError(t, run(ctx, cfg, deps))
	assert.False(t, built)
}

func TestRun_LevelUpBuildFailureStopsBeforeConsuming(t *testing.T) {
	p := &probe{}
	deps := p.deps(newFakeBroker(t), nil)
	deps.newLevelUp = func(env.Env, *metrics.Metrics) (generationRunner, func(), error) {
		return nil, nil, openrouter.ErrMissingAPIKey
	}

	err := run(context.Background(), levelUpEnv(), deps)

	require.ErrorIs(t, err, openrouter.ErrMissingAPIKey)
	assert.False(t, p.dialed)
}

func TestRun_LevelUpRunsBesideEmailAndCleansUp(t *testing.T) {
	p := &probe{}
	broker := newFakeBroker(t)
	broker.MockRepublisher.EXPECT().PublishTo(mock.Anything, mock.Anything, mock.Anything).Maybe()
	runner := newFakeGeneration()
	cleaned := false
	deps := p.deps(broker, nil)
	deps.newLevelUp = func(env.Env, *metrics.Metrics) (generationRunner, func(), error) {
		return runner, func() { cleaned = true }, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() { done <- run(ctx, levelUpEnv(), deps) }()
	<-runner.started
	cancel()

	require.NoError(t, <-done)
	<-runner.stopped
	assert.True(t, cleaned)
}

func TestBuildLevelUp(t *testing.T) {
	t.Run("Error: a missing LLM key is refused before any connection", func(t *testing.T) {
		cfg := levelUpEnv()
		cfg.Variables.LLMAPIKey = ""
		cfg.Variables.LLMProvider = "openrouter"

		_, _, err := buildLevelUp(cfg, metrics.New())

		require.ErrorIs(t, err, openrouter.ErrMissingAPIKey)
	})
}

func TestLevelUpConsumerConfig(t *testing.T) {
	t.Run("Happy path: the consumer reads the level-up queue, never generation's", func(t *testing.T) {
		cfg := levelUpEnv()

		consumer := levelUpConsumerConfig(cfg.Variables)

		assert.Equal(t, cfg.Variables.RabbitMQURL, consumer.URL)
		assert.Equal(t, generationamqp.QueueLevelUp, consumer.Topology.Queue)
		assert.Equal(t, generationamqp.QueueLevelUpDead, consumer.Topology.DeadQueue)
	})
}
