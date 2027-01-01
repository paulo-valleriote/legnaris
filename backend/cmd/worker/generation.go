package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/events"
	eventsamqp "legnaris/backend/internal/events/amqp"
	"legnaris/backend/internal/generation"
	generationamqp "legnaris/backend/internal/generation/amqp"
	"legnaris/backend/internal/llm"
	llmfactory "legnaris/backend/internal/llm/factory"
	"legnaris/backend/internal/llmconsent"
	"legnaris/backend/internal/platform/breaker"
	"legnaris/backend/internal/quota"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/env"
)

const generationShutdownTimeout = 5 * time.Second

func generationReasoningEffort(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return env.DefaultLLMReasoningEffort
	}
	return value
}

type generationRunner interface {
	Run(ctx context.Context) error
}

func buildGeneration(cfg env.Env, observer generation.WorkerObserver) (generationRunner, func(), error) {
	vars := cfg.Variables
	client, err := newLLMClient(cfg)
	if err != nil {
		return nil, nil, err
	}

	database, err := db.InitMongo(cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("open mongo: %w", err)
	}
	eventPublisher := eventsamqp.New(eventsamqp.Config{
		URL:           vars.RabbitMQURL,
		Logger:        cfg.Logger,
		RetryInterval: eventsamqp.DefaultRetryInterval,
	})
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), generationShutdownTimeout)
		defer cancel()
		eventPublisher.Shutdown(ctx)
		_ = database.Close(ctx)
	}

	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	if err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("build template registry: %w", err)
	}

	mdb := database.Client.Database(vars.DatabaseName)
	worker, err := buildGenerationWorker(cfg, observer,
		generation.NewMongoStore(mdb),
		registry,
		client,
		quota.NewService(quota.NewMongoStore(mdb), nil),
		llmconsent.NewStoreGate(llmconsent.NewConsentStore(mdb)),
		db.NewTransactor(database.Client, nil),
		eventPublisher,
	)
	if err != nil {
		cleanup()
		return nil, nil, err
	}

	consumer := generationamqp.NewConsumer(generationamqp.ConsumerConfig{URL: vars.RabbitMQURL},
		func(ctx context.Context, msg generation.Message) error {
			return worker.Process(ctx, msg.ID)
		}, cfg.Logger)
	return consumer, cleanup, nil
}

func newLLMClient(cfg env.Env) (llm.Client, error) {
	vars := cfg.Variables
	client, err := llmfactory.New(llmfactory.Config{
		Provider:        vars.LLMProvider,
		BaseURL:         vars.LLMBaseURL,
		APIKey:          vars.LLMAPIKey,
		Model:           vars.LLMModel,
		ReasoningEffort: generationReasoningEffort(vars.LLMReasoningEffort),
		Timeout:         vars.LLMTimeout,
		Logger:          cfg.Logger,
	})
	if err != nil {
		return nil, fmt.Errorf("build llm client: %w", err)
	}
	return client, nil
}

func buildGenerationWorker(
	cfg env.Env,
	observer generation.WorkerObserver,
	jobs generation.JobStore,
	catalog generation.Catalog,
	client llm.Client,
	quota generation.Quota,
	consent generation.ConsentGate,
	tx generation.Transactor,
	events events.Publisher,
) (*generation.Worker, error) {
	return generation.NewWorker(generation.WorkerDeps{
		Jobs:         jobs,
		Catalog:      catalog,
		Client:       client,
		Breaker:      newGenerationBreaker(cfg, time.Now),
		Quota:        quota,
		Consent:      consent,
		Tx:           tx,
		Events:       events,
		LLMTimeout:   cfg.Variables.LLMTimeout,
		Now:          time.Now,
		Logger:       cfg.Logger,
		Observer:     observer,
		ToolsEnabled: cfg.Variables.GenerationToolsEnabled,
	})
}

func newGenerationBreaker(cfg env.Env, now func() time.Time) *breaker.Breaker {
	return breaker.New(cfg.Variables.LLMBreakerThreshold, cfg.Variables.LLMBreakerProbeInterval, now)
}

func runConcurrently(ctx context.Context, runners ...func(context.Context) error) error {
	var wg sync.WaitGroup
	errs := make([]error, len(runners))
	for i, run := range runners {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = run(ctx)
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}
