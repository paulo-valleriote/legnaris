package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/llm/openrouter"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeResult struct {
	resp llm.Response
	err  error
}

type fakeClient struct {
	results  []fakeResult
	requests []llm.Request
}

func (f *fakeClient) Generate(_ context.Context, req llm.Request) (llm.Response, error) {
	f.requests = append(f.requests, req)
	if len(f.results) == 0 {
		return llm.Response{}, errors.New("unexpected provider call")
	}
	result := f.results[0]
	f.results = f.results[1:]
	return result.resp, result.err
}

func getenv(values map[string]string) func(string) string {
	return func(key string) string {
		return values[key]
	}
}

func runWithClient(t *testing.T, values map[string]string, client llm.Client, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, getenv(values), &stdout, &stderr, func(openrouter.Config) (llm.Client, error) {
		return client, nil
	})
	return code, stdout.String(), stderr.String()
}

func baseEnv(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"LLM_API_KEY":       "test-key",
		"EVAL_COST_LEDGER":  filepath.Join(t.TempDir(), "cost.jsonl"),
		"EVAL_MAX_COST_USD": "1.00",
	}
}

func sampleObject(t *testing.T, schema map[string]any) map[string]any {
	t.Helper()
	props, ok := schema["properties"].(map[string]any)
	require.True(t, ok)
	object := make(map[string]any, len(props))
	for name, raw := range props {
		prop, ok := raw.(map[string]any)
		require.True(t, ok)
		object[name] = sampleValue(t, prop)
	}
	return object
}

func sampleValue(t *testing.T, prop map[string]any) any {
	t.Helper()
	switch prop["type"] {
	case "object":
		return sampleObject(t, prop)
	case "array":
		return []any{}
	case "string":
		if enum, ok := prop["enum"].([]any); ok && len(enum) > 0 {
			return enum[0]
		}
		return "Sample"
	case "number":
		if enum, ok := prop["enum"].([]any); ok && len(enum) > 0 {
			return enum[0]
		}
		if minimum, ok := prop["minimum"].(float64); ok {
			return minimum
		}
		return float64(0)
	case "boolean":
		return false
	default:
		require.FailNow(t, "unsupported schema type", "%v", prop["type"])
		return nil
	}
}

func validDraftObject(t *testing.T) map[string]any {
	t.Helper()
	tmpl, dag, err := loadDefaultTemplate()
	require.NoError(t, err)
	raw, err := generation.OutputSchema(tmpl, defaultEvalKind)
	require.NoError(t, err)
	var schema map[string]any
	require.NoError(t, json.Unmarshal(raw, &schema))

	object := sampleObject(t, schema)
	identity, ok := object["identity"].(map[string]any)
	require.True(t, ok)
	identity["name"] = "Probe"
	identity["class"] = "Fighter"
	identity["subclass"] = ""
	identity["species"] = "Human"
	identity["background"] = "Soldier"
	identity["level"] = float64(1)

	abilities, ok := object["abilities"].(map[string]any)
	require.True(t, ok)
	for _, ability := range []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"} {
		group, ok := abilities[ability].(map[string]any)
		require.True(t, ok)
		group["score"] = float64(10)
	}

	saves, ok := object["saves"].(map[string]any)
	require.True(t, ok)
	for _, ability := range []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"} {
		group, ok := saves[ability].(map[string]any)
		require.True(t, ok)
		group["prof"] = float64(0)
	}
	saves["strength"].(map[string]any)["prof"] = float64(1)
	saves["constitution"].(map[string]any)["prof"] = float64(1)

	rawObject, err := json.Marshal(object)
	require.NoError(t, err)
	parsed, err := generation.ParseOutput(rawObject)
	require.NoError(t, err)
	expanded, err := generation.Expand(tmpl, defaultEvalKind, parsed)
	require.NoError(t, err)
	_, err = generation.Assemble(tmpl, dag, defaultEvalKind, expanded)
	require.NoError(t, err)
	return object
}

func draftResponse(t *testing.T, cost *float64) llm.Response {
	t.Helper()
	object := validDraftObject(t)
	raw, err := json.Marshal(object)
	require.NoError(t, err)
	return llm.Response{Output: raw, Model: "probe/model", Usage: llm.Usage{CostUSD: cost}}
}

func ptrFloat(value float64) *float64 {
	return &value
}

func readLedger(t *testing.T, path string) []costEntry {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	entries := make([]costEntry, 0)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var entry costEntry
		require.NoError(t, json.Unmarshal([]byte(line), &entry))
		entries = append(entries, entry)
	}
	return entries
}

