package assistant_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/events"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/llm/fake"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/sheettest"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	advisedOwner = "01900000-0000-7000-8000-0000000000aa"
	advisedSheet = "01900000-0000-7000-8000-000000000001"
	marker       = "zzprivate"
	improvement  = "ability_score_improvement"
)

type advising struct {
	t        *testing.T
	stored   *sheet.Sheet
	reads    *reads
	sheets   sheet.Service
	corpus   *rules.Corpus
	search   rules.Retriever
	steps    []assistant.Step
	passages map[string]string
}

func newAdvising(t *testing.T, class string, level int, updates map[string]any) *advising {
	t.Helper()
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	require.NoError(t, err)
	tmpl, ok := registry.FetchByID(levelup.TemplateID)
	require.True(t, ok)
	base := map[string]any{
		"identity.class": class, "identity.level": level, "identity.species": "Human",
		"combat.hp.base": 8, "combat.hp.perLevel": 5,
	}
	for _, ability := range []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"} {
		base["abilities."+ability+".score"] = 14
	}
	data := sheettest.SeedTemplateData(tmpl.Fields)
	for _, group := range []map[string]any{base, updates} {
		for path, value := range group {
			require.NoError(t, maputils.Set(data, strings.Split(path, "."), value))
		}
	}
	stored := &sheet.Sheet{ID: advisedSheet, OwnerID: advisedOwner, TemplateID: levelup.TemplateID, Data: data, Version: 7}
	repo := mocks.NewMockRepository(t)
	read := &reads{first: stored}
	repo.EXPECT().FetchByID(mock.Anything, advisedSheet).RunAndReturn(read.fetch).Maybe()
	corpus, err := rules.Load()
	require.NoError(t, err)
	passages := map[string]string{}
	for _, passage := range corpus.Passages {
		passages[passage.EntryID] = passage.ID
	}
	return &advising{
		t: t, stored: stored, reads: read, corpus: corpus, passages: passages,
		sheets: sheet.NewService(repo, nil, registry, logger.NewLogger(slog.LevelError), events.NoOp{}),
		search: rules.Retriever{Text: rules.NewIndex(corpus.Passages)},
	}
}

type reads struct {
	first, later *sheet.Sheet
	count        int
}

func (r *reads) fetch(context.Context, string) (*sheet.Sheet, error) {
	r.count++
	if r.later != nil && r.count > 1 {
		return r.later, nil
	}
	return r.first, nil
}

func (a *advising) saveAfterFirstRead(saved *sheet.Sheet) {
	a.reads.later, a.reads.count = saved, 0
}

func (a *advising) advise(client llm.Client, request string) (assistant.Advised, error) {
	advisor := assistant.NewAdvisor(client, a.sheets, a.search, a.corpus.Passages)
	return advisor.Advise(context.Background(), assistant.AdviseCommand{
		UserID: advisedOwner, SheetID: advisedSheet, Locale: "en", Request: request,
		OnStep: func(step assistant.Step) { a.steps = append(a.steps, step) },
	})
}

func (a *advising) plan(picks levelup.Picks) levelup.Plan {
	a.t.Helper()
	plan, err := levelup.For(levelup.TemplateID, a.stored.Data, picks)
	require.NoError(a.t, err)
	return plan
}

type choiceAnswer struct {
	ChoiceID  string             `json:"choice_id"`
	Suggested []string           `json:"suggested"`
	Options   []assistant.Reason `json:"options"`
}

func suggest(choices []levelup.Choice) []choiceAnswer {
	answers := []choiceAnswer{}
	used := map[string]bool{}
	for _, choice := range choices {
		suggested := []string{}
		if slices.ContainsFunc(choice.Options, func(o levelup.Option) bool { return o.ID == improvement }) {
			suggested = append(suggested, improvement)
		}
		for i := 0; len(suggested) < choice.Count; i++ {
			id := choice.Options[i%len(choice.Options)].ID
			if used[id] && i < len(choice.Options) {
				continue
			}
			suggested = append(suggested, id)
		}
		for _, id := range suggested {
			used[id] = true
		}
		reasons := []assistant.Reason{}
		for _, id := range slices.Compact(slices.Clone(suggested)) {
			reasons = append(reasons, assistant.Reason{OptionID: id, Text: "It fits."})
		}
		answers = append(answers, choiceAnswer{ChoiceID: choice.ID, Suggested: suggested, Options: reasons})
	}
	return answers
}

