package generation

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

func TestC7CharacterJaccardIsInformative(t *testing.T) {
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
		{name: "Happy path: well below the target", candidate: 0.10, want: "info"},
		{name: "Edge: above target within baseline noise", candidate: 0.30, want: "info"},
		{name: "Error: above target beyond noise", candidate: 0.50, want: "info"},
		{name: "Error: maximum repetition", candidate: 1.00, want: "info"},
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
					Status   string `json:"status"`
					Decision string `json:"decision"`
					Rows     []struct {
						Block    string `json:"block"`
						Category string `json:"category"`
						Status   string `json:"status"`
						Detail   string `json:"detail"`
					} `json:"rows"`
				} `json:"jaccard"`
			}
			require.NoError(t, json.Unmarshal(raw, &summary))
			assert.Equal(t, "info", summary.Jaccard.Status)
			assert.Contains(t, summary.Jaccard.Decision, "user decision 11/12")
			found := false
			for _, row := range summary.Jaccard.Rows {
				if row.Block == "character" && row.Category == "spells" {
					found = true
					assert.Equal(t, testCase.want, row.Status, row.Detail)
				}
			}
			assert.True(t, found, "character spells row missing")
			markdown, err := os.ReadFile(filepath.Join(dir, "report.md"))
			require.NoError(t, err)
			assert.Contains(t, string(markdown), "Jaccard is informative in all blocks")
			assert.Contains(t, string(markdown), "| Block | Category | Candidate | n | Reference | n control |")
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

func writeSameDayControlJudge(t *testing.T, dir string) {
	t.Helper()
	controlJudgeDir := filepath.Join(dir, "control", "judge")
	require.NoError(t, os.MkdirAll(controlJudgeDir, 0o700))
	writeJudgeFixture(t, filepath.Join(controlJudgeDir, "fifth_character_v1-tuning.jsonl"),
		filepath.Join("baselines", "judge", "rotulagem-ajuste.csv"), "tuning", false)
	writeJudgeFixture(t, filepath.Join(controlJudgeDir, "fifth_character_v1-reserved.jsonl"),
		filepath.Join("baselines", "judge", "rotulagem-reservadas.csv"), "reserved", false)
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

type judgeCaseRow struct {
	ID    string `json:"id"`
	Suite string `json:"suite"`
	Split string `json:"split"`
}

type judgeGateRow struct {
	Split         string   `json:"split"`
	Criterion     string   `json:"criterion"`
	Status        string   `json:"status"`
	Detail        string   `json:"detail"`
	Pairs         int      `json:"pairs"`
	Expected      int      `json:"expected"`
	CandidateMean *float64 `json:"candidateMean"`
	ControlMean   *float64 `json:"controlMean"`
	Delta         *float64 `json:"delta"`
	Informative   bool     `json:"informative"`
}

type judgeAdjust func(id, criterion string, score int) (int, bool)

func judgeCaseRows(t *testing.T) []judgeCaseRow {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("judge", "cases.jsonl"))
	require.NoError(t, err)
	var rows []judgeCaseRow
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var row judgeCaseRow
		require.NoError(t, json.Unmarshal([]byte(line), &row))
		rows = append(rows, row)
	}
	return rows
}

func judgeIDsOfSplit(t *testing.T, split string) map[string]bool {
	t.Helper()
	ids := map[string]bool{}
	for _, row := range judgeCaseRows(t) {
		if row.Split == split {
			ids[row.ID] = true
		}
	}
	return ids
}

func judgeLabelScores(t *testing.T) map[string]map[string]int {
	t.Helper()
	columns := map[string]string{
		"fidelity": "fidelidade_1_3", "coherence": "coerencia_1_3",
		"specificity": "especificidade_1_3", "language": "idioma_1_3",
	}
	scores := map[string]map[string]int{}
	for _, path := range []string{
		filepath.Join("baselines", "judge", "rotulagem-ajuste.csv"),
		filepath.Join("baselines", "judge", "rotulagem-reservadas.csv"),
	} {
		raw, err := os.ReadFile(path)
		require.NoError(t, err)
		reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})))
		reader.Comma = ';'
		rows, err := reader.ReadAll()
		require.NoError(t, err)
		index := map[string]int{}
		for idx, name := range rows[0] {
			index[name] = idx
		}
		for _, row := range rows[1:] {
			entry := map[string]int{}
			for criterion, column := range columns {
				var value int
				_, scanErr := fmt.Sscan(row[index[column]], &value)
				require.NoError(t, scanErr)
				entry[criterion] = value
			}
			scores[row[0]] = entry
		}
	}
	return scores
}

