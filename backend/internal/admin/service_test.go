package admin_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"legnaris/backend/internal/admin"
	"legnaris/backend/internal/billing"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/quota"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/apperr"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAccounts struct {
	byID     map[string]*user.User
	byEmail  map[string]*user.User
	emailLog []string
	idErr    error
	emailErr error
}

func (f *fakeAccounts) FetchByID(_ context.Context, id string) (*user.User, error) {
	if f.idErr != nil {
		return nil, f.idErr
	}
	account, ok := f.byID[id]
	if !ok {
		return nil, user.ErrUserNotFound
	}
	return account, nil
}

func (f *fakeAccounts) FetchByEmail(_ context.Context, email string) (*user.User, error) {
	f.emailLog = append(f.emailLog, email)
	if f.emailErr != nil {
		return nil, f.emailErr
	}
	account, ok := f.byEmail[email]
	if !ok {
		return nil, user.ErrUserNotFound
	}
	return account, nil
}

type fakeSubscriptions struct {
	subscription billing.Subscription
	found        bool
	err          error
}

func (f fakeSubscriptions) FindLive(context.Context, string) (billing.Subscription, bool, error) {
	return f.subscription, f.found, f.err
}

type fakeQuota struct {
	status quota.DailyStatus
	err    error
}

func (f fakeQuota) DailyStatus(context.Context, string) (quota.DailyStatus, error) {
	return f.status, f.err
}

type fakeResetter struct {
	calls []string
	err   error
}

func (f *fakeResetter) ResetDaily(_ context.Context, userID string) error {
	f.calls = append(f.calls, userID)
	return f.err
}

type fakeAudit struct {
	entries []admin.AuditEntry
	err     error
}

func (f *fakeAudit) Insert(_ context.Context, entry admin.AuditEntry) error {
	f.entries = append(f.entries, entry)
	return f.err
}

type fakeTransactor struct {
	calls int
	err   error
}

func (f *fakeTransactor) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	f.calls++
	if f.err != nil {
		return f.err
	}
	return fn(ctx)
}

const (
	adminID  = "01900000-0000-7000-8000-00000000a001"
	targetID = "01900000-0000-7000-8000-00000000b001"
)

func newService(t *testing.T, accounts admin.AccountReader, subs admin.SubscriptionReader, quotas admin.QuotaReader, resetter admin.QuotaResetter, audit admin.AuditStore, tx admin.Transactor) *admin.Service {
	t.Helper()
	return admin.NewService(accounts, subs, quotas, resetter, audit, tx,
		admin.WithNow(func() time.Time { return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) }),
		admin.WithIDGenerator(func() (string, error) { return "01900000-0000-7000-8000-00000000c001", nil }),
	)
}

func paidAccount() *user.User {
	return &user.User{ID: targetID, Email: "target@example.com", Plan: plan.IDPaid}
}

func viewService(t *testing.T) (*admin.Service, *fakeAccounts) {
	t.Helper()
	accounts := &fakeAccounts{
		byID:    map[string]*user.User{targetID: paidAccount()},
		byEmail: map[string]*user.User{"target@example.com": paidAccount()},
	}
	service := newService(t, accounts,
		fakeSubscriptions{
			subscription: billing.Subscription{ID: "sub-1", PlanID: plan.IDPaid, Provider: "stripe", Status: billing.StatusActive},
			found:        true,
		},
		fakeQuota{status: quota.DailyStatus{Limit: 30, Used: 4, Remaining: 26, ResetsAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}},
		&fakeResetter{}, &fakeAudit{}, &fakeTransactor{})
	return service, accounts
}

func TestService_ViewByID(t *testing.T) {
	t.Run("Happy path: a target view carries the user, plan, subscription and quota", func(t *testing.T) {
		service, _ := viewService(t)

		view, err := service.ViewByID(context.Background(), targetID)

		require.NoError(t, err)
		assert.Equal(t, admin.UserView{ID: targetID, Email: "target@example.com"}, view.User)
		assert.Equal(t, plan.IDPaid, view.Plan)
		require.NotNil(t, view.Subscription)
		assert.Equal(t, "sub-1", view.Subscription.ID)
		assert.Equal(t, 26, view.DailyQuota.Remaining)
	})

	t.Run("Edge: a free account reports zero remaining", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: {ID: targetID, Email: "target@example.com", Plan: plan.IDFree}}}
		service := newService(t, accounts, fakeSubscriptions{}, fakeQuota{status: quota.DailyStatus{Limit: 30, Used: 2, Remaining: 28}}, &fakeResetter{}, &fakeAudit{}, &fakeTransactor{})

		view, err := service.ViewByID(context.Background(), targetID)

		require.NoError(t, err)
		assert.Equal(t, plan.IDFree, view.Plan)
		assert.Nil(t, view.Subscription)
		assert.Zero(t, view.DailyQuota.Remaining)
	})

	t.Run("Error: a malformed or unknown id is a not found", func(t *testing.T) {
		service, _ := viewService(t)

		_, err := service.ViewByID(context.Background(), "not-an-id")
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeNotFound, appErr.Code)
	})
}

