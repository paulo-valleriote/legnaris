package assistant_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/generation"
	generationmocks "legnaris/backend/internal/generation/mocks"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/levelup/assistant/mocks"
	sheetmocks "legnaris/backend/internal/levelup/mocks"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/idgen"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const sheetID = "0196e4f2-6a1b-7c3d-8e4f-5a6b7c8d9e11"

const (
	choiceAhead   = 2
	noChoiceAhead = 4
)

var (
	errBroken = errors.New("broken")
	lateNight = time.Date(2026, 11, 14, 23, 0, 0, 0, time.UTC)
)

type inTransaction struct{}

func transactional() any {
	return mock.MatchedBy(func(ctx context.Context) bool { return ctx.Value(inTransaction{}) == true })
}

type rig struct {
	cfg     assistant.Config
	store   *mocks.MockStore
	consent *mocks.MockConsentGate
	sheets  *sheetmocks.MockSheets
	plans   *generationmocks.MockPlanSource
	tx      *generationmocks.MockTransactor
}

func newRig(t *testing.T) *rig {
	t.Helper()
	return &rig{
		cfg:     assistant.Config{Enabled: true, DailyCap: 100},
		store:   mocks.NewMockStore(t),
		consent: mocks.NewMockConsentGate(t),
		sheets:  sheetmocks.NewMockSheets(t),
		plans:   generationmocks.NewMockPlanSource(t),
		tx:      generationmocks.NewMockTransactor(t),
	}
}

func (r *rig) service() *assistant.Service {
	deps := assistant.Deps{Store: r.store, Sheets: r.sheets, Plans: r.plans, Consent: r.consent, Tx: r.tx}
	return assistant.NewService(r.cfg, deps, func() time.Time { return lateNight })
}

func (r *rig) paid() {
	r.plans.EXPECT().PlanOf(mock.Anything, player).Return(plan.Plan{ID: plan.IDPaid}, nil).Once()
}

func (r *rig) owns(level int) {
	r.sheets.EXPECT().FetchByID(mock.Anything, sheetID, player).Return(barbarian(level), nil).Once()
}

func (r *rig) consented() {
	r.consent.EXPECT().GateLevelUp(mock.Anything, player).Return(nil).Once()
}

func (r *rig) noOpenJob() {
	r.store.EXPECT().HasOpen(mock.Anything, player).Return(false, nil).Once()
}

func (r *rig) transaction() {
	r.tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, inTransaction{}, true))
		}).Once()
}

func (r *rig) capOpen() {
	r.store.EXPECT().ReserveCap(transactional(), today, 100, mock.Anything).Return(1, true, nil).Once()
}

func (r *rig) dailyOpen() {
	r.store.EXPECT().ReserveDaily(transactional(), player, today, mock.Anything).Return(assistant.Allowed, nil).Once()
}

func (r *rig) ready() {
	r.paid()
	r.owns(choiceAhead)
	r.consented()
	r.noOpenJob()
	r.transaction()
}

func barbarian(level int) *sheet.Sheet {
	return &sheet.Sheet{
		ID: sheetID, OwnerID: player, TemplateID: levelup.TemplateID, Version: 7,
		Data: map[string]any{"identity": map[string]any{"class": "Barbarian", "level": level, "species": "Human"}},
	}
}

func create() assistant.CreateCommand {
	return assistant.CreateCommand{UserID: player, SheetID: sheetID, Locale: "en", Request: "protect my allies"}
}

func requireCode(t *testing.T, err error, code apperr.Code) *apperr.Error {
	t.Helper()
	var appErr *apperr.Error
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, code, appErr.Code)
	return appErr
}