func TestRunInfo(t *testing.T) {
	t.Run("Happy path: info prints the prompt version without a provider call", func(t *testing.T) {
		called := false
		var stdout, stderr bytes.Buffer
		code := run([]string{"-info"}, getenv(map[string]string{}), &stdout, &stderr, func(openrouter.Config) (llm.Client, error) {
			called = true
			return nil, errors.New("should not be called")
		})

		require.Zero(t, code, stderr.String())
		require.False(t, called)
		var info evalInfo
		require.NoError(t, json.Unmarshal(stdout.Bytes(), &info))
		assert.Equal(t, "fifth_character_v1", info.TemplateID)
		assert.Equal(t, "character", info.Kind)
		assert.Equal(t, openrouter.DefaultModel, info.Model)
		assert.True(t, strings.HasPrefix(info.PromptVersion, "v1+"))
		assert.Len(t, info.PromptVersion, len("v1+")+12)
		assert.Equal(t, catalog.Version, info.CatalogVersion)
	})
	t.Run("Happy path: the character build path reports its stable suite version", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-info"}, getenv(map[string]string{"EVAL_CHARACTER_BUILD": "1"}), &stdout, &stderr, func(openrouter.Config) (llm.Client, error) {
			return nil, errors.New("should not be called")
		})

		require.Zero(t, code, stderr.String())
		var info evalInfo
		require.NoError(t, json.Unmarshal(stdout.Bytes(), &info))
		assert.Equal(t, generation.CharacterBuildPromptVersion("fifth_character_v1"), info.PromptVersion)
	})
}

func TestRunInfoSelectsTemplateAndKind(t *testing.T) {
	t.Run("Happy path: the stat block template and npc kind are reported", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-info", "--template", "fifth_stat_block_v1", "--kind", "npc"}, getenv(map[string]string{}), &stdout, &stderr, func(openrouter.Config) (llm.Client, error) {
			return nil, errors.New("should not be called")
		})
		require.Zero(t, code, stderr.String())
		var info evalInfo
		require.NoError(t, json.Unmarshal(stdout.Bytes(), &info))
		assert.Equal(t, "fifth_stat_block_v1", info.TemplateID)
		assert.Equal(t, "npc", info.Kind)
	})
	t.Run("Error: a kind the template does not accept is refused", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-info", "--template", "fifth_character_v1", "--kind", "npc"}, getenv(map[string]string{}), &stdout, &stderr, func(openrouter.Config) (llm.Client, error) {
			return nil, errors.New("should not be called")
		})
		require.Equal(t, 1, code)
		assert.Contains(t, stderr.String(), "does not accept kind")
	})
	t.Run("Error: an unknown template is refused", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"-info", "--template", "missing_v1"}, getenv(map[string]string{}), &stdout, &stderr, func(openrouter.Config) (llm.Client, error) {
			return nil, errors.New("should not be called")
		})
		require.Equal(t, 1, code)
		assert.Contains(t, stderr.String(), "is not in the registry")
	})
}

func TestRunDraft(t *testing.T) {
	t.Run("Happy path: a valid output is printed and the cost is recorded", func(t *testing.T) {
		env := baseEnv(t)
		client := &fakeClient{results: []fakeResult{{resp: draftResponse(t, ptrFloat(0.0012))}}}
		code, stdout, stderr := runWithClient(t, env, client, "a veteran city guard")

		require.Zero(t, code, stderr)
		var values map[string]any
		require.NoError(t, json.Unmarshal([]byte(stdout), &values))
		identity, ok := values["identity"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "Probe", identity["name"])

		entries := readLedger(t, env["EVAL_COST_LEDGER"])
		require.Len(t, entries, 1)
		assert.True(t, entries[0].Known)
		require.NotNil(t, entries[0].CostUSD)
		assert.InDelta(t, 0.0012, *entries[0].CostUSD, 1e-9)
		assert.Equal(t, "probe/model", entries[0].Model)
		assert.NotEmpty(t, entries[0].PromptVersion)
		require.Len(t, client.requests, 1)
		require.NotNil(t, client.requests[0].Temperature)
		assert.InDelta(t, 1.0, *client.requests[0].Temperature, 1e-9)
	})

	t.Run("Edge: an invalid output is retried before the valid one", func(t *testing.T) {
		env := baseEnv(t)
		client := &fakeClient{results: []fakeResult{
			{resp: llm.Response{Output: []byte(`{"identity":{"name":"Only"}}`), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}},
			{resp: draftResponse(t, ptrFloat(0.002))},
		}}
		code, stdout, stderr := runWithClient(t, env, client, "a ranger")

		require.Zero(t, code, stderr)
		require.NotEmpty(t, stdout)
		require.Len(t, client.requests, 2)
		assert.Contains(t, client.requests[1].Prompt, "previous answer was rejected")
		require.Len(t, readLedger(t, env["EVAL_COST_LEDGER"]), 2)
	})

	t.Run("Error: a rejected output after every retry fails without printing a sheet", func(t *testing.T) {
		env := baseEnv(t)
		results := make([]fakeResult, generation.MaxSchemaRetries+1)
		for i := range results {
			results[i] = fakeResult{resp: llm.Response{Output: []byte(`{"identity":{"name":"Only"}}`), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}}
		}
		client := &fakeClient{results: results}
		code, stdout, stderr := runWithClient(t, env, client, "a rogue")

		require.NotZero(t, code)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "output rejected")
		require.Len(t, client.requests, generation.MaxSchemaRetries+1)
	})
}

