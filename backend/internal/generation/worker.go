package generation

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/platform/breaker"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/logger"
)

const settleTimeout = 10 * time.Second

const (
	attrGenerationID = "generation_id"
	attrStatus       = "status"
	attrAttempts     = "attempts"
	attrLatency      = "latency_ms"
	attrErrorCode    = "error_code"
	attrProblems     = "problems"
	attrFinishReason = "finish_reason"
	attrOutputBytes  = "output_bytes"
	attrError        = "error"
	attrViolations   = "mechanical_violations"
	attrToolName     = "tool_name"
	attrToolRound    = "tool_round"
)

const maxProblemsBytes = 500

type WorkerDeps struct {
	Jobs         JobStore
	Catalog      Catalog
	Client       llm.Client
	Breaker      *breaker.Breaker
	Quota        Quota
	Consent      ConsentGate
	Tx           Transactor
	Events       events.Publisher
	LLMTimeout   time.Duration
	Now          func() time.Time
	Logger       logger.StructuredLogger
	Observer     WorkerObserver
	ToolsEnabled bool
}

type Worker struct {
	jobs     JobStore
	catalog  Catalog
	client   llm.Client
	breaker  *breaker.Breaker
	quota    Quota
	consent  ConsentGate
	tx       Transactor
	events   events.Publisher
	lease    time.Duration
	budget   time.Duration
	tools    bool
	now      func() time.Time
	backoff  time.Duration
	logger   logger.StructuredLogger
	observer WorkerObserver
}

func NewWorker(deps WorkerDeps) (*Worker, error) {
	switch {
	case deps.Jobs == nil:
		return nil, errors.New("generation worker: nil job store")
	case deps.Catalog == nil:
		return nil, errors.New("generation worker: nil catalog")
	case deps.Client == nil:
		return nil, errors.New("generation worker: nil llm client")
	case deps.Breaker == nil:
		return nil, errors.New("generation worker: nil breaker")
	case deps.Quota == nil:
		return nil, errors.New("generation worker: nil quota")
	case deps.Consent == nil:
		return nil, errors.New("generation worker: nil consent gate")
	case deps.Tx == nil:
		return nil, errors.New("generation worker: nil transactor")
	case deps.LLMTimeout <= 0:
		return nil, errors.New("generation worker: non-positive LLM timeout")
	case deps.Logger == nil:
		return nil, errors.New("generation worker: nil logger")
	}
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	calls := ProviderCallsFor(deps.ToolsEnabled)
	return &Worker{
		jobs:     deps.Jobs,
		catalog:  deps.Catalog,
		client:   deps.Client,
		breaker:  deps.Breaker,
		quota:    deps.Quota,
		consent:  deps.Consent,
		tx:       deps.Tx,
		events:   eventPublisher(deps.Events),
		lease:    LeaseDurationForCalls(deps.LLMTimeout, calls),
		budget:   jobBudgetForCalls(deps.LLMTimeout, calls),
		tools:    deps.ToolsEnabled,
		now:      now,
		backoff:  TransportBackoff,
		logger:   deps.Logger,
		observer: workerObserver(deps.Observer),
	}, nil
}

func (w *Worker) Process(ctx context.Context, id string) error {
	claimedAt := w.now()
	doc, claimed, err := w.jobs.ClaimQueued(ctx, id, claimedAt, w.lease)
	if err != nil {
		return err
	}
	if !claimed {
		w.logger.Info(ctx, "generation skipped: not queued",
			logger.Attribute{Key: attrGenerationID, Value: id})
		return nil
	}

	jobCtx, cancel := context.WithTimeout(ctx, w.budget)
	defer cancel()
	values, code, meta := w.generate(jobCtx, doc)

	settleCtx, settle := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer settle()
	if code == "" {
		return w.succeed(settleCtx, doc, values, meta, claimedAt)
	}
	return w.fail(settleCtx, doc, code, meta, claimedAt)
}

