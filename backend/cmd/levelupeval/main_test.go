package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/llm"
	llmfactory "legnaris/backend/internal/llm/factory"
	sharedjson "legnaris/backend/shared/json"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const casesPath = "../../../evals/levelup/cases.json"

type scripted struct {
	cost    *float64
	invent  bool
	failure error
	calls   int
	search  bool
}

func (s *scripted) Generate(_ context.Context, req llm.Request) (llm.Response, error) {
	s.calls++
	response := llm.Response{Usage: llm.Usage{TotalTokens: 100, CostUSD: s.cost}}
	if s.failure != nil {
		return response, s.failure
	}
	if s.search && len(req.Tools) > 0 && len(req.Messages) == 1 {
		response.ToolCalls = []llm.ToolCall{{ID: "1", Name: levelup.ToolSearchRules, Arguments: []byte(`{"question":"fire"}`)}}
		return response, nil
	}
	var asked struct {
		Choices []levelup.Choice `json:"choices"`
	}
	content := req.Messages[len(req.Messages)-1].Content
	if err := sharedjson.DecodeBytes([]byte(content[max(strings.Index(content, "{"), 0):]), &asked); err != nil || len(asked.Choices) == 0 {
		content = req.Messages[0].Content
		if err := sharedjson.DecodeBytes([]byte(content), &asked); err != nil {
			return response, err
		}
	}
	var choices []string
	for _, choice := range asked.Choices {
		var ids, reasons []string
		for i := range choice.Count {
			id := choice.Options[i%len(choice.Options)].ID
			if s.invent {
				id = "invented"
			}
			ids = append(ids, `"`+id+`"`)
			reasons = append(reasons, `{"option_id":"`+id+`","reason":"fits","passage_id":"unknown"}`)
		}
		choices = append(choices, `{"choice_id":"`+choice.ID+`","suggested":[`+strings.Join(ids, ",")+`],"options":[`+strings.Join(reasons, ",")+`]}`)
	}
	response.Output = []byte(`{"choices":[` + strings.Join(choices, ",") + `]}`)
	return response, nil
}