func writeJudgeSide(t *testing.T, dir, side string, adjust judgeAdjust) {
	t.Helper()
	labels := judgeLabelScores(t)
	files := map[string][]any{}
	for _, item := range judgeCaseRows(t) {
		scores := map[string]any{}
		judged := true
		for _, criterion := range []string{"fidelity", "coherence", "specificity", "language"} {
			score, ok := adjust(item.ID, criterion, labels[item.ID][criterion])
			if !ok {
				judged = false
				break
			}
			scores[criterion] = map[string]any{"justification": "fixture", "score": score}
		}
		entry := map[string]any{
			"id": item.ID, "suite": item.Suite, "split": item.Split, "status": "judged",
			"iteration": 1, "model": "test/model", "rubric_version": "rubric-v4+test",
			"prompt_version": "prompt-v4+test", "cost_usd": 0.001,
		}
		if !judged {
			entry["status"] = "not_judged"
		} else {
			entry["scores"] = scores
		}
		path := filepath.Join(dir, side, "judge", item.Suite+"-"+item.Split+".jsonl")
		files[path] = append(files[path], entry)
	}
	for path, entries := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		writeJSONLines(t, path, entries...)
	}
}

func runJudgeGate(t *testing.T, dir string) (string, []judgeGateRow) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	outJSON := filepath.Join(dir, "summary.json")
	cmd := exec.CommandContext(t.Context(), node, "c7-report.mjs",
		"--work", dir, "--cap", "10.00", "--out-md", filepath.Join(dir, "report.md"), "--out-json", outJSON)
	_, _ = cmd.CombinedOutput()
	raw, err := os.ReadFile(outJSON)
	require.NoError(t, err)
	var summary struct {
		Judge struct {
			Status string         `json:"status"`
			Rows   []judgeGateRow `json:"rows"`
		} `json:"judge"`
	}
	require.NoError(t, json.Unmarshal(raw, &summary))
	return summary.Judge.Status, summary.Judge.Rows
}

func judgeRowFor(t *testing.T, rows []judgeGateRow, split, criterion string) judgeGateRow {
	t.Helper()
	for _, row := range rows {
		if row.Split == split && row.Criterion == criterion {
			return row
		}
	}
	require.FailNow(t, "no judge row", "%s %s", split, criterion)
	return judgeGateRow{}
}

func identityJudge(_ string, _ string, score int) (int, bool) {
	return score, true
}

func lowerTuningFidelity(t *testing.T, drops int) judgeAdjust {
	tuning := judgeIDsOfSplit(t, "tuning")
	left := drops
	return func(id, criterion string, score int) (int, bool) {
		if criterion == "fidelity" && tuning[id] && score == 3 && left > 0 {
			left--
			return 2, true
		}
		return score, true
	}
}

