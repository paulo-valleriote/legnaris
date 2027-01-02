package assistant_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/generation"
	generationmocks "legnaris/backend/internal/generation/mocks"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/levelup/assistant/mocks"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/llm/fake"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	runID  = "01900000-0000-7000-8000-000000000077"
	runDay = "2027-01-01"
)

type working struct {
	a        *advising
	jobs     *mocks.MockJobStore
	consent  *mocks.MockConsentGate
	observer *mocks.MockCallObserver
	tx       *generationmocks.MockTransactor
	client   *fake.Client
	worker   *assistant.Worker

	completed []assistant.Completion
	steps     []assistant.Step
	outcomes  []string
	leases    []time.Duration
	settling  []error
	failed    []string
	spent     assistant.Spend
	refunds   int
}

func newWorking(t *testing.T, a *advising, steps ...fake.Step) *working {
	t.Helper()
	w := &working{
		a: a, client: fake.New(steps...),
		jobs: mocks.NewMockJobStore(t), consent: mocks.NewMockConsentGate(t),
		observer: mocks.NewMockCallObserver(t), tx: generationmocks.NewMockTransactor(t),
	}
	worker, err := assistant.NewWorker(w.deps())
	require.NoError(t, err)
	w.worker = worker
	return w
}

func (w *working) deps() assistant.WorkerDeps {
	return assistant.WorkerDeps{
		Jobs: w.jobs, Advisor: assistant.NewAdvisor(nil, w.a.sheets, w.a.search, w.a.corpus.Passages),
		Client: w.client, Sheets: w.a.sheets, Consent: w.consent, Tx: w.tx, Observer: w.observer,
		Logger: logger.NewLogger(slog.LevelError), LLMTimeout: time.Minute,
	}
}

func (w *working) claims() {
	w.jobs.EXPECT().ClaimQueued(mock.Anything, runID, mock.Anything).
		Run(func(_ context.Context, _ string, lease time.Time) { w.leases = append(w.leases, time.Until(lease)) }).
		Return(assistant.Job{
			ID: runID, UserID: advisedOwner, SheetID: advisedSheet, Locale: "en", DayUTC: runDay,
			Status: assistant.StatusRunning, Request: "keep my allies alive",
		}, true, nil).Once()
	w.jobs.EXPECT().SetStep(mock.Anything, runID, mock.Anything).
		RunAndReturn(func(_ context.Context, _ string, step assistant.Step) error {
			w.steps = append(w.steps, step)
			return nil
		}).Maybe()
	w.observer.EXPECT().GenerationAttempt(mock.Anything, assistant.PromptVersion, mock.Anything, mock.Anything, mock.Anything).
		Run(func(_, _ string, _ time.Duration, _ llm.Usage, outcome string) {
			w.outcomes = append(w.outcomes, outcome)
		}).Maybe()
}

func (w *working) completes(err error) {
	w.jobs.EXPECT().Complete(mock.Anything, runID, mock.Anything).
		RunAndReturn(func(_ context.Context, _ string, done assistant.Completion) (bool, error) {
			w.completed = append(w.completed, done)
			return true, err
		}).Once()
}

type txKey struct{}

func inTx(ctx context.Context) bool {
	marked, _ := ctx.Value(txKey{}).(bool)
	return marked
}

func (w *working) transaction() {
	w.tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, txKey{}, true))
		}).Once()
}

func (w *working) fails(stillRunning bool) {
	w.transaction()
	w.jobs.EXPECT().FailRunning(mock.Anything, runID, mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, _, code string, spend assistant.Spend) (assistant.Job, bool, error) {
			w.failed, w.spent = append(w.failed, code), spend
			w.settling = append(w.settling, ctx.Err())
			assert.True(w.a.t, inTx(ctx), "the job is failed inside the transaction")
			return assistant.Job{UserID: advisedOwner, DayUTC: runDay}, stillRunning, nil
		}).Once()
	if stillRunning {
		w.jobs.EXPECT().RefundDaily(mock.Anything, advisedOwner, runDay).
			RunAndReturn(func(ctx context.Context, _, _ string) error {
				assert.True(w.a.t, inTx(ctx), "the refund shares the transaction")
				w.refunds++
				return nil
			}).Once()
	}
}

func clericAdvising(t *testing.T) (*advising, []choiceAnswer, []choiceAnswer) {
	t.Helper()
	return newAdvising(t, "Cleric", 3, map[string]any{"identity.subclass": "Life Domain"}).cleric()
}

