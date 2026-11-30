package amqp

import (
	"context"
	"fmt"

	"legnaris/backend/internal/analytics"
	eventsamqp "legnaris/backend/internal/events/amqp"

	amqp091 "github.com/rabbitmq/amqp091-go"
)

const (
	QueueEvents = "analytics.events"
	QueueDead   = "analytics.dead"
)

const argQueueType = "x-queue-type"

const queueTypeQuorum = "quorum"

var bindings = []string{
	"generation.*",
	"quota.exhausted",
	analytics.TypeUserDeleted,
}

type channel interface {
	eventsamqp.TopologyChannel
	Qos(prefetchCount, prefetchSize int, global bool) error
	Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp091.Table) (<-chan amqp091.Delivery, error)
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error
	Close() error
}

func declareTopology(ch channel) error {
	if err := eventsamqp.DeclareTopology(ch); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(QueueEvents, true, false, false, false, amqp091.Table{argQueueType: queueTypeQuorum}); err != nil {
		return fmt.Errorf("declare queue %s: %w", QueueEvents, err)
	}
	for _, key := range bindings {
		if err := ch.QueueBind(QueueEvents, key, eventsamqp.ExchangeEvents, false, nil); err != nil {
			return fmt.Errorf("bind %s to %s: %w", key, QueueEvents, err)
		}
	}
	if _, err := ch.QueueDeclare(QueueDead, true, false, false, false, amqp091.Table{argQueueType: queueTypeQuorum}); err != nil {
		return fmt.Errorf("declare queue %s: %w", QueueDead, err)
	}
	return nil
}