func TestRunCostGuard(t *testing.T) {
	t.Run("Error: a response without cost blocks the eval", func(t *testing.T) {
		env := baseEnv(t)
		client := &fakeClient{results: []fakeResult{{resp: draftResponse(t, nil)}}}
		code, stdout, stderr := runWithClient(t, env, client, "a cleric")

		require.NotZero(t, code)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "cost is unknown")
		_, err := os.Stat(env["EVAL_COST_LEDGER"] + ".blocked")
		require.NoError(t, err)

		second := &fakeClient{results: []fakeResult{{resp: draftResponse(t, ptrFloat(0.01))}}}
		code, _, stderr = runWithClient(t, env, second, "a paladin")
		require.NotZero(t, code)
		assert.Contains(t, stderr, "eval aborted")
		assert.Empty(t, second.requests)
	})

	t.Run("Error: the cap stops the next call before it reaches the provider", func(t *testing.T) {
		env := baseEnv(t)
		require.NoError(t, os.WriteFile(env["EVAL_COST_LEDGER"], []byte(`{"model":"probe/model","known":true,"cost_usd":1.0}`+"\n"), 0o600))
		client := &fakeClient{results: []fakeResult{{resp: draftResponse(t, ptrFloat(0.01))}}}
		code, _, stderr := runWithClient(t, env, client, "a monk")

		require.NotZero(t, code)
		assert.Contains(t, stderr, "cost cap")
		assert.Empty(t, client.requests)
	})

	t.Run("Error: a non-finite cap is refused before the provider call", func(t *testing.T) {
		env := baseEnv(t)
		env["EVAL_MAX_COST_USD"] = "NaN"
		client := &fakeClient{results: []fakeResult{{resp: draftResponse(t, ptrFloat(0.01))}}}
		code, _, stderr := runWithClient(t, env, client, "a druid")

		require.NotZero(t, code)
		assert.Contains(t, stderr, "must be a positive number")
		assert.Empty(t, client.requests)
	})

	t.Run("Edge: a call that pushes the total over the cap blocks the eval", func(t *testing.T) {
		env := baseEnv(t)
		env["EVAL_MAX_COST_USD"] = "0.01"
		client := &fakeClient{results: []fakeResult{{resp: draftResponse(t, ptrFloat(0.02))}}}
		code, stdout, stderr := runWithClient(t, env, client, "a bard")

		require.NotZero(t, code)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "cost cap")
		_, err := os.Stat(env["EVAL_COST_LEDGER"] + ".blocked")
		require.NoError(t, err)
	})
}

func TestRunOpenRouterRoundTrip(t *testing.T) {
	t.Run("Happy path: the CLI reads usage.cost from the provider response", func(t *testing.T) {
		object := validDraftObject(t)
		rawObject, err := json.Marshal(object)
		require.NoError(t, err)
		quoted, err := json.Marshal(string(rawObject))
		require.NoError(t, err)

		var gotBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
			body := `{"choices":[{"message":{"role":"assistant","content":` + string(quoted) + `},"finish_reason":"stop"}],` +
				`"usage":{"prompt_tokens":11,"completion_tokens":7,"total_tokens":18,"cost":0.0012}}`
			_, _ = io.WriteString(w, body)
		}))
		t.Cleanup(srv.Close)

		env := baseEnv(t)
		env["LLM_BASE_URL"] = srv.URL + "/api/v1"
		var stdout, stderr bytes.Buffer
		code := run([]string{"a city guard"}, getenv(env), &stdout, &stderr, func(cfg openrouter.Config) (llm.Client, error) {
			return openrouter.New(cfg)
		})

		require.Zero(t, code, stderr.String())
		var values map[string]any
		require.NoError(t, json.Unmarshal(stdout.Bytes(), &values))
		assert.Contains(t, gotBody, "temperature")
		assert.InDelta(t, 1.0, gotBody["temperature"], 1e-9)
		entries := readLedger(t, env["EVAL_COST_LEDGER"])
		require.Len(t, entries, 1)
		require.NotNil(t, entries[0].CostUSD)
		assert.InDelta(t, 0.0012, *entries[0].CostUSD, 1e-9)
	})
}

