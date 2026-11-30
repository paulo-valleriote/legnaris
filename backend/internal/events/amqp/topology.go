package amqp

import (
	"fmt"

	amqp091 "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeEvents   = "legnaris.events"
	ExchangeUnrouted = "legnaris.events.unrouted"
	QueueUnrouted    = "events.unrouted"

	argAlternateExchange = "alternate-exchange"
	argQueueType         = "x-queue-type"
	queueTypeQuorum      = "quorum"
)

type TopologyChannel interface {
	ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error
	QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error)
	QueueBind(name, key, exchange string, noWait bool, args amqp091.Table) error
}

func DeclareTopology(ch TopologyChannel) error {
	return declareTopology(ch)
}

func declareTopology(ch TopologyChannel) error {
	if err := ch.ExchangeDeclare(ExchangeUnrouted, "fanout", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange %s: %w", ExchangeUnrouted, err)
	}
	if _, err := ch.QueueDeclare(QueueUnrouted, true, false, false, false, amqp091.Table{argQueueType: queueTypeQuorum}); err != nil {
		return fmt.Errorf("declare queue %s: %w", QueueUnrouted, err)
	}
	if err := ch.QueueBind(QueueUnrouted, "", ExchangeUnrouted, false, nil); err != nil {
		return fmt.Errorf("bind queue %s: %w", QueueUnrouted, err)
	}
	if err := ch.ExchangeDeclare(ExchangeEvents, "topic", true, false, false, false, amqp091.Table{argAlternateExchange: ExchangeUnrouted}); err != nil {
		return fmt.Errorf("declare exchange %s: %w", ExchangeEvents, err)
	}
	return nil
}
