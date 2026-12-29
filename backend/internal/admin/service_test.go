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
	return admin.NewService(accounts, subs, quotas, resetter, audit, nil, nil, nil, tx,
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

func viewByID(id string) admin.ViewByIDCommand {
	return admin.ViewByIDCommand{ActorUserID: adminID, TargetUserID: id, RequestID: "req-view", ClientIP: "203.0.113.7"}
}

func viewByEmail(email string) admin.ViewByEmailCommand {
	return admin.ViewByEmailCommand{ActorUserID: adminID, Email: email, RequestID: "req-view", ClientIP: "203.0.113.7"}
}

func TestService_ViewByID(t *testing.T) {
	t.Run("Happy path: a target view carries the user, plan, subscription and quota", func(t *testing.T) {
		service, _ := viewService(t)

		view, err := service.ViewByID(context.Background(), viewByID(targetID))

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

		view, err := service.ViewByID(context.Background(), viewByID(targetID))

		require.NoError(t, err)
		assert.Equal(t, plan.IDFree, view.Plan)
		assert.Nil(t, view.Subscription)
		assert.Zero(t, view.DailyQuota.Remaining)
	})

	t.Run("Error: a malformed or unknown id is a not found", func(t *testing.T) {
		service, _ := viewService(t)

		_, err := service.ViewByID(context.Background(), viewByID("not-an-id"))
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeNotFound, appErr.Code)
	})
}