func TestDataset(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	data, err := os.ReadFile(filepath.Join(root, "evals", "generation", "suites", "fifth_character_v1", "dataset.json"))
	require.NoError(t, err)
	var tests []struct {
		Description string            `json:"description"`
		Vars        map[string]string `json:"vars"`
		Metadata    struct {
			Category string         `json:"category"`
			Language string         `json:"language"`
			Expected map[string]any `json:"expected"`
		} `json:"metadata"`
	}
	require.NoError(t, json.Unmarshal(data, &tests))

	require.Len(t, tests, 79)
	seen := map[string]bool{}
	categories := map[string]int{}
	for _, test := range tests {
		require.NotEmpty(t, test.Description)
		require.NotEmpty(t, test.Vars["concept"])
		require.NotEmpty(t, test.Metadata.Category)
		require.NotEmpty(t, test.Metadata.Language)
		require.NotNil(t, test.Metadata.Expected)
		require.Contains(t, test.Metadata.Expected, "level")
		require.False(t, seen[test.Description], "duplicate description %q", test.Description)
		seen[test.Description] = true
		categories[test.Metadata.Category]++
	}
	assert.Equal(t, 79, categories["classic"]+categories["species"]+categories["background"]+categories["level"]+categories["multiclass"]+categories["nonsrd"]+categories["language"]+categories["edge"])
	assert.NotZero(t, categories["classic"])
	assert.NotZero(t, categories["edge"])
	assert.NotZero(t, categories["language"])
	assert.Len(t, categories, 8)
}

func TestHarnessConfig(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	t.Run("Happy path: the runner generates a config that checks JSON and coherence with one serial provider call", func(t *testing.T) {
		data, err := os.ReadFile(filepath.Join(root, "evals", "generation", "run.sh"))
		require.NoError(t, err)
		text := string(data)
		assert.Contains(t, text, "exec: $root/evals/generation/exec-provider.sh")
		assert.Contains(t, text, "value: file://$assertion_path")
		assert.Contains(t, text, "- type: is-json")
		assert.Contains(t, text, "maxConcurrency: 1")
		assert.Contains(t, text, "cache: false")
	})

	t.Run("Edge: the runner keeps the 90% gate and the 1.00 USD cap", func(t *testing.T) {
		data, err := os.ReadFile(filepath.Join(root, "evals", "generation", "run.sh"))
		require.NoError(t, err)
		text := string(data)
		assert.Contains(t, text, "PROMPTFOO_PASS_RATE_THRESHOLD=90")
		assert.Contains(t, text, "1.00")
		assert.Contains(t, text, "OPENROUTER_API_KEY")
	})

	t.Run("Edge: the workflow runs only manually and monthly, never on a pull request", func(t *testing.T) {
		data, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "prompt-evals.yml"))
		require.NoError(t, err)
		text := string(data)
		assert.Contains(t, text, "workflow_dispatch:")
		assert.Contains(t, text, "schedule:")
		assert.Contains(t, text, "0 6 1 * *")
		assert.NotContains(t, text, "0 6 * * *")
		assert.NotContains(t, text, "pull_request")
		assert.Contains(t, text, "OPENROUTER_API_KEY")
		assert.Contains(t, text, "Require the eval model")
		assert.Contains(t, text, "LLM_EVAL_MODEL: ${{ vars.LLM_EVAL_MODEL }}")
		assert.Contains(t, text, "if [ -z \"$LLM_EVAL_MODEL\" ]")
		assert.Contains(t, text, "LLM_REASONING_EFFORT: none")
		assert.Contains(t, text, "EVAL_MAX_COST_USD: \"1.00\"")
		assert.Contains(t, text, "timeout-minutes: 60")
	})
}

func TestClientConfigReasoningEffort(t *testing.T) {
	t.Run("Happy path: the eval reasoning effort reaches the client config", func(t *testing.T) {
		cfg, err := clientConfig(getenv(map[string]string{
			"LLM_API_KEY":          "test-key",
			"LLM_REASONING_EFFORT": "none",
		}), "deepseek-v4.1-flash")
		require.NoError(t, err)
		assert.Equal(t, "none", cfg.ReasoningEffort)
	})
}

