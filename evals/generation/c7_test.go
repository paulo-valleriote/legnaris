package generation

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestC7ReportDoesNotPassWithoutMeasurements(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	outMD := filepath.Join(dir, "c7-report.md")
	outJSON := filepath.Join(dir, "c7-summary.json")
	cmd := exec.CommandContext(t.Context(), node, "c7-report.mjs",
		"--work", dir, "--cap", "0.60", "--out-md", outMD, "--out-json", outJSON)
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr, string(out))
	raw, readErr := os.ReadFile(outJSON)
	require.NoError(t, readErr)
	var summary struct {
		Overall string `json:"overall"`
	}
	require.NoError(t, json.Unmarshal(raw, &summary))
	assert.Equal(t, "not measured", summary.Overall)
	assert.Contains(t, string(out), "Overall: NOT MEASURED")
	assert.Contains(t, string(out), "A criterion with no measurement is never a pass.")
	assert.Contains(t, string(out), "NOT MEASURED")
}

func TestC7JaccardDirection(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	baseline := map[string]any{
		"target_jaccard_change": -0.2,
		"blocks": map[string]any{
			"character": map[string]any{
				"categories": map[string]any{
					"spells": map[string]any{
						"mean_jaccard": map[string]any{"average": 0.2648415165, "noise": 0.0674063282},
					},
				},
			},
		},
	}
	tests := []struct {
		name      string
		candidate float64
		want      string
	}{
		{name: "Happy path: well below the target", candidate: 0.10, want: "pass"},
		{name: "Edge: above target within baseline noise", candidate: 0.30, want: "pass"},
		{name: "Error: above target beyond noise", candidate: 0.50, want: "fail"},
		{name: "Error: maximum repetition", candidate: 1.00, want: "fail"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			baselinePath := filepath.Join(dir, "baseline.json")
			encoded, err := json.Marshal(baseline)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(baselinePath, encoded, 0o600))
			work := filepath.Join(dir, "work")
			require.NoError(t, os.MkdirAll(filepath.Join(work, "candidate", "repetition-character"), 0o700))
			report := map[string]any{
				"blocks": []any{map[string]any{
					"id": "character",
					"categories": map[string]any{
						"spells": map[string]any{"mean_jaccard": testCase.candidate},
					},
				}},
			}
			encoded, err = json.Marshal(report)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(work, "candidate", "repetition-character", "repetition-report.json"), encoded, 0o600))
			outJSON := filepath.Join(dir, "summary.json")
			cmd := exec.CommandContext(t.Context(), node, "c7-report.mjs",
				"--work", work, "--cap", "0.60", "--repetition-baseline", baselinePath,
				"--out-md", filepath.Join(dir, "report.md"), "--out-json", outJSON)
			_, _ = cmd.CombinedOutput()
			raw, err := os.ReadFile(outJSON)
			require.NoError(t, err)
			var summary struct {
				Jaccard struct {
					Rows []struct {
						Block    string `json:"block"`
						Category string `json:"category"`
						Status   string `json:"status"`
						Detail   string `json:"detail"`
					} `json:"rows"`
				} `json:"jaccard"`
			}
			require.NoError(t, json.Unmarshal(raw, &summary))
			found := false
			for _, row := range summary.Jaccard.Rows {
				if row.Block == "character" && row.Category == "spells" {
					found = true
					assert.Equal(t, testCase.want, row.Status, row.Detail)
				}
			}
			assert.True(t, found, "character spells row missing")
		})
	}
}

func writeC7Metrics(t *testing.T, work, pass, suite string, cost, latency, passRate float64) {
	t.Helper()
	dir := filepath.Join(work, pass, "standard")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	cases := map[string]int{"fifth_character_v1": 79, "fifth_stat_block_v1": 16, "fifth_enemy_v1": 12}[suite]
	metrics := map[string]any{
		"suite": suite, "kind": "character", "cases": cases, "pass_rate": passRate,
		"cost_usd": cost, "latency_p50_ms": latency, "latency_p95_ms": latency,
		"final_failure_rate": 0.0, "delivered_legality": 100.0,
		"delivered_cases": cases, "delivered_illegal": 0,
		"model_error_rate": 0.0, "corrected_sheets": 0, "model_sheets": cases, "extra_attempts": 0,
	}
	encoded, err := json.Marshal(metrics)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "report-"+suite+".json"), encoded, 0o600))
}

