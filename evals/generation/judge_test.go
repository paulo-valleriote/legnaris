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

func TestJudgeInfo(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	for split, want := range map[string]int{"tuning": 20, "reserved": 10} {
		cmd := exec.CommandContext(t.Context(), node, "judge/run.mjs", "--info", "--split", split)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		var info struct {
			Cases           int            `json:"cases"`
			Counts          map[string]int `json:"counts"`
			Model           string         `json:"model"`
			RubricVersion   string         `json:"rubric_version"`
			PromptVersion   string         `json:"prompt_version"`
			ReasoningEffort string         `json:"reasoning_effort"`
			MaxTokens       int            `json:"max_tokens"`
			Temperature     int            `json:"temperature"`
			Cap             float64        `json:"cap"`
		}
		require.NoError(t, json.Unmarshal(out, &info))
		assert.Equal(t, want, info.Cases)
		assert.Equal(t, "deepseek/deepseek-v4.1-flash-1017", info.Model)
		assert.Equal(t, "medium", info.ReasoningEffort)
		assert.Equal(t, 16000, info.MaxTokens)
		assert.Zero(t, info.Temperature)
		assert.InDelta(t, 1.0, info.Cap, 1e-9)
		assert.NotEmpty(t, info.RubricVersion)
		assert.NotEmpty(t, info.PromptVersion)
	}
}

func TestJudgeRunWithResponses(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	casesPath := filepath.Join(dir, "cases.jsonl")
	writeJSONLine(t, casesPath, map[string]any{
		"id": "X1", "suite": "fifth_character_v1", "split": "tuning",
		"concept": "A test concept", "sheet": map[string]any{"identity": map[string]any{"name": "Test"}},
	})
	responsesPath := filepath.Join(dir, "responses.jsonl")
	writeJSONLine(t, responsesPath, map[string]any{
		"id":      "X1",
		"content": `{"fidelity":{"justification":"clear","score":3},"coherence":{"justification":"coherent","score":2},"specificity":{"justification":"specific","score":3},"language":{"justification":"natural","score":3}}`,
		"usage":   map[string]any{"cost": 0.001},
		"model":   "test/model",
	})
	outputPath := filepath.Join(dir, "judge.jsonl")
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	cmd := exec.CommandContext(t.Context(), node, "judge/run.mjs",
		"--cases", casesPath, "--split", "tuning", "--suite", "fifth_character_v1",
		"--output", outputPath, "--ledger", ledgerPath, "--responses", responsesPath, "--cap", "1.00")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	data, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	var entry struct {
		Status        string         `json:"status"`
		Scores        map[string]any `json:"scores"`
		Model         string         `json:"model"`
		RubricVersion string         `json:"rubric_version"`
		PromptVersion string         `json:"prompt_version"`
		Attempts      int            `json:"attempts"`
		CostUSD       float64        `json:"cost_usd"`
	}
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(data), &entry))
	assert.Equal(t, "judged", entry.Status)
	assert.Equal(t, "test/model", entry.Model)
	assert.Equal(t, 1, entry.Attempts)
	assert.InDelta(t, 0.001, entry.CostUSD, 1e-9)
	assert.NotEmpty(t, entry.RubricVersion)
	assert.NotEmpty(t, entry.PromptVersion)
	assert.InDelta(t, 3.0, entry.Scores["fidelity"].(map[string]any)["score"], 0)
}

func TestJudgeInvalidResponse(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	casesPath := filepath.Join(dir, "cases.jsonl")
	writeJSONLine(t, casesPath, map[string]any{
		"id": "X1", "suite": "fifth_character_v1", "split": "tuning",
		"concept": "A test concept", "sheet": map[string]any{},
	})
	responsesPath := filepath.Join(dir, "responses.jsonl")
	writeJSONLine(t, responsesPath, map[string]any{
		"id": "X1", "content": "not json", "usage": map[string]any{"cost": 0.001}, "model": "test/model",
	})
	outputPath := filepath.Join(dir, "judge.jsonl")
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	cmd := exec.CommandContext(t.Context(), node, "judge/run.mjs",
		"--cases", casesPath, "--split", "tuning", "--suite", "fifth_character_v1",
		"--output", outputPath, "--ledger", ledgerPath, "--responses", responsesPath, "--cap", "1.00")
	out, err := cmd.CombinedOutput()
	require.Error(t, err, string(out))

	data, readErr := os.ReadFile(outputPath)
	require.NoError(t, readErr)
	var entry struct {
		Status   string `json:"status"`
		Attempts int    `json:"attempts"`
		Scores   any    `json:"scores"`
		Error    string `json:"error"`
	}
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(data), &entry))
	assert.Equal(t, "not_judged", entry.Status)
	assert.Equal(t, 3, entry.Attempts)
	assert.Nil(t, entry.Scores)
	assert.NotEmpty(t, entry.Error)
}