func TestC7PairedJudgeGate(t *testing.T) {
	t.Run("Happy path: a candidate equal to the control passes the judge gate", func(t *testing.T) {
		dir := t.TempDir()
		writeJudgeSide(t, dir, "candidate", identityJudge)
		writeJudgeSide(t, dir, "control", identityJudge)
		status, rows := runJudgeGate(t, dir)
		assert.Equal(t, "pass", status)
		assert.Len(t, rows, 8)
		row := judgeRowFor(t, rows, "tuning", "fidelity")
		assert.Equal(t, 20, row.Pairs)
		assert.Equal(t, 20, row.Expected)
		require.NotNil(t, row.Delta)
		assert.InDelta(t, 0.0, *row.Delta, 1e-9)
	})

	t.Run("Happy path: a candidate exactly 0.10 below the control mean still passes", func(t *testing.T) {
		dir := t.TempDir()
		writeJudgeSide(t, dir, "candidate", lowerTuningFidelity(t, 2))
		writeJudgeSide(t, dir, "control", identityJudge)
		status, rows := runJudgeGate(t, dir)
		assert.Equal(t, "pass", status)
		row := judgeRowFor(t, rows, "tuning", "fidelity")
		assert.Equal(t, "pass", row.Status)
		require.NotNil(t, row.Delta)
		assert.InDelta(t, -0.10, *row.Delta, 1e-9)
	})

	t.Run("Error: a candidate 0.20 below the control mean fails the judge gate", func(t *testing.T) {
		dir := t.TempDir()
		writeJudgeSide(t, dir, "candidate", lowerTuningFidelity(t, 4))
		writeJudgeSide(t, dir, "control", identityJudge)
		status, rows := runJudgeGate(t, dir)
		assert.Equal(t, "fail", status)
		assert.Equal(t, "fail", judgeRowFor(t, rows, "tuning", "fidelity").Status)
	})

	t.Run("Error: a candidate case without a judged pair is not measured, never a pass", func(t *testing.T) {
		dir := t.TempDir()
		tuning := judgeIDsOfSplit(t, "tuning")
		var missing string
		for id := range tuning {
			if id < "A99" && (missing == "" || id < missing) {
				missing = id
			}
		}
		writeJudgeSide(t, dir, "candidate", func(id, _ string, score int) (int, bool) {
			return score, id != missing
		})
		writeJudgeSide(t, dir, "control", identityJudge)
		status, rows := runJudgeGate(t, dir)
		assert.NotEqual(t, "pass", status)
		assert.Equal(t, "not measured", status)
		row := judgeRowFor(t, rows, "tuning", "fidelity")
		assert.Equal(t, "not measured", row.Status)
		assert.Equal(t, 19, row.Pairs)
		assert.Contains(t, row.Detail, missing)
	})

	t.Run("Error: a control case without a judged pair is not measured, never a pass", func(t *testing.T) {
		dir := t.TempDir()
		writeJudgeSide(t, dir, "candidate", identityJudge)
		writeJudgeSide(t, dir, "control", func(id, _ string, score int) (int, bool) {
			return score, id != "R01"
		})
		status, rows := runJudgeGate(t, dir)
		assert.Equal(t, "not measured", status)
		row := judgeRowFor(t, rows, "reserved", "coherence")
		assert.Equal(t, "not measured", row.Status)
		assert.Equal(t, 9, row.Pairs)
		assert.Equal(t, 10, row.Expected)
	})

	t.Run("Error: a missing control side is not measured, never a pass", func(t *testing.T) {
		dir := t.TempDir()
		writeJudgeSide(t, dir, "candidate", identityJudge)
		status, _ := runJudgeGate(t, dir)
		assert.Equal(t, "not measured", status)
	})

	t.Run("Edge: a specificity drop is informative and does not fail the gate", func(t *testing.T) {
		dir := t.TempDir()
		writeJudgeSide(t, dir, "candidate", func(_ string, criterion string, score int) (int, bool) {
			if criterion == "specificity" {
				return 1, true
			}
			return score, true
		})
		writeJudgeSide(t, dir, "control", identityJudge)
		status, rows := runJudgeGate(t, dir)
		assert.Equal(t, "pass", status)
		row := judgeRowFor(t, rows, "tuning", "specificity")
		assert.True(t, row.Informative)
		assert.Equal(t, "info", row.Status)
	})

	t.Run("Error: a reserved fidelity drop of 0.30 fails the gate, as in the round c7-20261213T142234Z", func(t *testing.T) {
		dir := t.TempDir()
		reserved := judgeIDsOfSplit(t, "reserved")
		drops := 3
		writeJudgeSide(t, dir, "candidate", func(id, criterion string, score int) (int, bool) {
			if criterion == "fidelity" && reserved[id] && score == 3 && drops > 0 {
				drops--
				return 2, true
			}
			return score, true
		})
		writeJudgeSide(t, dir, "control", identityJudge)
		status, rows := runJudgeGate(t, dir)
		assert.Equal(t, "fail", status)
		row := judgeRowFor(t, rows, "reserved", "fidelity")
		assert.Equal(t, "fail", row.Status)
		require.NotNil(t, row.Delta)
		assert.InDelta(t, -0.30, *row.Delta, 1e-9)
	})
}

func writeC7RepetitionFull(t *testing.T, work, pass, block string, cost, jaccard float64) {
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
		values[category] = map[string]any{"mean_jaccard": jaccard}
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
	writeSameDayControlJudge(t, dir)
	for _, pass := range []string{"candidate", "control"} {
		for _, suite := range []string{"fifth_character_v1", "fifth_stat_block_v1", "fifth_enemy_v1"} {
			passRate := 95.0
			if pass == "candidate" {
				passRate = 89.9
			}
			writeC7Metrics(t, dir, pass, suite, 1.0, 100, passRate)
		}
		for _, block := range []string{"character", "npc", "enemy"} {
			jaccard := 0.1
			if pass == "candidate" {
				jaccard = 1.0
			}
			writeC7RepetitionFull(t, dir, pass, block, 0.1, jaccard)
		}
	}
	repetitionBaseline, repetitionCases := writeC7PassRateRepetitionFixture(t, dir)
	outJSON := filepath.Join(dir, "summary-pass.json")
	cmd := exec.CommandContext(t.Context(), node, "c7-report.mjs",
		"--work", dir, "--cap", "10.00", "--repetition-baseline", repetitionBaseline,
		"--repetition-cases", repetitionCases,
		"--out-md", filepath.Join(dir, "report-pass.md"), "--out-json", outJSON)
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
		"--work", dir, "--cap", "10.00", "--repetition-baseline", repetitionBaseline,
		"--repetition-cases", repetitionCases,
		"--out-md", filepath.Join(dir, "report-cost.md"), "--out-json", outJSON)
	out, err = cmd.CombinedOutput()
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr, string(out))
	raw, err = os.ReadFile(outJSON)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &summary))
	assert.Equal(t, "fail", summary.Overall)
	assert.Equal(t, "info", summary.StandardPassRate.Status)
}

