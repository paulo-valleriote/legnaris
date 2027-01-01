package generation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/template"
)

type CallBudget struct {
	left int
}

func NewCallBudget() *CallBudget {
	return newCallBudget(MaxProviderCalls)
}

func NewCharacterBudget(tools bool) *CallBudget {
	return newCallBudget(ProviderCallsFor(tools))
}

func newCallBudget(calls int) *CallBudget {
	return &CallBudget{left: calls}
}

func (b *CallBudget) Exhausted() bool {
	return b.left <= 0
}

func (b *CallBudget) Spend() {
	b.left--
}

type ProviderCall func(ctx context.Context, attempt int, req llm.Request, budget *CallBudget) (llm.Response, error)

type AttemptOutcome int

const (
	AttemptAccepted AttemptOutcome = iota + 1
	AttemptRepair
	AttemptCorrected
	AttemptRejected
	AttemptFailed
)

type Attempt struct {
	Number     int
	Kind       plan.SheetKind
	Response   llm.Response
	Outcome    AttemptOutcome
	Values     map[string]any
	Problems   []string
	Violations int
	Err        error

	CorrectionFailed bool
}

type Draft struct {
	Values     map[string]any
	Model      string
	Violations int
}

type OutputRejectedError struct {
	Attempts int
	Problems []string
}

func (e *OutputRejectedError) Error() string {
	noun := "attempts"
	if e.Attempts == 1 {
		noun = "attempt"
	}
	return fmt.Sprintf("output rejected after %d %s: %s", e.Attempts, noun, strings.Join(e.Problems, "; "))
}

func (e *OutputRejectedError) Is(target error) bool {
	return target == ErrInvalidOutput
}

type CharacterInput struct {
	Concept   string
	Selection Selection
	System    string
	Schema    json.RawMessage
	Template  *template.Template
	DAG       *template.DAG
	Call      ProviderCall
	Tools     *ToolSession
	Budget    *CallBudget
	Report    func(Attempt)
}

type SheetInput struct {
	Kind      plan.SheetKind
	Concept   string
	Selection Selection
	System    string
	Schema    json.RawMessage
	Parse     func(output []byte) (map[string]any, error)
	Call      ProviderCall
	Budget    *CallBudget
	Report    func(Attempt)
}

func DraftCharacter(ctx context.Context, in CharacterInput) (Draft, error) {
	temperature := Temperature
	var problems []string
	attempts := 0
	for attempt := 0; attempt <= MaxSchemaRetries && !in.Budget.Exhausted(); attempt++ {
		req := llm.Request{
			System:      in.System,
			Prompt:      UserPromptWithSelection(plan.KindCharacter, in.Concept, problems, in.Selection),
			Schema:      in.Schema,
			MaxTokens:   MaxOutputTokens,
			Temperature: &temperature,
		}
		resp, err := callWithTools(ctx, in.Call, in.Tools, attempt, req, in.Budget)
		if err != nil {
			return Draft{}, err
		}
		attempts = attempt + 1
		report := Attempt{Number: attempts, Kind: plan.KindCharacter, Response: resp}
		order, orderErr := ParseCharacterBuild(resp.Output)
		if orderErr == nil {
			values, violations, buildErr := BuildCharacterWithChoices(in.Selection, order)
			if buildErr == nil {
				report.Violations = violations
				if violations == 0 {
					return assembleCharacter(in, report, values, resp.Model, violations)
				}
				return correctCharacter(in, report, order, resp.Model)
			}
			orderErr = &OutputError{Problems: []string{buildErr.Error()}}
		}
		var outputErr *OutputError
		if !errors.As(orderErr, &outputErr) {
			report.Outcome = AttemptFailed
			report.Err = orderErr
			reportAttempt(in.Report, report)
			return Draft{}, orderErr
		}
		problems = problemsOf(orderErr)
		report.Problems = problems
		report.Err = orderErr
		report.Outcome = AttemptRepair
		if attempt == MaxSchemaRetries {
			report.Outcome = AttemptRejected
		}
		reportAttempt(in.Report, report)
	}
	return Draft{}, &OutputRejectedError{Attempts: attempts, Problems: problems}
}

func assembleCharacter(in CharacterInput, report Attempt, values map[string]any, model string, violations int) (Draft, error) {
	assembled, err := AssembleCharacter(in.Template, in.DAG, plan.KindCharacter, values)
	if err != nil {
		report.Outcome = AttemptFailed
		report.Err = err
		reportAttempt(in.Report, report)
		return Draft{}, err
	}
	report.Outcome = AttemptAccepted
	report.Values = assembled
	reportAttempt(in.Report, report)
	return Draft{Values: assembled, Model: model, Violations: violations}, nil
}

func correctCharacter(in CharacterInput, report Attempt, order CharacterOrder, model string) (Draft, error) {
	values, violations, err := buildCharacterWithChoices(in.Selection, order, true)
	if err != nil {
		report.Outcome = AttemptRejected
		report.CorrectionFailed = true
		report.Err = err
		report.Problems = []string{err.Error()}
		reportAttempt(in.Report, report)
		return Draft{}, &OutputRejectedError{Attempts: report.Number, Problems: report.Problems}
	}
	assembled, err := AssembleCharacter(in.Template, in.DAG, plan.KindCharacter, values)
	if err != nil {
		report.Outcome = AttemptFailed
		report.Err = err
		reportAttempt(in.Report, report)
		return Draft{}, err
	}
	report.Outcome = AttemptCorrected
	report.Values = assembled
	reportAttempt(in.Report, report)
	return Draft{Values: assembled, Model: model, Violations: violations}, nil
}

func DraftSheet(ctx context.Context, in SheetInput) (Draft, error) {
	temperature := Temperature
	var problems []string
	attempts := 0
	for attempt := 0; attempt <= MaxSchemaRetries && !in.Budget.Exhausted(); attempt++ {
		req := llm.Request{
			System:      in.System,
			Prompt:      UserPromptWithSelection(in.Kind, in.Concept, problems, in.Selection),
			Schema:      in.Schema,
			MaxTokens:   MaxOutputTokens,
			Temperature: &temperature,
		}
		resp, err := in.Call(ctx, attempt, req, in.Budget)
		if err != nil {
			return Draft{}, err
		}
		attempts = attempt + 1
		report := Attempt{Number: attempts, Kind: in.Kind, Response: resp}
		values, parseErr := in.Parse(resp.Output)
		if parseErr == nil {
			report.Outcome = AttemptAccepted
			report.Values = values
			reportAttempt(in.Report, report)
			return Draft{Values: values, Model: resp.Model}, nil
		}
		var outputErr *OutputError
		if !errors.As(parseErr, &outputErr) {
			report.Outcome = AttemptFailed
			report.Err = parseErr
			reportAttempt(in.Report, report)
			return Draft{}, parseErr
		}
		problems = problemsOf(parseErr)
		report.Problems = problems
		report.Err = parseErr
		report.Outcome = AttemptRepair
		if attempt == MaxSchemaRetries {
			report.Outcome = AttemptRejected
		}
		reportAttempt(in.Report, report)
	}
	return Draft{}, &OutputRejectedError{Attempts: attempts, Problems: problems}
}

func callWithTools(ctx context.Context, call ProviderCall, tools *ToolSession, attempt int, req llm.Request, budget *CallBudget) (llm.Response, error) {
	if tools == nil {
		return call(ctx, attempt, req, budget)
	}
	return tools.Complete(ctx, call, attempt, req, budget)
}

func reportAttempt(report func(Attempt), attempt Attempt) {
	if report != nil {
		report(attempt)
	}
}