func TestWorker_Process(t *testing.T) {
	t.Run("Happy path: the result, the version and the spend are stored, consent checked before each call", func(t *testing.T) {
		a, first, second := clericAdvising(t)
		w := newWorking(t, a, answer(t, first), answer(t, second))
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil).Times(2)
		w.completes(nil)

		require.NoError(t, w.worker.Process(context.Background(), runID))

		require.Len(t, w.completed, 1)
		done := w.completed[0]
		require.Len(t, w.leases, 1)
		assert.InDelta(t, (4*time.Minute + 80*time.Second).Seconds(), w.leases[0].Seconds(), 5)
		assert.Equal(t, 7, done.SheetVersion)
		assert.Equal(t, 240, done.Spend.TotalTokens)
		require.NotNil(t, done.Spend.CostUSD)
		assert.Len(t, done.Result.Advice, len(first)+len(second))
		assert.Equal(t, []assistant.Step{
			assistant.StepChoosing, assistant.StepChecking, assistant.StepChoosing, assistant.StepChecking,
		}, w.steps)
		assert.Equal(t, []string{generation.AttemptResultSuccess, generation.AttemptResultSuccess}, w.outcomes)
		assert.Contains(t, w.client.Requests()[0].Messages[0].Content, "keep my allies alive")
	})

	t.Run("Edge: a sheet saved during the job keeps the advice and version it was made on", func(t *testing.T) {
		a, first, second := clericAdvising(t)
		w := newWorking(t, a, answer(t, first), answer(t, second))
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
		w.completes(nil)
		cantrip := choiceNamed(t, adviceOf(first), "cantrips").Suggested[0]
		name := a.spellName(cantrip)
		a.saveAfterFirstRead(a.with(t, "spells.list.r00000000000000000000000000000009", map[string]any{"name": name, "level": 0}))

		require.NoError(t, w.worker.Process(context.Background(), runID))

		require.Len(t, w.completed, 1)
		assert.Equal(t, 7, w.completed[0].SheetVersion)
		assert.Contains(t, choiceNamed(t, w.completed[0].Result.Advice, "cantrips").Suggested, cantrip)
		_, _, stale := assistant.Revalidate(a.reads.later, w.completed[0].Result)
		assert.True(t, stale)
	})

	t.Run("Error: a level changed during the job fails it and refunds", func(t *testing.T) {
		a, first, second := clericAdvising(t)
		w := newWorking(t, a, answer(t, first), answer(t, second))
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
		w.fails(true)
		a.saveAfterFirstRead(a.with(t, "identity.level", 4))

		require.NoError(t, w.worker.Process(context.Background(), runID))

		assert.Equal(t, []string{generation.ErrorCodeTemplateUnavailable}, w.failed)
		assert.Equal(t, 1, w.refunds)
		assert.Empty(t, w.completed)
	})

	t.Run("Edge: a job that is not queued is left alone", func(t *testing.T) {
		a, _, _ := clericAdvising(t)
		w := newWorking(t, a)
		w.jobs.EXPECT().ClaimQueued(mock.Anything, runID, mock.Anything).Return(assistant.Job{}, false, nil).Once()

		require.NoError(t, w.worker.Process(context.Background(), runID))

		assert.Empty(t, w.client.Requests())
	})

	t.Run("Error: a failed claim is returned for redelivery", func(t *testing.T) {
		a, _, _ := clericAdvising(t)
		w := newWorking(t, a)
		down := errors.New("down")
		w.jobs.EXPECT().ClaimQueued(mock.Anything, runID, mock.Anything).Return(assistant.Job{}, false, down).Once()

		require.ErrorIs(t, w.worker.Process(context.Background(), runID), down)
	})

	t.Run("Error: consent withdrawn between calls stops the next one and refunds", func(t *testing.T) {
		a, first, second := clericAdvising(t)
		w := newWorking(t, a, answer(t, first), answer(t, second))
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil).Once()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).
			Return(apperr.NewError(apperr.CodeNotFound, "account gone", nil)).Once()
		w.fails(true)

		require.NoError(t, w.worker.Process(context.Background(), runID))

		assert.Len(t, w.client.Requests(), 1)
		assert.Equal(t, []string{generation.ErrorCodeProviderFailed}, w.failed)
		assert.Equal(t, 120, w.spent.TotalTokens)
		assert.Equal(t, 1, w.refunds)
		assert.Empty(t, w.completed)
	})

	for name, tc := range map[string]struct {
		cause   error
		code    string
		outcome string
	}{
		"Error: a transient provider failure": {llm.ErrTransient, generation.ErrorCodeProviderFailed, generation.AttemptResultError},
		"Error: no provider available":        {llm.ErrProviderUnavailable, generation.ErrorCodeProviderUnavailable, generation.AttemptResultError},
		"Error: output the provider rejects":  {fmt.Errorf("%w: bad", llm.ErrInvalidOutput), generation.ErrorCodeInvalidOutput, generation.AttemptResultSuccess},
	} {
		t.Run(name+" fails the job and refunds once", func(t *testing.T) {
			a, _, _ := clericAdvising(t)
			w := newWorking(t, a, fake.Step{Err: tc.cause}, fake.Step{Err: tc.cause})
			w.claims()
			w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
			w.fails(true)

			require.NoError(t, w.worker.Process(context.Background(), runID))

			assert.Equal(t, []string{tc.code}, w.failed)
			require.NotEmpty(t, w.outcomes)
			for _, outcome := range w.outcomes {
				assert.Equal(t, tc.outcome, outcome)
			}
			assert.Equal(t, 1, w.refunds)
		})
	}

	t.Run("Edge: a job already settled elsewhere is not refunded again", func(t *testing.T) {
		a, _, _ := clericAdvising(t)
		w := newWorking(t, a, fake.Step{Err: llm.ErrTransient})
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
		w.fails(false)

		require.NoError(t, w.worker.Process(context.Background(), runID))

		assert.Zero(t, w.refunds)
	})

	t.Run("Edge: a sheet with no choice left fails and refunds without a call", func(t *testing.T) {
		w := newWorking(t, newAdvising(t, "Fighter", 1, nil))
		w.claims()
		w.fails(true)

		require.NoError(t, w.worker.Process(context.Background(), runID))

		assert.Empty(t, w.client.Requests())
		assert.Equal(t, []string{generation.ErrorCodeTemplateUnavailable}, w.failed)
		assert.Equal(t, 1, w.refunds)
	})

	t.Run("Edge: a worker stopped during a call still settles and refunds", func(t *testing.T) {
		a, _, _ := clericAdvising(t)
		w := newWorking(t, a)
		ctx, stop := context.WithCancel(context.Background())
		deps := w.deps()
		deps.Client = stoppingClient(stop)
		worker, err := assistant.NewWorker(deps)
		require.NoError(t, err)
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
		w.fails(true)

		require.NoError(t, worker.Process(ctx, runID))

		assert.Equal(t, []string{generation.ErrorCodeProviderFailed}, w.failed)
		assert.Equal(t, []error{nil}, w.settling)
		assert.Equal(t, 1, w.refunds)
	})

	t.Run("Error: a call past the job deadline fails the job and refunds", func(t *testing.T) {
		a, _, _ := clericAdvising(t)
		w := newWorking(t, a)
		late := &lateClient{}
		deps := w.deps()
		deps.Client = late
		worker, err := assistant.NewWorker(deps)
		require.NoError(t, err)
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
		w.fails(true)
		started := time.Now()

		require.NoError(t, worker.Process(context.Background(), runID))

		require.True(t, late.bounded)
		assert.WithinDuration(t, started.Add(4*time.Minute+30*time.Second), late.deadline, 5*time.Second)
		assert.Equal(t, []string{generation.ErrorCodeProviderFailed}, w.failed)
		assert.Equal(t, 1, w.refunds)
	})

	t.Run("Error: a sheet that cannot be read again is not blamed on the sheet", func(t *testing.T) {
		a, first, second := clericAdvising(t)
		w := newWorking(t, a, answer(t, first), answer(t, second))
		deps := w.deps()
		deps.Sheets = unreadableSheets{Sheets: a.sheets}
		worker, err := assistant.NewWorker(deps)
		require.NoError(t, err)
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
		w.fails(true)

		require.NoError(t, worker.Process(context.Background(), runID))

		assert.Equal(t, []string{generation.ErrorCodeProviderFailed}, w.failed)
		assert.Equal(t, 1, w.refunds)
	})

	t.Run("Error: a sheet deleted before the job ran is reported as the sheet's fault", func(t *testing.T) {
		a, _, _ := clericAdvising(t)
		w := newWorking(t, a)
		deps := w.deps()
		deps.Advisor = assistant.NewAdvisor(nil, goneSheets{Sheets: a.sheets}, a.search, a.corpus.Passages)
		worker, err := assistant.NewWorker(deps)
		require.NoError(t, err)
		w.claims()
		w.fails(true)

		require.NoError(t, worker.Process(context.Background(), runID))

		assert.Equal(t, []string{generation.ErrorCodeTemplateUnavailable}, w.failed)
		assert.Equal(t, 1, w.refunds)
	})

	t.Run("Error: a refund that fails is returned, so the transaction is not committed", func(t *testing.T) {
		a, _, _ := clericAdvising(t)
		w := newWorking(t, a, fake.Step{Err: llm.ErrTransient})
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
		w.transaction()
		down := errors.New("down")
		w.jobs.EXPECT().FailRunning(mock.Anything, runID, mock.Anything, mock.Anything).
			Return(assistant.Job{UserID: advisedOwner, DayUTC: runDay}, true, nil).Once()
		w.jobs.EXPECT().RefundDaily(mock.Anything, advisedOwner, runDay).Return(down).Once()

		require.ErrorIs(t, w.worker.Process(context.Background(), runID), down)
	})

	t.Run("Error: a result that cannot be stored is returned", func(t *testing.T) {
		a, first, second := clericAdvising(t)
		w := newWorking(t, a, answer(t, first), answer(t, second))
		w.claims()
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
		down := errors.New("down")
		w.completes(down)

		require.ErrorIs(t, w.worker.Process(context.Background(), runID), down)
	})
}