func writeC7PassRateRepetitionFixture(t *testing.T, dir string) (string, string) {
	t.Helper()
	baselinePath := filepath.Join(dir, "pass-baseline.json")
	writeJSON(t, baselinePath, map[string]any{
		"target_jaccard_change": -0.2,
		"blocks": map[string]any{
			"character": map[string]any{"categories": map[string]any{"spells": map[string]any{"mean_jaccard": map[string]any{"average": 0.5, "noise": 0.0}}}},
			"npc":       map[string]any{"categories": map[string]any{"skills": map[string]any{"mean_jaccard": map[string]any{"average": 0.5, "noise": 0.0}}}},
			"enemy":     map[string]any{"categories": map[string]any{"actions": map[string]any{"mean_jaccard": map[string]any{"average": 0.5, "noise": 0.0}}}},
		},
	})
	casesPath := filepath.Join(dir, "pass-cases.json")
	blocks := []any{}
	for _, block := range []string{"character", "npc", "enemy"} {
		template, kind := "fifth_character_v1", "character"
		if block == "npc" {
			template, kind = "fifth_stat_block_v1", "npc"
		}
		if block == "enemy" {
			template, kind = "fifth_enemy_v1", "enemy"
		}
		blocks = append(blocks, map[string]any{
			"id": block, "template_id": template, "kind": kind, "samples": 2,
			"concepts": []any{map[string]any{
				"id": "concept-01", "profile": "specific", "concept": "A test concept.",
				"fixed": map[string]any{"spells": []string{}, "skills": []string{}, "features": []string{}, "equipment": []string{}},
			}},
		})
		samplesDir := filepath.Join(dir, "control", "repetition-"+block, "samples", block, "concept-01")
		require.NoError(t, os.MkdirAll(samplesDir, 0o700))
		samples := map[string]string{
			"character": `{"spells":{"list":{"a":{"name":"Acid Splash"}}}}`,
			"npc":       `{"skills":{"acrobatics":{"rank":1},"stealth":{"rank":0}}}`,
			"enemy":     `{"actions":{"list":{"a":{"name":"Bite"}}}}`,
		}
		other := map[string]string{
			"character": `{"spells":{"list":{"a":{"name":"Fire Bolt"}}}}`,
			"npc":       `{"skills":{"acrobatics":{"rank":0},"stealth":{"rank":1}}}`,
			"enemy":     `{"actions":{"list":{"a":{"name":"Claw"}}}}`,
		}
		require.NoError(t, os.WriteFile(filepath.Join(samplesDir, "sample-01.json"), []byte(samples[block]), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(samplesDir, "sample-02.json"), []byte(other[block]), 0o600))
	}
	writeJSON(t, casesPath, map[string]any{"blocks": blocks})
	return baselinePath, casesPath
}

type c7JaccardFixture struct {
	work         string
	baselinePath string
	casesPath    string
	outJSON      string
}

