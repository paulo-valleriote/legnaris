package assistant

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/template"
	sharedjson "legnaris/backend/shared/json"
)

const (
	MaxProviderCalls = 4
	maxToolCalls     = 8
	maxOutputTokens  = 3000
	answerCalls      = 2

	roleUser      = "user"
	roleAssistant = "assistant"
	roleTool      = "tool"

	toolErrBudget = `{"error":"tool_budget_exhausted"}`
)

var ErrAdviceRejected = fmt.Errorf("%w: level up advice rejected", llm.ErrInvalidOutput)

var errSheetChanged = errors.New("sheet changed while the level up was advised")

type AdviseCommand struct {
	UserID  string
	SheetID string
	Locale  string
	Request string
	OnStep  func(Step)
}

type Spend struct {
	Calls            int
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	ReasoningTokens  int
	CostUSD          *float64
}

type Advised struct {
	Result       Result
	SheetVersion int
	Spend        Spend
}

type Advisor struct {
	client   llm.Client
	sheets   levelup.Sheets
	search   rules.Retriever
	entries  map[string]string
	denylist []string
}

func NewAdvisor(client llm.Client, sheets levelup.Sheets, search rules.Retriever, passages []rules.Passage) *Advisor {
	entries := make(map[string]string, len(passages))
	for _, passage := range passages {
		entries[passage.ID] = passage.EntryID
	}
	denylist, _ := template.DefaultGameSystems().Denylist(template.GameSystemFifth)
	return &Advisor{client: client, sheets: sheets, search: search, entries: entries, denylist: denylist}
}

type snapshot struct {
	levelup.Sheets
	stored *sheet.Sheet
}

func (s snapshot) FetchByID(ctx context.Context, id, ownerID string) (*sheet.Sheet, error) {
	if id == s.stored.ID && ownerID == s.stored.OwnerID {
		return s.stored, nil
	}
	return s.Sheets.FetchByID(ctx, id, ownerID)
}

func (s snapshot) Preview(ctx context.Context, cmd sheet.PartialUpdateSheetCommand) (map[string]any, error) {
	derived, err := s.Sheets.Preview(ctx, cmd)
	if err != nil {
		return nil, err
	}
	current, err := s.Sheets.FetchByID(ctx, cmd.SheetID, cmd.OwnerID)
	if err != nil {
		return nil, err
	}
	if current.Version != s.stored.Version {
		return nil, errSheetChanged
	}
	return derived, nil
}

type conversation struct {
	advisor   *Advisor
	tools     *levelup.Toolset
	request   llm.Request
	specs     []llm.ToolSpec
	spend     Spend
	unpriced  bool
	toolCalls int
	onStep    func(Step)
}

func (a *Advisor) WithClient(client llm.Client) *Advisor {
	with := *a
	with.client = client
	return &with
}

func (a *Advisor) Advise(ctx context.Context, cmd AdviseCommand) (Advised, error) {
	stored, err := a.sheets.FetchByID(ctx, cmd.SheetID, cmd.UserID)
	if err != nil {
		return Advised{}, err
	}
	planned, err := levelup.PlanSheet(stored, nil)
	if err != nil {
		return Advised{}, err
	}
	advised := Advised{
		Result:       Result{Class: planned.Class, From: planned.From, Advice: []Advice{}},
		SheetVersion: int(stored.Version),
	}
	if len(planned.Choices) == 0 {
		return advised, nil
	}
	talk, err := a.open(cmd, stored, planned)
	if err != nil {
		return advised, err
	}
	picks, reasons, final, err := talk.settle(ctx, stored, planned)
	advised.Spend = talk.spend
	if err != nil {
		return advised, err
	}
	advised.Result.Advice = a.filter(final, picks, reasons)
	return advised, nil
}

func (a *Advisor) open(cmd AdviseCommand, stored *sheet.Sheet, planned levelup.Plan) (*conversation, error) {
	specs, err := levelup.ToolSpecs()
	if err != nil {
		return nil, fmt.Errorf("build level up tools: %w", err)
	}
	species, subclass := levelup.CatalogNames(stored.Data)
	prompt, err := render(askPayload{
		PlayerRequest: cmd.Request, Class: planned.Class, LevelFrom: planned.From, LevelTo: planned.To,
		Species: species, Subclass: subclass, Gains: planned.Gains, Choices: planned.Choices,
	})
	if err != nil {
		return nil, fmt.Errorf("render level up prompt: %w", err)
	}
	rulesOfSheet := levelup.NewService(snapshot{Sheets: a.sheets, stored: stored})
	onStep := cmd.OnStep
	if onStep == nil {
		onStep = func(Step) {}
	}
	return &conversation{
		advisor: a,
		tools:   levelup.NewToolset(rulesOfSheet, a.search, stored.ID, cmd.UserID),
		specs:   specs,
		onStep:  onStep,
		request: llm.Request{
			System: system(cmd.Locale), Schema: adviceSchema, MaxTokens: maxOutputTokens,
			Messages: []llm.Message{{Role: roleUser, Content: prompt}},
		},
	}, nil
}