func (w *Worker) generate(ctx context.Context, doc Document) (map[string]any, string, Metadata) {
	ctx = llm.WithGenerationID(ctx, doc.ID)
	seed := doc.SpellSeed
	if seed == 0 {
		seed = RandomSeed()
	}
	tmpl, dag, code := w.resolve(doc.TemplateID)
	if code != "" {
		return nil, code, Metadata{}
	}
	kind := plan.SheetKind(documentKind(doc.Kind))
	if kind == plan.KindCharacter && tmpl.ID == "fifth_character_v1" {
		return w.generateCharacter(ctx, doc, tmpl, dag, seed)
	}
	var selection Selection
	if kind == plan.KindCharacter {
		selection = ReadSelection(doc.Concept, selectionHash(doc.ID+"\x00"+doc.Concept))
		selection.Seed = seed
	} else {
		statBlock, err := StatBlockSelection(tmpl, doc.Concept, seed, doc.PartyLevel, doc.Threat)
		if err != nil {
			return nil, ErrorCodeTemplateUnavailable, Metadata{}
		}
		selection = statBlock
	}
	schema, err := OutputSchema(tmpl, kind)
	if err != nil {
		return nil, ErrorCodeTemplateUnavailable, Metadata{}
	}
	system, err := SystemPrompt(tmpl, kind)
	if err != nil {
		return nil, ErrorCodeTemplateUnavailable, Metadata{}
	}
	meta := Metadata{PromptVersion: PromptVersion(system), CatalogVersion: catalog.Version, Seed: seed}
	w.recordPrompt(ctx, doc, meta.PromptVersion)
	draft, err := DraftSheet(ctx, SheetInput{
		Kind:      kind,
		Concept:   doc.Concept,
		Selection: selection,
		System:    system,
		Schema:    schema,
		Parse: func(output []byte) (map[string]any, error) {
			return parseAndAssemble(tmpl, dag, kind, doc.Concept, output, selection)
		},
		Call:   w.providerCall(doc.UserID, meta.PromptVersion),
		Budget: NewCallBudget(),
		Report: w.reportAttempt(ctx, doc, &meta, false),
	})
	if err != nil {
		return nil, failureCode(err), meta
	}
	return draft.Values, "", meta
}

func (w *Worker) generateCharacter(ctx context.Context, doc Document, tmpl *template.Template, dag *template.DAG, seed int64) (map[string]any, string, Metadata) {
	ctx = llm.WithGenerationID(ctx, doc.ID)
	selection := ReadSelection(doc.Concept, selectionHash(doc.ID+"\x00"+doc.Concept))
	selection.Seed = seed
	schema, err := CharacterBuildSchema(selection)
	if err != nil {
		return nil, ErrorCodeTemplateUnavailable, Metadata{}
	}
	system, tools, err := OfferCharacterTools(w.tools, CharacterBuildPrompt(selection), selection, tmpl, dag, w.toolRoundReporter(ctx, doc))
	if err != nil {
		return nil, ErrorCodeTemplateUnavailable, Metadata{}
	}
	meta := Metadata{PromptVersion: ToolsPromptVersion(PromptVersion(system), w.tools), CatalogVersion: catalog.Version, Seed: seed}
	w.recordPrompt(ctx, doc, meta.PromptVersion)
	draft, err := DraftCharacter(ctx, CharacterInput{
		Concept:   doc.Concept,
		Selection: selection,
		System:    system,
		Schema:    schema,
		Template:  tmpl,
		DAG:       dag,
		Call:      w.providerCall(doc.UserID, meta.PromptVersion),
		Tools:     tools,
		Budget:    NewCharacterBudget(w.tools),
		Report:    w.reportAttempt(ctx, doc, &meta, true),
	})
	if err != nil {
		return nil, failureCode(err), meta
	}
	meta.MechanicalViolations = draft.Violations
	return draft.Values, "", meta
}

