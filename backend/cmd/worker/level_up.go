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
	"legnaris/backend/internal/platform/ollama"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/env"
	"legnaris/backend/shared/logger"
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
	retriever := levelUpRetriever(corpus, vars.OllamaURL, observer, cfg.Logger)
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
		Advisor:    assistant.NewAdvisor(client, sheets, retriever, corpus.Passages),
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

const (
	levelUpEmbedTimeout   = 60 * time.Second
	levelUpWarmUpTimeout  = 60 * time.Second
	levelUpWarmUpAttempts = 12
	levelUpWarmUpInterval = 5 * time.Second
)

func levelUpRetriever(corpus *rules.Corpus, ollamaURL string, observer rules.FallbackObserver, log logger.StructuredLogger) rules.Retriever {
	ctx := context.Background()
	retriever := rules.Retriever{Text: rules.NewIndex(corpus.Passages)}
	if ollamaURL == "" {
		return retriever
	}
	retriever.Observer = observer
	vectors, err := rules.LoadVectors(corpus)
	if err != nil {
		log.Warn(ctx, "rule search uses text only: shipped embeddings cannot be read", errorAttribute(err))
		return retriever
	}
	client := ollama.New(ollamaURL, rules.EmbeddingModel, levelUpEmbedTimeout)
	retriever.Vectors = vectors
	retriever.Embed = client.Embed
	retriever.Digest = client.Digest
	go warmUpEmbeddings(ctx, client, log)
	return retriever
}

func warmUpEmbeddings(ctx context.Context, client *ollama.Client, log logger.StructuredLogger) {
	for attempt := 1; attempt <= levelUpWarmUpAttempts; attempt++ {
		callCtx, cancel := context.WithTimeout(ctx, levelUpWarmUpTimeout)
		_, err := client.Embed(callCtx, rules.QuestionInput("warm up"))
		cancel()
		if err == nil {
			log.Info(ctx, "embedding model loaded")
			return
		}
		log.Warn(ctx, "embedding model did not load yet", errorAttribute(err))
		time.Sleep(levelUpWarmUpInterval)
	}
	log.Warn(ctx, "embedding model did not load: questions use text search until it answers")
}

func errorAttribute(err error) logger.Attribute {
	return logger.Attribute{Key: "error", Value: err.Error()}
}

func levelUpConsumerConfig(vars env.Variables) generationamqp.ConsumerConfig {
	return generationamqp.ConsumerConfig{URL: vars.RabbitMQURL, Topology: generationamqp.LevelUpTopology(), RetryDelay: 5 * time.Second}
}