func picksOf(answers []choiceAnswer) levelup.Picks {
	picks := levelup.Picks{}
	for _, answer := range answers {
		picks[answer.ChoiceID] = answer.Suggested
	}
	return picks
}

func (a *advising) rounds() ([]choiceAnswer, []choiceAnswer) {
	a.t.Helper()
	first := suggest(a.plan(nil).Choices)
	var opened []levelup.Choice
	for _, choice := range a.plan(picksOf(first)).Choices {
		if !slices.ContainsFunc(first, func(c choiceAnswer) bool { return c.ChoiceID == choice.ID }) {
			opened = append(opened, choice)
		}
	}
	return first, suggest(opened)
}

func (a *advising) cleric() (*advising, []choiceAnswer, []choiceAnswer) {
	first, second := a.rounds()
	require.NotEmpty(a.t, second, "the feat opens the ability increase")
	return a, first, second
}

func answer(t *testing.T, choices []choiceAnswer) fake.Step {
	t.Helper()
	cost := 0.001
	output, err := json.Marshal(map[string]any{"choices": choices})
	require.NoError(t, err)
	return fake.Step{Response: llm.Response{
		Output: output, FinishReason: "stop",
		Usage: llm.Usage{PromptTokens: 100, CompletionTokens: 20, TotalTokens: 120, CostUSD: &cost},
	}}
}

func calls(names ...string) fake.Step {
	cost := 0.001
	response := llm.Response{FinishReason: "tool_calls", Usage: llm.Usage{TotalTokens: 10, CostUSD: &cost}}
	for i, name := range names {
		arguments := json.RawMessage(`{"picks":{}}`)
		if name == levelup.ToolSearchRules {
			arguments = json.RawMessage(`{"question":"healing spell"}`)
		}
		response.ToolCalls = append(response.ToolCalls, llm.ToolCall{ID: fmt.Sprintf("call_%d", i), Name: name, Arguments: arguments})
	}
	return fake.Step{Response: response}
}

func choiceNamed(t *testing.T, advice []assistant.Advice, id string) assistant.Advice {
	t.Helper()
	at := slices.IndexFunc(advice, func(a assistant.Advice) bool { return a.ChoiceID == id })
	require.GreaterOrEqual(t, at, 0, id)
	return advice[at]
}