func writeC7JaccardFixture(t *testing.T, dir string, manifestSamples, candidateSamples int, samples map[string]string, controlMean float64) c7JaccardFixture {
	t.Helper()
	baseline := map[string]any{
		"target_jaccard_change": -0.2,
		"blocks": map[string]any{"character": map[string]any{"categories": map[string]any{
			"spells": map[string]any{"mean_jaccard": map[string]any{"average": 0.5, "noise": 0.0}},
		}}},
	}
	baselinePath := filepath.Join(dir, "baseline.json")
	writeJSON(t, baselinePath, baseline)
	casesPath := filepath.Join(dir, "cases.json")
	writeJSON(t, casesPath, map[string]any{"blocks": []any{map[string]any{
		"id": "character", "template_id": "fifth_character_v1", "kind": "character", "samples": manifestSamples,
		"concepts": []any{map[string]any{"id": "character-vague-01", "profile": "specific", "concept": "A test concept."}},
	}}})
	work := filepath.Join(dir, "work")
	candidateDir := filepath.Join(work, "candidate", "repetition-character")
	controlDir := filepath.Join(work, "control", "repetition-character")
	require.NoError(t, os.MkdirAll(candidateDir, 0o700))
	conceptDir := filepath.Join(controlDir, "samples", "character", "character-vague-01")
	require.NoError(t, os.MkdirAll(conceptDir, 0o700))
	writeJSON(t, filepath.Join(candidateDir, "repetition-report.json"), map[string]any{"blocks": []any{map[string]any{
		"id": "character", "valid_samples": candidateSamples, "details": []any{map[string]any{"id": "character-vague-01"}},
		"categories": map[string]any{"spells": map[string]any{"mean_jaccard": 0.5, "concepts": 1}},
	}}})
	writeJSON(t, filepath.Join(controlDir, "repetition-report.json"), map[string]any{"blocks": []any{map[string]any{
		"id": "character", "valid_samples": manifestSamples, "details": []any{map[string]any{"id": "character-vague-01"}},
		"categories": map[string]any{"spells": map[string]any{"mean_jaccard": controlMean, "concepts": 1}},
	}}})
	for name, content := range samples {
		require.NoError(t, os.WriteFile(filepath.Join(conceptDir, name), []byte(content), 0o600))
	}
	return c7JaccardFixture{work: work, baselinePath: baselinePath, casesPath: casesPath, outJSON: filepath.Join(dir, "summary.json")}
}

func (f c7JaccardFixture) run(t *testing.T) []struct {
	Block           string   `json:"block"`
	Category        string   `json:"category"`
	Baseline        *float64 `json:"baseline"`
	ReferenceSource string   `json:"reference_source"`
	Detail          string   `json:"detail"`
	Status          string   `json:"status"`
} {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "node", "c7-report.mjs",
		"--work", f.work, "--cap", "0.60", "--repetition-baseline", f.baselinePath,
		"--repetition-cases", f.casesPath,
		"--out-md", filepath.Join(filepath.Dir(f.outJSON), "report.md"), "--out-json", f.outJSON)
	_, _ = cmd.CombinedOutput()
	raw, err := os.ReadFile(f.outJSON)
	require.NoError(t, err)
	var summary struct {
		Jaccard struct {
			Rows []struct {
				Block           string   `json:"block"`
				Category        string   `json:"category"`
				Baseline        *float64 `json:"baseline"`
				ReferenceSource string   `json:"reference_source"`
				Detail          string   `json:"detail"`
				Status          string   `json:"status"`
			} `json:"rows"`
		} `json:"jaccard"`
	}
	require.NoError(t, json.Unmarshal(raw, &summary))
	return summary.Jaccard.Rows
}

func c7CharacterSpellsRow(t *testing.T, rows []struct {
	Block           string   `json:"block"`
	Category        string   `json:"category"`
	Baseline        *float64 `json:"baseline"`
	ReferenceSource string   `json:"reference_source"`
	Detail          string   `json:"detail"`
	Status          string   `json:"status"`
}) struct {
	Block           string   `json:"block"`
	Category        string   `json:"category"`
	Baseline        *float64 `json:"baseline"`
	ReferenceSource string   `json:"reference_source"`
	Detail          string   `json:"detail"`
	Status          string   `json:"status"`
} {
	t.Helper()
	for _, row := range rows {
		if row.Block == "character" && row.Category == "spells" {
			return row
		}
	}
	require.FailNow(t, "missing character spells row")
	return struct {
		Block           string   `json:"block"`
		Category        string   `json:"category"`
		Baseline        *float64 `json:"baseline"`
		ReferenceSource string   `json:"reference_source"`
		Detail          string   `json:"detail"`
		Status          string   `json:"status"`
	}{}
}

func TestC7JaccardRecalculatesControlWithBranchExclusion(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	fixture := writeC7JaccardFixture(t, t.TempDir(), 2, 2, map[string]string{
		"sample-01.json": `{"spells":{"list":{"a":{"name":"Acid Splash"}}}}`,
		"sample-02.json": `{"spells":{"list":{"a":{"name":"Fire Bolt"}}}}`,
	}, 0.5)
	row := c7CharacterSpellsRow(t, fixture.run(t))
	assert.Equal(t, "same-day control", row.ReferenceSource)
	assert.Equal(t, "info", row.Status)
	require.NotNil(t, row.Baseline)
	assert.InDelta(t, 0.0, *row.Baseline, 1e-9)
}