func writeC7Repetition(t *testing.T, work, pass, block string, cost float64) {
	t.Helper()
	dir := filepath.Join(work, pass, "repetition-"+block)
	require.NoError(t, os.MkdirAll(dir, 0o700))
	report := map[string]any{
		"blocks": []any{map[string]any{
			"id": block,
			"categories": map[string]any{
				"skills": map[string]any{"mean_jaccard": 0.1},
			},
			"cost": map[string]any{"total": cost},
		}},
	}
	encoded, err := json.Marshal(report)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "repetition-report.json"), encoded, 0o600))
}

func TestC7CostLatencyAndPassRateThresholds(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	tests := []struct {
		name          string
		candidateCost float64
		latency       float64
		passRate      float64
		wantCost      string
		wantLatency   string
		wantPassRate  string
	}{
		{name: "Happy path: at the limits", candidateCost: 1.3, latency: 120, passRate: 90, wantCost: "pass", wantLatency: "pass", wantPassRate: "info"},
		{name: "Error: cost above the limit", candidateCost: 1.50, latency: 100, passRate: 95, wantCost: "fail", wantLatency: "pass", wantPassRate: "info"},
		{name: "Error: latency above the limit", candidateCost: 1.0, latency: 121, passRate: 95, wantCost: "pass", wantLatency: "fail", wantPassRate: "info"},
		{name: "Error: pass rate below the limit", candidateCost: 1.0, latency: 100, passRate: 89.9, wantCost: "pass", wantLatency: "pass", wantPassRate: "info"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, pass := range []string{"candidate", "control"} {
				for _, suite := range []string{"fifth_character_v1", "fifth_stat_block_v1", "fifth_enemy_v1"} {
					cost := 1.0
					passRate := 95.0
					latency := 100.0
					if pass == "candidate" {
						cost = testCase.candidateCost
						latency = testCase.latency
						passRate = testCase.passRate
					}
					writeC7Metrics(t, dir, pass, suite, cost, latency, passRate)
				}
				for _, block := range []string{"character", "npc", "enemy"} {
					writeC7Repetition(t, dir, pass, block, 0.1)
				}
			}
			outJSON := filepath.Join(dir, "summary.json")
			cmd := exec.CommandContext(t.Context(), node, "c7-report.mjs",
				"--work", dir, "--cap", "10.00", "--out-md", filepath.Join(dir, "report.md"), "--out-json", outJSON)
			_, _ = cmd.CombinedOutput()
			raw, err := os.ReadFile(outJSON)
			require.NoError(t, err)
			var summary struct {
				Cost struct {
					Status string `json:"status"`
				} `json:"cost"`
				Latency struct {
					Status string `json:"status"`
				} `json:"latency"`
				StandardPassRate struct {
					Status string `json:"status"`
				} `json:"standard_pass_rate"`
			}
			require.NoError(t, json.Unmarshal(raw, &summary))
			assert.Equal(t, testCase.wantCost, summary.Cost.Status)
			assert.Equal(t, testCase.wantLatency, summary.Latency.Status)
			assert.Equal(t, testCase.wantPassRate, summary.StandardPassRate.Status)
		})
	}
}

func writeJudgeFixture(t *testing.T, path string, labelsPath, split string, failFidelity bool) {
	t.Helper()
	raw, err := os.ReadFile(labelsPath)
	require.NoError(t, err)
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	require.NoError(t, err)
	require.Greater(t, len(rows), 1)
	header := rows[0]
	index := map[string]int{}
	for idx, name := range header {
		index[name] = idx
	}
	var entries []any
	for _, row := range rows[1:] {
		scores := map[string]any{}
		for _, field := range []struct{ judge, label string }{
			{"fidelity", "fidelidade_1_3"}, {"coherence", "coerencia_1_3"},
			{"specificity", "especificidade_1_3"}, {"language", "idioma_1_3"},
		} {
			var score int
			_, scanErr := fmt.Sscan(row[index[field.label]], &score)
			require.NoError(t, scanErr)
			if failFidelity && field.judge == "fidelity" {
				score = 1
			}
			scores[field.judge] = map[string]any{"justification": "fixture", "score": score}
		}
		entries = append(entries, map[string]any{
			"id": row[0], "suite": "fifth_character_v1", "split": split, "status": "judged",
			"iteration": 1, "scores": scores, "model": "test/model",
			"rubric_version": "rubric-v3+test", "prompt_version": "prompt-v3+test",
			"cost_usd": 0.001,
		})
	}
	writeJSONLines(t, path, entries...)
}

