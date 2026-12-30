package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/llm"
)

func TestDraftCharacterOffersTheWorkerTools(t *testing.T) {
	tmpl, dag, err := loadTemplate("fifth_character_v1")
	require.NoError(t, err)
	const concept = "a veteran city guard"
	const build = `{"name":"Probe","species":"Human","order":["strength","dexterity","constitution","intelligence","wisdom","charisma"],"build":{"class":"Fighter"}}`
	lookup := llm.Response{Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}, ToolCalls: []llm.ToolCall{
		{ID: "1", Name: generation.ToolLookupCatalog, Arguments: json.RawMessage(`{"classe":"Fighter"}`)},
		{ID: "2", Name: "cast_wish", Arguments: json.RawMessage(`{}`)},
	}}
	answer := llm.Response{Output: []byte(build), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}
	cases := []struct {
		name      string
		tools     bool
		responses []llm.Response
		statuses  []string
	}{
		{name: "Happy path: tools on, the eval sends what the worker sends and traces the round", tools: true, responses: []llm.Response{lookup, answer}, statuses: []string{traceStatusToolRound, traceStatusSuccess}},
		{name: "Edge: tools off, no tool is offered and the call budget is unchanged", responses: []llm.Response{answer}, statuses: []string{traceStatusSuccess}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			tracePath := filepath.Join(dir, "trace.jsonl")
			client := &fakeClient{}
			for _, resp := range testCase.responses {
				client.results = append(client.results, fakeResult{resp: resp})
			}
			_, err := draftCharacter(context.Background(), client, tmpl, dag, concept, 7, filepath.Join(dir, "ledger.jsonl"), "v1", "probe/model", 1.0, tracePath, "abc123", evalMode{tools: testCase.tools})
			require.NoError(t, err)

			selection := generation.ReadSelection(concept, 0)
			selection.Seed = 7
			schema, err := generation.CharacterBuildSchema(selection)
			require.NoError(t, err)
			system, tools, err := generation.OfferCharacterTools(testCase.tools, generation.CharacterBuildPrompt(selection), selection, tmpl, dag, nil)
			require.NoError(t, err)
			var worker []llm.Request
			_, err = generation.DraftCharacter(context.Background(), generation.CharacterInput{
				Concept: concept, Selection: selection, System: system, Schema: schema, Template: tmpl, DAG: dag,
				Tools: tools, Budget: generation.NewCharacterBudget(testCase.tools),
				Call: func(_ context.Context, _ int, req llm.Request, budget *generation.CallBudget) (llm.Response, error) {
					budget.Spend()
					worker = append(worker, req)
					return testCase.responses[len(worker)-1], nil
				},
			})
			require.NoError(t, err)

			assert.Equal(t, worker, client.requests)
			if testCase.tools {
				assert.Len(t, client.requests[0].Tools, 2)
			} else {
				assert.Nil(t, client.requests[0].Tools)
				assert.Equal(t, generation.CharacterBuildPrompt(selection), client.requests[0].System)
			}
			entries := readTrace(t, tracePath)
			require.Len(t, entries, len(testCase.statuses))
			for i, status := range testCase.statuses {
				assert.Equal(t, status, entries[i].Status)
			}
			if testCase.tools {
				assert.Equal(t, []string{generation.ToolLookupCatalog, "cast_wish:" + generation.ToolErrUnknownTool}, entries[0].ToolCalls)
				assert.Empty(t, entries[1].ToolCalls)
				summary, err := summarizeTraces([]string{tracePath})
				require.NoError(t, err)
				assert.Equal(t, 1, summary["character"].Cases, "a tool round is not a second generation")
				assert.Equal(t, 2, summary["character"].Calls)
			}
		})
	}
}

func TestRunUnknownCostIsAcceptedOnlyForALocalModel(t *testing.T) {
	cases := []struct {
		name    string
		baseURL string
		model   string
		local   bool
	}{
		{name: "Happy path: the local alias on localhost", baseURL: "http://localhost:11434/v1", model: localModelAlias, local: true},
		{name: "Happy path: the local alias on an IPv6 loopback", baseURL: "http://[::1]:11434/v1", model: localModelAlias, local: true},
		{name: "Edge: another model on loopback may be a paid proxy", baseURL: "http://127.0.0.1:4000/v1", model: "probe/model"},
		{name: "Edge: the local alias on a remote host", baseURL: "https://openrouter.ai/api/v1", model: localModelAlias},
		{name: "Edge: a host that only starts with localhost", baseURL: "http://localhost.example.com/v1", model: localModelAlias},
		{name: "Edge: no base URL means the paid default", model: localModelAlias},
		{name: "Error: an unreadable base URL", baseURL: "://", model: localModelAlias},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			values := baseEnv(t)
			values["LLM_BASE_URL"] = testCase.baseURL
			values["LLM_MODEL"] = testCase.model
			response := draftResponse(t, nil)
			client := &fakeClient{results: []fakeResult{{resp: response}, {resp: response}}}

			code, _, stderr := runWithClient(t, values, client, "a veteran city guard")

			if testCase.local {
				require.Equal(t, 0, code, stderr)
				second, _, secondErr := runWithClient(t, values, client, "a veteran city guard")
				require.Equal(t, 0, second, secondErr)
				ledger := readLedger(t, values["EVAL_COST_LEDGER"])
				require.Len(t, ledger, 2)
				assert.False(t, ledger[0].Known)
				return
			}
			require.Equal(t, 1, code)
			assert.Contains(t, stderr, "cost is unknown")
		})
	}
}