func TestService_CreateRefusals(t *testing.T) {
	notFound := apperr.NewError(apperr.CodeNotFound, "sheet not found", nil)
	noConsent := apperr.NewError(apperr.CodeLLMConsentRequired, "consent", nil)
	tests := []struct {
		name  string
		given func(r *rig)
		cmd   func(cmd *assistant.CreateCommand)
		code  apperr.Code
		retry time.Duration
	}{
		{name: "Edge: a disabled feature refuses", given: func(r *rig) { r.cfg.Enabled = false }, code: apperr.CodeProviderUnavailable},
		{name: "Error: a missing locale is refused", cmd: func(c *assistant.CreateCommand) { c.Locale = "" }, code: apperr.CodeInvalidRequest},
		{name: "Error: an unknown locale is refused", cmd: func(c *assistant.CreateCommand) { c.Locale = "pt" }, code: apperr.CodeInvalidRequest},
		{name: "Edge: a request of 501 characters is refused", cmd: func(c *assistant.CreateCommand) { c.Request = strings.Repeat("\u00e9", 501) }, code: apperr.CodeInvalidRequest},
		{name: "Error: a failed plan lookup is internal", given: func(r *rig) {
			r.plans.EXPECT().PlanOf(mock.Anything, player).Return(plan.Plan{}, errBroken).Once()
		}, code: apperr.CodeInternal},
		{name: "Edge: a free account is refused", given: func(r *rig) {
			r.plans.EXPECT().PlanOf(mock.Anything, player).Return(plan.Plan{ID: plan.IDFree}, nil).Once()
		}, code: apperr.CodePlanUpgradeRequired},
		{name: "Edge: a sheet of another user is not found", given: func(r *rig) {
			r.paid()
			r.sheets.EXPECT().FetchByID(mock.Anything, sheetID, player).Return(nil, notFound).Once()
		}, code: apperr.CodeNotFound},
		{name: "Edge: a sheet at level 20 has no level up", given: func(r *rig) {
			r.paid()
			r.owns(20)
		}, code: apperr.CodeInvalidRequest},
		{name: "Edge: missing or old consent is refused before any reservation", given: func(r *rig) {
			r.paid()
			r.owns(choiceAhead)
			r.consent.EXPECT().GateLevelUp(mock.Anything, player).Return(noConsent).Once()
		}, code: apperr.CodeLLMConsentRequired},
		{name: "Edge: an open job refuses before any reservation, whatever the allowance", given: func(r *rig) {
			r.paid()
			r.owns(choiceAhead)
			r.consented()
			r.store.EXPECT().HasOpen(mock.Anything, player).Return(true, nil).Once()
		}, code: apperr.CodeGenerationInProgress},
		{name: "Error: a failed open job lookup is internal", given: func(r *rig) {
			r.paid()
			r.owns(choiceAhead)
			r.consented()
			r.store.EXPECT().HasOpen(mock.Anything, player).Return(false, errBroken).Once()
		}, code: apperr.CodeInternal},
		{name: "Error: a cap store failure is internal", given: func(r *rig) {
			r.ready()
			r.store.EXPECT().ReserveCap(transactional(), today, 100, mock.Anything).Return(0, false, errBroken).Once()
		}, code: apperr.CodeInternal},
		{name: "Edge: a reached global cap refuses until the next day", given: func(r *rig) {
			r.ready()
			r.store.EXPECT().ReserveCap(transactional(), today, 100, mock.Anything).Return(100, false, nil).Once()
		}, code: apperr.CodeGenerationCapReached, retry: time.Hour},
		{name: "Error: a quota store failure is internal", given: func(r *rig) {
			r.ready()
			r.capOpen()
			r.store.EXPECT().ReserveDaily(transactional(), player, today, mock.Anything).Return(assistant.Allowed, errBroken).Once()
		}, code: apperr.CodeInternal},
		{name: "Edge: exhausted requests refuse until the next day", given: func(r *rig) {
			r.ready()
			r.capOpen()
			r.store.EXPECT().ReserveDaily(transactional(), player, today, mock.Anything).Return(assistant.RequestsExhausted, nil).Once()
		}, code: apperr.CodeQuotaExceeded, retry: time.Hour},
		{name: "Edge: exhausted starts refuse the same way", given: func(r *rig) {
			r.ready()
			r.capOpen()
			r.store.EXPECT().ReserveDaily(transactional(), player, today, mock.Anything).Return(assistant.StartsExhausted, nil).Once()
		}, code: apperr.CodeQuotaExceeded, retry: time.Hour},
		{name: "Edge: a job opened meanwhile is refused", given: func(r *rig) {
			r.ready()
			r.capOpen()
			r.dailyOpen()
			r.store.EXPECT().Insert(transactional(), mock.Anything).Return(assistant.ErrActiveExists).Once()
		}, code: apperr.CodeGenerationInProgress},
		{name: "Error: a failed insert is internal", given: func(r *rig) {
			r.ready()
			r.capOpen()
			r.dailyOpen()
			r.store.EXPECT().Insert(transactional(), mock.Anything).Return(errBroken).Once()
		}, code: apperr.CodeInternal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			if tc.given != nil {
				tc.given(r)
			}
			if tc.code == apperr.CodeQuotaExceeded || tc.code == apperr.CodeGenerationCapReached {
				r.noOpenJob()
			}
			cmd := create()
			if tc.cmd != nil {
				tc.cmd(&cmd)
			}

			created, err := r.service().Create(context.Background(), cmd)

			appErr := requireCode(t, err, tc.code)
			assert.Equal(t, tc.retry, appErr.RetryAfter)
			assert.Empty(t, created)
		})
	}
}

