package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/generation"
	generationmocks "legnaris/backend/internal/generation/mocks"
	llmfactory "legnaris/backend/internal/llm/factory"
	llmmocks "legnaris/backend/internal/llm/mocks"
	"legnaris/backend/internal/llm/openrouter"
	"legnaris/backend/internal/platform/breaker"
	"legnaris/backend/shared/env"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type fakeGeneration struct {
	started chan struct{}
	stopped chan struct{}
}

func newFakeGeneration() *fakeGeneration {
	return &fakeGeneration{started: make(chan struct{}), stopped: make(chan struct{})}
}

func (g *fakeGeneration) Run(ctx context.Context) error {
	close(g.started)
	<-ctx.Done()
	close(g.stopped)
	return nil
}

func generationEnv() env.Env {
	cfg := testEnv()
	cfg.Variables.GenerationEnabled = true
	cfg.Variables.LLMAPIKey = "test-key"
	return cfg
}

func TestRun_GenerationOffNeverBuildsTheConsumer(t *testing.T) {
	p := &probe{}
	broker := newFakeBroker(t)
	broker.MockRepublisher.EXPECT().PublishTo(mock.Anything, mock.Anything, mock.Anything).Maybe()
	built := false
	deps := p.deps(broker, nil)
	deps.newGeneration = func(env.Env, generation.WorkerObserver) (generationRunner, func(), error) {
		built = true
		return newFakeGeneration(), func() {}, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.NoError(t, run(ctx, testEnv(), deps))
	assert.False(t, built)
}

func TestRun_GenerationBuildFailureStopsBeforeConsuming(t *testing.T) {
	p := &probe{}
	deps := p.deps(newFakeBroker(t), nil)
	deps.newGeneration = func(env.Env, generation.WorkerObserver) (generationRunner, func(), error) {
		return nil, nil, openrouter.ErrMissingAPIKey
	}

	err := run(context.Background(), generationEnv(), deps)
	require.ErrorIs(t, err, openrouter.ErrMissingAPIKey)
	assert.False(t, p.dialed, "the broker must not be dialed when generation cannot start")
}

func TestRun_GenerationRunsBesideEmailAndCleansUp(t *testing.T) {
	p := &probe{}
	broker := newFakeBroker(t)
	broker.MockRepublisher.EXPECT().PublishTo(mock.Anything, mock.Anything, mock.Anything).Maybe()
	runner := newFakeGeneration()
	cleaned := make(chan struct{})
	deps := p.deps(broker, nil)
	deps.newGeneration = func(env.Env, generation.WorkerObserver) (generationRunner, func(), error) {
		return runner, func() { close(cleaned) }, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- run(ctx, generationEnv(), deps) }()

	require.Eventually(t, func() bool { return broker.declared.Load() }, 5*time.Second, 5*time.Millisecond)
	select {
	case <-runner.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the generation consumer never started")
	}
	cancel()

	require.NoError(t, <-done)
	<-runner.stopped
	<-cleaned
	assert.True(t, broker.closed)
}

func TestGenerationReasoningEffort(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "Happy path: an empty effort defaults to none", value: "", want: "none"},
		{name: "Happy path: whitespace defaults to none", value: "  ", want: "none"},
		{name: "Happy path: an explicit effort is kept", value: "low", want: "low"},
		{name: "Happy path: none is kept", value: "none", want: "none"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, generationReasoningEffort(tc.value))
		})
	}
}