func TestRunTrace(t *testing.T) {
	t.Run("Happy path: a generation writes the trace with commit, prompt, model and assembled sheet", func(t *testing.T) {
		env := baseEnv(t)
		tracePath := filepath.Join(t.TempDir(), "trace.jsonl")
		env["EVAL_TRACE_PATH"] = tracePath
		env["EVAL_COMMIT"] = "abc123"
		client := &fakeClient{results: []fakeResult{{resp: draftResponse(t, ptrFloat(0.001))}}}

		code, stdout, stderr := runWithClient(t, env, client, "a veteran city guard")
		require.Zero(t, code, stderr)
		require.NotEmpty(t, stdout)

		data, err := os.ReadFile(tracePath)
		require.NoError(t, err)
		var entry traceEntry
		require.NoError(t, json.Unmarshal([]byte(strings.TrimSpace(string(data))), &entry))
		assert.Equal(t, "abc123", entry.Commit)
		assert.Equal(t, "fifth_character_v1", entry.TemplateID)
		assert.Equal(t, "character", entry.Kind)
		assert.Equal(t, "a veteran city guard", entry.Concept)
		assert.Equal(t, 1, entry.Attempt)
		assert.Equal(t, "success", entry.Status)
		assert.NotEmpty(t, entry.PromptVersion)
		assert.Equal(t, catalog.Version, entry.CatalogVersion)
		assert.NotEmpty(t, entry.Model)
		assert.NotEmpty(t, entry.RawOutput)
		assert.NotNil(t, entry.AssembledSheet)
		assert.NotNil(t, entry.CostUSD)
		assert.GreaterOrEqual(t, entry.LatencyMS, int64(0))
		assert.Positive(t, entry.Seed)
	})

	t.Run("Happy path: an explicit seed is recorded in the trace", func(t *testing.T) {
		env := baseEnv(t)
		tracePath := filepath.Join(t.TempDir(), "trace.jsonl")
		env["EVAL_TRACE_PATH"] = tracePath
		env["EVAL_COMMIT"] = "abc123"
		client := &fakeClient{results: []fakeResult{{resp: draftResponse(t, ptrFloat(0.001))}}}

		code, _, stderr := runWithClient(t, env, client, "--seed", "123456", "a veteran city guard")
		require.Zero(t, code, stderr)

		data, err := os.ReadFile(tracePath)
		require.NoError(t, err)
		var entry traceEntry
		require.NoError(t, json.Unmarshal([]byte(strings.TrimSpace(string(data))), &entry))
		assert.Equal(t, int64(123456), entry.Seed)
	})
}

func TestBuildValuesNormalizesArmorBase(t *testing.T) {
	tmpl, dag, err := loadTemplate("fifth_stat_block_v1")
	require.NoError(t, err)
	rawSchema, err := generation.OutputSchema(tmpl, plan.KindNPC)
	require.NoError(t, err)
	var schema map[string]any
	require.NoError(t, json.Unmarshal(rawSchema, &schema))
	object := sampleObject(t, schema)
	armor := object["armor"].(map[string]any)
	armor["base"] = float64(17)
	armor["misc"] = float64(0)
	raw, err := json.Marshal(object)
	require.NoError(t, err)

	values, retry, err := buildValues(tmpl, dag, plan.KindNPC, "A veteran with a longsword", raw, generation.Selection{})
	require.NoError(t, err)
	assert.False(t, retry)
	armor = values["armor"].(map[string]any)
	assert.InDelta(t, 0.0, armor["base"], 0)
	assert.InDelta(t, 1.0, armor["choiceNone"], 0)

	object["armor"].(map[string]any)["base"] = float64(0)
	raw, err = json.Marshal(object)
	require.NoError(t, err)
	values, retry, err = buildValues(tmpl, dag, plan.KindNPC, "A veteran who wears chain mail", raw, generation.Selection{})
	require.NoError(t, err)
	assert.False(t, retry)
	armor = values["armor"].(map[string]any)
	assert.InDelta(t, 16.0, armor["base"], 0)
	assert.InDelta(t, 1.0, armor["choiceHeavy"], 0)
	assert.InDelta(t, 16.0, armor["armorClass"], 0)
}

