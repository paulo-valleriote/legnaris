package billing

import (
	"context"
	"time"

	"legnaris/backend/internal/sweeper"
)

const CompExpiryQueueName = "billing_comp_expiry"

const CompExpiryInterval = time.Hour

type CompExpiryLedger interface {
	ClaimExpiredComps(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]Subscription, error)
	CancelExpiredComp(ctx context.Context, id string, now time.Time) (bool, error)
	RescheduleCompExpiry(ctx context.Context, id string, nextAt time.Time, reason string) error
	FailCompExpiry(ctx context.Context, id string, reason string) error
	OldestCompExpiry(ctx context.Context) (time.Time, bool, error)
	AccountPlan(ctx context.Context, userID string) (AccountPlan, error)
}

type PlanSyncer interface {
	Sync(ctx context.Context, userID string, account AccountPlan, now time.Time) (bool, error)
}

type CompExpiryDeps struct {
	Ledger   CompExpiryLedger
	Tx       Transactor
	PlanSync PlanSyncer
}

type compExpiryStore struct {
	ledger CompExpiryLedger
}

func (s compExpiryStore) Claim(ctx context.Context, _ string, now time.Time, lease time.Duration, limit int) ([]sweeper.Job[Subscription], error) {
	subs, err := s.ledger.ClaimExpiredComps(ctx, now, lease, limit)
	if err != nil {
		return nil, err
	}
	jobs := make([]sweeper.Job[Subscription], 0, len(subs))
	for _, sub := range subs {
		jobs = append(jobs, sweeper.Job[Subscription]{ID: sub.ID, Attempts: sub.CompExpiryAttempts, Payload: sub})
	}
	return jobs, nil
}

func (s compExpiryStore) Reschedule(ctx context.Context, id string, _, nextAt time.Time, reason string) error {
	return s.ledger.RescheduleCompExpiry(ctx, id, nextAt, reason)
}

func (s compExpiryStore) MarkDead(ctx context.Context, id string, _ time.Time, reason string) error {
	return s.ledger.FailCompExpiry(ctx, id, reason)
}

func (s compExpiryStore) OldestPending(ctx context.Context) (time.Time, bool, error) {
	return s.ledger.OldestCompExpiry(ctx)
}

func NewCompExpiryQueue(deps CompExpiryDeps, attemptCap, batch int) (sweeper.Queue, error) {
	return sweeper.NewQueue(sweeper.QueueSpec[Subscription]{
		Name:       CompExpiryQueueName,
		Interval:   CompExpiryInterval,
		AttemptCap: attemptCap,
		Batch:      batch,
		Store:      compExpiryStore{ledger: deps.Ledger},
		Handle:     compExpiryHandler{deps: deps}.Handle,
	})
}

type compExpiryHandler struct {
	deps CompExpiryDeps
}

func (h compExpiryHandler) Handle(ctx context.Context, job sweeper.Job[Subscription], now time.Time) error {
	sub := job.Payload
	return h.deps.Tx.WithTransaction(ctx, func(txCtx context.Context) error {
		account, err := h.deps.Ledger.AccountPlan(txCtx, sub.UserID)
		if err != nil {
			return err
		}
		canceled, err := h.deps.Ledger.CancelExpiredComp(txCtx, sub.ID, now)
		if err != nil {
			return err
		}
		if !canceled {
			return nil
		}
		if h.deps.PlanSync == nil || !account.Exists || account.Deleting {
			return nil
		}
		_, err = h.deps.PlanSync.Sync(txCtx, sub.UserID, account, now)
		return err
	})
}