func TestBuildGeneration(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*env.Env)
		wantErr error
	}{
		{name: "Error: a missing LLM_API_KEY fails at boot", mutate: func(c *env.Env) { c.Variables.LLMAPIKey = "" }, wantErr: openrouter.ErrMissingAPIKey},
		{name: "Error: a blank LLM_API_KEY fails at boot", mutate: func(c *env.Env) { c.Variables.LLMAPIKey = "   " }, wantErr: openrouter.ErrMissingAPIKey},
		{name: "Error: a :free model is refused at boot", mutate: func(c *env.Env) { c.Variables.LLMModel = "deepseek/deepseek-v4.1-flash-1017:free" }, wantErr: openrouter.ErrFreeModel},
		{name: "Error: an invalid reasoning effort is refused at boot", mutate: func(c *env.Env) { c.Variables.LLMReasoningEffort = "turbo" }, wantErr: openrouter.ErrInvalidReasoningEffort},
		{name: "Error: an unknown provider is refused at boot", mutate: func(c *env.Env) { c.Variables.LLMProvider = "carrier-pigeon" }, wantErr: llmfactory.ErrUnknownProvider},
		{name: "Error: a missing database is refused after the LLM check", mutate: func(c *env.Env) { c.Variables.DatabaseURI = "" }, wantErr: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := generationEnv()
			tc.mutate(&cfg)
			runner, cleanup, err := buildGeneration(cfg, nil)
			require.Error(t, err)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr, "got %v", err)
			}
			assert.Nil(t, runner)
			assert.Nil(t, cleanup)
		})
	}
}

func TestBuildGenerationWorker_WiresTheConfiguredLLMTimeout(t *testing.T) {
	tests := []struct {
		name    string
		timeout time.Duration
	}{
		{name: "Happy path: the default LLM timeout derives the claim lease", timeout: env.DefaultLLMTimeout},
		{name: "Happy path: a configured LLM timeout derives the claim lease", timeout: 300 * time.Second},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := generationEnv()
			cfg.Variables.LLMTimeout = tc.timeout

			jobs := generationmocks.NewMockJobStore(t)
			jobs.EXPECT().
				ClaimQueued(mock.Anything, "job", mock.Anything, generation.LeaseDurationFor(tc.timeout)).
				Return(generation.Document{}, false, nil).
				Once()

			worker, err := buildGenerationWorker(cfg, nil, jobs,
				generationmocks.NewMockCatalog(t), llmmocks.NewMockClient(t),
				generationmocks.NewMockQuota(t), generationmocks.NewMockConsentGate(t), generationmocks.NewMockTransactor(t), nil)
			require.NoError(t, err)

			require.NoError(t, worker.Process(context.Background(), "job"))
		})
	}
}

func TestBuildGenerationWorker_ToolsFlagSetsTheClaimLease(t *testing.T) {
	t.Run("Happy path: with GENERATION_TOOLS_ENABLED the claim lease covers the tool budget", func(t *testing.T) {
		cfg := generationEnv()
		cfg.Variables.GenerationToolsEnabled = true

		jobs := generationmocks.NewMockJobStore(t)
		jobs.EXPECT().
			ClaimQueued(mock.Anything, "job", mock.Anything, generation.LeaseDurationForCalls(cfg.Variables.LLMTimeout, generation.ProviderCallsFor(true))).
			Return(generation.Document{}, false, nil).
			Once()

		worker, err := buildGenerationWorker(cfg, nil, jobs,
			generationmocks.NewMockCatalog(t), llmmocks.NewMockClient(t),
			generationmocks.NewMockQuota(t), generationmocks.NewMockConsentGate(t), generationmocks.NewMockTransactor(t), nil)
		require.NoError(t, err)

		require.NoError(t, worker.Process(context.Background(), "job"))
	})
}

type workerEventSink struct {
	seen []events.Event
}

func (s *workerEventSink) Publish(ev events.Event) {
	s.seen = append(s.seen, ev)
}