func TestService_CreateOpenedMeanwhileAtALimit(t *testing.T) {
	tests := []struct {
		name  string
		given func(r *rig)
	}{
		{name: "Edge: the other request took the last allowance", given: func(r *rig) {
			r.capOpen()
			r.store.EXPECT().ReserveDaily(transactional(), player, today, mock.Anything).Return(assistant.RequestsExhausted, nil).Once()
		}},
		{name: "Edge: the other request took the last of the global cap", given: func(r *rig) {
			r.store.EXPECT().ReserveCap(transactional(), today, 100, mock.Anything).Return(100, false, nil).Once()
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			r.paid()
			r.owns(choiceAhead)
			r.consented()
			r.transaction()
			r.store.EXPECT().HasOpen(mock.Anything, player).Return(false, nil).Once()
			r.store.EXPECT().HasOpen(mock.Anything, player).Return(true, nil).Once()
			tc.given(r)

			_, err := r.service().Create(context.Background(), create())

			_ = requireCode(t, err, apperr.CodeGenerationInProgress)
		})
	}
}

func TestService_CreateWithdrawalDuringCreation(t *testing.T) {
	queue := func(r *rig) {
		r.ready()
		r.capOpen()
		r.dailyOpen()
		r.store.EXPECT().Insert(transactional(), mock.Anything).Return(nil).Once()
	}
	tests := []struct {
		name      string
		recheck   error
		removeErr error
		removed   bool
		code      apperr.Code
	}{
		{name: "Edge: a withdrawn consent removes the new job", recheck: apperr.NewError(apperr.CodeLLMConsentRequired, "consent", nil), removed: true, code: apperr.CodeLLMConsentRequired},
		{name: "Edge: a deleted account removes the new job", recheck: apperr.NewError(apperr.CodeNotFound, "user", nil), removed: true, code: apperr.CodeNotFound},
		{name: "Error: a failed removal is internal", recheck: apperr.NewError(apperr.CodeLLMConsentRequired, "consent", nil), removed: true, removeErr: errBroken, code: apperr.CodeInternal},
		{name: "Error: a failed recheck keeps the queued job", recheck: errBroken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			queue(r)
			r.consent.EXPECT().GateLevelUp(mock.Anything, player).Return(tc.recheck).Once()
			if tc.removed {
				r.transaction()
				r.store.EXPECT().RemoveByUserID(transactional(), player).Return(tc.removeErr).Once()
			}

			created, err := r.service().Create(context.Background(), create())

			if tc.code == "" {
				require.NoError(t, err)
				assert.NotEmpty(t, created.JobID)
				return
			}
			_ = requireCode(t, err, tc.code)
			assert.Empty(t, created)
		})
	}
}

func TestService_CreateQueuesTheJob(t *testing.T) {
	r := newRig(t)
	r.ready()
	r.consented()
	counters := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)
	r.store.EXPECT().ReserveCap(transactional(), today, 100, counters).Return(1, true, nil).Once()
	r.store.EXPECT().ReserveDaily(transactional(), player, today, counters).Return(assistant.Allowed, nil).Once()
	var inserted assistant.Job
	r.store.EXPECT().Insert(transactional(), mock.Anything).
		RunAndReturn(func(_ context.Context, job assistant.Job) error { inserted = job; return nil }).Once()
	cmd := create()
	cmd.Request = "  protect\u200b\r\n\nmy\tallies\x00 " + strings.Repeat("\u00e9", 482) + "  "

	created, err := r.service().Create(context.Background(), cmd)

	require.NoError(t, err)
	require.NoError(t, idgen.Validate(created.JobID))
	assert.Nil(t, created.Plan)
	assert.Equal(t, assistant.Job{
		ID: created.JobID, UserID: player, SheetID: sheetID, SheetVersion: 7, Locale: "en",
		Request: "protect my allies " + strings.Repeat("\u00e9", 482), Status: assistant.StatusQueued, Step: assistant.StepQueued,
		ActiveUserID: player, DayUTC: today, CreatedAt: lateNight, ExpiresAt: lateNight.Add(24 * time.Hour),
	}, inserted)
}