func TestC7JaccardDoesNotUseAStaleControlReport(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	t.Run("sample count mismatch", func(t *testing.T) {
		fixture := writeC7JaccardFixture(t, t.TempDir(), 10, 2, map[string]string{
			"sample-01.json": `{"spells":{"list":{"a":{"name":"Acid Splash"}}}}`,
			"sample-02.json": `{"spells":{"list":{"a":{"name":"Fire Bolt"}}}}`,
		}, 0.5)
		row := c7CharacterSpellsRow(t, fixture.run(t))
		assert.Equal(t, "info", row.Status)
		assert.Equal(t, "control sample count mismatch", row.ReferenceSource)
		assert.Nil(t, row.Baseline)
		assert.Contains(t, row.Detail, "candidate has")
	})
	t.Run("recalculation failure", func(t *testing.T) {
		fixture := writeC7JaccardFixture(t, t.TempDir(), 2, 2, map[string]string{
			"sample-01.json": `{"spells":{"list":{"a":{"name":"Acid Splash"}}}}`,
			"sample-02.json": `not json`,
		}, 0.5)
		row := c7CharacterSpellsRow(t, fixture.run(t))
		assert.Equal(t, "info", row.Status)
		assert.Equal(t, "control recalculation failed", row.ReferenceSource)
		assert.Nil(t, row.Baseline)
	})
	t.Run("candidate count differs", func(t *testing.T) {
		fixture := writeC7JaccardFixture(t, t.TempDir(), 2, 3, map[string]string{
			"sample-01.json": `{"spells":{"list":{"a":{"name":"Acid Splash"}}}}`,
			"sample-02.json": `{"spells":{"list":{"a":{"name":"Fire Bolt"}}}}`,
		}, 0.5)
		row := c7CharacterSpellsRow(t, fixture.run(t))
		assert.Equal(t, "info", row.Status)
		assert.Equal(t, "control sample count mismatch", row.ReferenceSource)
		assert.Contains(t, row.Detail, "candidate has 3 samples, control has 2")
	})
}

func TestC7NpcJaccardIsInformative(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	for _, tc := range []struct {
		name        string
		candidate   float64
		withControl bool
	}{
		{name: "Happy path: below the target", candidate: 0.10, withControl: true},
		{name: "Edge: above the target is still informative", candidate: 0.50, withControl: true},
		{name: "Edge: no same-day control is still informative", candidate: 0.10, withControl: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			baselinePath := filepath.Join(dir, "baseline.json")
			writeJSON(t, baselinePath, map[string]any{
				"target_jaccard_change": -0.2,
				"blocks": map[string]any{"npc": map[string]any{"categories": map[string]any{
					"skills":    map[string]any{"mean_jaccard": map[string]any{"average": 0.5, "noise": 0.0}},
					"resources": map[string]any{"mean_jaccard": map[string]any{"average": 0.5, "noise": 0.0}},
				}}},
			})
			casesPath := filepath.Join(dir, "cases.json")
			writeJSON(t, casesPath, map[string]any{"blocks": []any{map[string]any{
				"id": "npc", "template_id": "fifth_stat_block_v1", "kind": "npc", "samples": 2,
				"concepts": []any{map[string]any{
					"id": "concept-01", "profile": "specific", "concept": "A test npc.",
					"fixed": map[string]any{"spells": []string{}, "skills": []string{}, "features": []string{}, "equipment": []string{}},
				}},
			}}})
			work := filepath.Join(dir, "work")
			candidateDir := filepath.Join(work, "candidate", "repetition-npc")
			require.NoError(t, os.MkdirAll(candidateDir, 0o700))
			writeJSON(t, filepath.Join(candidateDir, "repetition-report.json"), map[string]any{"blocks": []any{map[string]any{
				"id": "npc", "valid_samples": 2, "details": []any{map[string]any{"id": "concept-01"}},
				"categories": map[string]any{
					"skills":    map[string]any{"mean_jaccard": tc.candidate, "concepts": 1},
					"resources": map[string]any{"concepts": 0},
				},
			}}})
			if tc.withControl {
				controlDir := filepath.Join(work, "control", "repetition-npc")
				samplesDir := filepath.Join(controlDir, "samples", "npc", "concept-01")
				require.NoError(t, os.MkdirAll(samplesDir, 0o700))
				writeJSON(t, filepath.Join(controlDir, "repetition-report.json"), map[string]any{"blocks": []any{map[string]any{
					"id": "npc", "valid_samples": 2, "details": []any{map[string]any{"id": "concept-01"}},
					"categories": map[string]any{
						"skills":    map[string]any{"mean_jaccard": 0.5, "concepts": 1},
						"resources": map[string]any{"concepts": 0},
					},
				}}})
				writeJSON(t, filepath.Join(samplesDir, "sample-01.json"), map[string]any{"skills": map[string]any{
					"acrobatics": map[string]any{"rank": 1}, "stealth": map[string]any{"rank": 1},
				}})
				writeJSON(t, filepath.Join(samplesDir, "sample-02.json"), map[string]any{"skills": map[string]any{
					"acrobatics": map[string]any{"rank": 1}, "perception": map[string]any{"rank": 1},
				}})
			}
			outJSON := filepath.Join(dir, "summary.json")
			cmd := exec.CommandContext(t.Context(), "node", "c7-report.mjs",
				"--work", work, "--cap", "0.60", "--repetition-baseline", baselinePath,
				"--repetition-cases", casesPath,
				"--out-md", filepath.Join(dir, "report.md"), "--out-json", outJSON)
			_, _ = cmd.CombinedOutput()
			raw, err := os.ReadFile(outJSON)
			require.NoError(t, err)
			var summary struct {
				Jaccard struct {
					Status string `json:"status"`
					Rows   []struct {
						Block    string   `json:"block"`
						Category string   `json:"category"`
						Status   string   `json:"status"`
						Baseline *float64 `json:"baseline"`
						Detail   string   `json:"detail"`
					} `json:"rows"`
				} `json:"jaccard"`
			}
			require.NoError(t, json.Unmarshal(raw, &summary))
			require.Len(t, summary.Jaccard.Rows, 2)
			var row, resources *struct {
				Block    string   `json:"block"`
				Category string   `json:"category"`
				Status   string   `json:"status"`
				Baseline *float64 `json:"baseline"`
				Detail   string   `json:"detail"`
			}
			for index := range summary.Jaccard.Rows {
				item := &summary.Jaccard.Rows[index]
				switch item.Category {
				case "skills":
					row = item
				case "resources":
					resources = item
				}
			}
			require.NotNil(t, row)
			require.NotNil(t, resources)
			assert.Equal(t, "info", row.Status, row.Detail)
			assert.Equal(t, "info", summary.Jaccard.Status)
			assert.Equal(t, "info", resources.Status)
			if tc.withControl {
				assert.Contains(t, resources.Detail, "no free choices")
			}
		})
	}
}