func (c *conversation) settle(ctx context.Context, stored *sheet.Sheet, planned levelup.Plan) (levelup.Picks, map[string][]Reason, levelup.Plan, error) {
	picks, reasons := levelup.Picks{}, map[string][]Reason{}
	current, pending, repaired := planned, planned.Choices, false
	for len(pending) > 0 {
		answer, problems, err := c.ask(ctx)
		if err != nil {
			return nil, nil, current, err
		}
		c.onStep(StepChecking)
		var trial levelup.Picks
		var next levelup.Plan
		if len(problems) == 0 {
			trial, next, problems = c.advisor.check(stored, picks, pending, answer)
		}
		if len(problems) > 0 {
			if repaired || c.spend.Calls >= MaxProviderCalls {
				return nil, nil, current, fmt.Errorf("%w: %v", ErrAdviceRejected, problems)
			}
			repaired = true
			c.say(repair(problems))
			continue
		}
		picks, current = trial, next
		for _, choice := range pending {
			reasons[choice.ID] = answer[choice.ID].Options
		}
		pending = slices.DeleteFunc(slices.Clone(current.Choices), func(choice levelup.Choice) bool {
			return len(picks[choice.ID]) >= choice.Count
		})
		needed := 2
		if repaired {
			needed = 1
		}
		if len(pending) == 0 || MaxProviderCalls-c.spend.Calls < needed {
			break
		}
		pending = compatible(stored, picks, pending)
		message, err := followUp(pending)
		if err != nil {
			return nil, nil, current, fmt.Errorf("render level up follow up: %w", err)
		}
		c.say(message)
	}
	return picks, reasons, current, nil
}

func (c *conversation) say(content string) {
	c.request.Messages = append(c.request.Messages, llm.Message{Role: roleUser, Content: content})
}

type answeredChoice struct {
	ChoiceID  string   `json:"choice_id"`
	Suggested []string `json:"suggested"`
	Options   []Reason `json:"options"`
}

func (c *conversation) ask(ctx context.Context) (map[string]answeredChoice, []string, error) {
	for c.spend.Calls < MaxProviderCalls {
		c.onStep(StepChoosing)
		request := c.request
		if c.spend.Calls < MaxProviderCalls-answerCalls {
			request.Tools = c.specs
		}
		request.Messages = slices.Clone(c.request.Messages)
		response, err := c.advisor.client.Generate(ctx, request)
		c.count(response.Usage, err)
		if errors.Is(err, llm.ErrInvalidOutput) {
			return nil, []string{"the answer is not valid JSON"}, nil
		}
		if err != nil {
			return nil, nil, err
		}
		if len(response.ToolCalls) > 0 && len(request.Tools) > 0 {
			c.run(ctx, response.ToolCalls)
			continue
		}
		c.request.Messages = append(c.request.Messages, llm.Message{Role: roleAssistant, Content: string(response.Output)})
		var body struct {
			Choices []answeredChoice `json:"choices"`
		}
		if err := sharedjson.DecodeBytesStrict(response.Output, &body); err != nil {
			return nil, []string{"the answer does not follow the schema"}, nil
		}
		answer := make(map[string]answeredChoice, len(body.Choices))
		for _, choice := range body.Choices {
			answer[choice.ChoiceID] = choice
		}
		return answer, nil, nil
	}
	return nil, nil, fmt.Errorf("%w: no answer within %d calls", ErrAdviceRejected, MaxProviderCalls)
}

func (c *conversation) run(ctx context.Context, calls []llm.ToolCall) {
	c.request.Messages = append(c.request.Messages, llm.Message{Role: roleAssistant, ToolCalls: calls})
	for _, call := range calls {
		content := []byte(toolErrBudget)
		if c.toolCalls < maxToolCalls {
			c.toolCalls++
			if call.Name == levelup.ToolSearchRules {
				c.onStep(StepSearchingRules)
			}
			content, _ = c.tools.Run(ctx, call.Name, call.Arguments)
		}
		c.request.Messages = append(c.request.Messages, llm.Message{Role: roleTool, ToolCallID: call.ID, Content: string(content)})
	}
}

func (c *conversation) count(usage llm.Usage, err error) {
	c.spend.Calls++
	c.spend.PromptTokens += usage.PromptTokens
	c.spend.CompletionTokens += usage.CompletionTokens
	c.spend.TotalTokens += usage.TotalTokens
	c.spend.ReasoningTokens += usage.ReasoningTokens
	cost, priced := usage.Cost()
	if !priced {
		c.unpriced = c.unpriced || err == nil || errors.Is(err, llm.ErrInvalidOutput) || usage.TotalTokens > 0
	}
	if c.unpriced {
		c.spend.CostUSD = nil
		return
	}
	if priced {
		if c.spend.CostUSD != nil {
			cost += *c.spend.CostUSD
		}
		c.spend.CostUSD = &cost
	}
}