func TestNewWorker_RefusesMissingDependencies(t *testing.T) {
	a, _, _ := clericAdvising(t)
	base := newWorking(t, a).deps()
	for name, drop := range map[string]func(*assistant.WorkerDeps){
		"jobs":     func(d *assistant.WorkerDeps) { d.Jobs = nil },
		"advisor":  func(d *assistant.WorkerDeps) { d.Advisor = nil },
		"client":   func(d *assistant.WorkerDeps) { d.Client = nil },
		"sheets":   func(d *assistant.WorkerDeps) { d.Sheets = nil },
		"consent":  func(d *assistant.WorkerDeps) { d.Consent = nil },
		"tx":       func(d *assistant.WorkerDeps) { d.Tx = nil },
		"observer": func(d *assistant.WorkerDeps) { d.Observer = nil },
		"logger":   func(d *assistant.WorkerDeps) { d.Logger = nil },
		"timeout":  func(d *assistant.WorkerDeps) { d.LLMTimeout = 0 },
	} {
		t.Run("Error: no "+name, func(t *testing.T) {
			deps := base
			drop(&deps)

			_, err := assistant.NewWorker(deps)

			require.Error(t, err)
		})
	}
}

func adviceOf(choices []choiceAnswer) []assistant.Advice {
	advice := []assistant.Advice{}
	for _, choice := range choices {
		advice = append(advice, assistant.Advice{ChoiceID: choice.ChoiceID, Suggested: choice.Suggested})
	}
	return advice
}

