package assistant

import (
	"context"
	"time"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/sweeper"
)

const (
	RepublishQueueName = "level_up"
	ReapQueueName      = "level_up_lease"

	republishAge = generation.RepublishAge
)

type SweepStore interface {
	ClaimUnpublished(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]Job, error)
	ReschedulePublish(ctx context.Context, id string, nextAt time.Time) error
	FailQueued(ctx context.Context, id, code string) (Job, bool, error)
	OldestQueued(ctx context.Context) (time.Time, bool, error)
	ClaimExpired(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]Job, error)
	RescheduleExpired(ctx context.Context, id string, nextAt time.Time) error
	FailExpired(ctx context.Context, id string, now time.Time, code string) (Job, bool, error)
	OldestRunning(ctx context.Context) (time.Time, bool, error)
	RefundDaily(ctx context.Context, userID, dayUTC string) error
}

type SweepDeps struct {
	Store     SweepStore
	Publisher generation.Publisher
	Tx        generation.Transactor
}

type republishStore struct {
	deps SweepDeps
}

func (r republishStore) Claim(ctx context.Context, _ string, now time.Time, lease time.Duration, limit int) ([]sweeper.Job[Job], error) {
	jobs, err := r.deps.Store.ClaimUnpublished(ctx, now, lease, limit)
	return swept(jobs, func(job Job) int { return job.PublishAttempts }), err
}

func (r republishStore) Reschedule(ctx context.Context, id string, _, nextAt time.Time, _ string) error {
	return r.deps.Store.ReschedulePublish(ctx, id, nextAt)
}

func (r republishStore) MarkDead(ctx context.Context, id string, _ time.Time, _ string) error {
	return refundFailed(ctx, r.deps.Tx, r.deps.Store, func(txCtx context.Context) (Job, bool, error) {
		return r.deps.Store.FailQueued(txCtx, id, generation.ErrorCodePublishFailed)
	})
}

func (r republishStore) OldestPending(ctx context.Context) (time.Time, bool, error) {
	return r.deps.Store.OldestQueued(ctx)
}

type reapStore struct {
	deps SweepDeps
}

func (r reapStore) Claim(ctx context.Context, _ string, now time.Time, lease time.Duration, limit int) ([]sweeper.Job[Job], error) {
	jobs, err := r.deps.Store.ClaimExpired(ctx, now, lease, limit)
	return swept(jobs, func(job Job) int { return job.ReapAttempts }), err
}

func (r reapStore) Reschedule(ctx context.Context, id string, _, nextAt time.Time, _ string) error {
	return r.deps.Store.RescheduleExpired(ctx, id, nextAt)
}

func (r reapStore) MarkDead(ctx context.Context, id string, now time.Time, _ string) error {
	return r.fail(ctx, id, now)
}

func (r reapStore) OldestPending(ctx context.Context) (time.Time, bool, error) {
	return r.deps.Store.OldestRunning(ctx)
}

func (r reapStore) fail(ctx context.Context, id string, now time.Time) error {
	return refundFailed(ctx, r.deps.Tx, r.deps.Store, func(txCtx context.Context) (Job, bool, error) {
		return r.deps.Store.FailExpired(txCtx, id, now, generation.ErrorCodeLeaseExpired)
	})
}

func swept(jobs []Job, attempts func(Job) int) []sweeper.Job[Job] {
	out := make([]sweeper.Job[Job], 0, len(jobs))
	for _, job := range jobs {
		out = append(out, sweeper.Job[Job]{ID: job.ID, Attempts: attempts(job), Payload: job})
	}
	return out
}

type refunder interface {
	RefundDaily(ctx context.Context, userID, dayUTC string) error
}

func refundFailed(ctx context.Context, tx generation.Transactor, quota refunder, fail func(context.Context) (Job, bool, error)) error {
	return tx.WithTransaction(ctx, func(txCtx context.Context) error {
		before, failed, err := fail(txCtx)
		if err != nil || !failed {
			return err
		}
		return quota.RefundDaily(txCtx, before.UserID, before.DayUTC)
	})
}

func NewRepublishQueue(deps SweepDeps, attemptCap, batch int) (sweeper.Queue, error) {
	return sweeper.NewQueue(sweeper.QueueSpec[Job]{
		Name:       RepublishQueueName,
		Interval:   generation.RepublishInterval,
		AttemptCap: attemptCap,
		Batch:      batch,
		Store:      republishStore{deps: deps},
		Handle: func(ctx context.Context, job sweeper.Job[Job], _ time.Time) error {
			return deps.Publisher.Publish(ctx, generation.Message{ID: job.ID})
		},
	})
}

func NewReapQueue(deps SweepDeps, attemptCap, batch int) (sweeper.Queue, error) {
	store := reapStore{deps: deps}
	return sweeper.NewQueue(sweeper.QueueSpec[Job]{
		Name:       ReapQueueName,
		Interval:   generation.ReapInterval,
		AttemptCap: attemptCap,
		Batch:      batch,
		Store:      store,
		Handle: func(ctx context.Context, job sweeper.Job[Job], now time.Time) error {
			return store.fail(ctx, job.ID, now)
		},
	})
}