func TestBuildGenerationWorker_PublishesDomainEventsToTheConfiguredPublisher(t *testing.T) {
	const (
		jobID = "0190a1b2-0000-7000-8000-0000000000a1"
		user  = "0190a1b2-0000-7000-8000-000000000001"
	)
	cfg := generationEnv()
	sink := &workerEventSink{}
	doc := generation.Document{
		ID: jobID, UserID: user, TemplateID: "missing_v1", Kind: "character",
		Status: generation.StatusRunning,
		Quota:  generation.Reservation{Kind: generation.ReservationDaily, DayUTC: "2026-11-14"},
	}

	jobs := generationmocks.NewMockJobStore(t)
	jobs.EXPECT().ClaimQueued(mock.Anything, jobID, mock.Anything, mock.Anything).Return(doc, true, nil).Once()
	catalog := generationmocks.NewMockCatalog(t)
	catalog.EXPECT().FetchByID("missing_v1").Return(nil, false).Once()
	tx := generationmocks.NewMockTransactor(t)
	tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).Once()
	jobs.EXPECT().FailRunning(mock.Anything, jobID, generation.ErrorCodeTemplateUnavailable, mock.Anything).
		Return(doc, true, nil).Once()
	quota := generationmocks.NewMockQuota(t)
	quota.EXPECT().RefundDaily(mock.Anything, user, "2026-11-14").Return(nil).Once()

	worker, err := buildGenerationWorker(cfg, nil, jobs, catalog, llmmocks.NewMockClient(t), quota, generationmocks.NewMockConsentGate(t), tx, sink)
	require.NoError(t, err)
	require.NoError(t, worker.Process(context.Background(), jobID))

	require.Len(t, sink.seen, 1)
	ev := sink.seen[0]
	assert.Equal(t, "generation.failed", ev.Type)
	raw, err := json.Marshal(ev.Data)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"error_code":"template_unavailable"`)
}

func TestBuildGenerationWorker_RefusesANonPositiveLLMTimeout(t *testing.T) {
	tests := []struct {
		name    string
		timeout time.Duration
	}{
		{name: "Edge: a zero LLM timeout", timeout: 0},
		{name: "Edge: a negative LLM timeout", timeout: -time.Second},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := generationEnv()
			cfg.Variables.LLMTimeout = tc.timeout

			worker, err := buildGenerationWorker(cfg, nil,
				generationmocks.NewMockJobStore(t), generationmocks.NewMockCatalog(t),
				llmmocks.NewMockClient(t), generationmocks.NewMockQuota(t),
				generationmocks.NewMockConsentGate(t), generationmocks.NewMockTransactor(t), nil)
			require.Error(t, err)
			assert.Nil(t, worker)
		})
	}
}

func TestNewGenerationBreaker_UsesTheConfiguredThresholdAndProbeInterval(t *testing.T) {
	cfg := generationEnv()
	cfg.Variables.LLMBreakerThreshold = 2
	cfg.Variables.LLMBreakerProbeInterval = 30 * time.Second
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	b := newGenerationBreaker(cfg, func() time.Time { return now })

	t.Run("Happy path: the configured threshold opens the breaker", func(t *testing.T) {
		require.False(t, b.IsOpen())
		b.Record(0, breaker.OutcomeOutage)
		assert.False(t, b.IsOpen())
		b.Record(0, breaker.OutcomeOutage)
		assert.True(t, b.IsOpen())
	})

	t.Run("Happy path: the configured probe interval admits the half-open probe", func(t *testing.T) {
		now = now.Add(29 * time.Second)
		assert.False(t, b.Admit().Proceed)
		now = now.Add(time.Second)
		assert.True(t, b.Admit().Proceed)
	})
}

func TestRunConcurrently(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		runners []func(context.Context) error
		wantErr error
	}{
		{name: "Happy path: every runner returns nil", runners: []func(context.Context) error{
			func(context.Context) error { return nil }, func(context.Context) error { return nil },
		}},
		{name: "Error: a failing runner's error is joined", runners: []func(context.Context) error{
			func(context.Context) error { return nil }, func(context.Context) error { return boom },
		}, wantErr: boom},
		{name: "Edge: no runner at all returns nil", runners: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := runConcurrently(context.Background(), tc.runners...)
			if tc.wantErr == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