func (w *Worker) toolRoundReporter(ctx context.Context, doc Document) func(ToolRound) {
	return func(round ToolRound) {
		attrs := []logger.Attribute{
			{Key: attrGenerationID, Value: doc.ID},
			{Key: attrToolName, Value: round.Name},
			{Key: attrToolRound, Value: strconv.Itoa(round.Round)},
			{Key: attrLatency, Value: strconv.FormatInt(round.Latency.Milliseconds(), 10)},
		}
		if round.Code != "" {
			attrs = append(attrs, logger.Attribute{Key: attrErrorCode, Value: round.Code})
		}
		w.logger.Info(ctx, "generation tool round", attrs...)
	}
}

func ToolsPromptVersion(version string, tools bool) string {
	if tools {
		return version + toolsVersionMarker
	}
	return version
}

func (w *Worker) providerCall(userID, promptVersion string) ProviderCall {
	return func(ctx context.Context, _ int, req llm.Request, budget *CallBudget) (llm.Response, error) {
		resp, code := w.call(ctx, userID, req, promptVersion, budget)
		if code != "" {
			return resp, &callFailure{code: code}
		}
		return resp, nil
	}
}

func (w *Worker) reportAttempt(ctx context.Context, doc Document, meta *Metadata, build bool) func(Attempt) {
	return func(a Attempt) {
		if a.Response.Model != "" {
			meta.Model = a.Response.Model
		}
		id := logger.Attribute{Key: attrGenerationID, Value: doc.ID}
		switch a.Outcome {
		case AttemptAccepted:
			if build {
				w.observer.GenerationCharacterBuild(a.Response.Model, meta.PromptVersion, CharacterBuildAccepted)
				w.logger.Info(ctx, "character build assembled", id,
					logger.Attribute{Key: attrViolations, Value: strconv.Itoa(a.Violations)})
			}
		case AttemptCorrected:
			w.observer.GenerationCharacterBuild(a.Response.Model, meta.PromptVersion, CharacterBuildCorrected)
			w.logger.Info(ctx, "character build assembled with corrected choices", id,
				logger.Attribute{Key: attrViolations, Value: strconv.Itoa(a.Violations)})
		case AttemptRepair, AttemptRejected:
			if a.CorrectionFailed {
				meta.MechanicalViolations = a.Violations
				w.observer.GenerationCharacterBuild(a.Response.Model, meta.PromptVersion, CharacterBuildCorrectionFailed)
			}
			w.observer.GenerationInvalidOutput(a.Response.Model, meta.PromptVersion)
			if a.Outcome == AttemptRepair {
				w.observer.GenerationSchemaRetry(a.Response.Model, meta.PromptVersion)
			}
			w.logger.Info(ctx, "generation output rejected", id,
				logger.Attribute{Key: attrAttempts, Value: strconv.Itoa(a.Number)},
				logger.Attribute{Key: attrProblems, Value: logger.Truncate(strings.Join(a.Problems, "; "), maxProblemsBytes)},
				logger.Attribute{Key: attrFinishReason, Value: a.Response.FinishReason},
				logger.Attribute{Key: attrOutputBytes, Value: strconv.Itoa(len(a.Response.Output))},
				logger.Attribute{Key: attrErrorCode, Value: ErrorCodeInvalidOutput})
		case AttemptFailed:
			message := "generation assemble failed"
			if build {
				message = "character assembly failed"
			}
			w.logger.Error(ctx, message, id,
				logger.Attribute{Key: attrAttempts, Value: strconv.Itoa(a.Number)},
				logger.Attribute{Key: attrError, Value: logger.Truncate(a.Err.Error(), maxProblemsBytes)},
				logger.Attribute{Key: attrFinishReason, Value: a.Response.FinishReason},
				logger.Attribute{Key: attrOutputBytes, Value: strconv.Itoa(len(a.Response.Output))},
				logger.Attribute{Key: attrErrorCode, Value: ErrorCodeTemplateUnavailable})
		}
	}
}

type callFailure struct {
	code string
}

func (f *callFailure) Error() string {
	return "provider call failed: " + f.code
}

func failureCode(err error) string {
	var failure *callFailure
	if errors.As(err, &failure) {
		return failure.code
	}
	if errors.Is(err, ErrInvalidOutput) {
		return ErrorCodeInvalidOutput
	}
	return ErrorCodeTemplateUnavailable
}

