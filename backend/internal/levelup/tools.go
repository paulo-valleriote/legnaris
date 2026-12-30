package levelup

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/rules"
	"legnaris/backend/shared/apperr"
	sharedjson "legnaris/backend/shared/json"
	"legnaris/backend/shared/maputils"
)

const (
	ToolPlan        = "level_up_plan"
	ToolSimulate    = "level_up_simulate"
	ToolValidate    = "level_up_validate"
	ToolSearchRules = "search_rules"

	ToolErrUnknownTool      = "unknown_tool"
	ToolErrInvalidArguments = "invalid_arguments"
	ToolErrUnsupportedSheet = "unsupported_sheet"
	ToolErrInvalidLevel     = "invalid_level"
	ToolErrMaxLevel         = "max_level"
	ToolErrMulticlass       = "multiclass"
	ToolErrUnknownClass     = "unknown_class"
	ToolErrIllegalOption    = "illegal_option"
	ToolErrAlreadyOnSheet   = "already_on_sheet"
	ToolErrIncompletePlan   = "incomplete_plan"
	ToolErrRefusedBySheet   = "refused_by_sheet"
	ToolErrSheetNotFound    = "sheet_not_found"
	ToolErrUnavailable      = "unavailable"

	toolMaxArgumentBytes = 16 * 1024
	toolMaxPassages      = 5

	schemaType        = "type"
	schemaDescription = "description"
	schemaProperties  = "properties"
	schemaRequired    = "required"
	schemaAdditional  = "additionalProperties"
	schemaItems       = "items"
	schemaObject      = "object"
)

var toolErrors = []struct {
	cause error
	code  string
}{
	{ErrUnsupportedSheet, ToolErrUnsupportedSheet},
	{ErrInvalidLevel, ToolErrInvalidLevel},
	{ErrMaxLevel, ToolErrMaxLevel},
	{ErrMulticlass, ToolErrMulticlass},
	{ErrUnknownClass, ToolErrUnknownClass},
	{ErrIllegalOption, ToolErrIllegalOption},
	{ErrAlreadyOnSheet, ToolErrAlreadyOnSheet},
	{ErrIncompletePlan, ToolErrIncompletePlan},
}

type Toolset struct {
	service *Service
	search  rules.Retriever
	sheetID string
	ownerID string
}

func NewToolset(service *Service, search rules.Retriever, sheetID, ownerID string) *Toolset {
	return &Toolset{service: service, search: search, sheetID: sheetID, ownerID: ownerID}
}

type picksArguments struct {
	Picks Picks `json:"picks"`
}

type searchArguments struct {
	Question string `json:"question"`
}

type planResult struct {
	Class       string   `json:"class"`
	From        int      `json:"from"`
	To          int      `json:"to"`
	Gains       []Gain   `json:"gains"`
	Choices     []Choice `json:"choices"`
	Manual      []string `json:"manual,omitempty"`
	Unsupported []string `json:"unsupported,omitempty"`
}

type simulationResult struct {
	Plan   planResult         `json:"plan"`
	Values map[string]float64 `json:"values"`
}

type validationResult struct {
	Valid bool `json:"valid"`
}

type passageResult struct {
	ID   string     `json:"id"`
	Kind rules.Kind `json:"kind"`
	Name string     `json:"name"`
	Page int        `json:"page"`
	Text string     `json:"text"`
}

type searchResult struct {
	Passages []passageResult `json:"passages"`
}

type errorResult struct {
	Error string `json:"error"`
}

func ToolSpecs() ([]llm.ToolSpec, error) {
	picks := map[string]any{
		schemaType: schemaObject,
		schemaProperties: map[string]any{
			"picks": map[string]any{
				schemaType:        schemaObject,
				schemaDescription: "Option ids picked so far, keyed by choice id.",
				schemaAdditional:  map[string]any{schemaType: "array", schemaItems: map[string]any{schemaType: "string"}},
			},
		},
		schemaAdditional: false,
	}
	question := map[string]any{
		schemaType: schemaObject,
		schemaProperties: map[string]any{
			"question": map[string]any{schemaType: "string", schemaDescription: "What to look for in the rules."},
		},
		schemaRequired:   []string{"question"},
		schemaAdditional: false,
	}
	var specs []llm.ToolSpec
	for _, tool := range []struct {
		name, description string
		parameters        map[string]any
	}{
		{ToolPlan, "What the next level of this character brings on its own and each choice to make with its legal options. A pick such as a subclass can open more choices, so send the picks made so far.", picks},
		{ToolSimulate, "The plan and the numbers the sheet would have after the picks. Nothing is saved.", picks},
		{ToolValidate, "Check that the picks fill every choice and that the sheet accepts the result. Nothing is saved.", picks},
		{ToolSearchRules, "Search the rules text for passages that explain a spell, feat or feature. Cite a passage by its id.", question},
	} {
		parameters, err := json.Marshal(tool.parameters)
		if err != nil {
			return nil, err
		}
		specs = append(specs, llm.ToolSpec{Name: tool.name, Description: tool.description, Parameters: parameters})
	}
	return specs, nil
}

