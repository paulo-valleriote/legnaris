package llmconsent_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"legnaris/backend/internal/llmconsent"
	"legnaris/backend/internal/llmconsent/mocks"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/user"
	usermocks "legnaris/backend/internal/user/mocks"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/requestcache"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

var errStore = errors.New("store unavailable")

var fixedNow = time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)

func consentedAt(version string) llmconsent.Record {
	at := fixedNow.Add(-time.Hour)
	return llmconsent.Record{At: &at, Version: version}
}

func requireAppCode(t *testing.T, err error, code apperr.Code) *apperr.Error {
	t.Helper()
	var appErr *apperr.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, code, appErr.Code)
	return appErr
}

func TestCheckConsent(t *testing.T) {
	tests := []struct {
		name     string
		record   llmconsent.Record
		wantCode apperr.Code
		wantErr  bool
	}{
		{name: "Edge: never consented is refused", record: llmconsent.Record{}, wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Edge: timestamp without version is refused", record: llmconsent.Record{At: &fixedNow}, wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Edge: version without timestamp is refused", record: llmconsent.Record{Version: llmconsent.Version}, wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Edge: outdated version is refused", record: consentedAt("0"), wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Error: consent to version 3 is refused after the summary change", record: consentedAt("3"), wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Happy path: current version passes", record: consentedAt(llmconsent.Version)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := llmconsent.CheckConsent(tc.record)
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			appErr := requireAppCode(t, err, tc.wantCode)
			assert.Equal(t, http.StatusForbidden, appErr.HttpStatus())
		})
	}
}

func TestService_Grant(t *testing.T) {
	tests := []struct {
		name      string
		version   string
		plan      plan.Plan
		planErr   error
		storeErr  error
		wantStore bool
		wantCode  apperr.Code
		wantErr   error
	}{
		{name: "Edge: a Free account is refused with PLAN_UPGRADE_REQUIRED", version: llmconsent.Version, plan: plan.Free, wantCode: apperr.CodePlanUpgradeRequired},
		{name: "Edge: empty version is a bad request", version: "", plan: plan.Paid, wantCode: apperr.CodeInvalidRequest},
		{name: "Edge: outdated version is a validation error", version: "0", plan: plan.Paid, wantCode: apperr.CodeValidation},
		{name: "Edge: future version is a validation error", version: "6", plan: plan.Paid, wantCode: apperr.CodeValidation},
		{name: "Error: granting version 3 is a version mismatch after the summary change", version: "3", plan: plan.Paid, wantCode: apperr.CodeValidation},
		{name: "Edge: version 4 still covers generation but cannot be granted anew", version: "4", plan: plan.Paid, wantCode: apperr.CodeValidation},
		{name: "Edge: retired version 1 is a validation error", version: "1", plan: plan.Paid, wantCode: apperr.CodeValidation},
		{name: "Error: a missing plan owner is not found", version: llmconsent.Version, plan: plan.Paid, planErr: user.ErrUserNotFound, wantCode: apperr.CodeNotFound},
		{name: "Error: a plan lookup failure is returned", version: llmconsent.Version, plan: plan.Paid, planErr: errStore, wantErr: errStore},
		{name: "Error: missing user is not found", version: llmconsent.Version, plan: plan.Paid, storeErr: llmconsent.ErrUserNotFound, wantStore: true, wantCode: apperr.CodeNotFound},
		{name: "Error: store failure is not an apperr", version: llmconsent.Version, plan: plan.Paid, storeErr: errStore, wantStore: true, wantErr: errStore},
		{name: "Happy path: current version is recorded", version: llmconsent.Version, plan: plan.Paid, wantStore: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			consents := mocks.NewMockConsentStore(t)
			plans := mocks.NewMockPlanSource(t)
			if tc.version != "" {
				plans.EXPECT().PlanOf(mock.Anything, "user-1").Return(tc.plan, tc.planErr).Once()
			}
			if tc.wantStore {
				consents.EXPECT().Grant(mock.Anything, "user-1", tc.version, fixedNow).Return(tc.storeErr).Once()
			}
			svc := llmconsent.NewService(consents, plans, mocks.NewMockGenerationStore(t), mocks.NewMockQuotaRefunder(t), mocks.NewMockLevelUpRemover(t), mocks.NewMockTransactor(t), func() time.Time { return fixedNow })

			err := svc.Grant(context.Background(), "user-1", tc.version)

			switch {
			case tc.wantCode != "":
				_ = requireAppCode(t, err, tc.wantCode)
			case tc.wantErr != nil:
				require.ErrorIs(t, err, tc.wantErr)
			default:
				require.NoError(t, err)
			}
		})
	}
}

