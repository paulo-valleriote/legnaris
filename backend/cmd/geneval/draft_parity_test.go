package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/plan"
)

func TestDraftCharacterMatchesWorkerLoop(t *testing.T) {
	tmpl, dag, err := loadTemplate("fifth_character_v1")
	require.NoError(t, err)
	const concept = "a veteran city guard"
	const seed = int64(7)
	partial := `{"name":"Probe","species":"Human","order":["strength","dexterity","constitution","intelligence","wisdom","charisma"],"build":{"class":"Fighter"}}`
	cases := []struct {
		name      string
		outputs   []string
		wantCalls int
		wantErr   bool
	}{
		{name: "Happy path: a build with missing choices is corrected on the first call", outputs: []string{partial}, wantCalls: 1},
		{name: "Edge: a non-JSON reply is repaired, then the corrected build is delivered", outputs: []string{"not json", partial}, wantCalls: 2},
		{name: "Error: three invalid replies reject the generation within the budget", outputs: []string{"not json", "not json", "not json"}, wantCalls: 3, wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			ledgerPath := filepath.Join(t.TempDir(), "ledger.jsonl")
			tracePath := filepath.Join(t.TempDir(), "trace.jsonl")
			evalClient := &fakeClient{results: scriptedResults(testCase.outputs)}
			values, evalErr := draftCharacter(context.Background(), evalClient, tmpl, dag, concept, seed, ledgerPath, "v1", "probe/model", 1.0, tracePath, "abc123", evalMode{})

			selection := generation.ReadSelection(concept, 0)
			selection.Seed = seed
			schema, err := generation.CharacterBuildSchema(selection)
			require.NoError(t, err)
			workerCalls := 0
			draft, workerErr := generation.DraftCharacter(context.Background(), generation.CharacterInput{
				Concept:   concept,
				Selection: selection,
				System:    generation.CharacterBuildPrompt(selection),
				Schema:    schema,
				Template:  tmpl,
				DAG:       dag,
				Call:      scriptedProviderCall(testCase.outputs, &workerCalls),
				Budget:    generation.NewCallBudget(),
			})

			assert.Len(t, evalClient.requests, testCase.wantCalls, "eval provider calls")
			assert.Equal(t, testCase.wantCalls, workerCalls, "worker provider calls")
			if testCase.wantErr {
				require.Error(t, evalErr)
				require.Error(t, workerErr)
				require.ErrorIs(t, workerErr, generation.ErrInvalidOutput)
				return
			}
			require.NoError(t, evalErr)
			require.NoError(t, workerErr)
			assert.Equal(t, draft.Values, values)
		})
	}
}

func scriptedResults(outputs []string) []fakeResult {
	results := make([]fakeResult, 0, len(outputs))
	for _, output := range outputs {
		results = append(results, fakeResult{resp: llm.Response{Output: []byte(output), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}})
	}
	return results
}

func scriptedProviderCall(outputs []string, calls *int) generation.ProviderCall {
	return func(_ context.Context, _ int, _ llm.Request, budget *generation.CallBudget) (llm.Response, error) {
		budget.Spend()
		index := *calls
		*calls++
		if index >= len(outputs) {
			return llm.Response{}, errors.New("unexpected provider call")
		}
		return llm.Response{Output: []byte(outputs[index]), Model: "probe/model"}, nil
	}
}

func TestDraftSheetSpendsTheSharedBudget(t *testing.T) {
	tmpl, dag, err := loadTemplate("fifth_stat_block_v1")
	require.NoError(t, err)
	transient := fakeResult{
		resp: llm.Response{Usage: llm.Usage{CostUSD: ptrFloat(0.001)}},
		err:  fmt.Errorf("%w: upstream hiccup", llm.ErrTransient),
	}
	for _, kind := range []plan.SheetKind{plan.KindNPC, plan.KindEnemy} {
		rawSchema, err := generation.OutputSchema(tmpl, kind)
		require.NoError(t, err)
		var schema map[string]any
		require.NoError(t, json.Unmarshal(rawSchema, &schema))
		object, err := json.Marshal(sampleObject(t, schema))
		require.NoError(t, err)
		valid := string(object)
		cases := []struct {
			name      string
			results   []fakeResult
			wantCalls int
			wantErr   bool
		}{
			{name: "Happy path: a valid sheet is delivered on the first call", results: []fakeResult{{resp: llm.Response{Output: []byte(valid), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}}}, wantCalls: 1},
			{name: "Edge: a rejected reply is repaired on the second call", results: []fakeResult{
				{resp: llm.Response{Output: []byte("not json"), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}},
				{resp: llm.Response{Output: []byte(valid), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}},
			}, wantCalls: 2},
			{name: "Error: a transient retry and two rejected replies stop at three calls", results: []fakeResult{
				transient,
				{resp: llm.Response{Output: []byte("not json"), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}},
				{resp: llm.Response{Output: []byte("not json"), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}},
				{resp: llm.Response{Output: []byte(valid), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}},
			}, wantCalls: 3, wantErr: true},
		}
		for _, testCase := range cases {
			t.Run(string(kind)+" "+testCase.name, func(t *testing.T) {
				client := &fakeClient{results: testCase.results}
				values, err := draft(context.Background(), client, tmpl, dag, kind, "a veteran with a longsword", 7, nil, "",
					filepath.Join(t.TempDir(), "ledger.jsonl"), "v1", "probe/model", 1.0, filepath.Join(t.TempDir(), "trace.jsonl"), "abc123", evalMode{})
				assert.Len(t, client.requests, testCase.wantCalls, "provider calls")
				if testCase.wantErr {
					require.Error(t, err)
					assert.Contains(t, err.Error(), "output rejected after 3 attempts")
					return
				}
				require.NoError(t, err)
				assert.NotEmpty(t, values)
			})
		}
	}
}

func TestDraftStopsSpendingWhenTheTraceCannotBeWritten(t *testing.T) {
	tmpl, dag, err := loadTemplate("fifth_character_v1")
	require.NoError(t, err)
	client := &fakeClient{results: scriptedResults([]string{"not json", "not json", "not json"})}
	blocked := filepath.Join(t.TempDir(), "missing", "trace.jsonl")
	_, err = draftCharacter(context.Background(), client, tmpl, dag, "a veteran city guard", 7,
		filepath.Join(t.TempDir(), "ledger.jsonl"), "v1", "probe/model", 1.0, blocked, "abc123", evalMode{})
	require.Error(t, err)
	assert.Len(t, client.requests, 1, "a trace write failure must stop the generation before the next provider call")
}