func TestAdvisor_Advise(t *testing.T) {
	t.Run("Happy path: tools run, the opened choices are asked next and the result reads back whole", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, map[string]any{"identity.subclass": "Life Domain"}).cleric()
		client := fake.New(
			calls(levelup.ToolPlan, levelup.ToolSearchRules, levelup.ToolSimulate, levelup.ToolValidate),
			answer(t, first),
			answer(t, second),
		)

		advised, err := a.advise(client, "I want to protect my allies")

		require.NoError(t, err)
		assert.Equal(t, "Cleric", advised.Result.Class)
		assert.Equal(t, 3, advised.Result.From)
		assert.Equal(t, 7, advised.SheetVersion)
		require.Len(t, advised.Result.Advice, len(first)+len(second))
		for _, given := range append(slices.Clone(first), second...) {
			assert.Equal(t, given.Suggested, choiceNamed(t, advised.Result.Advice, given.ChoiceID).Suggested)
		}
		assert.Equal(t, 3, advised.Spend.Calls)
		assert.Equal(t, 250, advised.Spend.TotalTokens)
		require.NotNil(t, advised.Spend.CostUSD)
		assert.InDelta(t, 0.003, *advised.Spend.CostUSD, 1e-9)
		assert.Equal(t, []assistant.Step{
			assistant.StepChoosing, assistant.StepSearchingRules, assistant.StepChoosing,
			assistant.StepChecking, assistant.StepChoosing, assistant.StepChecking,
		}, a.steps)

		requests := client.Requests()
		require.Len(t, requests, 3)
		assert.Len(t, requests[0].Tools, 4)
		assert.Len(t, requests[1].Tools, 4)
		assert.Empty(t, requests[2].Tools)
		assert.Contains(t, requests[0].System, "English")
		for _, request := range requests {
			assert.Equal(t, 3000, request.MaxTokens)
		}
		assert.Contains(t, requests[0].Messages[0].Content, "protect my allies")
		assert.Contains(t, requests[0].Messages[0].Content, `"subclass":"Life Domain"`)
		assert.Len(t, requests[1].Messages, 6)
		assert.Contains(t, requests[2].Messages[len(requests[2].Messages)-1].Content, second[0].ChoiceID)

		plan, kept, stale := assistant.Revalidate(a.stored, advised.Result)
		require.NotNil(t, plan)
		assert.False(t, stale)
		assert.ElementsMatch(t, advised.Result.Advice, kept)
	})

	t.Run("Happy path: reasons are asked in Brazilian Portuguese", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, map[string]any{"identity.subclass": "Life Domain"}).cleric()
		client := fake.New(answer(t, first), answer(t, second))
		advisor := assistant.NewAdvisor(client, a.sheets, a.search, a.corpus.Passages)

		_, err := advisor.Advise(context.Background(), assistant.AdviseCommand{UserID: advisedOwner, SheetID: advisedSheet, Locale: "pt-BR"})

		require.NoError(t, err)
		assert.Contains(t, client.Requests()[0].System, "Write reasons in Brazilian Portuguese.")
	})

	t.Run("Edge: a level with no choice calls no model", func(t *testing.T) {
		a := newAdvising(t, "Fighter", 1, nil)
		client := fake.New()

		advised, err := a.advise(client, "")

		require.NoError(t, err)
		assert.NotNil(t, advised.Result.Advice)
		assert.Empty(t, advised.Result.Advice)
		assert.Empty(t, client.Requests())
	})

	t.Run("Edge: a response without a cost leaves the total unknown", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, map[string]any{"identity.subclass": "Life Domain"}).cleric()
		unpriced := answer(t, first)
		unpriced.Response.Usage.CostUSD = nil

		advised, err := a.advise(fake.New(unpriced, answer(t, second)), "")

		require.NoError(t, err)
		assert.Nil(t, advised.Spend.CostUSD)
		assert.Equal(t, 240, advised.Spend.TotalTokens)
	})
}

func TestAdvisor_SendsNoSheetText(t *testing.T) {
	private := map[string]any{
		"identity.subclass": "Life Domain",
		"bio.notes":         marker + " notes",
		"bio.backstory":     marker + " backstory",
		"features.list.r00000000000000000000000000000001":   map[string]any{"name": marker + " pact", "source": marker, "text": marker},
		"spells.list.r00000000000000000000000000000002":     map[string]any{"name": marker + " spell", "level": 1, "notes": marker},
		"resources.list.r00000000000000000000000000000003":  map[string]any{"name": marker + " luck", "max": 3},
		"inventory.items.r00000000000000000000000000000004": map[string]any{"name": marker + " locket"},
	}

	typed := maps.Clone(private)
	typed["identity.subclass"], typed["identity.species"] = marker+" order", marker+" folk"

	for name, updates := range map[string]map[string]any{
		"Happy path: no request carries a name, a note, free text or a custom record": private,
		"Edge: a subclass and species typed by the player are not sent":               typed,
	} {
		t.Run(name, func(t *testing.T) {
			sendsNothingPrivate(t, updates)
		})
	}
}

func sendsNothingPrivate(t *testing.T, updates map[string]any) {
	t.Helper()
	a := newAdvising(t, "Cleric", 3, updates)
	a.stored.Name = marker + " hero"
	_, first, second := a.cleric()
	client := fake.New(
		calls(levelup.ToolPlan, levelup.ToolSimulate, levelup.ToolValidate, levelup.ToolSearchRules),
		answer(t, first),
		answer(t, second),
	)

	_, err := a.advise(client, "heal more")

	require.NoError(t, err)
	requests := client.Requests()
	require.Len(t, requests, 3)
	for _, request := range requests {
		sent, err := json.Marshal(request)
		require.NoError(t, err)
		assert.NotContains(t, strings.ToLower(string(sent)), marker)
		assert.NotContains(t, string(sent), advisedSheet)
		assert.NotContains(t, string(sent), advisedOwner)
	}
	results := requests[1].Messages[2:6]
	assert.Contains(t, results[0].Content, `"choices"`)
	assert.Contains(t, results[1].Content, `"values"`)
	assert.JSONEq(t, `{"error":"incomplete_plan"}`, results[2].Content)
	assert.Contains(t, results[3].Content, `"passages"`)
}