func (t *Toolset) Run(ctx context.Context, name string, arguments json.RawMessage) (json.RawMessage, string) {
	result, code := t.run(ctx, name, arguments)
	if code == "" {
		encoded, err := json.Marshal(result)
		if err == nil {
			return encoded, ""
		}
		code = ToolErrUnavailable
	}
	encoded, _ := json.Marshal(errorResult{Error: code})
	return encoded, code
}

func (t *Toolset) run(ctx context.Context, name string, arguments json.RawMessage) (any, string) {
	switch name {
	case ToolSearchRules:
		return t.searchRules(ctx, arguments)
	case ToolPlan, ToolSimulate, ToolValidate:
	default:
		return nil, ToolErrUnknownTool
	}
	var args picksArguments
	if !decodeArguments(arguments, &args) {
		return nil, ToolErrInvalidArguments
	}
	cmd := Command{SheetID: t.sheetID, OwnerID: t.ownerID, Picks: args.Picks}
	switch name {
	case ToolSimulate:
		simulation, err := t.service.Simulate(ctx, cmd)
		if err != nil {
			return nil, toolErrorCode(err)
		}
		values, err := sheetNumbers(simulation.Plan.Changes, simulation.Derived)
		if err != nil {
			return nil, ToolErrUnavailable
		}
		return simulationResult{Plan: viewPlan(simulation.Plan), Values: values}, ""
	case ToolValidate:
		if _, err := t.service.Validate(ctx, cmd); err != nil {
			return nil, toolErrorCode(err)
		}
		return validationResult{Valid: true}, ""
	}
	plan, err := t.service.Plan(ctx, cmd)
	if err != nil {
		return nil, toolErrorCode(err)
	}
	return viewPlan(plan), ""
}

func (t *Toolset) searchRules(ctx context.Context, arguments json.RawMessage) (any, string) {
	var args searchArguments
	if !decodeArguments(arguments, &args) || strings.TrimSpace(args.Question) == "" {
		return nil, ToolErrInvalidArguments
	}
	result := searchResult{Passages: []passageResult{}}
	for _, hit := range t.search.Retrieve(ctx, args.Question, toolMaxPassages).Hits {
		passage := hit.Passage
		result.Passages = append(result.Passages, passageResult{
			ID: passage.ID, Kind: passage.Kind, Name: passage.Name, Page: passage.Page, Text: passage.Text,
		})
	}
	return result, ""
}

func decodeArguments[T any](arguments json.RawMessage, into *T) bool {
	if len(arguments) > toolMaxArgumentBytes {
		return false
	}
	return sharedjson.DecodeBytesStrict(arguments, into) == nil
}

func viewPlan(plan Plan) planResult {
	return planResult{
		Class: plan.Class, From: plan.From, To: plan.To, Gains: plan.Gains, Choices: plan.Choices,
		Manual: plan.Manual, Unsupported: plan.Unsupported,
	}
}

func sheetNumbers(changes, derived map[string]any) (map[string]float64, error) {
	numbers := map[string]float64{}
	for _, values := range []map[string]any{changes, derived} {
		flat, err := maputils.FlattenPathKeys(values)
		if err != nil {
			return nil, err
		}
		for path, value := range flat {
			number, ok := maputils.ToFloat64(value)
			if ok && !slices.Contains(strings.Split(path, "."), "list") {
				numbers[path] = number
			}
		}
	}
	return numbers, nil
}

func toolErrorCode(err error) string {
	for _, known := range toolErrors {
		if errors.Is(err, known.cause) {
			return known.code
		}
	}
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		return ToolErrUnavailable
	}
	switch appErr.Code {
	case apperr.CodeNotFound:
		return ToolErrSheetNotFound
	case apperr.CodeInvalidRequest, apperr.CodeUnknownField:
		return ToolErrRefusedBySheet
	default:
		return ToolErrUnavailable
	}
}
