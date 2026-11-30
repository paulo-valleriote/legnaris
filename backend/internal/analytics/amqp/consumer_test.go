package amqp

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"legnaris/backend/internal/analytics"
	"legnaris/backend/shared/logger"

	amqp091 "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAck struct {
	acked    int
	nacked   int
	requeued bool
	rejected bool
}

func (a *fakeAck) Ack(bool) error {
	a.acked++
	return nil
}

func (a *fakeAck) Nack(_ bool, requeue bool) error {
	a.nacked++
	a.requeued = requeue
	return nil
}

func (a *fakeAck) Reject(requeue bool) error {
	a.rejected = true
	a.requeued = requeue
	return nil
}

type fakeDead struct {
	body  []byte
	calls int
	err   error
}

func (d *fakeDead) PublishWithContext(_ context.Context, exchange, key string, _, _ bool, msg amqp091.Publishing) error {
	d.calls++
	d.body = msg.Body
	return d.err
}

type fakeHandler struct {
	errs   []error
	calls  int
	bodies [][]byte
}

func (h *fakeHandler) Process(_ context.Context, body []byte) error {
	h.calls++
	h.bodies = append(h.bodies, body)
	if len(h.errs) == 0 {
		return nil
	}
	err := h.errs[0]
	h.errs = h.errs[1:]
	return err
}

type fakeObserver struct {
	stored     []string
	duplicates int
	dead       []string
	anonymized int64
}

func (o *fakeObserver) EventStored(eventType, result string) {
	o.stored = append(o.stored, eventType+"/"+result)
}

func (o *fakeObserver) Duplicate() { o.duplicates++ }

func (o *fakeObserver) Dead(reason string) { o.dead = append(o.dead, reason) }

func (o *fakeObserver) Anonymized(rows int64) { o.anonymized += rows }

func TestNewConsumer(t *testing.T) {
	tests := []struct {
		name          string
		cfg           ConsumerConfig
		wantPrefetch  int
		wantAttempts  int
		wantBackoff   time.Duration
		wantReconnect time.Duration
	}{
		{name: "Edge: zero values take the defaults", cfg: ConsumerConfig{}, wantPrefetch: DefaultPrefetch, wantAttempts: DefaultRetryAttempts, wantBackoff: DefaultRetryBackoff, wantReconnect: DefaultReconnectDelay},
		{name: "Edge: negative values take the defaults", cfg: ConsumerConfig{Prefetch: -1, RetryAttempts: -1, RetryBackoff: -time.Second, ReconnectDelay: -time.Second}, wantPrefetch: DefaultPrefetch, wantAttempts: DefaultRetryAttempts, wantBackoff: DefaultRetryBackoff, wantReconnect: DefaultReconnectDelay},
		{name: "Happy path: explicit values are kept", cfg: ConsumerConfig{Prefetch: 2, RetryAttempts: 4, RetryBackoff: time.Millisecond, ReconnectDelay: time.Second}, wantPrefetch: 2, wantAttempts: 4, wantBackoff: time.Millisecond, wantReconnect: time.Second},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			consumer := NewConsumer(tc.cfg, &fakeHandler{}, &fakeObserver{}, logger.NewLogger(slog.LevelError))
			assert.Equal(t, tc.wantPrefetch, consumer.prefetch)
			assert.Equal(t, tc.wantAttempts, consumer.retryAttempts)
			assert.Equal(t, tc.wantBackoff, consumer.retryBackoff)
			assert.Equal(t, tc.wantReconnect, consumer.reconnectDelay)
		})
	}
}