func TestService_ViewByEmail(t *testing.T) {
	t.Run("Happy path: a canonical address is looked up first", func(t *testing.T) {
		service, accounts := viewService(t)

		view, err := service.ViewByEmail(context.Background(), viewByEmail(" Target@Example.com "))

		require.NoError(t, err)
		assert.Equal(t, targetID, view.User.ID)
		assert.Equal(t, []string{"target@example.com"}, accounts.emailLog)
	})

	t.Run("Edge: a raw spelling is tried after the canonical miss", func(t *testing.T) {
		accounts := &fakeAccounts{byEmail: map[string]*user.User{"spelled <spelled@example.com>": {ID: targetID, Email: "spelled@example.com", Plan: plan.IDFree}}}
		service := newService(t, accounts, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.ViewByEmail(context.Background(), viewByEmail("Spelled <spelled@example.com>"))

		require.NoError(t, err)
		require.Len(t, accounts.emailLog, 2)
		assert.Equal(t, "spelled <spelled@example.com>", accounts.emailLog[1])
	})

	t.Run("Error: an unknown or empty address is a not found", func(t *testing.T) {
		service, _ := viewService(t)

		_, err := service.ViewByEmail(context.Background(), viewByEmail("missing@example.com"))
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeNotFound, appErr.Code)

		_, err = service.ViewByEmail(context.Background(), viewByEmail("  "))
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

type fakeComps struct {
	live        billing.Subscription
	liveFound   bool
	liveErr     error
	latest      billing.Subscription
	latestFound bool
	latestErr   error
	inserted    []billing.Subscription
	insertErr   error
	cancelOK    bool
	cancelErr   error
	cancelled   []string
}

func (f *fakeComps) FindLive(context.Context, string) (billing.Subscription, bool, error) {
	return f.live, f.liveFound, f.liveErr
}

func (f *fakeComps) LatestComp(context.Context, string) (billing.Subscription, bool, error) {
	return f.latest, f.latestFound, f.latestErr
}

func (f *fakeComps) InsertComp(_ context.Context, sub billing.Subscription) error {
	if f.insertErr != nil {
		return f.insertErr
	}
	f.inserted = append(f.inserted, sub)
	return nil
}

func (f *fakeComps) CancelComp(_ context.Context, id string, _ time.Time) (bool, error) {
	f.cancelled = append(f.cancelled, id)
	return f.cancelOK, f.cancelErr
}

type fakePlanSync struct {
	calls int
	err   error
}

func (f *fakePlanSync) Sync(context.Context, string, billing.AccountPlan, time.Time) (bool, error) {
	f.calls++
	return true, f.err
}

func newCompService(t *testing.T, accounts admin.AccountReader, comps admin.CompStore, planSync admin.PlanSyncer, audit admin.AuditStore, tx admin.Transactor) *admin.Service {
	t.Helper()
	return admin.NewService(accounts, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, audit, comps, planSync, nil, tx,
		admin.WithNow(func() time.Time { return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) }),
		admin.WithIDGenerator(func() (string, error) { return "01900000-0000-7000-8000-00000000c002", nil }),
	)
}

func TestService_GrantComp(t *testing.T) {
	expiresAt := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	t.Run("Happy path: a paid comp is inserted, the plan is synced and the audit is written", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		comps := &fakeComps{}
		sync := &fakePlanSync{}
		audit := &fakeAudit{}
		service := newCompService(t, accounts, comps, sync, audit, &fakeTransactor{})

		result, err := service.GrantComp(context.Background(), admin.GrantCompCommand{
			ActorUserID: adminID, TargetUserID: targetID, PlanID: plan.IDPaid, ExpiresAt: expiresAt, Reason: "support",
		})

		require.NoError(t, err)
		assert.Equal(t, "granted", result.Status)
		require.NotNil(t, result.Subscription)
		require.Len(t, comps.inserted, 1)
		inserted := comps.inserted[0]
		assert.Equal(t, billing.ProviderComp, inserted.Provider)
		assert.Equal(t, billing.StatusActive, inserted.Status)
		require.NotNil(t, inserted.CurrentPeriodEnd)
		assert.True(t, inserted.CurrentPeriodEnd.Equal(expiresAt))
		assert.Equal(t, 1, sync.calls)
		require.Len(t, audit.entries, 1)
		assert.Equal(t, admin.ActionCompGrant, audit.entries[0].Action)
	})

	t.Run("Edge: an expired live comp is canceled before the new one is inserted", func(t *testing.T) {
		expired := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		comps := &fakeComps{live: billing.Subscription{ID: "old-comp", Provider: billing.ProviderComp, Status: billing.StatusActive, CurrentPeriodEnd: &expired}, liveFound: true, cancelOK: true}
		service := newCompService(t, accounts, comps, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.GrantComp(context.Background(), admin.GrantCompCommand{ActorUserID: adminID, TargetUserID: targetID, PlanID: plan.IDPaid, ExpiresAt: expiresAt, Reason: "renew"})

		require.NoError(t, err)
		assert.Equal(t, []string{"old-comp"}, comps.cancelled)
		require.Len(t, comps.inserted, 1)
	})

	t.Run("Error: a free or unknown plan is a bad request and nothing runs", func(t *testing.T) {
		comps := &fakeComps{}
		tx := &fakeTransactor{}
		service := newCompService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, comps, &fakePlanSync{}, &fakeAudit{}, tx)

		_, err := service.GrantComp(context.Background(), admin.GrantCompCommand{ActorUserID: adminID, TargetUserID: targetID, PlanID: plan.IDFree, ExpiresAt: expiresAt, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
		assert.Zero(t, tx.calls)
	})

	t.Run("Error: an expiry under one hour is a bad request", func(t *testing.T) {
		service := newCompService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, &fakeComps{}, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.GrantComp(context.Background(), admin.GrantCompCommand{ActorUserID: adminID, TargetUserID: targetID, PlanID: plan.IDPaid, ExpiresAt: time.Date(2026, 11, 30, 12, 30, 0, 0, time.UTC), Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
	})

	limits := []struct {
		name    string
		expiry  time.Time
		wantErr string
	}{
		{name: "Edge: an expiry exactly 365 days ahead is accepted", expiry: time.Date(2027, 11, 30, 12, 0, 0, 0, time.UTC)},
		{name: "Error: an expiry one second past 365 days is a bad request", expiry: time.Date(2027, 11, 30, 12, 0, 1, 0, time.UTC), wantErr: admin.MsgCompExpiryTooFar},
		{name: "Error: an expiry in the far future is a bad request", expiry: time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), wantErr: admin.MsgCompExpiryTooFar},
	}
	for _, tc := range limits {
		t.Run(tc.name, func(t *testing.T) {
			comps := &fakeComps{}
			service := newCompService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, comps, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})
			command := admin.GrantCompCommand{ActorUserID: adminID, TargetUserID: targetID, PlanID: plan.IDPaid, ExpiresAt: tc.expiry, Reason: "x"}

			precheckErr := service.PrecheckGrantComp(context.Background(), command)
			_, grantErr := service.GrantComp(context.Background(), command)

			if tc.wantErr == "" {
				require.NoError(t, precheckErr)
				require.NoError(t, grantErr)
				assert.Len(t, comps.inserted, 1)
				return
			}
			for _, err := range []error{precheckErr, grantErr} {
				var appErr *apperr.Error
				require.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
				assert.Equal(t, tc.wantErr, appErr.Message)
			}
			assert.Empty(t, comps.inserted)
		})
	}

	t.Run("Error: a live paid subscription is a conflict", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		comps := &fakeComps{live: billing.Subscription{ID: "paid", Provider: "stripe", Status: billing.StatusActive}, liveFound: true}
		service := newCompService(t, accounts, comps, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.GrantComp(context.Background(), admin.GrantCompCommand{ActorUserID: adminID, TargetUserID: targetID, PlanID: plan.IDPaid, ExpiresAt: expiresAt, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeConflict, appErr.Code)
		assert.Empty(t, comps.inserted)
	})

	t.Run("Error: a live comp that is not expired is a conflict", func(t *testing.T) {
		future := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		comps := &fakeComps{live: billing.Subscription{ID: "comp", Provider: billing.ProviderComp, Status: billing.StatusActive, CurrentPeriodEnd: &future}, liveFound: true}
		service := newCompService(t, accounts, comps, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.GrantComp(context.Background(), admin.GrantCompCommand{ActorUserID: adminID, TargetUserID: targetID, PlanID: plan.IDPaid, ExpiresAt: expiresAt, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeConflict, appErr.Code)
	})
}

func TestService_RevokeComp(t *testing.T) {
	t.Run("Happy path: the live comp is canceled, the plan is synced and audited", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		comps := &fakeComps{latest: billing.Subscription{ID: "comp-1", Provider: billing.ProviderComp, Status: billing.StatusActive, PlanID: plan.IDPaid}, latestFound: true, cancelOK: true}
		sync := &fakePlanSync{}
		audit := &fakeAudit{}
		service := newCompService(t, accounts, comps, sync, audit, &fakeTransactor{})

		result, err := service.RevokeComp(context.Background(), admin.RevokeCompCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "abuse"})

		require.NoError(t, err)
		assert.Equal(t, "canceled", result.Status)
		assert.Equal(t, []string{"comp-1"}, comps.cancelled)
		assert.Equal(t, 1, sync.calls)
		require.Len(t, audit.entries, 1)
		assert.Equal(t, admin.ActionCompRevoke, audit.entries[0].Action)
	})

	t.Run("Edge: repeating after a concurrent cancel still answers 200 and audits", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		comps := &fakeComps{latest: billing.Subscription{ID: "comp-1", Provider: billing.ProviderComp, Status: billing.StatusCanceled}, latestFound: true}
		audit := &fakeAudit{}
		service := newCompService(t, accounts, comps, &fakePlanSync{}, audit, &fakeTransactor{})

		result, err := service.RevokeComp(context.Background(), admin.RevokeCompCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "repeat"})

		require.NoError(t, err)
		assert.Equal(t, "canceled", result.Status)
		assert.Empty(t, comps.cancelled)
		assert.Len(t, audit.entries, 1)
	})

	t.Run("Error: no comp for the account is a conflict", func(t *testing.T) {
		service := newCompService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, &fakeComps{}, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.RevokeComp(context.Background(), admin.RevokeCompCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeConflict, appErr.Code)
	})

	t.Run("Error: a concurrent cancel with no canceled row is a conflict", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		comps := &fakeComps{
			latest:      billing.Subscription{ID: "comp-1", Provider: billing.ProviderComp, Status: billing.StatusActive},
			latestFound: true,
			cancelOK:    false,
		}
		service := newCompService(t, accounts, comps, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.RevokeComp(context.Background(), admin.RevokeCompCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeConflict, appErr.Code)
	})
}

type fakeRefunds struct {
	live       billing.Subscription
	found      bool
	findErr    error
	requestOK  bool
	requestErr error
	requested  []string
}

func (f *fakeRefunds) FindLive(context.Context, string) (billing.Subscription, bool, error) {
	return f.live, f.found, f.findErr
}

func (f *fakeRefunds) RequestRefund(_ context.Context, id string, _ time.Time) (bool, error) {
	f.requested = append(f.requested, id)
	return f.requestOK, f.requestErr
}

func newRefundService(t *testing.T, accounts admin.AccountReader, refunds admin.RefundStore, audit admin.AuditStore, tx admin.Transactor) *admin.Service {
	t.Helper()
	return admin.NewService(accounts, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, audit, nil, nil, refunds, tx,
		admin.WithNow(func() time.Time { return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) }),
		admin.WithIDGenerator(func() (string, error) { return "01900000-0000-7000-8000-00000000c003", nil }),
	)
}