func (w *Worker) resolve(templateID string) (*template.Template, *template.DAG, string) {
	tmpl, ok := w.catalog.FetchByID(templateID)
	if !ok {
		return nil, nil, ErrorCodeTemplateUnavailable
	}
	dag, ok := w.catalog.DAG(templateID)
	if !ok {
		return nil, nil, ErrorCodeTemplateUnavailable
	}
	return tmpl, dag, ""
}

func (w *Worker) consented(ctx context.Context, userID string) bool {
	err := w.consent.Gate(ctx, userID)
	if err == nil {
		return true
	}
	w.logger.Warn(ctx, "generation provider call refused: llm consent not confirmed",
		logger.Attribute{Key: attrGenerationID, Value: llm.GenerationID(ctx)},
		logger.Attribute{Key: attrError, Value: logger.Truncate(err.Error(), maxProblemsBytes)})
	return false
}

func (w *Worker) call(ctx context.Context, userID string, req llm.Request, promptVersion string, budget *CallBudget) (llm.Response, string) {
	if !w.consented(ctx, userID) {
		return llm.Response{}, ErrorCodeProviderFailed
	}
	probe, admitted := w.admit()
	if !admitted {
		return llm.Response{}, ErrorCodeProviderUnavailable
	}
	for transport := 0; ; transport++ {
		budget.Spend()
		started := time.Now()
		resp, err := w.client.Generate(ctx, req)
		duration := time.Since(started)
		if err == nil {
			w.observer.GenerationAttempt(resp.Model, promptVersion, duration, resp.Usage, AttemptResultSuccess)
			w.report(ctx, probe, breaker.OutcomeSuccess)
			return resp, ""
		}
		if errors.Is(err, llm.ErrInvalidOutput) {
			w.observer.GenerationAttempt(resp.Model, promptVersion, duration, resp.Usage, AttemptResultSuccess)
			w.report(ctx, probe, breaker.OutcomeSuccess)
			return resp, ""
		}
		w.observer.GenerationAttempt("", promptVersion, duration, llm.Usage{}, AttemptResultError)
		w.report(ctx, probe, classifyLLM(err))

		switch {
		case errors.Is(err, llm.ErrProviderUnavailable):
			return llm.Response{}, ErrorCodeProviderUnavailable
		case errors.Is(err, llm.ErrTransient) && transport < TransportRetries && !budget.Exhausted():
			if !pause(ctx, w.backoff) || !w.consented(ctx, userID) {
				return llm.Response{}, ErrorCodeProviderFailed
			}
			if probe, admitted = w.admit(); !admitted {
				return llm.Response{}, ErrorCodeProviderUnavailable
			}
		default:
			return llm.Response{}, ErrorCodeProviderFailed
		}
	}
}

func (w *Worker) admit() (uint64, bool) {
	admission := w.breaker.Admit()
	return admission.Probe, admission.Proceed
}

func (w *Worker) report(ctx context.Context, probe uint64, outcome breaker.Outcome) {
	transition := w.breaker.Record(probe, outcome)
	w.observer.GenerationBreakerState(w.breaker.IsOpen())
	switch transition {
	case breaker.TransitionOpened:
		w.observer.GenerationBreakerOpened()
		w.logger.Warn(ctx, "generation provider breaker opened")
	case breaker.TransitionClosed:
		w.logger.Info(ctx, "generation provider breaker closed")
	case breaker.TransitionNone:
	}
}

func classifyLLM(err error) breaker.Outcome {
	if errors.Is(err, llm.ErrTransient) || errors.Is(err, llm.ErrProviderUnavailable) {
		return breaker.OutcomeOutage
	}
	return breaker.OutcomeNeutral
}

