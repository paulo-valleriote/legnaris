package assistant_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"legnaris/backend/internal/generation"
	generationmocks "legnaris/backend/internal/generation/mocks"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/levelup/assistant/mocks"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/llm/fake"
	"legnaris/backend/shared/logger"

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
	w.jobs.EXPECT().ClaimQueued(mock.Anything, runID, mock.Anything).Return(assistant.Job{
		ID: runID, UserID: advisedOwner, SheetID: advisedSheet, Locale: "en", DayUTC: runDay,
		Status: assistant.StatusRunning,
	}, true, nil).Once()
	w.jobs.EXPECT().SetStep(mock.Anything, runID, mock.Anything).Return(nil).Maybe()
	w.observer.EXPECT().GenerationAttempt(mock.Anything, assistant.PromptVersion, mock.Anything, mock.Anything, mock.Anything).Maybe()
}

func (w *working) completes(err error) {
	w.jobs.EXPECT().Complete(mock.Anything, runID, mock.Anything).
		RunAndReturn(func(_ context.Context, _ string, done assistant.Completion) (bool, error) {
			w.completed = append(w.completed, done)
			return true, err
		}).Once()
}

func (w *working) fails(stillRunning bool) {
	w.tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).Once()
	w.jobs.EXPECT().FailRunning(mock.Anything, runID, mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, _, code string, spend assistant.Spend) (assistant.Job, bool, error) {
			w.failed, w.spent = append(w.failed, code), spend
			return assistant.Job{UserID: advisedOwner, DayUTC: runDay}, stillRunning, nil
		}).Once()
	if stillRunning {
		w.jobs.EXPECT().RefundDaily(mock.Anything, advisedOwner, runDay).
			RunAndReturn(func(context.Context, string, string) error { w.refunds++; return nil }).Once()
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
		assert.Equal(t, 7, done.SheetVersion)
		assert.Equal(t, 240, done.Spend.TotalTokens)
		require.NotNil(t, done.Spend.CostUSD)
		assert.Len(t, done.Result.Advice, len(first)+len(second))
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
		w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(errors.New("withdrawn")).Once()
		w.fails(true)

		require.NoError(t, w.worker.Process(context.Background(), runID))

		assert.Len(t, w.client.Requests(), 1)
		assert.Equal(t, []string{generation.ErrorCodeProviderFailed}, w.failed)
		assert.Equal(t, 120, w.spent.TotalTokens)
		assert.Equal(t, 1, w.refunds)
		assert.Empty(t, w.completed)
	})

	for name, tc := range map[string]struct {
		cause error
		code  string
	}{
		"Error: a transient provider failure": {llm.ErrTransient, generation.ErrorCodeProviderFailed},
		"Error: no provider available":        {llm.ErrProviderUnavailable, generation.ErrorCodeProviderUnavailable},
		"Error: output the provider rejects":  {fmt.Errorf("%w: bad", llm.ErrInvalidOutput), generation.ErrorCodeInvalidOutput},
	} {
		t.Run(name+" fails the job and refunds once", func(t *testing.T) {
			a, _, _ := clericAdvising(t)
			w := newWorking(t, a, fake.Step{Err: tc.cause}, fake.Step{Err: tc.cause})
			w.claims()
			w.consent.EXPECT().GateLevelUp(mock.Anything, advisedOwner).Return(nil)
			w.fails(true)

			require.NoError(t, w.worker.Process(context.Background(), runID))

			assert.Equal(t, []string{tc.code}, w.failed)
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