func TestAdvisor_Filters(t *testing.T) {
	t.Run("Error: illegal options and citations that are not about the option never reach the result", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, map[string]any{"identity.subclass": "Life Domain"}).cleric()
		choices := a.plan(nil).Choices
		at := slices.IndexFunc(choices, func(c levelup.Choice) bool { return c.ID == "cantrips" })
		require.GreaterOrEqual(t, at, 0)
		options := choices[at].Options
		require.GreaterOrEqual(t, len(options), 6)
		own := a.passages["spell/"+options[0].ID]
		require.NotEmpty(t, own)
		index := slices.IndexFunc(first, func(c choiceAnswer) bool { return c.ChoiceID == "cantrips" })
		first[index].Suggested = []string{options[0].ID}
		first[index].Options = []assistant.Reason{
			{OptionID: options[0].ID, Text: "  Strong\u200b\n pick. ", PassageID: own},
			{OptionID: "invented_spell", Text: "Not real."},
			{OptionID: "wish", Text: "Not at this level."},
			{OptionID: options[1].ID, Text: "Wrong passage.", PassageID: own},
			{OptionID: options[1].ID, Text: "Twice."},
			{OptionID: options[2].ID, Text: "Unknown passage.", PassageID: "spell/nothing"},
			{OptionID: options[3].ID, Text: "Like the Forgotten Realms."},
			{OptionID: options[4].ID, Text: "   "},
			{OptionID: options[3].ID, Text: strings.Repeat("→", 400)},
			{OptionID: options[5].ID, Text: "A fourth alternative."},
		}

		advised, err := a.advise(fake.New(answer(t, first), answer(t, second)), "")

		require.NoError(t, err)
		got := choiceNamed(t, advised.Result.Advice, "cantrips")
		assert.Equal(t, []assistant.Reason{
			{OptionID: options[0].ID, Text: "Strong pick.", PassageID: own},
			{OptionID: options[1].ID, Text: "Wrong passage."},
			{OptionID: options[2].ID, Text: "Unknown passage."},
			{OptionID: options[3].ID, Text: strings.Repeat("→", 300)},
		}, got.Options)
	})
}

func TestAdvisor_Repairs(t *testing.T) {
	life := map[string]any{"identity.subclass": "Life Domain"}
	edit := func(choices []choiceAnswer, change func(*choiceAnswer)) []choiceAnswer {
		out := slices.Clone(choices)
		change(&out[0])
		return out
	}
	broken := []struct {
		name string
		step func(t *testing.T, first []choiceAnswer) fake.Step
	}{
		{"Error: an illegal suggestion", func(t *testing.T, first []choiceAnswer) fake.Step {
			return answer(t, edit(first, func(c *choiceAnswer) { c.Suggested = []string{"invented"} }))
		}},
		{"Error: the wrong number of suggestions", func(t *testing.T, first []choiceAnswer) fake.Step {
			return answer(t, edit(first, func(c *choiceAnswer) { c.Suggested = nil }))
		}},
		{"Error: a suggestion with no reason", func(t *testing.T, first []choiceAnswer) fake.Step {
			return answer(t, edit(first, func(c *choiceAnswer) { c.Options = nil }))
		}},
		{"Error: a suggestion whose reason names product identity", func(t *testing.T, first []choiceAnswer) fake.Step {
			return answer(t, edit(first, func(c *choiceAnswer) {
				c.Options = []assistant.Reason{{OptionID: c.Suggested[0], Text: "Like the Forgotten Realms."}}
			}))
		}},
		{"Error: a choice left out", func(t *testing.T, first []choiceAnswer) fake.Step {
			return answer(t, first[1:])
		}},
		{"Error: a field outside the schema", func(t *testing.T, _ []choiceAnswer) fake.Step {
			return fake.Step{Response: llm.Response{Output: json.RawMessage(`{"choices":[],"note":"x"}`)}}
		}},
		{"Error: output the provider rejects", func(t *testing.T, _ []choiceAnswer) fake.Step {
			return fake.Step{Err: fmt.Errorf("%w: output is not valid JSON", llm.ErrInvalidOutput)}
		}},
	}
	for _, tc := range broken {
		t.Run(tc.name+" is repaired once", func(t *testing.T) {
			a, first, second := newAdvising(t, "Cleric", 3, life).cleric()
			client := fake.New(tc.step(t, first), answer(t, first), answer(t, second))

			advised, err := a.advise(client, "")

			require.NoError(t, err)
			assert.Len(t, advised.Result.Advice, len(first)+len(second))
			requests := client.Requests()
			require.Len(t, requests, 3)
			assert.True(t, strings.HasPrefix(requests[1].Messages[len(requests[1].Messages)-1].Content, assistant.RepairPrefix))
		})

		t.Run(tc.name+" twice fails the job", func(t *testing.T) {
			a, first, _ := newAdvising(t, "Cleric", 3, life).cleric()
			client := fake.New(tc.step(t, first), tc.step(t, first), answer(t, first))

			advised, err := a.advise(client, "")

			require.ErrorIs(t, err, assistant.ErrAdviceRejected)
			require.ErrorIs(t, err, llm.ErrPermanent)
			assert.Equal(t, 2, advised.Spend.Calls)
			assert.Len(t, client.Requests(), 2)
		})
	}
}