func TestC7JudgeThreshold(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	tests := []struct {
		name         string
		failFidelity bool
		want         string
	}{
		{name: "Happy path: candidate matches the labels", failFidelity: false, want: "pass"},
		{name: "Error: candidate loses fidelity", failFidelity: true, want: "fail"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			judgeDir := filepath.Join(dir, "candidate", "judge")
			require.NoError(t, os.MkdirAll(judgeDir, 0o700))
			writeJudgeFixture(t, filepath.Join(judgeDir, "fifth_character_v1-tuning.jsonl"),
				filepath.Join("baselines", "judge", "rotulagem-ajuste.csv"), "tuning", testCase.failFidelity)
			writeJudgeFixture(t, filepath.Join(judgeDir, "fifth_character_v1-reserved.jsonl"),
				filepath.Join("baselines", "judge", "rotulagem-reservadas.csv"), "reserved", testCase.failFidelity)
			outJSON := filepath.Join(dir, "summary.json")
			cmd := exec.CommandContext(t.Context(), node, "c7-report.mjs",
				"--work", dir, "--cap", "10.00", "--out-md", filepath.Join(dir, "report.md"), "--out-json", outJSON)
			_, _ = cmd.CombinedOutput()
			raw, err := os.ReadFile(outJSON)
			require.NoError(t, err)
			var summary struct {
				Judge struct {
					Status string `json:"status"`
				} `json:"judge"`
			}
			require.NoError(t, json.Unmarshal(raw, &summary))
			assert.Equal(t, testCase.want, summary.Judge.Status)
		})
	}
}

func writeC7RepetitionFull(t *testing.T, work, pass, block string, cost float64) {
	t.Helper()
	dir := filepath.Join(work, pass, "repetition-"+block)
	require.NoError(t, os.MkdirAll(dir, 0o700))
	categories := map[string][]string{
		"character": {"spells", "skills", "features", "equipment"},
		"npc":       {"skills", "features", "actions", "resources"},
		"enemy":     {"skills", "features", "actions", "resources"},
	}[block]
	values := map[string]any{}
	for _, category := range categories {
		values[category] = map[string]any{"mean_jaccard": 0.1}
	}
	report := map[string]any{
		"blocks": []any{map[string]any{
			"id":         block,
			"categories": values,
			"cost":       map[string]any{"total": cost},
		}},
	}
	encoded, err := json.Marshal(report)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "repetition-report.json"), encoded, 0o600))
}