func paidSubscription() billing.Subscription {
	firstPaid := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	return billing.Subscription{ID: "sub-1", UserID: targetID, PlanID: plan.IDPaid, Provider: "stripe", Status: billing.StatusActive, FirstPaidAt: &firstPaid}
}

func TestService_Refund(t *testing.T) {
	t.Run("Happy path: an eligible refund is requested and audited", func(t *testing.T) {
		refunds := &fakeRefunds{live: paidSubscription(), found: true, requestOK: true}
		audit := &fakeAudit{}
		service := newRefundService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, refunds, audit, &fakeTransactor{})

		result, err := service.Refund(context.Background(), admin.RefundCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "support"})

		require.NoError(t, err)
		assert.Equal(t, "requested", result.Status)
		assert.Equal(t, []string{"sub-1"}, refunds.requested)
		require.Len(t, audit.entries, 1)
		assert.Equal(t, admin.ActionRefundRequest, audit.entries[0].Action)
	})

	t.Run("Edge: an override skips only the window", func(t *testing.T) {
		old := paidSubscription()
		firstPaid := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		old.FirstPaidAt = &firstPaid
		refunds := &fakeRefunds{live: old, found: true, requestOK: true}
		service := newRefundService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, refunds, &fakeAudit{}, &fakeTransactor{})

		_, err := service.Refund(context.Background(), admin.RefundCommand{ActorUserID: adminID, TargetUserID: targetID, Override: true, Reason: "goodwill"})

		require.NoError(t, err)
		assert.Len(t, refunds.requested, 1)
	})

	t.Run("Error: a comp is not refundable even with an override", func(t *testing.T) {
		comp := paidSubscription()
		comp.Provider = billing.ProviderComp
		refunds := &fakeRefunds{live: comp, found: true, requestOK: true}
		service := newRefundService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, refunds, &fakeAudit{}, &fakeTransactor{})

		_, err := service.Refund(context.Background(), admin.RefundCommand{ActorUserID: adminID, TargetUserID: targetID, Override: true, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeRefundNotEligible, appErr.Code)
		assert.Equal(t, map[string]any{"reason": billing.ReasonCompNotRefundable}, appErr.Details)
		assert.Empty(t, refunds.requested)
	})

	t.Run("Error: an expired window is refused without an override", func(t *testing.T) {
		old := paidSubscription()
		firstPaid := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		old.FirstPaidAt = &firstPaid
		service := newRefundService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, &fakeRefunds{live: old, found: true, requestOK: true}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.Refund(context.Background(), admin.RefundCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeRefundNotEligible, appErr.Code)
		assert.Equal(t, map[string]any{"reason": billing.ReasonWindowExpired}, appErr.Details)
	})

	t.Run("Error: no live subscription is not_subscribed", func(t *testing.T) {
		service := newRefundService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, &fakeRefunds{}, &fakeAudit{}, &fakeTransactor{})

		_, err := service.Refund(context.Background(), admin.RefundCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, map[string]any{"reason": billing.ReasonNotSubscribed}, appErr.Details)
	})

	t.Run("Error: a second refund is already_used", func(t *testing.T) {
		refunds := &fakeRefunds{live: paidSubscription(), found: true, requestOK: false}
		service := newRefundService(t, &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}, refunds, &fakeAudit{}, &fakeTransactor{})

		_, err := service.Refund(context.Background(), admin.RefundCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "x"})

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, map[string]any{"reason": billing.ReasonAlreadyUsed}, appErr.Details)
	})
}