func TestRunCharacterBuildPathCountsMechanicalViolations(t *testing.T) {
	env := baseEnv(t)
	env["EVAL_CHARACTER_BUILD"] = "1"
	tracePath := filepath.Join(t.TempDir(), "trace.jsonl")
	env["EVAL_TRACE_PATH"] = tracePath
	env["EVAL_COMMIT"] = "abc123"
	order := `{"name":"Probe","species":"Human","order":["strength","dexterity","constitution","intelligence","wisdom","charisma"],"build":{"class":"Fighter"}}`
	client := &fakeClient{results: []fakeResult{{resp: llm.Response{Output: []byte(order), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}}}}

	code, stdout, stderr := runWithClient(t, env, client, "a veteran city guard")
	require.Zero(t, code, stderr)
	require.Len(t, client.requests, 1, "a build with mechanical violations is corrected on the same call")
	require.NotEmpty(t, stdout)
	var values map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &values))
	assert.Equal(t, "Fighter", values["identity"].(map[string]any)["class"])

	data, err := os.ReadFile(tracePath)
	require.NoError(t, err)
	var entry traceEntry
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var candidate traceEntry
		require.NoError(t, json.Unmarshal([]byte(line), &candidate))
		if candidate.Status == traceStatusSuccess {
			entry = candidate
		}
	}
	require.NotNil(t, entry.MechanicalViolations)
	assert.Positive(t, *entry.MechanicalViolations)
	require.NotNil(t, entry.DeliveredViolations)
	assert.Zero(t, *entry.DeliveredViolations, entry.DeliveredProblems)
	assert.NotNil(t, entry.AssembledSheet)

	entries := readLedger(t, env["EVAL_COST_LEDGER"])
	require.Len(t, entries, 1)
	stable := generation.CharacterBuildPromptVersion("fifth_character_v1")
	for _, ledgerEntry := range entries {
		assert.Equal(t, stable, ledgerEntry.PromptVersion)
	}
	selection := generation.ReadSelection("a veteran city guard", 0)
	assert.Equal(t, generation.PromptVersion(generation.CharacterBuildPrompt(selection)), entry.PromptVersion)
	assert.NotEqual(t, stable, entry.PromptVersion)
}

func TestRunCharacterBuildTraceRecordsTheClassTransition(t *testing.T) {
	t.Run("Happy path: the trace records the transition class and its source", func(t *testing.T) {
		env := baseEnv(t)
		env["EVAL_CHARACTER_BUILD"] = "1"
		tracePath := filepath.Join(t.TempDir(), "trace.jsonl")
		env["EVAL_TRACE_PATH"] = tracePath
		env["EVAL_COMMIT"] = "abc123"
		order := `{"name":"Probe","species":"Human","order":["strength","dexterity","constitution","intelligence","wisdom","charisma"],"build":{"class":"Wizard"}}`
		client := &fakeClient{results: []fakeResult{{resp: llm.Response{Output: []byte(order), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}}}}

		concept := "Um humano que comecou como guerreiro e depois virou mago, usando armadura leve e magias de protecao."
		code, _, stderr := runWithClient(t, env, client, concept)
		require.Zero(t, code, stderr)

		data, err := os.ReadFile(tracePath)
		require.NoError(t, err)
		var entry traceEntry
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			var candidate traceEntry
			require.NoError(t, json.Unmarshal([]byte(line), &candidate))
			if candidate.Status == traceStatusSuccess {
				entry = candidate
			}
		}
		assert.Equal(t, "Wizard", entry.Class)
		assert.Equal(t, "transition", entry.ClassSource)
	})
}

func TestRunCharacterBuildPathKeepsOneLedgerVersion(t *testing.T) {
	env := baseEnv(t)
	env["EVAL_CHARACTER_BUILD"] = "1"
	tracePath := filepath.Join(t.TempDir(), "trace.jsonl")
	env["EVAL_TRACE_PATH"] = tracePath
	env["EVAL_COMMIT"] = "abc123"
	cases := []struct {
		concept string
		class   string
	}{
		{concept: "a fighter who hates fire", class: "Fighter"},
		{concept: "a level 3 dwarf wizard", class: "Wizard"},
	}
	for _, testCase := range cases {
		order := fmt.Sprintf(`{"name":"Probe","species":"Human","order":["strength","dexterity","constitution","intelligence","wisdom","charisma"],"build":{"class":%q}}`, testCase.class)
		client := &fakeClient{results: []fakeResult{{resp: llm.Response{Output: []byte(order), Model: "probe/model", Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}}}}
		code, _, stderr := runWithClient(t, env, client, testCase.concept)
		require.Zero(t, code, stderr)
		require.Len(t, client.requests, 1)
	}

	entries := readLedger(t, env["EVAL_COST_LEDGER"])
	require.Len(t, entries, len(cases))
	stable := generation.CharacterBuildPromptVersion("fifth_character_v1")
	for _, entry := range entries {
		assert.Equal(t, stable, entry.PromptVersion)
	}

	data, err := os.ReadFile(tracePath)
	require.NoError(t, err)
	versions := make(map[string]struct{})
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var entry traceEntry
		require.NoError(t, json.Unmarshal([]byte(line), &entry))
		versions[entry.PromptVersion] = struct{}{}
		assert.NotEqual(t, stable, entry.PromptVersion)
	}
	assert.Len(t, versions, len(cases))
}