func TestC7PassRateIsInformative(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	judgeDir := filepath.Join(dir, "candidate", "judge")
	require.NoError(t, os.MkdirAll(judgeDir, 0o700))
	writeJudgeFixture(t, filepath.Join(judgeDir, "fifth_character_v1-tuning.jsonl"),
		filepath.Join("baselines", "judge", "rotulagem-ajuste.csv"), "tuning", false)
	writeJudgeFixture(t, filepath.Join(judgeDir, "fifth_character_v1-reserved.jsonl"),
		filepath.Join("baselines", "judge", "rotulagem-reservadas.csv"), "reserved", false)
	for _, pass := range []string{"candidate", "control"} {
		for _, suite := range []string{"fifth_character_v1", "fifth_stat_block_v1", "fifth_enemy_v1"} {
			passRate := 95.0
			if pass == "candidate" {
				passRate = 89.9
			}
			writeC7Metrics(t, dir, pass, suite, 1.0, 100, passRate)
		}
		for _, block := range []string{"character", "npc", "enemy"} {
			writeC7RepetitionFull(t, dir, pass, block, 0.1)
		}
	}
	outJSON := filepath.Join(dir, "summary-pass.json")
	cmd := exec.CommandContext(t.Context(), node, "c7-report.mjs",
		"--work", dir, "--cap", "10.00", "--out-md", filepath.Join(dir, "report-pass.md"), "--out-json", outJSON)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	raw, err := os.ReadFile(outJSON)
	require.NoError(t, err)
	var summary struct {
		Overall          string `json:"overall"`
		StandardPassRate struct {
			Status string `json:"status"`
		} `json:"standard_pass_rate"`
	}
	require.NoError(t, json.Unmarshal(raw, &summary))
	assert.Equal(t, "pass", summary.Overall)
	assert.Equal(t, "info", summary.StandardPassRate.Status)

	for _, suite := range []string{"fifth_character_v1", "fifth_stat_block_v1", "fifth_enemy_v1"} {
		writeC7Metrics(t, dir, "candidate", suite, 1.5, 100, 95)
	}
	outJSON = filepath.Join(dir, "summary-cost.json")
	cmd = exec.CommandContext(t.Context(), node, "c7-report.mjs",
		"--work", dir, "--cap", "10.00", "--out-md", filepath.Join(dir, "report-cost.md"), "--out-json", outJSON)
	out, err = cmd.CombinedOutput()
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr, string(out))
	raw, err = os.ReadFile(outJSON)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &summary))
	assert.Equal(t, "fail", summary.Overall)
	assert.Equal(t, "info", summary.StandardPassRate.Status)
}

func TestC7JaccardRecalculatesControlWithBranchExclusion(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	baseline := map[string]any{
		"target_jaccard_change": -0.2,
		"blocks": map[string]any{"character": map[string]any{"categories": map[string]any{
			"spells": map[string]any{"mean_jaccard": map[string]any{"average": 0.5, "noise": 0.0}},
		}}},
	}
	baselinePath := filepath.Join(dir, "baseline.json")
	writeJSON(t, baselinePath, baseline)
	work := filepath.Join(dir, "work")
	candidateDir := filepath.Join(work, "candidate", "repetition-character")
	controlDir := filepath.Join(work, "control", "repetition-character")
	require.NoError(t, os.MkdirAll(candidateDir, 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(controlDir, "samples", "character", "character-vague-01"), 0o700))
	writeJSON(t, filepath.Join(candidateDir, "repetition-report.json"), map[string]any{"blocks": []any{map[string]any{
		"id": "character", "categories": map[string]any{"spells": map[string]any{"mean_jaccard": 0.5}},
	}}})
	writeJSON(t, filepath.Join(controlDir, "repetition-report.json"), map[string]any{"blocks": []any{map[string]any{
		"id": "character", "categories": map[string]any{"spells": map[string]any{"mean_jaccard": 0.5}},
	}}})
	for sample, spells := range map[string][]string{
		"sample-01.json": {"Acid Splash"},
		"sample-02.json": {"Fire Bolt"},
	} {
		writeJSON(t, filepath.Join(controlDir, "samples", "character", "character-vague-01", sample), map[string]any{
			"spells": map[string]any{"list": map[string]any{
				"a": map[string]any{"name": spells[0]},
			}},
		})
	}
	outJSON := filepath.Join(dir, "summary.json")
	cmd := exec.CommandContext(t.Context(), node, "c7-report.mjs",
		"--work", work, "--cap", "0.60", "--repetition-baseline", baselinePath,
		"--repetition-cases", filepath.Join("repetition", "cases.json"),
		"--out-md", filepath.Join(dir, "report.md"), "--out-json", outJSON)
	_, _ = cmd.CombinedOutput()
	raw, err := os.ReadFile(outJSON)
	require.NoError(t, err)
	var summary struct {
		Jaccard struct {
			Rows []struct {
				Block           string `json:"block"`
				Category        string `json:"category"`
				ReferenceSource string `json:"reference_source"`
			} `json:"rows"`
		} `json:"jaccard"`
	}
	require.NoError(t, json.Unmarshal(raw, &summary))
	found := false
	for _, row := range summary.Jaccard.Rows {
		if row.Block == "character" && row.Category == "spells" {
			found = true
			assert.Equal(t, "same-day control", row.ReferenceSource)
		}
	}
	assert.True(t, found)
}
