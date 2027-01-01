package assistant_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"legnaris/backend/internal/generation"
	generationmocks "legnaris/backend/internal/generation/mocks"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/levelup/assistant/mocks"
	"legnaris/backend/internal/sweeper"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type published struct {
	err  error
	sent []generation.Message
}

func (p *published) Publish(_ context.Context, msg generation.Message) error {
	p.sent = append(p.sent, msg)
	return p.err
}

type silentSweep struct{}

func (silentSweep) OldestPending(string, time.Duration) {}
func (silentSweep) Failed(string)                       {}

func sweepOnce(t *testing.T, queue sweeper.Queue) {
	t.Helper()
	runner, err := sweeper.New([]sweeper.Queue{queue}, "relay", silentSweep{}, logger.NewLogger(slog.LevelError))
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	require.NoError(t, runner.Run(ctx))
}

type sweeping struct {
	store     *mocks.MockSweepStore
	tx        *generationmocks.MockTransactor
	publisher *published
	deps      assistant.SweepDeps
}

func newSweeping(t *testing.T) *sweeping {
	t.Helper()
	s := &sweeping{store: mocks.NewMockSweepStore(t), tx: generationmocks.NewMockTransactor(t), publisher: &published{}}
	s.deps = assistant.SweepDeps{Store: s.store, Publisher: s.publisher, Tx: s.tx}
	s.store.EXPECT().OldestQueued(mock.Anything).Return(time.Time{}, false, nil).Maybe()
	s.store.EXPECT().OldestRunning(mock.Anything).Return(time.Time{}, false, nil).Maybe()
	return s
}

func (s *sweeping) transaction() {
	s.tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, txKey{}, true))
		}).Once()
}

func (s *sweeping) refunds() *int {
	count := 0
	s.store.EXPECT().RefundDaily(mock.Anything, player, today).
		RunAndReturn(func(ctx context.Context, _, _ string) error {
			if inTx(ctx) {
				count++
			}
			return nil
		}).Once()
	return &count
}

func (s *sweeping) unpublished(attempts int) {
	s.store.EXPECT().ClaimUnpublished(mock.Anything, mock.Anything, mock.Anything, 5).
		Return([]assistant.Job{{ID: jobA, PublishAttempts: attempts}}, nil).Once()
}

func TestRepublishQueue(t *testing.T) {
	spent := assistant.Job{UserID: player, DayUTC: today}

	t.Run("Happy path: a queued job is published again", func(t *testing.T) {
		s := newSweeping(t)
		s.unpublished(0)
		queue, err := assistant.NewRepublishQueue(s.deps, 3, 5)
		require.NoError(t, err)

		sweepOnce(t, queue)

		assert.Equal(t, assistant.RepublishQueueName, queue.Name)
		assert.Equal(t, []generation.Message{{ID: jobA}}, s.publisher.sent)
	})

	t.Run("Error: a refused publish is rescheduled", func(t *testing.T) {
		s := newSweeping(t)
		s.publisher.err = errors.New("refused")
		s.unpublished(0)
		s.store.EXPECT().ReschedulePublish(mock.Anything, jobA, mock.Anything).Return(nil).Once()
		queue, err := assistant.NewRepublishQueue(s.deps, 3, 5)
		require.NoError(t, err)

		sweepOnce(t, queue)
	})

	t.Run("Edge: a job past the attempt cap fails and refunds in one transaction", func(t *testing.T) {
		s := newSweeping(t)
		s.publisher.err = errors.New("refused")
		s.unpublished(2)
		s.transaction()
		s.store.EXPECT().FailQueued(mock.Anything, jobA, generation.ErrorCodePublishFailed).
			RunAndReturn(func(ctx context.Context, _, _ string) (assistant.Job, bool, error) {
				assert.True(t, inTx(ctx), "the job fails inside the transaction")
				return spent, true, nil
			}).Once()
		count := s.refunds()
		queue, err := assistant.NewRepublishQueue(s.deps, 3, 5)
		require.NoError(t, err)

		sweepOnce(t, queue)

		assert.Equal(t, 1, *count)
	})
}

func TestReapQueue(t *testing.T) {
	expired := func(s *sweeping) {
		s.store.EXPECT().ClaimExpired(mock.Anything, mock.Anything, mock.Anything, 5).
			Return([]assistant.Job{{ID: jobA}}, nil).Once()
		s.transaction()
	}

	t.Run("Happy path: a job left running past its lease fails and refunds once", func(t *testing.T) {
		s := newSweeping(t)
		expired(s)
		s.store.EXPECT().FailExpired(mock.Anything, jobA, mock.Anything, generation.ErrorCodeLeaseExpired).
			RunAndReturn(func(ctx context.Context, _ string, _ time.Time, _ string) (assistant.Job, bool, error) {
				assert.True(t, inTx(ctx), "the job fails inside the transaction")
				return assistant.Job{UserID: player, DayUTC: today}, true, nil
			}).Once()
		count := s.refunds()
		queue, err := assistant.NewReapQueue(s.deps, 3, 5)
		require.NoError(t, err)

		sweepOnce(t, queue)

		assert.Equal(t, assistant.ReapQueueName, queue.Name)
		assert.Equal(t, 1, *count)
	})

	t.Run("Edge: a job that already ended is not refunded", func(t *testing.T) {
		s := newSweeping(t)
		expired(s)
		s.store.EXPECT().FailExpired(mock.Anything, jobA, mock.Anything, generation.ErrorCodeLeaseExpired).
			Return(assistant.Job{}, false, nil).Once()
		queue, err := assistant.NewReapQueue(s.deps, 3, 5)
		require.NoError(t, err)

		sweepOnce(t, queue)
	})

	t.Run("Error: a failed write is rescheduled", func(t *testing.T) {
		s := newSweeping(t)
		expired(s)
		s.store.EXPECT().FailExpired(mock.Anything, jobA, mock.Anything, mock.Anything).
			Return(assistant.Job{}, false, errors.New("down")).Once()
		s.store.EXPECT().RescheduleExpired(mock.Anything, jobA, mock.Anything).Return(nil).Once()
		queue, err := assistant.NewReapQueue(s.deps, 3, 5)
		require.NoError(t, err)

		sweepOnce(t, queue)
	})
}