func TestRunCharacterBuildSeedChangesSpellCrop(t *testing.T) {
	concept := "An elven wizard of level 10 who studies in a tower."
	order := `{"name":"Probe","species":"Elf","order":["intelligence","dexterity","constitution","wisdom","charisma","strength"],"build":{"class":"Wizard"}}`
	runSeed := func(t *testing.T, seed string) llm.Request {
		t.Helper()
		env := baseEnv(t)
		env["EVAL_CHARACTER_BUILD"] = "1"
		results := make([]fakeResult, 0, generation.MaxSchemaRetries+1)
		for attempt := 0; attempt <= generation.MaxSchemaRetries; attempt++ {
			results = append(results, fakeResult{resp: llm.Response{Output: []byte(order), Usage: llm.Usage{CostUSD: ptrFloat(0.001)}}})
		}
		client := &fakeClient{results: results}
		code, _, stderr := runWithClient(t, env, client, "--seed", seed, concept)
		require.Zero(t, code, stderr)
		require.NotEmpty(t, client.requests)
		return client.requests[0]
	}
	first := runSeed(t, "11")
	second := runSeed(t, "12")
	again := runSeed(t, "11")
	assert.NotEqual(t, first.System, second.System)
	assert.NotEqual(t, string(first.Schema), string(second.Schema))
	assert.Equal(t, first.System, again.System)
	assert.Equal(t, string(first.Schema), string(again.Schema))
}

func TestRunTraceRecordsResponseMetadataOnError(t *testing.T) {
	env := baseEnv(t)
	tracePath := filepath.Join(t.TempDir(), "trace.jsonl")
	env["EVAL_TRACE_PATH"] = tracePath
	env["EVAL_COMMIT"] = "abc123"
	empty := fakeResult{
		resp: llm.Response{
			Model:        "probe/model",
			Provider:     "together",
			FinishReason: "length",
			Usage:        llm.Usage{PromptTokens: 900, CompletionTokens: 6000, ReasoningTokens: 6000, CostUSD: ptrFloat(0.0015)},
		},
		err: fmt.Errorf("%w: completion content is empty", llm.ErrTransient),
	}
	client := &fakeClient{results: []fakeResult{empty, empty}}
	code, _, _ := runWithClient(t, env, client, "a veteran city guard")
	require.NotZero(t, code)
	data, err := os.ReadFile(tracePath)
	require.NoError(t, err)
	var entry traceEntry
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var candidate traceEntry
		require.NoError(t, json.Unmarshal([]byte(line), &candidate))
		if candidate.Status == traceStatusError {
			entry = candidate
		}
	}
	assert.Equal(t, traceStatusError, entry.Status)
	assert.Equal(t, "length", entry.FinishReason)
	assert.Equal(t, "together", entry.Provider)
	assert.Equal(t, 900, entry.PromptTokens)
	assert.Equal(t, 6000, entry.CompletionTokens)
	assert.Equal(t, 6000, entry.ReasoningTokens)
	assert.Contains(t, entry.Error, "completion content is empty")
}

func TestGenerateWithRetryRecordsTransientAndCost(t *testing.T) {
	dir := t.TempDir()
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	tracePath := filepath.Join(dir, "trace.jsonl")
	client := &fakeClient{results: []fakeResult{
		{
			resp: llm.Response{Model: "probe/model", Provider: "together", FinishReason: "length",
				Usage: llm.Usage{PromptTokens: 900, CompletionTokens: 6000, ReasoningTokens: 6000, CostUSD: ptrFloat(0.01)}},
			err: fmt.Errorf("%w: completion content is empty", llm.ErrTransient),
		},
		{resp: llm.Response{Output: []byte("{}"), Model: "probe/model", Provider: "together",
			Usage: llm.Usage{PromptTokens: 100, CompletionTokens: 50, CostUSD: ptrFloat(0.001)}}},
	}}
	entry := traceEntry{Commit: "abc123", PromptVersion: "v1", CatalogVersion: "test", Model: "probe/model", Attempt: 1}
	_, err := generateWithRetry(context.Background(), client, llm.Request{}, ledgerPath, "v1", "probe/model", 1.0, tracePath, false, 0, &entry, generation.NewCallBudget())
	require.NoError(t, err)
	require.Len(t, client.requests, 2)

	data, err := os.ReadFile(tracePath)
	require.NoError(t, err)
	var retry traceEntry
	require.NoError(t, json.Unmarshal([]byte(strings.TrimSpace(string(data))), &retry))
	assert.Equal(t, traceStatusRetry, retry.Status)
	assert.Equal(t, "length", retry.FinishReason)
	assert.Equal(t, "together", retry.Provider)
	assert.Equal(t, 6000, retry.ReasoningTokens)
	assert.Contains(t, retry.Error, "completion content is empty")
	assert.Len(t, readLedger(t, ledgerPath), 2)
}