func TestService_Prechecks(t *testing.T) {
	requireCode := func(t *testing.T, err error, code apperr.Code) {
		t.Helper()
		require.Error(t, err)
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, code, appErr.Code)
	}

	t.Run("Happy path: a live target passes every precheck", func(t *testing.T) {
		accounts := &fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}}
		reset := newService(t, accounts, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, &fakeAudit{}, &fakeTransactor{})
		require.NoError(t, reset.PrecheckResetQuota(context.Background(), admin.ResetQuotaCommand{TargetUserID: targetID, Reason: "support"}))

		grant := newCompService(t, accounts, &fakeComps{}, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})
		require.NoError(t, grant.PrecheckGrantComp(context.Background(), admin.GrantCompCommand{
			TargetUserID: targetID,
			PlanID:       plan.IDPaid,
			ExpiresAt:    time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			Reason:       "support",
		}))

		revoke := newCompService(t, accounts, &fakeComps{latestFound: true}, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})
		require.NoError(t, revoke.PrecheckRevokeComp(context.Background(), admin.RevokeCompCommand{TargetUserID: targetID, Reason: "abuse"}))

		refund := newRefundService(t, accounts, &fakeRefunds{live: paidSubscription(), found: true}, &fakeAudit{}, &fakeTransactor{})
		require.NoError(t, refund.PrecheckRefund(context.Background(), admin.RefundCommand{TargetUserID: targetID, Reason: "goodwill"}))
	})

	t.Run("Error: missing and deleting targets are 404 and 409", func(t *testing.T) {
		missing := newService(t, &fakeAccounts{byID: map[string]*user.User{}}, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, &fakeAudit{}, &fakeTransactor{})
		requireCode(t, missing.PrecheckResetQuota(context.Background(), admin.ResetQuotaCommand{TargetUserID: targetID, Reason: "x"}), apperr.CodeNotFound)

		deleting := paidAccount()
		deleting.Status = user.StatusDeleting
		blocked := newService(t, &fakeAccounts{byID: map[string]*user.User{targetID: deleting}}, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, &fakeAudit{}, &fakeTransactor{})
		requireCode(t, blocked.PrecheckResetQuota(context.Background(), admin.ResetQuotaCommand{TargetUserID: targetID, Reason: "x"}), apperr.CodeConflict)
	})

	t.Run("Error: a live non-comp subscription blocks a grant", func(t *testing.T) {
		periodEnd := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
		service := newCompService(t,
			&fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}},
			&fakeComps{live: billing.Subscription{Provider: "stripe", CurrentPeriodEnd: &periodEnd}, liveFound: true},
			&fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})

		err := service.PrecheckGrantComp(context.Background(), admin.GrantCompCommand{
			TargetUserID: targetID,
			PlanID:       plan.IDPaid,
			ExpiresAt:    time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			Reason:       "support",
		})
		requireCode(t, err, apperr.CodeConflict)
	})

	t.Run("Error: a missing comp blocks a revoke", func(t *testing.T) {
		service := newCompService(t,
			&fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}},
			&fakeComps{}, &fakePlanSync{}, &fakeAudit{}, &fakeTransactor{})

		requireCode(t, service.PrecheckRevokeComp(context.Background(), admin.RevokeCompCommand{TargetUserID: targetID, Reason: "abuse"}), apperr.CodeConflict)
	})

	t.Run("Error: a missing subscription blocks a refund as not_subscribed", func(t *testing.T) {
		service := newRefundService(t,
			&fakeAccounts{byID: map[string]*user.User{targetID: paidAccount()}},
			&fakeRefunds{}, &fakeAudit{}, &fakeTransactor{})

		err := service.PrecheckRefund(context.Background(), admin.RefundCommand{TargetUserID: targetID, Reason: "goodwill"})
		requireCode(t, err, apperr.CodeRefundNotEligible)
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, map[string]any{"reason": billing.ReasonNotSubscribed}, appErr.Details)
	})
}

