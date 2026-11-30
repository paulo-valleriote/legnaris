package billing

import (
	"context"
	"errors"
	"testing"
	"time"

	"legnaris/backend/internal/sweeper"
	"legnaris/backend/shared/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeExpiryLedger struct {
	account     AccountPlan
	accountErr  error
	canceled    bool
	cancelErr   error
	cancelCalls []string
}

func (f *fakeExpiryLedger) ClaimExpiredComps(context.Context, time.Time, time.Duration, int) ([]Subscription, error) {
	return nil, nil
}

func (f *fakeExpiryLedger) CancelExpiredComp(_ context.Context, id string, _ time.Time) (bool, error) {
	f.cancelCalls = append(f.cancelCalls, id)
	return f.canceled, f.cancelErr
}

func (f *fakeExpiryLedger) RescheduleCompExpiry(context.Context, string, time.Time, string) error {
	return nil
}

func (f *fakeExpiryLedger) FailCompExpiry(context.Context, string, string) error {
	return nil
}

func (f *fakeExpiryLedger) OldestCompExpiry(context.Context) (time.Time, bool, error) {
	return time.Time{}, false, nil
}

func (f *fakeExpiryLedger) AccountPlan(context.Context, string) (AccountPlan, error) {
	return f.account, f.accountErr
}

type fakeExpiryTx struct {
	calls int
	err   error
}

func (f *fakeExpiryTx) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	f.calls++
	if f.err != nil {
		return f.err
	}
	return fn(ctx)
}

func (f *fakeExpiryTx) Step(context.Context, db.Step) error {
	return nil
}

type fakePlanSyncer struct {
	calls int
	err   error
}

func (f *fakePlanSyncer) Sync(context.Context, string, AccountPlan, time.Time) (bool, error) {
	f.calls++
	return true, f.err
}

func TestCompExpiryHandler(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	sub := Subscription{ID: "comp-1", UserID: "user-1", Provider: ProviderComp, Status: StatusActive}

	t.Run("Happy path: an expired comp is canceled and the plan is synced", func(t *testing.T) {
		ledger := &fakeExpiryLedger{account: AccountPlan{Exists: true, Plan: "paid"}, canceled: true}
		sync := &fakePlanSyncer{}
		handler := compExpiryHandler{deps: CompExpiryDeps{Ledger: ledger, Tx: &fakeExpiryTx{}, PlanSync: sync}}

		err := handler.Handle(context.Background(), sweeper.Job[Subscription]{ID: sub.ID, Payload: sub}, now)

		require.NoError(t, err)
		assert.Equal(t, []string{"comp-1"}, ledger.cancelCalls)
		assert.Equal(t, 1, sync.calls)
	})

	t.Run("Edge: a deleting account cancels the comp without a plan sync", func(t *testing.T) {
		ledger := &fakeExpiryLedger{account: AccountPlan{Exists: true, Deleting: true}, canceled: true}
		sync := &fakePlanSyncer{}
		handler := compExpiryHandler{deps: CompExpiryDeps{Ledger: ledger, Tx: &fakeExpiryTx{}, PlanSync: sync}}

		err := handler.Handle(context.Background(), sweeper.Job[Subscription]{ID: sub.ID, Payload: sub}, now)

		require.NoError(t, err)
		assert.Empty(t, sync.calls)
	})

	t.Run("Edge: an already canceled comp skips the plan sync", func(t *testing.T) {
		ledger := &fakeExpiryLedger{account: AccountPlan{Exists: true, Plan: "paid"}, canceled: false}
		sync := &fakePlanSyncer{}
		handler := compExpiryHandler{deps: CompExpiryDeps{Ledger: ledger, Tx: &fakeExpiryTx{}, PlanSync: sync}}

		err := handler.Handle(context.Background(), sweeper.Job[Subscription]{ID: sub.ID, Payload: sub}, now)

		require.NoError(t, err)
		assert.Empty(t, sync.calls)
	})

	t.Run("Error: an account read failure aborts the job", func(t *testing.T) {
		ledger := &fakeExpiryLedger{accountErr: errors.New("read down")}
		handler := compExpiryHandler{deps: CompExpiryDeps{Ledger: ledger, Tx: &fakeExpiryTx{}, PlanSync: &fakePlanSyncer{}}}

		err := handler.Handle(context.Background(), sweeper.Job[Subscription]{ID: sub.ID, Payload: sub}, now)

		require.Error(t, err)
		assert.Empty(t, ledger.cancelCalls)
	})
}
