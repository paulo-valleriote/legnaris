package eval_test

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/levelup/eval"
	"legnaris/backend/internal/llm"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixed struct {
	response llm.Response
	err      error
	calls    int
	ledger   string
	booked   []byte
}

func (f *fixed) Generate(context.Context, llm.Request) (llm.Response, error) {
	f.calls++
	f.booked, _ = os.ReadFile(f.ledger)
	return f.response, f.err
}

func TestMeter(t *testing.T) {
	cost, dear := 0.002, 0.4
	asked := llm.Request{Messages: []llm.Message{
		{Role: "user", Content: `{"choices":[{"id":"feat","options":[{"id":"alert"}]}]}`},
		{Role: "tool", Content: `{"plan":{"choices":[{"id":"land","options":[{"id":"arid"}]}]}}`},
		{Role: "user", Content: `Your picks open these choices. Answer for these only: {"choices":[{"id":"asi","options":[{"id":"wisdom"}]}]}`},
		{Role: "tool", Content: `{"passages":[{"id":"feat/alert"}]}`},
		{Role: "assistant", Content: `{"choices":[{"id":"feat","options":[{"id":"made_up"}]}]}`},
	}}
	huge := llm.Request{MaxTokens: 3000, Messages: []llm.Message{{Role: "user", Content: strings.Repeat("a", 20000)}}}
	answered := func(usd *float64, output string) llm.Response {
		return llm.Response{Usage: llm.Usage{TotalTokens: 10, CostUSD: usd}, Output: []byte(output)}
	}
	cut := llm.Response{Usage: llm.Usage{CompletionTokens: 5, CostUSD: &cost}}
	legal := `{"choices":[{"choice_id":"feat","suggested":["alert"],"options":[{"option_id":"made_up","passage_id":"feat/alert"},{"option_id":"alert","passage_id":"feat/invented"}]},{"choice_id":"land","suggested":["arid"]},{"choice_id":"asi","suggested":["wisdom"]}]}`
	cases := []struct {
		name   string
		client *fixed
		req    llm.Request
		ledger string
		capUSD float64
		times  int
		calls  int
		spent  float64
		job    eval.Job
		want   error
	}{
		{name: "Happy path: ids offered by the player message or a tool are not invented", client: &fixed{response: answered(&cost, legal)},
			req: asked, capUSD: 1, times: 1, calls: 1, spent: 0.002, job: eval.Job{Cost: 0.002, Tokens: 10, Raw: 4, RawBad: 1, Cited: 2, BadCited: 1}},
		{name: "Edge: a tool call when none was offered is a refused answer", client: &fixed{response: llm.Response{ToolCalls: []llm.ToolCall{{}}, Usage: llm.Usage{CostUSD: &cost}}},
			capUSD: 1, times: 1, calls: 1, spent: 0.002, job: eval.Job{Cost: 0.002, Unreadable: 1}},
		{name: "Edge: an answer with an unknown field is unreadable", client: &fixed{response: answered(&cost, `{"extra":1}`)},
			capUSD: 1, times: 1, calls: 1, spent: 0.002, job: eval.Job{Cost: 0.002, Tokens: 10, Unreadable: 1}},
		{name: "Error: a truncated answer is unreadable", client: &fixed{response: cut, err: llm.ErrTransient},
			capUSD: 1, times: 1, calls: 1, spent: 0.002, job: eval.Job{Cost: 0.002, Unreadable: 1}, want: llm.ErrTransient},
		{name: "Error: invalid output without usage is unreadable", client: &fixed{err: llm.ErrInvalidOutput},
			capUSD: 1, times: 1, calls: 1, spent: 0.01, job: eval.Job{Cost: 0.01, Reserved: 0.01, Unpriced: true, Unreadable: 1}, want: llm.ErrInvalidOutput},
		{name: "Edge: a tool round is not an answer", client: &fixed{response: llm.Response{ToolCalls: []llm.ToolCall{{}}, Usage: llm.Usage{CostUSD: &cost}}},
			req: llm.Request{Tools: []llm.ToolSpec{{}}}, capUSD: 1, times: 1, calls: 1, spent: 0.002, job: eval.Job{Cost: 0.002}},
		{name: "Edge: a repair request counts the refused answer", client: &fixed{response: answered(&cost, `{"choices":[]}`)},
			req:    llm.Request{Messages: []llm.Message{{Role: "user", Content: assistant.RepairPrefix + "x"}}},
			capUSD: 1, times: 1, calls: 1, spent: 0.002, job: eval.Job{Cost: 0.002, Tokens: 10, Refused: 1}},
		{name: "Error: an unpriced failure books the reserve", client: &fixed{err: llm.ErrTransient},
			capUSD: 1, times: 1, calls: 1, spent: 0.01, job: eval.Job{Cost: 0.01, Reserved: 0.01, Unpriced: true}, want: llm.ErrTransient},
		{name: "Edge: earlier runs used the cap", client: &fixed{}, ledger: "0.995\n", capUSD: 1, times: 1, spent: 0.995, want: eval.ErrSpendCap},
		{name: "Edge: a cap below the dollar holds", client: &fixed{}, capUSD: 0.005, times: 1, want: eval.ErrSpendCap},
		{name: "Edge: a large request reserves more than the floor", client: &fixed{}, req: huge, capUSD: 0.03, times: 1, want: eval.ErrSpendCap},
		{name: "Edge: a call billed above its reservation stops the run", client: &fixed{response: answered(&dear, "{}")},
			capUSD: 1, times: 2, calls: 1, spent: 0.4, job: eval.Job{Cost: 0.4, Tokens: 10}, want: eval.ErrSpendCap},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ledger := filepath.Join(t.TempDir(), "ledger")
			if tc.ledger != "" {
				require.NoError(t, os.WriteFile(ledger, []byte(tc.ledger), 0o600))
			}
			tc.client.ledger = ledger
			meter, err := eval.NewMeter(tc.client, ledger, tc.capUSD)
			require.NoError(t, err)
			for range tc.times {
				_, err = meter.Generate(context.Background(), tc.req)
			}
			require.ErrorIs(t, err, tc.want)
			if tc.calls > 0 {
				assert.Contains(t, string(tc.client.booked), "0.", "the reservation is written before the call")
			}
			assert.Equal(t, tc.calls, tc.client.calls)
			assert.InDelta(t, tc.spent, meter.Spent(), 1e-9)
			job := meter.TakeJob()
			assert.InDelta(t, tc.job.Cost, job.Cost, 1e-9)
			job.Cost = tc.job.Cost
			assert.Equal(t, tc.job, job)
			assert.Zero(t, meter.TakeJob(), "taking a job resets it")
			require.NoError(t, meter.Close())
			rerun, err := eval.NewMeter(tc.client, ledger, tc.capUSD)
			require.NoError(t, err)
			assert.InDelta(t, tc.spent, rerun.Spent(), 1e-9)
			require.NoError(t, rerun.Close())
		})
	}
	t.Run("Error: a ledger that cannot be written stops the call", func(t *testing.T) {
		client := &fixed{}
		meter, err := eval.NewMeter(client, filepath.Join(t.TempDir(), "ledger"), eval.MaxCapUSD)
		require.NoError(t, err)
		require.NoError(t, meter.Close())
		_, err = meter.Generate(context.Background(), asked)
		require.ErrorIs(t, err, os.ErrClosed)
		assert.Zero(t, client.calls)
	})
	t.Run("Error: a bad cap, an unwritable or broken ledger, or a second run", func(t *testing.T) {
		ledger := filepath.Join(t.TempDir(), "ledger")
		for _, capUSD := range []float64{0, -1, 1.01, math.NaN()} {
			_, err := eval.NewMeter(&fixed{}, ledger, capUSD)
			require.Error(t, err)
		}
		_, err := eval.NewMeter(&fixed{}, filepath.Join(ledger, "no", "dir"), eval.MaxCapUSD)
		require.Error(t, err)
		first, err := eval.NewMeter(&fixed{}, ledger, eval.MaxCapUSD)
		require.NoError(t, err)
		_, err = eval.NewMeter(&fixed{}, ledger, eval.MaxCapUSD)
		require.ErrorContains(t, err, "another run")
		require.NoError(t, first.Close())
		require.NoError(t, os.WriteFile(ledger, []byte("unknown\n"), 0o600))
		_, err = eval.NewMeter(&fixed{}, ledger, eval.MaxCapUSD)
		assert.ErrorContains(t, err, "invalid line")
	})
}