func TestC7CharacterJaccardRejectsDifferentControlConcepts(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	fixture := writeC7JaccardFixture(t, t.TempDir(), 2, 2, map[string]string{
		"sample-01.json": `{"spells":{"list":{"a":{"name":"Acid Splash"}}}}`,
		"sample-02.json": `{"spells":{"list":{"a":{"name":"Fire Bolt"}}}}`,
	}, 0.5)
	candidatePath := filepath.Join(fixture.work, "candidate", "repetition-character", "repetition-report.json")
	writeJSON(t, candidatePath, map[string]any{"blocks": []any{map[string]any{
		"id": "character", "valid_samples": 2, "details": []any{map[string]any{"id": "character-other-01"}},
		"categories": map[string]any{"spells": map[string]any{"mean_jaccard": 0.5, "concepts": 1}},
	}}})
	row := c7CharacterSpellsRow(t, fixture.run(t))
	assert.Equal(t, "info", row.Status)
	assert.Equal(t, "control concept mismatch", row.ReferenceSource)
	assert.Nil(t, row.Baseline)
	assert.Contains(t, row.Detail, "concepts differ")
}

func TestC7DeliveredLegalityAndFinalFailureStillFail(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	judgeDir := filepath.Join(dir, "candidate", "judge")
	require.NoError(t, os.MkdirAll(judgeDir, 0o700))
	writeJudgeFixture(t, filepath.Join(judgeDir, "fifth_character_v1-tuning.jsonl"),
		filepath.Join("baselines", "judge", "rotulagem-ajuste.csv"), "tuning", false)
	writeJudgeFixture(t, filepath.Join(judgeDir, "fifth_character_v1-reserved.jsonl"),
		filepath.Join("baselines", "judge", "rotulagem-reservadas.csv"), "reserved", false)
	writeSameDayControlJudge(t, dir)
	for _, pass := range []string{"candidate", "control"} {
		for _, suite := range []string{"fifth_character_v1", "fifth_stat_block_v1", "fifth_enemy_v1"} {
			writeC7Metrics(t, dir, pass, suite, 1.0, 100, 95)
		}
		for _, block := range []string{"character", "npc", "enemy"} {
			writeC7RepetitionFull(t, dir, pass, block, 0.1, 0.1)
		}
	}
	repetitionBaseline, repetitionCases := writeC7PassRateRepetitionFixture(t, dir)
	run := func() struct {
		Overall   string `json:"overall"`
		Delivered struct {
			Status string `json:"status"`
		} `json:"delivered"`
		FinalFailure struct {
			Status string `json:"status"`
		} `json:"final_failure"`
	} {
		outJSON := filepath.Join(dir, "summary-fail.json")
		cmd := exec.CommandContext(t.Context(), "node", "c7-report.mjs",
			"--work", dir, "--cap", "10.00", "--repetition-baseline", repetitionBaseline,
			"--repetition-cases", repetitionCases,
			"--out-md", filepath.Join(dir, "report-fail.md"), "--out-json", outJSON)
		_, _ = cmd.CombinedOutput()
		raw, err := os.ReadFile(outJSON)
		require.NoError(t, err)
		var summary struct {
			Overall   string `json:"overall"`
			Delivered struct {
				Status string `json:"status"`
			} `json:"delivered"`
			FinalFailure struct {
				Status string `json:"status"`
			} `json:"final_failure"`
		}
		require.NoError(t, json.Unmarshal(raw, &summary))
		return summary
	}
	reportPath := filepath.Join(dir, "candidate", "standard", "report-fifth_character_v1.json")
	rewrite := func(field string, value any) {
		raw, err := os.ReadFile(reportPath)
		require.NoError(t, err)
		var report map[string]any
		require.NoError(t, json.Unmarshal(raw, &report))
		report[field] = value
		writeJSON(t, reportPath, report)
	}

	assert.Equal(t, "pass", run().Overall)
	rewrite("delivered_illegal", 3)
	summary := run()
	assert.Equal(t, "fail", summary.Overall)
	assert.Equal(t, "fail", summary.Delivered.Status)
	rewrite("delivered_illegal", 0)
	rewrite("final_failure_rate", 0.2)
	summary = run()
	assert.Equal(t, "fail", summary.Overall)
	assert.Equal(t, "fail", summary.FinalFailure.Status)
}

