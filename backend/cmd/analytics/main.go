package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"legnaris/backend/internal/analytics"
	analyticsaggregates "legnaris/backend/internal/analytics/aggregates"
	analyticsamqp "legnaris/backend/internal/analytics/amqp"
	emailamqp "legnaris/backend/internal/email/amqp"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/env"
	"legnaris/backend/shared/logger"
)

const shutdownTimeout = 5 * time.Second

func main() {
	log := logger.NewLogger(slog.LevelInfo)
	cfg := env.NewEnv(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, cfg); err != nil {
		log.Error(ctx, "analytics terminated with error", logger.Attribute{Key: "error", Value: err.Error()})
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg env.Env) error {
	if err := emailamqp.ValidateURL(cfg.Variables.RabbitMQURL); err != nil {
		return err
	}
	database, err := db.InitMongo(cfg)
	if err != nil {
		return fmt.Errorf("open mongo: %w", err)
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		_ = database.Close(closeCtx)
	}()

	mdb := database.Client.Database(cfg.Variables.DatabaseName)
	if err := analytics.EnsureIndexes(ctx, mdb); err != nil {
		return err
	}

	metrics := analytics.NewMetrics()
	if cfg.Variables.AnalyticsAggregatesToken == "" {
		cfg.Logger.Warn(ctx, "analytics aggregates endpoint disabled: ANALYTICS_AGGREGATES_TOKEN is empty",
			logger.Attribute{Key: "endpoint", Value: analyticsaggregates.PathPrefix})
	}
	mux := analyticsMux(metrics.Handler(), analyticsaggregates.NewHandler(
		analyticsaggregates.NewMongoStore(mdb),
		analyticsaggregates.Options{Token: cfg.Variables.AnalyticsAggregatesToken},
	))
	shutdownMetrics, err := serveMetrics(cfg.Variables.AnalyticsMetricsAddr, mux)
	if err != nil {
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		_ = shutdownMetrics(shutdownCtx)
	}()

	store := analytics.NewMongoStore(mdb, db.NewTransactor(database.Client, nil))
	service := analytics.NewService(store, metrics, time.Now)
	consumer := analyticsamqp.NewConsumer(analyticsamqp.ConsumerConfig{
		URL:      cfg.Variables.RabbitMQURL,
		Prefetch: cfg.Variables.AnalyticsPrefetch,
	}, service, metrics, cfg.Logger)
	return consumer.Run(ctx)
}

func analyticsMux(metrics http.Handler, aggregates http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics)
	mux.Handle(analyticsaggregates.PathPrefix, aggregates)
	return mux
}

func serveMetrics(addr string, handler http.Handler) (func(context.Context) error, error) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen metrics on %s: %w", addr, err)
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = server.Serve(listener) }()
	return server.Shutdown, nil
}
