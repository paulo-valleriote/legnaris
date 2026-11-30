package amqp

import (
	amqp091 "github.com/rabbitmq/amqp091-go"
)

type connection interface {
	Channel() (channel, error)
	Close() error
}

type dialer func(url string) (connection, error)

func dialAMQP(url string) (connection, error) {
	conn, err := amqp091.Dial(url)
	if err != nil {
		return nil, err
	}
	return liveConnection{conn: conn}, nil
}

type liveConnection struct {
	conn *amqp091.Connection
}

func (c liveConnection) Channel() (channel, error) {
	ch, err := c.conn.Channel()
	if err != nil {
		return nil, err
	}
	return ch, nil
}

func (c liveConnection) Close() error {
	return c.conn.Close()
}
