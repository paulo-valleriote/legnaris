package generation

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportToolCallsAndUnknownCost(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	resultsPath := filepath.Join(dir, "results.json")
	writeJSON(t, resultsPath, map[string]any{"results": map[string]any{
		"stats":   map[string]any{"successes": 1, "failures": 0, "errors": 0},
		"results": []any{map[string]any{"success": true, "testCase": map[string]any{"metadata": map[string]any{"language": "en"}}}},
	}})
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	requireNoError(t, os.WriteFile(ledgerPath, []byte(`{"model":"legnaris-local","prompt_version":"v1","known":false}`+"\n"), 0o600))
	tracePath := filepath.Join(dir, "trace.jsonl")
	requireNoError(t, os.WriteFile(tracePath, []byte(`{"commit":"a","concept":"c","attempt":1,"status":"tool_round","tool_calls":["lookup_catalog","validate_draft"],"latency_ms":10}
{"commit":"a","concept":"c","attempt":1,"status":"success","latency_ms":20}
`), 0o600))

	cases := []struct {
		name string
		info string
		want []string
		not  []string
		json []any
	}{
		{name: "Happy path: a local run with tools", info: `{"tools":true,"local_model":true}`,
			want: []string{"| Tool calls per sheet | 2.00 (2 calls) |", "| Cost per sheet (USD) | n/a |", "| unknown | PASS |"},
			json: []any{nil, nil, 2.0}},
		{name: "Error: an unknown cost from a paid model fails the gate", info: `{}`,
			want: []string{"returned an unknown cost", "| FAIL |"}, not: []string{"Tool calls per sheet"},
			json: []any{0.0, 0.0, nil}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			metricsPath := filepath.Join(t.TempDir(), "metrics.json")
			out, _ := exec.CommandContext(t.Context(), node, "report.mjs", resultsPath, ledgerPath, testCase.info, "1.00", tracePath, metricsPath).CombinedOutput()
			for _, want := range testCase.want {
				if !strings.Contains(string(out), want) {
					t.Fatalf("report does not contain %q:\n%s", want, out)
				}
			}
			for _, not := range testCase.not {
				if strings.Contains(string(out), not) {
					t.Fatalf("report contains %q:\n%s", not, out)
				}
			}
			raw, err := os.ReadFile(metricsPath)
			requireNoError(t, err)
			var metrics map[string]any
			requireNoError(t, json.Unmarshal(raw, &metrics))
			for i, key := range []string{"cost_usd", "cost_per_sheet", "tool_calls_per_sheet"} {
				if got := metrics[key]; got != testCase.json[i] {
					t.Fatalf("%s = %v, want %v", key, got, testCase.json[i])
				}
			}
		})
	}
}