func TestAdvisor_Budget(t *testing.T) {
	life := map[string]any{"identity.subclass": "Life Domain"}
	search := calls(levelup.ToolSearchRules)

	t.Run("Edge: opened choices are left without reasons when no call is left", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, life).cleric()
		client := fake.New(search, search, answer(t, first[1:]), answer(t, first), answer(t, second))

		advised, err := a.advise(client, "")

		require.NoError(t, err)
		assert.Len(t, advised.Result.Advice, len(first))
		assert.Len(t, client.Requests(), assistant.MaxProviderCalls)
	})

	t.Run("Edge: opened choices are not asked when no call would be left to repair them", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, life).cleric()
		client := fake.New(search, search, answer(t, first), answer(t, second))

		advised, err := a.advise(client, "")

		require.NoError(t, err)
		assert.Len(t, advised.Result.Advice, len(first))
		assert.Len(t, client.Requests(), 3)
	})

	t.Run("Happy path: a refused answer for the opened choices is repaired", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, life).cleric()
		client := fake.New(answer(t, first), answer(t, first[:1]), answer(t, second))

		advised, err := a.advise(client, "")

		require.NoError(t, err)
		assert.Len(t, advised.Result.Advice, len(first)+len(second))
	})

	refusedAfterRepair := map[string]func(refused, first, opened fake.Step) []fake.Step{
		"Error: the repair went to the first answer": func(refused, first, opened fake.Step) []fake.Step {
			return []fake.Step{refused, first, opened}
		},
		"Error: the repair went to the opened choices": func(refused, first, _ fake.Step) []fake.Step {
			return []fake.Step{first, refused, refused}
		},
		"Error: tool calls and the repair came before the opened choices": func(refused, first, opened fake.Step) []fake.Step {
			return []fake.Step{search, refused, first, opened}
		},
	}
	for name, script := range refusedAfterRepair {
		t.Run(name, func(t *testing.T) {
			a, first, _ := newAdvising(t, "Cleric", 3, life).cleric()
			wrong := fake.Step{Response: llm.Response{Output: json.RawMessage(`{}`)}}
			steps := script(wrong, answer(t, first), wrong)
			client := fake.New(steps...)

			_, err := a.advise(client, "")

			require.ErrorIs(t, err, assistant.ErrAdviceRejected)
			assert.Len(t, client.Requests(), len(steps))
		})
	}

	t.Run("Happy path: a choice whose count grows with the picks is asked again", func(t *testing.T) {
		a := newAdvising(t, "Wizard", 4, map[string]any{
			"identity.subclass":                             "Evoker",
			"spells.list.r00000000000000000000000000000001": map[string]any{"name": "Magic Missile", "level": 1},
		})
		first, _ := a.rounds()
		at := slices.IndexFunc(first, func(c choiceAnswer) bool { return c.ChoiceID == "prepared_spells" })
		require.GreaterOrEqual(t, at, 0)
		require.Len(t, first[at].Suggested, 1)
		var grown []levelup.Choice
		var opened []levelup.Choice
		for _, choice := range a.plan(picksOf(first)).Choices {
			index := slices.IndexFunc(first, func(c choiceAnswer) bool { return c.ChoiceID == choice.ID })
			switch {
			case index < 0:
				opened = append(opened, choice)
			case len(first[index].Suggested) < choice.Count:
				grown = append(grown, choice)
			}
		}
		require.Len(t, grown, 1)
		second := suggest(append(grown, opened...))

		advised, err := a.advise(fake.New(answer(t, first), answer(t, second)), "")

		require.NoError(t, err)
		assert.Len(t, choiceNamed(t, advised.Result.Advice, "prepared_spells").Suggested, 2)
	})

	t.Run("Error: tool calls cannot spend past the limit", func(t *testing.T) {
		a := newAdvising(t, "Cleric", 3, life)
		client := fake.New(search, search, search, search, search)

		_, err := a.advise(client, "")

		require.ErrorIs(t, err, assistant.ErrAdviceRejected)
		requests := client.Requests()
		require.Len(t, requests, assistant.MaxProviderCalls)
		assert.Empty(t, requests[2].Tools)
		assert.Empty(t, requests[3].Tools)
	})

	t.Run("Edge: a ninth tool call in one job runs nothing", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, life).cleric()
		names := slices.Repeat([]string{levelup.ToolPlan}, 9)
		client := fake.New(calls(names...), answer(t, first), answer(t, second))

		_, err := a.advise(client, "")

		require.NoError(t, err)
		sent := client.Requests()[1].Messages
		assert.NotContains(t, sent[len(sent)-2].Content, "error")
		assert.JSONEq(t, `{"error":"tool_budget_exhausted"}`, sent[len(sent)-1].Content)
	})
}