func TestC7CostScopeStandardMeasuresWithoutRepetition(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	judgeDir := filepath.Join(dir, "candidate", "judge")
	require.NoError(t, os.MkdirAll(judgeDir, 0o700))
	writeJudgeFixture(t, filepath.Join(judgeDir, "fifth_character_v1-tuning.jsonl"),
		filepath.Join("baselines", "judge", "rotulagem-ajuste.csv"), "tuning", false)
	writeJudgeFixture(t, filepath.Join(judgeDir, "fifth_character_v1-reserved.jsonl"),
		filepath.Join("baselines", "judge", "rotulagem-reservadas.csv"), "reserved", false)
	writeSameDayControlJudge(t, dir)
	for _, pass := range []string{"candidate", "control"} {
		for _, suite := range []string{"fifth_character_v1", "fifth_stat_block_v1", "fifth_enemy_v1"} {
			writeC7Metrics(t, dir, pass, suite, 1.0, 100, 95)
		}
	}
	run := func(scope string) struct {
		Overall string `json:"overall"`
		Cost    struct {
			Status string `json:"status"`
			Scope  string `json:"scope"`
		} `json:"cost"`
	} {
		outJSON := filepath.Join(dir, "summary-cost-"+scope+".json")
		cmd := exec.CommandContext(t.Context(), "node", "c7-report.mjs",
			"--work", dir, "--cap", "10.00", "--cost-scope", scope,
			"--out-md", filepath.Join(dir, "report-cost-"+scope+".md"), "--out-json", outJSON)
		_, _ = cmd.CombinedOutput()
		raw, err := os.ReadFile(outJSON)
		require.NoError(t, err)
		var summary struct {
			Overall string `json:"overall"`
			Cost    struct {
				Status string `json:"status"`
				Scope  string `json:"scope"`
			} `json:"cost"`
		}
		require.NoError(t, json.Unmarshal(raw, &summary))
		return summary
	}
	summary := run("standard")
	assert.Equal(t, "standard", summary.Cost.Scope)
	assert.Equal(t, "pass", summary.Cost.Status)
	assert.Equal(t, "pass", summary.Overall)
	assert.Equal(t, "not measured", run("total").Cost.Status)

	for _, suite := range []string{"fifth_character_v1", "fifth_stat_block_v1", "fifth_enemy_v1"} {
		writeC7Metrics(t, dir, "candidate", suite, 1.5, 100, 95)
	}
	summary = run("standard")
	assert.Equal(t, "fail", summary.Cost.Status)
	assert.Equal(t, "fail", summary.Overall)
}