func TestService_ViewAudit(t *testing.T) {
	reads := []struct {
		name   string
		lookup string
		read   func(*admin.Service) (admin.View, error)
	}{
		{
			name:   "by id",
			lookup: "id",
			read: func(s *admin.Service) (admin.View, error) {
				return s.ViewByID(context.Background(), viewByID(targetID))
			},
		},
		{
			name:   "by e-mail",
			lookup: "email",
			read: func(s *admin.Service) (admin.View, error) {
				return s.ViewByEmail(context.Background(), viewByEmail("target@example.com"))
			},
		},
	}
	accounts := func() *fakeAccounts {
		return &fakeAccounts{
			byID:    map[string]*user.User{targetID: paidAccount()},
			byEmail: map[string]*user.User{"target@example.com": paidAccount()},
		}
	}

	for _, tc := range reads {
		t.Run("Error: a failed audit write refuses the read "+tc.name, func(t *testing.T) {
			audit := &fakeAudit{err: errors.New("insert failed")}
			service := newService(t, accounts(), fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, audit, &fakeTransactor{})

			view, err := tc.read(service)

			var appErr *apperr.Error
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, apperr.CodeInternal, appErr.Code)
			assert.Equal(t, admin.View{}, view)
		})

		t.Run("Edge: a view that fails to load writes no audit row "+tc.name, func(t *testing.T) {
			audit := &fakeAudit{}
			service := newService(t, accounts(), fakeSubscriptions{err: errors.New("down")}, fakeQuota{}, &fakeResetter{}, audit, &fakeTransactor{})

			_, err := tc.read(service)

			require.Error(t, err)
			assert.Empty(t, audit.entries)
		})

		t.Run("Happy path: a read records who read whom and when "+tc.name, func(t *testing.T) {
			audit := &fakeAudit{}
			service := newService(t, accounts(), fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, audit, &fakeTransactor{})

			_, err := tc.read(service)

			require.NoError(t, err)
			assert.Equal(t, []admin.AuditEntry{{
				ID:           "01900000-0000-7000-8000-00000000c001",
				ActorUserID:  adminID,
				Action:       admin.ActionUserView,
				TargetUserID: targetID,
				Payload:      map[string]any{"lookup": tc.lookup},
				RequestID:    "req-view",
				ClientIP:     "203.0.113.7",
				CreatedAt:    time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC),
			}}, audit.entries)
		})
	}

	t.Run("Edge: a user that is not found writes no audit row", func(t *testing.T) {
		audit := &fakeAudit{}
		service := newService(t, &fakeAccounts{}, fakeSubscriptions{}, fakeQuota{}, &fakeResetter{}, audit, &fakeTransactor{})

		_, idErr := service.ViewByID(context.Background(), viewByID(targetID))
		_, emailErr := service.ViewByEmail(context.Background(), viewByEmail("missing@example.com"))

		require.Error(t, idErr)
		require.Error(t, emailErr)
		assert.Empty(t, audit.entries)
	})
}