func TestJudgeReport(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	labelsPath := filepath.Join("baselines", "judge", "rotulagem-reservadas.csv")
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

	dir := t.TempDir()
	judgePath := filepath.Join(dir, "judge.jsonl")
	var lines []string
	for _, row := range rows[1:] {
		id := row[0]
		scores := map[string]any{}
		for _, field := range []struct{ judge, label string }{
			{"fidelity", "fidelidade_1_3"}, {"coherence", "coerencia_1_3"},
			{"specificity", "especificidade_1_3"}, {"language", "idioma_1_3"},
		} {
			var score int
			_, scanErr := fmt.Sscan(row[index[field.label]], &score)
			require.NoError(t, scanErr)
			scores[field.judge] = map[string]any{"justification": "fixture", "score": score}
		}
		encoded, err := json.Marshal(map[string]any{
			"id": id, "suite": "fifth_character_v1", "split": "reserved", "status": "judged",
			"iteration": 1, "scores": scores, "model": "test/model",
			"rubric_version": "rubric-v1+test", "prompt_version": "prompt-v1+test",
			"cost_usd": 0.001,
		})
		require.NoError(t, err)
		lines = append(lines, string(encoded))
	}
	require.NoError(t, os.WriteFile(judgePath, []byte(strings.Join(lines, "\n")+"\n"), 0o600))

	jsonPath := filepath.Join(dir, "report.json")
	cmd := exec.CommandContext(t.Context(), node, "judge/report.mjs",
		"--labels", labelsPath, "--split", "reserved", "--judges", judgePath, "--json", jsonPath)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	jsonRaw, err := os.ReadFile(jsonPath)
	require.NoError(t, err)
	var summary struct {
		Overall []struct {
			Key       string  `json:"key"`
			ExactRate float64 `json:"exactRate"`
		} `json:"overall"`
	}
	require.NoError(t, json.Unmarshal(jsonRaw, &summary))
	require.Len(t, summary.Overall, 4)
	assert.Equal(t, "fidelity", summary.Overall[0].Key)
	assert.InDelta(t, 100.0, summary.Overall[0].ExactRate, 1e-9)
	report := string(out)
	assert.Contains(t, report, "| Fidelity | 10 | 10 | 100.0% | 0 | 0.0% |")
	assert.Contains(t, report, "| Coherence | 10 | 10 | 100.0% | 0 | 0.0% |")
	assert.Contains(t, report, "Fidelity: PASS")
}

func TestCandidateCasesReplaceSheets(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	casesPath := filepath.Join(dir, "cases.jsonl")
	writeJSONLines(t, casesPath,
		map[string]any{
			"id": "A01", "suite": "fifth_enemy_v1", "split": "tuning",
			"concept": "match", "sheet": map[string]any{"identity": map[string]any{"name": "old"}},
		},
		map[string]any{
			"id": "A02", "suite": "fifth_enemy_v1", "split": "tuning",
			"concept": "missing", "sheet": map[string]any{"identity": map[string]any{"name": "old"}},
		})
	tracePath := filepath.Join(dir, "trace.jsonl")
	writeJSONLine(t, tracePath, map[string]any{
		"concept": "match", "status": "repair", "assembled_sheet": map[string]any{"identity": map[string]any{"name": "repair"}},
	})
	writeJSONLine(t, tracePath, map[string]any{
		"concept": "match", "status": "success", "assembled_sheet": map[string]any{"identity": map[string]any{"name": "candidate"}},
	})
	outPath := filepath.Join(dir, "candidate.jsonl")
	cmd := exec.CommandContext(t.Context(), node, "judge/candidate-cases.mjs",
		"--cases", casesPath, "--trace", tracePath, "--suite", "fifth_enemy_v1", "--out", outPath)
	stdout, err := cmd.CombinedOutput()
	require.NoError(t, err, string(stdout))
	rows := strings.Split(strings.TrimSpace(string(mustReadFile(t, outPath))), "\n")
	require.Len(t, rows, 1)
	var row struct {
		ID    string         `json:"id"`
		Sheet map[string]any `json:"sheet"`
	}
	require.NoError(t, json.Unmarshal([]byte(rows[0]), &row))
	assert.Equal(t, "A01", row.ID)
	identity, _ := row.Sheet["identity"].(map[string]any)
	assert.Equal(t, "candidate", identity["name"])
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	return raw
}

func writeJSONLines(t *testing.T, path string, values ...any) {
	t.Helper()
	lines := make([]string, 0, len(values))
	for _, value := range values {
		encoded, err := json.Marshal(value)
		require.NoError(t, err)
		lines = append(lines, string(encoded))
	}
	require.NoError(t, os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600))
}

func writeJSONLine(t *testing.T, path string, value any) {
	t.Helper()
	encoded, err := json.Marshal(value)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, append(encoded, '\n'), 0o600))
}