func TestService_CreateWithoutChoice(t *testing.T) {
	t.Run("Happy path: the plan is answered without consent, quota or a job", func(t *testing.T) {
		r := newRig(t)
		r.paid()
		r.owns(noChoiceAhead)

		created, err := r.service().Create(context.Background(), create())

		require.NoError(t, err)
		assert.Empty(t, created.JobID)
		require.NotNil(t, created.Plan)
		assert.Equal(t, noChoiceAhead+1, created.Plan.To)
		assert.Empty(t, created.Plan.Choices)
	})
}

func TestService_Preview(t *testing.T) {
	command := levelup.Command{SheetID: sheetID, OwnerID: player}
	tests := []struct {
		name  string
		given func(r *rig)
		code  apperr.Code
	}{
		{name: "Edge: a disabled feature refuses", given: func(r *rig) { r.cfg.Enabled = false }, code: apperr.CodeProviderUnavailable},
		{name: "Edge: a free account is refused", given: func(r *rig) {
			r.plans.EXPECT().PlanOf(mock.Anything, player).Return(plan.Plan{ID: plan.IDFree}, nil).Once()
		}, code: apperr.CodePlanUpgradeRequired},
		{name: "Happy path: a paid player sees the simulated level without consent or quota", given: func(r *rig) {
			r.paid()
			r.owns(noChoiceAhead)
			r.sheets.EXPECT().Preview(mock.Anything, mock.Anything).Return(map[string]any{"proficiency": 3}, nil).Once()
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			tc.given(r)

			simulation, err := r.service().Preview(context.Background(), command)

			if tc.code != "" {
				_ = requireCode(t, err, tc.code)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, noChoiceAhead+1, simulation.Plan.To)
			assert.Equal(t, map[string]any{"proficiency": 3}, simulation.Derived)
		})
	}
}

func TestService_CreatePublishes(t *testing.T) {
	reserved := func(r *rig) {
		r.ready()
		r.capOpen()
		r.dailyOpen()
		r.store.EXPECT().Insert(transactional(), mock.Anything).Return(nil).Once()
		r.consented()
	}
	serve := func(r *rig, publisher generation.Publisher, observer assistant.CapObserver) *assistant.Service {
		deps := assistant.Deps{
			Store: r.store, Sheets: r.sheets, Plans: r.plans, Consent: r.consent, Tx: r.tx,
			Publisher: publisher, Observer: observer, Logger: logger.NewLogger(slog.LevelError),
		}
		return assistant.NewService(r.cfg, deps, func() time.Time { return lateNight })
	}

	t.Run("Happy path: the stored job is published and the cap usage reported", func(t *testing.T) {
		r := newRig(t)
		reserved(r)
		publisher, observer := &published{}, mocks.NewMockCapObserver(t)
		observer.EXPECT().LevelUpCapUsage(1, 100).Once()

		created, err := serve(r, publisher, observer).Create(context.Background(), create())

		require.NoError(t, err)
		assert.Equal(t, []generation.Message{{ID: created.JobID}}, publisher.sent)
	})

	t.Run("Error: a refused publish still returns the job for the sweeper", func(t *testing.T) {
		r := newRig(t)
		reserved(r)
		publisher := &published{err: errors.New("broker down")}

		created, err := serve(r, publisher, nil).Create(context.Background(), create())

		require.NoError(t, err)
		assert.NotEmpty(t, created.JobID)
	})

	t.Run("Edge: a refused request publishes nothing", func(t *testing.T) {
		r := newRig(t)
		r.ready()
		r.store.EXPECT().ReserveCap(transactional(), today, 100, mock.Anything).Return(100, false, nil).Once()
		r.store.EXPECT().HasOpen(mock.Anything, player).Return(false, nil).Once()
		publisher, observer := &published{}, mocks.NewMockCapObserver(t)
		observer.EXPECT().LevelUpCapUsage(100, 100).Once()

		_, err := serve(r, publisher, observer).Create(context.Background(), create())

		_ = requireCode(t, err, apperr.CodeGenerationCapReached)
		assert.Empty(t, publisher.sent)
	})

	t.Run("Edge: a rolled back reservation does not move the cap gauge", func(t *testing.T) {
		r := newRig(t)
		r.ready()
		r.capOpen()
		r.store.EXPECT().ReserveDaily(transactional(), player, today, mock.Anything).Return(assistant.RequestsExhausted, nil).Once()
		r.store.EXPECT().HasOpen(mock.Anything, player).Return(false, nil).Once()

		_, err := serve(r, &published{}, mocks.NewMockCapObserver(t)).Create(context.Background(), create())

		_ = requireCode(t, err, apperr.CodeQuotaExceeded)
	})
}