func (a *advising) spellName(id string) string {
	a.t.Helper()
	for _, choice := range a.plan(nil).Choices {
		for _, option := range choice.Options {
			if option.ID == id {
				return option.Name
			}
		}
	}
	a.t.Fatalf("no option %s", id)
	return ""
}

func (a *advising) with(t *testing.T, path string, value any) *sheet.Sheet {
	t.Helper()
	saved := *a.stored
	saved.Version++
	raw, err := json.Marshal(a.stored.Data)
	require.NoError(t, err)
	saved.Data = map[string]any{}
	require.NoError(t, json.Unmarshal(raw, &saved.Data))
	require.NoError(t, maputils.Set(saved.Data, strings.Split(path, "."), value))
	return &saved
}

type stoppingClient context.CancelFunc

func (stop stoppingClient) Generate(ctx context.Context, _ llm.Request) (llm.Response, error) {
	stop()
	return llm.Response{}, ctx.Err()
}

type lateClient struct {
	deadline time.Time
	bounded  bool
}

func (c *lateClient) Generate(ctx context.Context, _ llm.Request) (llm.Response, error) {
	c.deadline, c.bounded = ctx.Deadline()
	return llm.Response{}, context.DeadlineExceeded
}

type unreadableSheets struct {
	levelup.Sheets
}

func (unreadableSheets) FetchByID(context.Context, string, string) (*sheet.Sheet, error) {
	return nil, apperr.NewError(apperr.CodeInternal, "read failed", errors.New("down"))
}

type goneSheets struct {
	levelup.Sheets
}

func (goneSheets) FetchByID(context.Context, string, string) (*sheet.Sheet, error) {
	return nil, apperr.NewError(apperr.CodeNotFound, "sheet not found", errors.New("gone"))
}