type inTransaction struct{}

func TestService_Revoke(t *testing.T) {
	queued := llmconsent.OpenGeneration{ID: "gen-1", UserID: "user-1", ReservationKind: llmconsent.ReservationDaily, DayUTC: "2026-11-14"}
	running := llmconsent.OpenGeneration{ID: "gen-2", UserID: "user-1", ReservationKind: llmconsent.ReservationDaily, DayUTC: "2026-11-14"}

	tests := []struct {
		name        string
		clearErr    error
		listErr     error
		open        []llmconsent.OpenGeneration
		refundErr   error
		deleteErr   error
		levelUpErr  error
		deleted     int64
		wantRefunds []llmconsent.OpenGeneration
		wantDelete  bool
		wantErr     bool
		wantErrIs   error
	}{
		{name: "Edge: revoke without a consent or generations is a no-op", deleted: 0, wantDelete: true},
		{name: "Edge: terminal generations are not refunded again", deleted: 2, wantDelete: true},
		{name: "Happy path: clears consent and deletes generations in one transaction", deleted: 3, wantDelete: true},
		{
			name: "Happy path: refunds every open generation before deleting it",
			open: []llmconsent.OpenGeneration{queued, running}, deleted: 2,
			wantRefunds: []llmconsent.OpenGeneration{queued, running}, wantDelete: true,
		},
		{name: "Error: clear failure rolls back and skips the refund and delete", clearErr: errStore, wantErr: true, wantErrIs: errStore},
		{name: "Error: list failure rolls back and skips the delete", listErr: errStore, wantErr: true, wantErrIs: errStore},
		{
			name: "Error: refund failure rolls back and skips the delete", open: []llmconsent.OpenGeneration{queued},
			refundErr: errStore, wantRefunds: []llmconsent.OpenGeneration{queued}, wantErr: true, wantErrIs: errStore,
		},
		{
			name: "Error: delete failure is returned", open: []llmconsent.OpenGeneration{queued},
			deleteErr: errStore, wantRefunds: []llmconsent.OpenGeneration{queued}, wantDelete: true, wantErr: true, wantErrIs: errStore,
		},
		{name: "Error: a level-up removal failure rolls back the revoke", levelUpErr: errStore, wantDelete: true, wantErr: true, wantErrIs: errStore},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			consents := mocks.NewMockConsentStore(t)
			generations := mocks.NewMockGenerationStore(t)
			refunder := mocks.NewMockQuotaRefunder(t)
			tx := mocks.NewMockTransactor(t)
			levelUps := mocks.NewMockLevelUpRemover(t)

			tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).RunAndReturn(
				func(ctx context.Context, fn func(context.Context) error) error {
					return fn(context.WithValue(ctx, inTransaction{}, true))
				},
			).Once()
			consents.EXPECT().Clear(mock.Anything, "user-1").Return(tc.clearErr).Once()
			if !tc.wantErr {
				tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).RunAndReturn(
					func(ctx context.Context, fn func(context.Context) error) error {
						return fn(context.WithValue(ctx, inTransaction{}, true))
					},
				).Once()
				levelUps.EXPECT().RemoveByUserID(mock.MatchedBy(func(ctx context.Context) bool { return ctx.Value(inTransaction{}) == true }), "user-1").Return(nil).Once()
			}
			if tc.clearErr == nil {
				generations.EXPECT().ListOpenByUserID(mock.Anything, "user-1").Return(tc.open, tc.listErr).Once()
			}
			for _, open := range tc.wantRefunds {
				refunder.EXPECT().RefundOpen(mock.Anything, open).Return(tc.refundErr).Once()
			}
			if tc.wantDelete {
				generations.EXPECT().DeleteByUserID(mock.Anything, "user-1").Return(tc.deleted, tc.deleteErr).Once()
			}
			if tc.wantDelete && tc.deleteErr == nil {
				levelUps.EXPECT().RemoveByUserID(mock.MatchedBy(func(ctx context.Context) bool { return ctx.Value(inTransaction{}) == true }), "user-1").Return(tc.levelUpErr).Once()
			}

			svc := llmconsent.NewService(consents, mocks.NewMockPlanSource(t), generations, refunder, levelUps, tx, time.Now)
			err := svc.Revoke(context.Background(), "user-1")

			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, tc.wantErrIs)
		})
	}
}