func TestRunLocalCharacterBuildAcceptsAnUnknownCost(t *testing.T) {
	t.Run("Edge: the build path with tools makes two calls without a cost", func(t *testing.T) {
		values := baseEnv(t)
		values["LLM_BASE_URL"] = "http://localhost:11434/v1"
		values["LLM_MODEL"] = localModelAlias
		values["EVAL_CHARACTER_BUILD"] = "1"
		values["EVAL_GENERATION_TOOLS"] = "1"
		client := &fakeClient{results: []fakeResult{
			{resp: llm.Response{ToolCalls: []llm.ToolCall{{ID: "1", Name: generation.ToolLookupCatalog, Arguments: json.RawMessage(`{"classe":"Fighter"}`)}}}},
			{resp: llm.Response{Output: []byte(`{"name":"Probe","species":"Human","order":["strength","dexterity","constitution","intelligence","wisdom","charisma"],"build":{"class":"Fighter"}}`)}},
		}}

		code, _, stderr := runWithClient(t, values, client, "a veteran city guard")

		require.Equal(t, 0, code, stderr)
		assert.Len(t, readLedger(t, values["EVAL_COST_LEDGER"]), 2)
	})
}

func TestRunInfoMarksToolsAndLocalModel(t *testing.T) {
	cases := []struct {
		name  string
		kind  string
		build string
		tools bool
	}{
		{name: "Happy path: tools on for the character build", kind: "character", build: "1", tools: true},
		{name: "Edge: the legacy character path has no tools", kind: "character"},
		{name: "Edge: the stat block has no tools", kind: "npc", build: "1"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			values := map[string]string{"EVAL_GENERATION_TOOLS": "1", "EVAL_CHARACTER_BUILD": testCase.build, "LLM_BASE_URL": "http://localhost:11434/v1", "LLM_MODEL": localModelAlias}
			template := "fifth_character_v1"
			if testCase.kind == "npc" {
				template = "fifth_stat_block_v1"
			}

			code, stdout, stderr := runWithClient(t, values, &fakeClient{}, "-info", "--template", template, "--kind", testCase.kind)

			require.Equal(t, 0, code, stderr)
			var info evalInfo
			require.NoError(t, json.Unmarshal([]byte(stdout), &info))
			assert.Equal(t, testCase.tools, info.Tools)
			assert.True(t, info.LocalModel)
			assert.Equal(t, testCase.tools, info.PromptVersion == generation.ToolsPromptVersion(generation.CharacterBuildPromptVersion(template), true))
		})
	}
}

func readTrace(t *testing.T, path string) []traceEntry {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var entries []traceEntry
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var entry traceEntry
		require.NoError(t, json.Unmarshal([]byte(line), &entry))
		entries = append(entries, entry)
	}
	return entries
}

func TestDraftCharacterCallBudgetFollowsTheTools(t *testing.T) {
	tmpl, dag, err := loadTemplate("fifth_character_v1")
	require.NoError(t, err)
	usage := llm.Usage{CostUSD: ptrFloat(0.001)}
	round := fakeResult{resp: llm.Response{Usage: usage, ToolCalls: []llm.ToolCall{{ID: "1", Name: generation.ToolLookupCatalog, Arguments: json.RawMessage(`{"classe":"Fighter"}`)}}}}
	invalid := fakeResult{resp: llm.Response{Output: []byte("not json"), Usage: usage}}
	transient := fakeResult{resp: llm.Response{Usage: usage}, err: llm.ErrTransient}
	cases := []struct {
		name      string
		tools     bool
		results   []fakeResult
		wantCalls int
	}{
		{name: "Edge: tools on, two rounds and two repairs use five calls", tools: true, results: []fakeResult{round, round, invalid, invalid, invalid, invalid}, wantCalls: 5},
		{name: "Edge: tools off, a transient retry and the repairs stop at three calls", results: []fakeResult{transient, invalid, invalid, invalid}, wantCalls: 3},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			client := &fakeClient{results: testCase.results}
			_, err := draftCharacter(context.Background(), client, tmpl, dag, "a veteran city guard", 7, filepath.Join(dir, "ledger.jsonl"), "v1", "probe/model", 1.0, filepath.Join(dir, "trace.jsonl"), "abc123", evalMode{tools: testCase.tools})
			require.ErrorIs(t, err, generation.ErrInvalidOutput)
			assert.Len(t, client.requests, testCase.wantCalls)
		})
	}
}

func TestGenerateWithRetryRetriesALocalTransientError(t *testing.T) {
	t.Run("Edge: an empty completion without a cost is retried for a local model", func(t *testing.T) {
		client := &fakeClient{results: []fakeResult{{err: llm.ErrTransient}, {resp: llm.Response{Output: []byte("{}")}}}}
		entry := traceEntry{}
		_, err := generateWithRetry(context.Background(), client, llm.Request{}, filepath.Join(t.TempDir(), "cost.jsonl"), "v1", localModelAlias, 1.0, "", true, 0, &entry, generation.NewCallBudget())
		require.NoError(t, err)
		assert.Len(t, client.requests, 2)
	})
}

func TestTraceSummaryKeepsAnInterruptedToolRunApart(t *testing.T) {
	t.Run("Edge: a run killed after a tool round does not absorb the next concept", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "trace.jsonl")
		require.NoError(t, recordTrace(path, traceEntry{Kind: "character", Concept: "first", Attempt: 1, Status: traceStatusToolRound}))
		require.NoError(t, recordTrace(path, traceEntry{Kind: "character", Concept: "second", Attempt: 1, Status: traceStatusSuccess, FinishReason: "stop"}))

		summary, err := summarizeTraces([]string{path})

		require.NoError(t, err)
		assert.Equal(t, 2, summary["character"].Cases)
		assert.Equal(t, 1, summary["character"].MaxCalls)
	})
}