func parseAndAssemble(tmpl *template.Template, dag *template.DAG, kind plan.SheetKind, concept string, raw []byte, selection Selection) (map[string]any, error) {
	object, err := ParseOutput(raw)
	if err != nil {
		return nil, err
	}
	applySelection(object, selection)
	expanded, err := Expand(tmpl, kind, object)
	if err != nil {
		return nil, err
	}
	values, err := AssembleSelected(tmpl, dag, kind, expanded, selection)
	if err != nil {
		return nil, err
	}
	return template.NormalizeGenerated(tmpl, dag, kind, concept, values)
}

func problemsOf(err error) []string {
	var outErr *OutputError
	if errors.As(err, &outErr) && len(outErr.Problems) > 0 {
		return outErr.Problems
	}
	return []string{"output does not match the schema"}
}

func (w *Worker) succeed(ctx context.Context, doc Document, values map[string]any, meta Metadata, claimedAt time.Time) error {
	meta.FinishedAt = w.now()
	landed, err := w.jobs.Complete(ctx, doc.ID, values, meta)
	if err != nil {
		return fmt.Errorf("complete generation %s: %w", doc.ID, err)
	}
	if !landed {
		w.logger.Info(ctx, "generation discarded: no longer running",
			logger.Attribute{Key: attrGenerationID, Value: doc.ID})
		return nil
	}
	publishSucceeded(w.events, doc, w.latency(claimedAt))
	w.logger.Info(ctx, "generation succeeded", w.attrs(doc, StatusSucceeded, claimedAt, "")...)
	return nil
}

func (w *Worker) fail(ctx context.Context, doc Document, code string, meta Metadata, claimedAt time.Time) error {
	meta.FinishedAt = w.now()
	var settled bool
	err := w.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		before, failed, err := w.jobs.FailRunning(txCtx, doc.ID, code, meta)
		if err != nil {
			return err
		}
		if !failed {
			return nil
		}
		settled = true
		return RefundQuota(txCtx, w.quota, before)
	})
	if err != nil {
		return fmt.Errorf("fail generation %s: %w", doc.ID, err)
	}
	if settled {
		publishFailed(w.events, doc, code, latencyPointer(w.latency(claimedAt)))
	}
	w.logger.Warn(ctx, "generation failed", w.attrs(doc, StatusFailed, claimedAt, code)...)
	return nil
}

func (w *Worker) latency(claimedAt time.Time) int64 {
	return w.now().Sub(claimedAt).Milliseconds()
}

func (w *Worker) attrs(doc Document, status Status, claimedAt time.Time, code string) []logger.Attribute {
	attrs := []logger.Attribute{
		{Key: attrGenerationID, Value: doc.ID},
		{Key: attrStatus, Value: string(status)},
		{Key: attrAttempts, Value: strconv.Itoa(doc.Attempts)},
		{Key: attrLatency, Value: strconv.FormatInt(w.now().Sub(claimedAt).Milliseconds(), 10)},
	}
	if code != "" {
		attrs = append(attrs, logger.Attribute{Key: attrErrorCode, Value: code})
	}
	return attrs
}

func pause(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (w *Worker) recordPrompt(ctx context.Context, doc Document, promptVersion string) {
	if err := w.jobs.RecordPrompt(ctx, doc.ID, promptVersion); err != nil {
		w.logger.Warn(ctx, "generation prompt version not recorded",
			logger.Attribute{Key: attrGenerationID, Value: doc.ID},
			logger.Attribute{Key: attrError, Value: logger.Truncate(err.Error(), maxProblemsBytes)})
	}
}

type noopWorkerObserver struct{}

func (noopWorkerObserver) GenerationAttempt(string, string, time.Duration, llm.Usage, string) {}

func (noopWorkerObserver) GenerationInvalidOutput(string, string) {}

func (noopWorkerObserver) GenerationSchemaRetry(string, string) {}

func (noopWorkerObserver) GenerationCharacterBuild(string, string, string) {}

func (noopWorkerObserver) GenerationBreakerState(bool) {}

func (noopWorkerObserver) GenerationBreakerOpened() {}

func workerObserver(observer WorkerObserver) WorkerObserver {
	if observer == nil {
		return noopWorkerObserver{}
	}
	return observer
}