func TestService_ViewByEmail(t *testing.T) {
	t.Run("Happy path: a canonical address is looked up first", func(t *testing.T) {
		service, accounts := viewService(t)

		view, err := service.ViewByEmail(context.Background(), " Target@Example.com ")

		require.NoError(t, err)
		assert.Equal(t, targetID, view.User.ID)
		assert.Equal(t, []string{"target@example.com"}, accounts.emailLog)
	})

	t.Run("Edge: a raw spelling is tried after the canonical miss", func(t *testing.T) {
		accounts := &fakeAccounts{byEmail: map[string]*user.User{"spelled <spelled@example.com>": {ID: targetID, Email: "spelled@example.com", Plan: plan.IDFree}}}
		service := newService(t, accounts, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.ViewByEmail(context.Background(), "Spelled <spelled@example.com>")

		require.NoError(t, err)
		require.Len(t, accounts.emailLog, 2)
		assert.Equal(t, "spelled <spelled@example.com>", accounts.emailLog[1])
	})

	t.Run("Error: an unknown or empty address is a not found", func(t *testing.T) {
		service, _ := viewService(t)

		_, err := service.ViewByEmail(context.Background(), "missing@example.com")
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeNotFound, appErr.Code)

		_, err = service.ViewByEmail(context.Background(), "  ")
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeNotFound, appErr.Code)
	})
}

func TestService_ResetQuota(t *testing.T) {
	t.Run("Happy path: the counter is reset and the audit row is written in the transaction", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		resetter := &fakeResetter{}
		audit := &fakeAudit{}
		tx := &fakeTransactor{}
		service := newService(t, accounts, fakeSubscriptions{}, fakeQuota{}, resetter, audit, tx)

		result, err := service.ResetQuota(context.Background(), admin.ResetQuotaCommand{
			ActorUserID: adminID, TargetUserID: targetID, Reason: "  support ticket  ",
			RequestID: "req-1", ClientIP: "203.0.113.7",
		})

		require.NoError(t, err)
		assert.Equal(t, admin.ResetQuotaResult{Status: "reset"}, result)
		assert.Equal(t, 1, tx.calls)
		assert.Equal(t, []string{targetID}, resetter.calls)
		require.Len(t, audit.entries, 1)
		entry := audit.entries[0]
		assert.Equal(t, "01900000-0000-7000-8000-00000000c001", entry.ID)
		assert.Equal(t, adminID, entry.ActorUserID)
		assert.Equal(t, admin.ActionQuotaReset, entry.Action)
		assert.Equal(t, targetID, entry.TargetUserID)
		assert.Equal(t, "support ticket", entry.Reason)
		assert.Equal(t, "req-1", entry.RequestID)
		assert.Equal(t, "203.0.113.7", entry.ClientIP)
		assert.True(t, entry.CreatedAt.Equal(time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)))
	})

	t.Run("Edge: resetting twice is idempotent at the service boundary", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		resetter := &fakeResetter{}
		service := newService(t, accounts, fakeSubscriptions{}, fakeQuota{}, resetter, &fakeAudit{}, &fakeTransactor{})

		command := admin.ResetQuotaCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "repeat"}
		_, err := service.ResetQuota(context.Background(), command)
		require.NoError(t, err)
		_, err = service.ResetQuota(context.Background(), command)
		require.NoError(t, err)
		assert.Len(t, resetter.calls, 2)
	})

	t.Run("Error: an empty, long or control reason is a bad request", func(t *testing.T) {
		service := newService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, &fakeAudit{}, &fakeTransactor{})

		for _, reason := range []string{"   ", string(make([]rune, 501)), "bad\nreason"} {
			_, err := service.ResetQuota(context.Background(), admin.ResetQuotaCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: reason})
			var appErr *apperr.Error
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
		}
	})

	t.Run("Error: an unknown target is a not found and nothing is reset", func(t *testing.T) {
		resetter := &fakeResetter{}
		audit := &fakeAudit{}
		service := newService(t, &fakeAccounts{}, fakeSubscriptions{}, fakeQuota{}, resetter, audit, &fakeTransactor{})

		_, err := service.ResetQuota(context.Background(), admin.ResetQuotaCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeNotFound, appErr.Code)
		assert.Empty(t, resetter.calls)
		assert.Empty(t, audit.entries)
	})

	t.Run("Error: a deleting target is a conflict and nothing is reset", func(t *testing.T) {
		deleting := paidAccount()
		deleting.Status = user.StatusDeleting
		resetter := &fakeResetter{}
		service := newService(t, &fakeAccounts{byID: map[string]*user.User{targetID: deleting}}, fakeSubscriptions{}, fakeQuota{}, resetter, &fakeAudit{}, &fakeTransactor{})

		_, err := service.ResetQuota(context.Background(), admin.ResetQuotaCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeConflict, appErr.Code)
		assert.Empty(t, resetter.calls)
	})

	t.Run("Error: an audit failure aborts with an internal error", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		audit := &fakeAudit{err: errors.New("audit down")}
		service := newService(t, accounts, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, audit, &fakeTransactor{})

		_, err := service.ResetQuota(context.Background(), admin.ResetQuotaCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeInternal, appErr.Code)
	})
}
