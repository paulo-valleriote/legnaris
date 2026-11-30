package billingtest

import (
	"context"
	"time"

	"legnaris/backend/internal/billing"
)

func (l *Ledger) ClaimExpiredComps(context.Context, time.Time, time.Duration, int) ([]billing.Subscription, error) {
	return nil, nil
}

func (l *Ledger) CancelExpiredComp(context.Context, string, time.Time) (bool, error) {
	return false, nil
}

func (l *Ledger) RescheduleCompExpiry(context.Context, string, time.Time, string) error {
	return nil
}

func (l *Ledger) FailCompExpiry(context.Context, string, string) error {
	return nil
}

func (l *Ledger) OldestCompExpiry(context.Context) (time.Time, bool, error) {
	return time.Time{}, false, nil
}