func TestRun(t *testing.T) {
	cheap, dear := 0.001, 0.02
	one, two, four := filepath.Join(t.TempDir(), "one.json"), filepath.Join(t.TempDir(), "two.json"), filepath.Join(t.TempDir(), "four.json")
	barbarian := `{"id":"barbarian-2-en","class":"Barbarian","level":2,"locale":"en","request":""}`
	require.NoError(t, os.WriteFile(one, []byte("["+barbarian+"]"), 0o600))
	require.NoError(t, os.WriteFile(two, []byte("["+barbarian+","+barbarian+"]"), 0o600))
	header, err := os.ReadFile("../../internal/rules/data/vectors.bin")
	require.NoError(t, err)
	var vectors struct {
		Digest string `json:"digest"`
	}
	line, _, _ := strings.Cut(string(header), "\n")
	require.NoError(t, sharedjson.DecodeBytes([]byte(line), &vectors))
	embeddings := func(digest string, answers int) string {
		embedded := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body := `{"embeddings":[[1` + strings.Repeat(",0", 767) + `]]}`
			if r.URL.Path == "/api/tags" {
				body = `{"models":[{"name":"embeddinggemma:300m","digest":"` + digest + `"}]}`
			} else if embedded++; embedded > answers {
				w.WriteHeader(http.StatusInternalServerError)
			}
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(server.Close)
		return server.URL
	}
	require.NoError(t, os.WriteFile(four, []byte("["+strings.Repeat(barbarian+",", 3)+barbarian+"]"), 0o600))
	otherBuild := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := `{"embeddings":[[1,0]]}`
		if r.URL.Path == "/api/tags" {
			body = `{"models":[{"name":"embeddinggemma:300m","digest":"another"}]}`
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(otherBuild.Close)
	cases := []struct {
		name     string
		client   *scripted
		model    string
		fallback bool
		ledger   string
		args     []string
		code     int
		calls    int
		want     []string
	}{
		{name: "Error: a cap above the authorized dollar calls nothing", client: &scripted{cost: &cheap}, args: []string{"-max-cost", "1.01"}, code: 1},
		{name: "Error: a cap that is not a number calls nothing", client: &scripted{cost: &cheap}, args: []string{"-max-cost", "NaN"}, code: 1},
		{name: "Error: a model whose price the cap does not assume", client: &scripted{cost: &cheap}, model: "other/model", code: 1},
		{name: "Error: an embedding model that does not answer spends nothing", client: &scripted{cost: &cheap}, args: []string{"-ollama", "http://127.0.0.1:1"}, code: 1},
		{name: "Error: another build of the embedding model spends nothing", client: &scripted{cost: &cheap}, args: []string{"-ollama", otherBuild.URL}, code: 1},
		{name: "Error: a refused key stops at the first call", client: &scripted{failure: llm.ErrPermanent}, args: []string{"-cases", four}, code: 1, calls: 3,
			want: []string{"3 of 4 run"}},
		{name: "Error: a limited run is not a pass", client: &scripted{cost: &cheap}, args: []string{"-cases", two, "-limit", "1"}, code: 1, calls: 1,
			want: []string{"1 of 2 run"}},
		{name: "Error: a broken ledger calls nothing", client: &scripted{cost: &cheap}, ledger: "unknown\n", code: 1},
		{name: "Edge: earlier runs used the cap", client: &scripted{cost: &cheap}, ledger: "0.995\n", code: 1, want: []string{"0 of 1 run", "STOPPED at the spend cap"}},
		{name: "Error: a provider failure books the reserve", client: &scripted{failure: llm.ErrTransient}, code: 1, calls: 1,
			want: []string{"1 failed", "1 jobs with a call without a price left out"}},
		{name: "Error: invented options are counted raw and never delivered", client: &scripted{cost: &cheap, invent: true}, args: []string{"-cases", two}, code: 1, calls: 4,
			want: []string{"Delivered options: 0", "8 of 8 option ids not offered", "8 of 8 passage ids not searched", "2 refused and repaired, 2 jobs rejected", "2 of 2 run"}},
		{name: "Error: a costly job breaks the ceiling", client: &scripted{cost: &dear}, code: 1, calls: 1,
			want: []string{"US$ 6.2000 (310 jobs)", "illegal 0"}},
		{name: "Error: a question that falls back to text is not a pass", client: &scripted{cost: &cheap, search: true}, fallback: true, code: 1, calls: 2,
			want: []string{"1 fallbacks to text", "Not a pass"}},
		{name: "Error: a text-only run is not a pass", client: &scripted{cost: &cheap}, args: []string{"-ollama", ""}, code: 1, calls: 1,
			want: []string{"search: text only", "Not a pass"}},
		{name: "Happy path: a legal answer passes", client: &scripted{cost: &cheap}, calls: 1,
			want: []string{"search: embeddings, 0 fallbacks", "1 of 1 run, 0 failed", "illegal 0", "invalid 0", "0 of 2 option ids", "US$ 0.3100 (310 jobs), 4.6%"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ledger := filepath.Join(t.TempDir(), "ledger")
			if tc.ledger != "" {
				require.NoError(t, os.WriteFile(ledger, []byte(tc.ledger), 0o600))
			}
			var out, errOut strings.Builder
			answers := 100
			if tc.fallback {
				answers = 2
			}
			args := append([]string{"-cases", one, "-ledger", ledger, "-ollama", embeddings(vectors.Digest, answers)}, tc.args...)
			code := run(context.Background(), args, func(key string) string { return map[string]string{"LLM_MODEL": tc.model}[key] }, &out, &errOut,
				func(llmfactory.Config) (llm.Client, error) { return tc.client, nil })
			assert.Equal(t, tc.code, code, out.String()+errOut.String())
			assert.Equal(t, tc.calls, tc.client.calls)
			for _, want := range tc.want {
				assert.Contains(t, out.String(), want)
			}
		})
	}
	t.Run("Happy path: the LLM settings reach the client", func(t *testing.T) {
		settings := map[string]string{"LLM_API_KEY": "key", "LLM_BASE_URL": "http://llm.test", "LLM_REASONING_EFFORT": "low", "LLM_TIMEOUT": "7s"}
		var built llmfactory.Config
		var out strings.Builder
		run(context.Background(), []string{"-cases", one, "-ledger", filepath.Join(t.TempDir(), "ledger")}, func(key string) string { return settings[key] }, &out, &out,
			func(config llmfactory.Config) (llm.Client, error) {
				built = config
				return &scripted{cost: &cheap}, nil
			})
		assert.Equal(t, []any{"key", "http://llm.test", "low", 7 * time.Second}, []any{built.APIKey, built.BaseURL, built.ReasoningEffort, built.Timeout})
		assert.Contains(t, out.String(), "reasoning low, search: text only")
		settings["LLM_TIMEOUT"] = "soon"
		assert.Equal(t, 1, run(context.Background(), []string{"-cases", one}, func(key string) string { return settings[key] }, &out, &out, nil))
		assert.Contains(t, out.String(), "LLM_TIMEOUT")
	})
	t.Run("Error: a client that cannot be built", func(t *testing.T) {
		var errOut strings.Builder
		code := run(context.Background(), []string{"-cases", casesPath}, func(string) string { return "" }, &errOut, &errOut,
			func(llmfactory.Config) (llm.Client, error) { return nil, errors.New("no key") })
		assert.Equal(t, 1, code)
		assert.Contains(t, errOut.String(), "no key")
	})
}