func TestService_Gate(t *testing.T) {
	tests := []struct {
		name     string
		record   llmconsent.Record
		fetchErr error
		wantCode apperr.Code
		wantErr  bool
	}{
		{name: "Edge: user without consent is refused", record: llmconsent.Record{}, wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Edge: outdated consent is refused", record: consentedAt("0"), wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Error: consent to version 3 must be given again", record: consentedAt("3"), wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Edge: consent to version 4 still covers generation", record: consentedAt("4")},
		{name: "Happy path: consent to version 5 covers generation", record: consentedAt("5")},
		{name: "Edge: a version without a grant time is refused", record: llmconsent.Record{Version: llmconsent.Version}, wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Error: missing user is not found", fetchErr: llmconsent.ErrUserNotFound, wantErr: true, wantCode: apperr.CodeNotFound},
		{name: "Error: store failure is not an apperr", fetchErr: errStore, wantErr: true},
		{name: "Happy path: current consent passes", record: consentedAt(llmconsent.Version)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			consents := mocks.NewMockConsentStore(t)
			consents.EXPECT().Fetch(mock.Anything, "user-1").Return(tc.record, tc.fetchErr).Once()
			svc := llmconsent.NewService(consents, mocks.NewMockPlanSource(t), mocks.NewMockGenerationStore(t), mocks.NewMockQuotaRefunder(t), mocks.NewMockLevelUpRemover(t), mocks.NewMockTransactor(t), time.Now)

			err := svc.Gate(context.Background(), "user-1")

			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			if tc.wantCode != "" {
				_ = requireAppCode(t, err, tc.wantCode)
				return
			}
			require.ErrorIs(t, err, tc.fetchErr)
		})
	}
}

func TestService_GateLevelUp(t *testing.T) {
	tests := []struct {
		name     string
		record   llmconsent.Record
		fetchErr error
		wantCode apperr.Code
		wantErr  bool
	}{
		{name: "Edge: user without consent is refused", record: llmconsent.Record{}, wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Edge: consent to version 4 does not cover level up", record: consentedAt("4"), wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Edge: a version without a grant time is refused", record: llmconsent.Record{Version: llmconsent.Version}, wantErr: true, wantCode: apperr.CodeLLMConsentRequired},
		{name: "Error: missing user is not found", fetchErr: llmconsent.ErrUserNotFound, wantErr: true, wantCode: apperr.CodeNotFound},
		{name: "Error: store failure is not an apperr", fetchErr: errStore, wantErr: true},
		{name: "Happy path: current consent passes", record: consentedAt(llmconsent.Version)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			consents := mocks.NewMockConsentStore(t)
			consents.EXPECT().Fetch(mock.Anything, "user-1").Return(tc.record, tc.fetchErr).Once()
			svc := llmconsent.NewService(consents, mocks.NewMockPlanSource(t), mocks.NewMockGenerationStore(t), mocks.NewMockQuotaRefunder(t), mocks.NewMockLevelUpRemover(t), mocks.NewMockTransactor(t), time.Now)

			err := svc.GateLevelUp(context.Background(), "user-1")

			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			if tc.wantCode != "" {
				_ = requireAppCode(t, err, tc.wantCode)
				return
			}
			require.ErrorIs(t, err, tc.fetchErr)
		})
	}
}