func TestProcessDelivery(t *testing.T) {
	log := logger.NewLogger(slog.LevelError)
	body := []byte(`{"id":"0190a1b2-0000-7000-8000-0000000000a1"}`)

	t.Run("Happy path: a processed event is acknowledged", func(t *testing.T) {
		ack := &fakeAck{}
		handler := &fakeHandler{}
		observer := &fakeObserver{}

		processDelivery(context.Background(), body, ack, &fakeDead{}, handler, observer, 3, 0, log)

		assert.Equal(t, 1, ack.acked)
		assert.Zero(t, ack.nacked)
		assert.Equal(t, 1, handler.calls)
		assert.Empty(t, observer.dead)
	})

	t.Run("Edge: an invalid event is dead-lettered and acknowledged", func(t *testing.T) {
		ack := &fakeAck{}
		dead := &fakeDead{}
		handler := &fakeHandler{errs: []error{analytics.ErrInvalidEvent}}
		observer := &fakeObserver{}

		processDelivery(context.Background(), body, ack, dead, handler, observer, 3, 0, log)

		assert.Equal(t, 1, ack.acked)
		assert.Equal(t, 1, dead.calls)
		assert.Equal(t, body, dead.body)
		assert.Equal(t, []string{analytics.DeadInvalidEvent}, observer.dead)
		assert.Equal(t, 1, handler.calls, "an invalid event is not retried")
	})

	t.Run("Edge: an unknown type is dead-lettered and not retried", func(t *testing.T) {
		ack := &fakeAck{}
		dead := &fakeDead{}
		handler := &fakeHandler{errs: []error{analytics.ErrUnknownType}}
		observer := &fakeObserver{}

		processDelivery(context.Background(), body, ack, dead, handler, observer, 3, 0, log)

		assert.Equal(t, 1, ack.acked)
		assert.Equal(t, []string{analytics.DeadUnknownType}, observer.dead)
		assert.Equal(t, 1, handler.calls)
	})

	t.Run("Happy path: a transient failure is retried and can succeed", func(t *testing.T) {
		ack := &fakeAck{}
		dead := &fakeDead{}
		handler := &fakeHandler{errs: []error{errors.New("mongo down"), nil}}
		observer := &fakeObserver{}

		processDelivery(context.Background(), body, ack, dead, handler, observer, 3, 0, log)

		assert.Equal(t, 1, ack.acked)
		assert.Equal(t, 2, handler.calls)
		assert.Zero(t, dead.calls)
		assert.Empty(t, observer.dead)
	})

	t.Run("Edge: three failed attempts dead-letter the raw message", func(t *testing.T) {
		ack := &fakeAck{}
		dead := &fakeDead{}
		handler := &fakeHandler{errs: []error{errors.New("mongo down"), errors.New("mongo down"), errors.New("mongo down")}}
		observer := &fakeObserver{}

		processDelivery(context.Background(), body, ack, dead, handler, observer, 3, 0, log)

		assert.Equal(t, 1, ack.acked)
		assert.Equal(t, 1, dead.calls)
		assert.Equal(t, body, dead.body)
		assert.Equal(t, 3, handler.calls)
		assert.Equal(t, []string{analytics.DeadRetryExhausted}, observer.dead)
	})

	t.Run("Error: a failed dead-letter publish requeues the message", func(t *testing.T) {
		ack := &fakeAck{}
		dead := &fakeDead{err: errors.New("channel closed")}
		handler := &fakeHandler{errs: []error{analytics.ErrInvalidEvent}}
		observer := &fakeObserver{}

		processDelivery(context.Background(), body, ack, dead, handler, observer, 3, 0, log)

		assert.Zero(t, ack.acked)
		assert.Equal(t, 1, ack.nacked)
		assert.True(t, ack.requeued)
		assert.Empty(t, observer.dead, "the dead counter moves only after a successful publish")
	})
}

type topologyChannel struct {
	exchanges []string
	queues    []string
	bindings  []string
}

func (c *topologyChannel) ExchangeDeclare(name, _ string, _, _, _, _ bool, _ amqp091.Table) error {
	c.exchanges = append(c.exchanges, name)
	return nil
}

func (c *topologyChannel) QueueDeclare(name string, _, _, _, _ bool, _ amqp091.Table) (amqp091.Queue, error) {
	c.queues = append(c.queues, name)
	return amqp091.Queue{Name: name}, nil
}

func (c *topologyChannel) QueueBind(name, key, _ string, _ bool, _ amqp091.Table) error {
	c.bindings = append(c.bindings, name+"/"+key)
	return nil
}

func (c *topologyChannel) Qos(int, int, bool) error { return nil }

func (c *topologyChannel) Consume(string, string, bool, bool, bool, bool, amqp091.Table) (<-chan amqp091.Delivery, error) {
	return nil, nil
}

func (c *topologyChannel) PublishWithContext(context.Context, string, string, bool, bool, amqp091.Publishing) error {
	return nil
}

func (c *topologyChannel) Close() error { return nil }

func TestDeclareTopology(t *testing.T) {
	ch := &topologyChannel{}
	require.NoError(t, declareTopology(ch))

	assert.Contains(t, ch.exchanges, "legnaris.events")
	assert.Contains(t, ch.queues, QueueEvents)
	assert.Contains(t, ch.queues, QueueDead)
	assert.Subset(t, ch.bindings, []string{
		QueueEvents + "/generation.*",
		QueueEvents + "/quota.exhausted",
		QueueEvents + "/user.deleted",
	})
}

func TestRunStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	consumer := NewConsumer(ConsumerConfig{URL: "amqp://unused"}, &fakeHandler{}, &fakeObserver{}, logger.NewLogger(slog.LevelError))
	require.NoError(t, consumer.Run(ctx))
}
