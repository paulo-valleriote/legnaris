package generation

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/sheet/template"
)

const (
	roleUser      = "user"
	roleAssistant = "assistant"
	roleTool      = "tool"

	ToolErrUnknownTool = "unknown_tool"
)

type ToolHandler func(args json.RawMessage) (json.RawMessage, error)

type ToolRound struct {
	Name    string
	Round   int
	Latency time.Duration
	Code    string
}

type ToolSession struct {
	specs    []llm.ToolSpec
	handlers map[string]ToolHandler
	observe  func(ToolRound)
	rounds   int
}

func newToolSession(specs []llm.ToolSpec, handlers map[string]ToolHandler, observe func(ToolRound)) *ToolSession {
	return &ToolSession{specs: specs, handlers: handlers, observe: observe}
}

func characterToolSession(selection Selection, tmpl *template.Template, dag *template.DAG, observe func(ToolRound)) (*ToolSession, error) {
	lookup, err := LookupCatalogSpec()
	if err != nil {
		return nil, err
	}
	validate, err := ValidateDraftSpec(selection)
	if err != nil {
		return nil, err
	}
	handlers := map[string]ToolHandler{
		ToolLookupCatalog: LookupCatalog,
		ToolValidateDraft: func(args json.RawMessage) (json.RawMessage, error) {
			return ValidateDraft(DraftContext{Selection: selection, Template: tmpl, DAG: dag}, args)
		},
	}
	return newToolSession([]llm.ToolSpec{lookup, validate}, handlers, observe), nil
}

func OfferCharacterTools(enabled bool, system string, selection Selection, tmpl *template.Template, dag *template.DAG, observe func(ToolRound)) (string, *ToolSession, error) {
	if !enabled {
		return system, nil, nil
	}
	tools, err := characterToolSession(selection, tmpl, dag, observe)
	if err != nil {
		return "", nil, err
	}
	return system + "\n\n" + toolsGuidance, tools, nil
}

func (s *ToolSession) Complete(ctx context.Context, call ProviderCall, attempt int, req llm.Request, budget *CallBudget) (llm.Response, error) {
	history := []llm.Message{{Role: roleUser, Content: req.Prompt}}
	current := req
	current.Tools = s.specs
	for {
		resp, err := call(ctx, attempt, current, budget)
		if err != nil {
			return resp, err
		}
		if len(resp.ToolCalls) == 0 || s.rounds >= MaxToolRounds {
			return resp, nil
		}
		if budget.Exhausted() {
			return llm.Response{}, &OutputRejectedError{Attempts: attempt + 1, Problems: []string{"tool round exceeds the call budget"}}
		}
		s.rounds++
		history = append(history, llm.Message{Role: roleAssistant, ToolCalls: resp.ToolCalls})
		for _, toolCall := range resp.ToolCalls {
			history = append(history, s.answer(toolCall))
		}
		current = req
		current.Prompt = ""
		current.Messages = history
		current.Tools = nil
		if s.rounds < MaxToolRounds {
			current.Tools = s.specs
		}
	}
}

func (s *ToolSession) answer(call llm.ToolCall) llm.Message {
	started := time.Now()
	content, err := s.run(call)
	code := ""
	if err != nil {
		code = toolErrorCode(err)
		content = ToolErrorResult(err)
	}
	s.report(ToolRound{Name: call.Name, Round: s.rounds, Latency: time.Since(started), Code: code})
	return llm.Message{Role: roleTool, ToolCallID: call.ID, Content: string(content)}
}

func (s *ToolSession) run(call llm.ToolCall) (json.RawMessage, error) {
	handler, ok := s.handlers[call.Name]
	if !ok {
		return nil, toolError(ToolErrUnknownTool, "", ToolLookupCatalog, ToolValidateDraft)
	}
	return handler(call.Arguments)
}

func (s *ToolSession) report(round ToolRound) {
	if s.observe != nil {
		s.observe(round)
	}
}

func toolErrorCode(err error) string {
	var toolErr *ToolError
	if errors.As(err, &toolErr) {
		return toolErr.Code
	}
	return ToolErrCatalogUnavailable
}