func TestService_GateLevelUpRefusesADeletingAccount(t *testing.T) {
	t.Run("Edge: an account marked for deletion is not found, whatever its consent", func(t *testing.T) {
		at := time.Now()
		accounts := usermocks.NewMockRepository(t)
		accounts.EXPECT().FetchByID(mock.Anything, "user-1").
			Return(&user.User{ID: "user-1", Status: user.StatusDeleting, LLMConsentAt: &at, LLMConsentVersion: llmconsent.Version}, nil).Once()
		consents := llmconsent.NewAccountConsentStore(accounts, mocks.NewMockConsentStore(t))
		svc := llmconsent.NewService(consents, mocks.NewMockPlanSource(t), mocks.NewMockGenerationStore(t), mocks.NewMockQuotaRefunder(t), mocks.NewMockLevelUpRemover(t), mocks.NewMockTransactor(t), time.Now)

		_ = requireAppCode(t, svc.GateLevelUp(context.Background(), "user-1"), apperr.CodeNotFound)
	})
}

func TestService_GateLevelUpReadsTheAccountAgain(t *testing.T) {
	t.Run("Edge: a withdrawal made by another request is seen", func(t *testing.T) {
		at := time.Now()
		accounts := usermocks.NewMockRepository(t)
		accounts.EXPECT().FetchByID(mock.Anything, "user-1").
			Return(&user.User{ID: "user-1", LLMConsentAt: &at, LLMConsentVersion: llmconsent.Version}, nil).Once()
		accounts.EXPECT().FetchByID(mock.Anything, "user-1").Return(&user.User{ID: "user-1"}, nil).Once()
		consents := llmconsent.NewAccountConsentStore(user.NewCachedRepository(accounts), mocks.NewMockConsentStore(t))
		svc := llmconsent.NewService(consents, mocks.NewMockPlanSource(t), mocks.NewMockGenerationStore(t), mocks.NewMockQuotaRefunder(t), mocks.NewMockLevelUpRemover(t), mocks.NewMockTransactor(t), time.Now)
		ctx := requestcache.WithScope(context.Background())

		require.NoError(t, svc.GateLevelUp(ctx, "user-1"))
		_ = requireAppCode(t, svc.GateLevelUp(ctx, "user-1"), apperr.CodeLLMConsentRequired)
	})
}

func TestService_RevokeRemovesLevelUpsAgain(t *testing.T) {
	run := func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
	t.Run("Error: a job created during the revoke that cannot be removed fails it", func(t *testing.T) {
		consents := mocks.NewMockConsentStore(t)
		generations := mocks.NewMockGenerationStore(t)
		levelUps := mocks.NewMockLevelUpRemover(t)
		tx := mocks.NewMockTransactor(t)
		tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).RunAndReturn(run).Twice()
		consents.EXPECT().Clear(mock.Anything, "user-1").Return(nil).Once()
		generations.EXPECT().ListOpenByUserID(mock.Anything, "user-1").Return(nil, nil).Once()
		generations.EXPECT().DeleteByUserID(mock.Anything, "user-1").Return(0, nil).Once()
		levelUps.EXPECT().RemoveByUserID(mock.Anything, "user-1").Return(nil).Once()
		levelUps.EXPECT().RemoveByUserID(mock.Anything, "user-1").Return(errStore).Once()
		svc := llmconsent.NewService(consents, mocks.NewMockPlanSource(t), generations, mocks.NewMockQuotaRefunder(t), levelUps, tx, time.Now)

		require.ErrorIs(t, svc.Revoke(context.Background(), "user-1"), errStore)
	})
}
