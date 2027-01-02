package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
}

func (s *scripted) Generate(_ context.Context, req llm.Request) (llm.Response, error) {
	s.calls++
	response := llm.Response{Usage: llm.Usage{TotalTokens: 100, CostUSD: s.cost}}
	if s.failure != nil {
		return response, s.failure
	}
	var asked struct {
		Choices []levelup.Choice `json:"choices"`
	}
	content := req.Messages[len(req.Messages)-1].Content
	if err := sharedjson.DecodeBytes([]byte(content[max(strings.Index(content, "{"), 0):]), &asked); err != nil {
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
	cases := []struct {
		name   string
		client *scripted
		model  string
		ledger string
		args   []string
		code   int
		calls  int
		want   []string
	}{
		{name: "Error: a cap above the authorized dollar calls nothing", client: &scripted{cost: &cheap}, args: []string{"-max-cost", "1.01"}, code: 1},
		{name: "Error: a cap that is not a number calls nothing", client: &scripted{cost: &cheap}, args: []string{"-max-cost", "NaN"}, code: 1},
		{name: "Error: a model whose price the cap does not assume", client: &scripted{cost: &cheap}, model: "other/model", code: 1},
		{name: "Error: an embedding model that does not answer spends nothing", client: &scripted{cost: &cheap}, args: []string{"-ollama", "http://127.0.0.1:1"}, code: 1},
		{name: "Error: a broken ledger calls nothing", client: &scripted{cost: &cheap}, ledger: "unknown\n", code: 1},
		{name: "Edge: earlier runs used the cap", client: &scripted{cost: &cheap}, ledger: "0.995\n", code: 1, want: []string{"0 of 1 run", "STOPPED at the spend cap"}},
		{name: "Error: a provider failure books the reserve", client: &scripted{failure: llm.ErrTransient}, code: 1, calls: 1,
			want: []string{"1 failed", "1 jobs with a call booked"}},
		{name: "Error: invented options are counted raw and never delivered", client: &scripted{cost: &cheap, invent: true}, code: 1, calls: 2,
			want: []string{"Delivered options: 0", "4 of 4 option ids not offered", "4 of 4 passage ids not searched", "1 refused and repaired, 1 jobs rejected"}},
		{name: "Error: a costly job breaks the ceiling", client: &scripted{cost: &dear}, code: 1, calls: 1,
			want: []string{"US$ 6.2000 (310 jobs)", "illegal 0"}},
		{name: "Happy path: a legal answer passes", client: &scripted{cost: &cheap}, calls: 1,
			want: []string{"1 of 1 run, 0 failed", "illegal 0", "invalid 0", "0 of 2 option ids", "US$ 0.3100 (310 jobs), 4.6%"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ledger := filepath.Join(t.TempDir(), "ledger")
			if tc.ledger != "" {
				require.NoError(t, os.WriteFile(ledger, []byte(tc.ledger), 0o600))
			}
			var out, errOut strings.Builder
			args := append([]string{"-cases", casesPath, "-ledger", ledger, "-limit", "1"}, tc.args...)
			code := run(context.Background(), args, func(key string) string { return map[string]string{"LLM_MODEL": tc.model}[key] }, &out, &errOut,
				func(llmfactory.Config) (llm.Client, error) { return tc.client, nil })
			assert.Equal(t, tc.code, code, out.String()+errOut.String())
			assert.Equal(t, tc.calls, tc.client.calls)
			for _, want := range tc.want {
				assert.Contains(t, out.String(), want)
			}
		})
	}
	t.Run("Error: a client that cannot be built", func(t *testing.T) {
		var errOut strings.Builder
		code := run(context.Background(), []string{"-cases", casesPath}, func(string) string { return "" }, &errOut, &errOut,
			func(llmfactory.Config) (llm.Client, error) { return nil, errors.New("no key") })
		assert.Equal(t, 1, code)
		assert.Contains(t, errOut.String(), "no key")
	})
}
