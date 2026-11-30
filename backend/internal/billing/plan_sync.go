package billing

import (
	"context"
	"fmt"
	"time"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/events/outbox"
	"legnaris/backend/internal/plan"
	"legnaris/backend/shared/db"
)

type PlanSyncDeps struct {
	Ledger Ledger
	Outbox Outbox
	Tx     Transactor
}

type PlanSync struct {
	deps PlanSyncDeps
}

func NewPlanSync(deps PlanSyncDeps) *PlanSync {
	return &PlanSync{deps: deps}
}

func (p *PlanSync) Sync(ctx context.Context, userID string, account AccountPlan, now time.Time) (bool, error) {
	subs, err := p.deps.Ledger.SubscriptionsOf(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("load subscriptions: %w", err)
	}
	derived := DerivePlanID(subs)
	current := account.Plan
	if current == "" {
		current = plan.IDFree
	}
	if derived == current {
		return false, nil
	}

	version, err := p.deps.Ledger.SetPlan(ctx, userID, derived)
	if err != nil {
		return false, fmt.Errorf("set plan: %w", err)
	}
	entry, err := outbox.NewEntry(events.Event{
		Type:             PlanChangedEvent,
		AggregateType:    userAggregate,
		AggregateID:      userID,
		AggregateVersion: version,
		Data:             map[string]string{"from": current, "to": derived},
	}, now)
	if err != nil {
		return false, fmt.Errorf("plan changed entry: %w", err)
	}
	if err := p.deps.Outbox.Insert(ctx, entry); err != nil {
		return false, fmt.Errorf("insert plan changed: %w", err)
	}
	if err := p.deps.Tx.Step(ctx, db.StepAfterOutboxInsert); err != nil {
		return false, err
	}
	return true, nil
}
