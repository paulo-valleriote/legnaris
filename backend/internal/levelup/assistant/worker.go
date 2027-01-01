package assistant

import (
	"context"
	"errors"
	"fmt"
	"time"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/llm"
	"legnaris/backend/shared/logger"
)

const (
	PromptVersion = "level_up_1"

	workerMargin  = 30 * time.Second
	settleTimeout = 10 * time.Second

	attrJobID     = "level_up_id"
	attrErrorCode = "error_code"
	attrError     = "error"
)

var (
	errConsentRefused = errors.New("level up consent not confirmed")
	errNothingToDo    = errors.New("the sheet has no choice left to advise")
	errOutdated       = errors.New("the sheet changed level or class while the level up ran")
)

type JobStore interface {
	ClaimQueued(ctx context.Context, id string, leaseUntil time.Time) (Job, bool, error)
	SetStep(ctx context.Context, id string, step Step) error
	Complete(ctx context.Context, id string, done Completion) (bool, error)
	FailRunning(ctx context.Context, id, code string, spend Spend) (Job, bool, error)
	RefundDaily(ctx context.Context, userID, dayUTC string) error
}

type CallObserver interface {
	GenerationAttempt(model, promptVersion string, duration time.Duration, usage llm.Usage, result string)
}

type WorkerDeps struct {
	Jobs       JobStore
	Advisor    *Advisor
	Client     llm.Client
	Sheets     levelup.Sheets
	Consent    ConsentGate
	Tx         generation.Transactor
	Observer   CallObserver
	Logger     logger.StructuredLogger
	LLMTimeout time.Duration
	Now        func() time.Time
}

type Worker struct {
	deps   WorkerDeps
	budget time.Duration
	now    func() time.Time
}

func NewWorker(deps WorkerDeps) (*Worker, error) {
	switch {
	case deps.Jobs == nil:
		return nil, errors.New("level up worker: nil job store")
	case deps.Advisor == nil:
		return nil, errors.New("level up worker: nil advisor")
	case deps.Client == nil:
		return nil, errors.New("level up worker: nil llm client")
	case deps.Sheets == nil:
		return nil, errors.New("level up worker: nil sheets")
	case deps.Consent == nil:
		return nil, errors.New("level up worker: nil consent gate")
	case deps.Tx == nil:
		return nil, errors.New("level up worker: nil transactor")
	case deps.Observer == nil:
		return nil, errors.New("level up worker: nil observer")
	case deps.Logger == nil:
		return nil, errors.New("level up worker: nil logger")
	case deps.LLMTimeout <= 0:
		return nil, errors.New("level up worker: non-positive LLM timeout")
	}
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	return &Worker{deps: deps, budget: MaxProviderCalls*deps.LLMTimeout + workerMargin, now: now}, nil
}

func (w *Worker) Process(ctx context.Context, id string) error {
	job, claimed, err := w.deps.Jobs.ClaimQueued(ctx, id, w.now().Add(w.budget+workerMargin))
	if err != nil {
		return err
	}
	if !claimed {
		w.deps.Logger.Info(ctx, "level up skipped: not queued", logger.Attribute{Key: attrJobID, Value: id})
		return nil
	}

	jobCtx, cancel := context.WithTimeout(llm.WithGenerationID(ctx, job.ID), w.budget)
	defer cancel()
	advised, cause := w.advise(jobCtx, job)

	if cause == nil {
		readCtx, done := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
		advised.Result, cause = w.current(readCtx, job, advised)
		done()
	}

	settleCtx, settle := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer settle()
	if cause != nil {
		return w.fail(settleCtx, job, cause, advised.Spend)
	}
	landed, err := w.deps.Jobs.Complete(settleCtx, job.ID, Completion(advised))
	if err != nil {
		return err
	}
	if landed {
		w.deps.Logger.Info(settleCtx, "level up succeeded", logger.Attribute{Key: attrJobID, Value: job.ID})
	}
	return nil
}

func (w *Worker) advise(ctx context.Context, job Job) (Advised, error) {
	client := gatedClient{client: w.deps.Client, consent: w.deps.Consent, observer: w.deps.Observer, userID: job.UserID}
	return w.deps.Advisor.WithClient(client).Advise(ctx, AdviseCommand{
		UserID: job.UserID, SheetID: job.SheetID, Locale: job.Locale, Request: job.Request,
		OnStep: func(step Step) {
			if err := w.deps.Jobs.SetStep(ctx, job.ID, step); err != nil {
				w.deps.Logger.Warn(ctx, "level up step not recorded",
					logger.Attribute{Key: attrJobID, Value: job.ID},
					logger.Attribute{Key: attrError, Value: err.Error()})
			}
		},
	})
}

func (w *Worker) current(ctx context.Context, job Job, advised Advised) (Result, error) {
	if advised.Spend.Calls == 0 {
		return Result{}, errNothingToDo
	}
	stored, err := w.deps.Sheets.FetchByID(ctx, job.SheetID, job.UserID)
	if err != nil {
		return Result{}, fmt.Errorf("read the sheet again: %w", err)
	}
	plan, advice, _ := revalidate(stored, advised.Result)
	if plan == nil {
		return Result{}, errOutdated
	}
	if int(stored.Version) != advised.SheetVersion {
		return advised.Result, nil
	}
	result := advised.Result
	result.Advice = advice
	return result, nil
}

func (w *Worker) fail(ctx context.Context, job Job, cause error, spend Spend) error {
	code := failureCode(cause)
	err := w.deps.Tx.WithTransaction(ctx, func(txCtx context.Context) error {
		before, failed, err := w.deps.Jobs.FailRunning(txCtx, job.ID, code, spend)
		if err != nil || !failed {
			return err
		}
		return w.deps.Jobs.RefundDaily(txCtx, before.UserID, before.DayUTC)
	})
	if err != nil {
		return fmt.Errorf("fail level up %s: %w", job.ID, err)
	}
	w.deps.Logger.Warn(ctx, "level up failed",
		logger.Attribute{Key: attrJobID, Value: job.ID},
		logger.Attribute{Key: attrErrorCode, Value: code},
		logger.Attribute{Key: attrError, Value: logger.Truncate(cause.Error(), maxLoggedError)})
	return nil
}

const maxLoggedError = 500

func failureCode(err error) string {
	switch {
	case errors.Is(err, llm.ErrInvalidOutput):
		return generation.ErrorCodeInvalidOutput
	case errors.Is(err, llm.ErrProviderUnavailable):
		return generation.ErrorCodeProviderUnavailable
	case errors.Is(err, llm.ErrTransient), errors.Is(err, llm.ErrPermanent),
		errors.Is(err, errConsentRefused), errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return generation.ErrorCodeProviderFailed
	default:
		return generation.ErrorCodeTemplateUnavailable
	}
}

type gatedClient struct {
	client   llm.Client
	consent  ConsentGate
	observer CallObserver
	userID   string
}

func (g gatedClient) Generate(ctx context.Context, req llm.Request) (llm.Response, error) {
	if err := g.consent.GateLevelUp(ctx, g.userID); err != nil {
		return llm.Response{}, fmt.Errorf("%w: %w", errConsentRefused, err)
	}
	started := time.Now()
	response, err := g.client.Generate(ctx, req)
	outcome := generation.AttemptResultSuccess
	if err != nil && !errors.Is(err, llm.ErrInvalidOutput) {
		outcome = generation.AttemptResultError
	}
	g.observer.GenerationAttempt(response.Model, PromptVersion, time.Since(started), response.Usage, outcome)
	return response, err
}