func TestGenerateWithRetryReturnsNonJSONOutputForRepair(t *testing.T) {
	dir := t.TempDir()
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	client := &fakeClient{results: []fakeResult{{
		resp: llm.Response{Output: []byte("hello"), Model: "probe/model", FinishReason: "stop",
			Usage: llm.Usage{PromptTokens: 100, CompletionTokens: 5, CostUSD: ptrFloat(0.001)}},
		err: fmt.Errorf("%w: output is not valid JSON", llm.ErrInvalidOutput),
	}}}
	entry := traceEntry{Commit: "abc123", PromptVersion: "v1", CatalogVersion: "test", Model: "probe/model", Attempt: 1}
	resp, err := generateWithRetry(context.Background(), client, llm.Request{}, ledgerPath, "v1", "probe/model", 1.0, "", false, 0, &entry, generation.NewCallBudget())
	require.NoError(t, err)
	assert.Equal(t, "hello", string(resp.Output))
	require.Len(t, client.requests, 1)
	assert.Len(t, readLedger(t, ledgerPath), 1)
}

func TestGenerateWithRetryRespectsCostCap(t *testing.T) {
	dir := t.TempDir()
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	client := &fakeClient{results: []fakeResult{{
		resp: llm.Response{Model: "probe/model", Provider: "together", FinishReason: "length",
			Usage: llm.Usage{CompletionTokens: 6000, ReasoningTokens: 6000, CostUSD: ptrFloat(0.60)}},
		err: fmt.Errorf("%w: completion content is empty", llm.ErrTransient),
	}}}
	entry := traceEntry{Commit: "abc123", PromptVersion: "v1", CatalogVersion: "test", Model: "probe/model", Attempt: 1}
	_, err := generateWithRetry(context.Background(), client, llm.Request{}, ledgerPath, "v1", "probe/model", 0.50, "", false, 0, &entry, generation.NewCallBudget())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "completion content is empty")
	assert.Contains(t, err.Error(), "cost cap")
	require.Len(t, client.requests, 1)
	_, statErr := os.Stat(ledgerPath + ".blocked")
	require.NoError(t, statErr)
}

func TestGenerateWithRetryBlocksUnknownCost(t *testing.T) {
	dir := t.TempDir()
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	client := &fakeClient{results: []fakeResult{{
		resp: llm.Response{Model: "probe/model", FinishReason: "stop"},
		err:  fmt.Errorf("%w: completion content is empty", llm.ErrTransient),
	}}}
	entry := traceEntry{Commit: "abc123", PromptVersion: "v1", CatalogVersion: "test", Model: "probe/model", Attempt: 1}
	_, err := generateWithRetry(context.Background(), client, llm.Request{}, ledgerPath, "v1", "probe/model", 1.0, "", false, 0, &entry, generation.NewCallBudget())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "completion content is empty")
	assert.Contains(t, err.Error(), "cost is unknown")
	require.Len(t, client.requests, 1)
	_, statErr := os.Stat(ledgerPath + ".blocked")
	require.NoError(t, statErr)
}

func TestBuildValuesMergesTheCodeChallengeRating(t *testing.T) {
	tmpl, dag, err := loadTemplate("fifth_stat_block_v1")
	require.NoError(t, err)
	rawSchema, err := generation.OutputSchema(tmpl, plan.KindNPC)
	require.NoError(t, err)
	var schema map[string]any
	require.NoError(t, json.Unmarshal(rawSchema, &schema))
	object := sampleObject(t, schema)
	armor := object["armor"].(map[string]any)
	armor["base"] = float64(17)
	armor["misc"] = float64(0)
	raw, err := json.Marshal(object)
	require.NoError(t, err)

	selection, err := generation.StatBlockSelection(tmpl, "CR 5 orc chief", 0, nil, "")
	require.NoError(t, err)
	values, retry, err := buildValues(tmpl, dag, plan.KindNPC, "CR 5 orc chief", raw, selection)
	require.NoError(t, err)
	assert.False(t, retry)
	identity := values["identity"].(map[string]any)
	assert.InDelta(t, 5.0, identity["challengeRating"], 1e-9)
	assert.InDelta(t, 3.0, identity["proficiencyBonus"], 1e-9)
}

func TestRunRefusesAnUnknownThreat(t *testing.T) {
	t.Run("Error: an unknown -threat is refused before any provider call", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--template", "fifth_stat_block_v1", "--threat", "boss", "--kind", "npc", "a village guard captain"}, getenv(map[string]string{}), &stdout, &stderr, func(openrouter.Config) (llm.Client, error) {
			return nil, errors.New("should not be called")
		})
		require.Equal(t, 2, code)
		assert.Contains(t, stderr.String(), "-threat must be civilian, standard, strong or legendary")
	})
}
