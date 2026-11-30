package amqp

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"legnaris/backend/internal/analytics"
	"legnaris/backend/shared/logger"

	amqp091 "github.com/rabbitmq/amqp091-go"
)

const (
	DefaultPrefetch       = 10
	DefaultRetryAttempts  = 3
	DefaultRetryBackoff   = 1 * time.Second
	DefaultReconnectDelay = 5 * time.Second
	deadlineTimeout       = 5 * time.Second
	attrError             = "error"
)

type Handler interface {
	Process(ctx context.Context, body []byte) error
}

type ConsumerConfig struct {
	URL            string
	Prefetch       int
	RetryAttempts  int
	RetryBackoff   time.Duration
	ReconnectDelay time.Duration
}

type Consumer struct {
	url            string
	prefetch       int
	retryAttempts  int
	retryBackoff   time.Duration
	reconnectDelay time.Duration
	handler        Handler
	observer       analytics.Observer
	logger         logger.StructuredLogger
	dial           dialer
}

func NewConsumer(cfg ConsumerConfig, handler Handler, observer analytics.Observer, log logger.StructuredLogger) *Consumer {
	prefetch := cfg.Prefetch
	if prefetch <= 0 {
		prefetch = DefaultPrefetch
	}
	retryAttempts := cfg.RetryAttempts
	if retryAttempts <= 0 {
		retryAttempts = DefaultRetryAttempts
	}
	retryBackoff := cfg.RetryBackoff
	if retryBackoff <= 0 {
		retryBackoff = DefaultRetryBackoff
	}
	reconnectDelay := cfg.ReconnectDelay
	if reconnectDelay <= 0 {
		reconnectDelay = DefaultReconnectDelay
	}
	if observer == nil {
		observer = analytics.NoOpObserver{}
	}
	return &Consumer{
		url:            cfg.URL,
		prefetch:       prefetch,
		retryAttempts:  retryAttempts,
		retryBackoff:   retryBackoff,
		reconnectDelay: reconnectDelay,
		handler:        handler,
		observer:       observer,
		logger:         log,
		dial:           dialAMQP,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	for ctx.Err() == nil {
		err := c.session(ctx)
		if ctx.Err() != nil {
			return nil
		}
		c.logger.Error(ctx, "analytics consumer stopped; reconnecting",
			logger.Attribute{Key: attrError, Value: err.Error()})
		if !pause(ctx, c.reconnectDelay) {
			return nil
		}
	}
	return nil
}

func (c *Consumer) session(ctx context.Context) error {
	conn, err := c.dial(c.url)
	if err != nil {
		return fmt.Errorf("dial broker: %w", err)
	}
	defer func() { _ = conn.Close() }()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open channel: %w", err)
	}
	defer func() { _ = ch.Close() }()

	if err := declareTopology(ch); err != nil {
		return err
	}
	if err := ch.Qos(c.prefetch, 0, false); err != nil {
		return fmt.Errorf("set prefetch: %w", err)
	}
	deliveries, err := ch.Consume(QueueEvents, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume %s: %w", QueueEvents, err)
	}

	var inflight sync.WaitGroup
	defer inflight.Wait()
	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return errors.New("delivery stream closed")
			}
			inflight.Add(1)
			go func() {
				defer inflight.Done()
				processDelivery(ctx, delivery.Body, delivery, ch, c.handler, c.observer, c.retryAttempts, c.retryBackoff, c.logger)
			}()
		}
	}
}

type Acknowledger interface {
	Ack(multiple bool) error
	Nack(multiple, requeue bool) error
	Reject(requeue bool) error
}

type deadPublisher interface {
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error
}

func processDelivery(ctx context.Context, body []byte, ack Acknowledger, dead deadPublisher, handler Handler, observer analytics.Observer, retryAttempts int, backoff time.Duration, log logger.StructuredLogger) {
	err := handler.Process(ctx, body)
	if err == nil {
		_ = ack.Ack(false)
		return
	}
	if errors.Is(err, analytics.ErrInvalidEvent) {
		deadLetter(ctx, body, ack, dead, observer, analytics.DeadInvalidEvent, log)
		return
	}
	if errors.Is(err, analytics.ErrUnknownType) {
		deadLetter(ctx, body, ack, dead, observer, analytics.DeadUnknownType, log)
		return
	}
	for attempt := 1; attempt < retryAttempts; attempt++ {
		if !pause(ctx, backoff) {
			_ = ack.Nack(false, true)
			return
		}
		err = handler.Process(ctx, body)
		if err == nil {
			_ = ack.Ack(false)
			return
		}
		if errors.Is(err, analytics.ErrInvalidEvent) {
			deadLetter(ctx, body, ack, dead, observer, analytics.DeadInvalidEvent, log)
			return
		}
		if errors.Is(err, analytics.ErrUnknownType) {
			deadLetter(ctx, body, ack, dead, observer, analytics.DeadUnknownType, log)
			return
		}
	}
	deadLetter(ctx, body, ack, dead, observer, analytics.DeadRetryExhausted, log)
}

func deadLetter(ctx context.Context, body []byte, ack Acknowledger, publisher deadPublisher, observer analytics.Observer, reason string, log logger.StructuredLogger) {
	publishCtx, cancel := context.WithTimeout(ctx, deadlineTimeout)
	defer cancel()
	err := publisher.PublishWithContext(publishCtx, "", QueueDead, false, false, amqp091.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp091.Persistent,
		Body:         body,
	})
	if err != nil {
		log.Warn(ctx, "analytics dead-letter publish failed; requeueing",
			logger.Attribute{Key: attrError, Value: err.Error()})
		_ = ack.Nack(false, true)
		return
	}
	observer.Dead(reason)
	_ = ack.Ack(false)
}

func pause(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
