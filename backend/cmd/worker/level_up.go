package main

import (
	"context"
	"fmt"
	"time"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/events"
	"legnaris/backend/internal/generation"
	generationamqp "legnaris/backend/internal/generation/amqp"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/llmconsent"
	"legnaris/backend/internal/platform/metrics"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/env"
)

func buildLevelUp(cfg env.Env, observer *metrics.Metrics) (generationRunner, func(), error) {
	vars := cfg.Variables
	client, err := newLLMClient(cfg)
	if err != nil {
		return nil, nil, err
	}
	corpus, err := rules.Load()
	if err != nil {
		return nil, nil, fmt.Errorf("load rules: %w", err)
	}
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	if err != nil {
		return nil, nil, fmt.Errorf("build template registry: %w", err)
	}
	database, err := db.InitMongo(cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("open mongo: %w", err)
	}
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), generationShutdownTimeout)
		defer cancel()
		_ = database.Close(ctx)
	}

	mdb := database.Client.Database(vars.DatabaseName)
	sheets := sheet.NewService(sheet.NewRepository(mdb, cfg.Logger), nil, registry, cfg.Logger, events.NoOp{})
	worker, err := assistant.NewWorker(assistant.WorkerDeps{
		Jobs:       assistant.NewMongoStore(mdb),
		Advisor:    assistant.NewAdvisor(client, sheets, rules.Retriever{Text: rules.NewIndex(corpus.Passages)}, corpus.Passages),
		Client:     client,
		Sheets:     sheets,
		Consent:    llmconsent.NewStoreGate(llmconsent.NewConsentStore(mdb)),
		Tx:         db.NewTransactor(database.Client, nil),
		Observer:   observer,
		Logger:     cfg.Logger,
		LLMTimeout: vars.LLMTimeout,
	})
	if err != nil {
		cleanup()
		return nil, nil, err
	}

	consumer := generationamqp.NewConsumer(
		levelUpConsumerConfig(vars),
		func(ctx context.Context, msg generation.Message) error {
			return worker.Process(ctx, msg.ID)
		}, cfg.Logger)
	return consumer, cleanup, nil
}

func levelUpConsumerConfig(vars env.Variables) generationamqp.ConsumerConfig {
	return generationamqp.ConsumerConfig{URL: vars.RabbitMQURL, Topology: generationamqp.LevelUpTopology(), RetryDelay: 5 * time.Second}
}