func TestAdvisor_Errors(t *testing.T) {
	t.Run("Error: a provider failure is returned with what was spent", func(t *testing.T) {
		a := newAdvising(t, "Cleric", 3, map[string]any{"identity.subclass": "Life Domain"})
		client := fake.New(calls(levelup.ToolPlan), fake.Step{Err: llm.ErrTransient})

		advised, err := a.advise(client, "")

		require.ErrorIs(t, err, llm.ErrTransient)
		assert.Equal(t, 2, advised.Spend.Calls)
		assert.Equal(t, 10, advised.Spend.TotalTokens)
		require.NotNil(t, advised.Spend.CostUSD)
	})

	t.Run("Edge: output the provider rejects has an unknown cost", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, map[string]any{"identity.subclass": "Life Domain"}).cleric()
		rejected := fake.Step{Err: llm.ErrInvalidOutput}

		advised, err := a.advise(fake.New(rejected, answer(t, first), answer(t, second)), "")

		require.NoError(t, err)
		assert.Nil(t, advised.Spend.CostUSD)
	})

	t.Run("Edge: a sheet saved during the job gives no simulated numbers", func(t *testing.T) {
		a, first, second := newAdvising(t, "Cleric", 3, map[string]any{"identity.subclass": "Life Domain"}).cleric()
		client := fake.New(calls(levelup.ToolSimulate), answer(t, first), answer(t, second))
		saved := *a.stored
		saved.Version++
		a.saveAfterFirstRead(&saved)

		advised, err := a.advise(client, "")

		require.NoError(t, err)
		assert.Equal(t, 7, advised.SheetVersion)
		assert.JSONEq(t, `{"error":"unavailable"}`, client.Requests()[1].Messages[2].Content)
	})

	t.Run("Error: a sheet that cannot level up is refused before any call", func(t *testing.T) {
		a := newAdvising(t, "Cleric", 20, nil)
		client := fake.New()

		_, err := a.advise(client, "")

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
		assert.Empty(t, client.Requests())
	})

	t.Run("Error: another player's sheet is not found", func(t *testing.T) {
		a := newAdvising(t, "Cleric", 3, nil)
		a.stored.OwnerID = "01900000-0000-7000-8000-0000000000bb"
		client := fake.New()

		_, err := a.advise(client, "")

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeNotFound, appErr.Code)
		assert.Empty(t, client.Requests())
	})
}
