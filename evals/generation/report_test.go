package generation

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestReportFailureReason(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	resultsPath := filepath.Join(dir, "results.json")
	results := map[string]any{
		"results": map[string]any{
			"stats": map[string]any{"successes": 0, "failures": 2, "errors": 0},
			"results": []any{
				map[string]any{
					"success":       false,
					"testCase":      map[string]any{"description": "classic/09-human-druid", "metadata": map[string]any{"language": "en"}},
					"failureReason": 2,
					"gradingResult": map[string]any{
						"pass": false,
						"componentResults": []any{
							map[string]any{"pass": true, "reason": "sheet is valid JSON"},
							map[string]any{
								"pass":      false,
								"reason":    `subclass "Circle of the Land" should be ""`,
								"assertion": map[string]any{"type": "javascript"},
							},
						},
					},
				},
				map[string]any{
					"success":  false,
					"testCase": map[string]any{"description": "classic/16-human-cleric", "metadata": map[string]any{"language": "en"}},
					"error":    "geneval: output rejected after 3 attempts: saves.strength: must have exactly 2 save proficiencies",
				},
			},
		},
	}
	writeJSON(t, resultsPath, results)

	ledgerPath := filepath.Join(dir, "cost.jsonl")
	if err := os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600); err != nil {
		t.Fatalf("write ledger: %v", err)
	}

	cmd := exec.CommandContext(t.Context(), node, "report.mjs", resultsPath, ledgerPath,
		`{"template_id":"fifth_character_v1","kind":"character","model":"deepseek-v4.1-flash","prompt_version":"v1"}`, "1.00")
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("run report: %v\n%s", err, out)
	}

	report := string(out)
	for _, want := range []string{
		`Suite: fifth_character_v1 (character)`,
		`classic/09-human-druid: subclass "Circle of the Land" should be ""`,
		`classic/16-human-cleric: geneval: output rejected after 3 attempts: saves.strength: must have exactly 2 save proficiencies`,
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report does not contain %q:\n%s", want, report)
		}
	}
	if strings.Contains(report, "classic/09-human-druid: 2") {
		t.Fatalf("report printed the numeric failure code instead of the assertion reason:\n%s", report)
	}
}

func TestReportLanguageMetrics(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	resultsPath := filepath.Join(dir, "results.json")
	results := map[string]any{
		"results": map[string]any{
			"stats": map[string]any{"successes": 3, "failures": 1, "errors": 0},
			"results": []any{
				map[string]any{"success": true, "testCase": map[string]any{"description": "en/01", "metadata": map[string]any{"language": "en"}}},
				map[string]any{"success": true, "testCase": map[string]any{"description": "en/02", "metadata": map[string]any{"language": "en"}}},
				map[string]any{"success": true, "testCase": map[string]any{"description": "ptbr/01", "metadata": map[string]any{"language": "pt-BR"}}},
				map[string]any{"success": false, "testCase": map[string]any{"description": "ptbr/02", "metadata": map[string]any{"language": "pt-BR"}}},
			},
		},
	}
	writeJSON(t, resultsPath, results)

	ledgerPath := filepath.Join(dir, "cost.jsonl")
	if err := os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600); err != nil {
		t.Fatalf("write ledger: %v", err)
	}

	cmd := exec.CommandContext(t.Context(), node, "report.mjs", resultsPath, ledgerPath,
		`{"template_id":"fifth_character_v1","kind":"character","model":"deepseek-v4.1-flash","prompt_version":"v1"}`, "1.00")
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("run report: %v\n%s", err, out)
	}

	report := string(out)
	for _, want := range []string{
		`| Language | Cases | Passed | Failed | Errors | Pass rate |`,
		`| en | 2 | 2 | 0 | 0 | 100.0% |`,
		`| pt-BR | 2 | 1 | 1 | 0 | 50.0% |`,
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report does not contain %q:\n%s", want, report)
		}
	}
}

func writeJSON(t *testing.T, path string, value any) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode fixture: %v", err)
	}
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}

func TestReportStructuralLegality(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	resultsPath := filepath.Join(dir, "results.json")
	writeJSON(t, resultsPath, map[string]any{
		"results": map[string]any{
			"stats": map[string]any{"successes": 1, "failures": 1, "errors": 0},
			"results": []any{
				map[string]any{
					"success":  true,
					"testCase": map[string]any{"description": "case", "metadata": map[string]any{"language": "en"}},
					"gradingResult": map[string]any{"componentResults": []any{
						map[string]any{"pass": true, "assertion": map[string]any{"type": "is-json"}},
						map[string]any{"pass": true, "assertion": map[string]any{"type": "javascript"}},
					}},
				},
				map[string]any{
					"success":  false,
					"testCase": map[string]any{"description": "case", "metadata": map[string]any{"language": "en"}},
					"gradingResult": map[string]any{"componentResults": []any{
						map[string]any{"pass": true, "assertion": map[string]any{"type": "is-json"}},
						map[string]any{"pass": false, "assertion": map[string]any{"type": "javascript"}},
					}},
				},
			},
		},
	})

	ledgerPath := filepath.Join(dir, "cost.jsonl")
	if err := os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600); err != nil {
		t.Fatalf("write ledger: %v", err)
	}

	tracePath := filepath.Join(dir, "trace.jsonl")
	trace := strings.Join([]string{
		`{"commit":"abc123","prompt_version":"v1","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"a","attempt":1,"status":"success","latency_ms":100}`,
		`{"commit":"abc123","prompt_version":"v1","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"b","attempt":1,"status":"success","latency_ms":100}`,
	}, "\n") + "\n"
	if err := os.WriteFile(tracePath, []byte(trace), 0o600); err != nil {
		t.Fatalf("write trace: %v", err)
	}

	cmd := exec.CommandContext(t.Context(), node, "report.mjs", resultsPath, ledgerPath,
		`{"template_id":"fifth_character_v1","kind":"character","model":"deepseek-v4.1-flash","prompt_version":"v1"}`, "1.00", tracePath)
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("run report: %v\n%s", err, out)
	}

	report := string(out)
	for _, want := range []string{
		`| 50.0% | 0.0100 | FAIL |`,
		`| Structural legality | 100.0% |`,
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report does not contain %q:\n%s", want, report)
		}
	}
}

func TestReportMetrics(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	resultsPath := filepath.Join(dir, "results.json")
	writeJSON(t, resultsPath, map[string]any{
		"results": map[string]any{
			"stats": map[string]any{"successes": 2, "failures": 0, "errors": 0},
			"results": []any{
				map[string]any{
					"success":  true,
					"testCase": map[string]any{"description": "case", "metadata": map[string]any{"language": "en"}},
					"gradingResult": map[string]any{"componentResults": []any{
						map[string]any{"pass": true, "assertion": map[string]any{"type": "is-json"}},
						map[string]any{"pass": true, "assertion": map[string]any{"type": "javascript"}},
					}},
				},
				map[string]any{
					"success":  true,
					"testCase": map[string]any{"description": "case", "metadata": map[string]any{"language": "en"}},
					"gradingResult": map[string]any{"componentResults": []any{
						map[string]any{"pass": true, "assertion": map[string]any{"type": "is-json"}},
						map[string]any{"pass": true, "assertion": map[string]any{"type": "javascript"}},
					}},
				},
			},
		},
	})

	ledgerPath := filepath.Join(dir, "cost.jsonl")
	if err := os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.02}`+"\n"), 0o600); err != nil {
		t.Fatalf("write ledger: %v", err)
	}

	tracePath := filepath.Join(dir, "trace.jsonl")
	trace := strings.Join([]string{
		`{"commit":"abc123","prompt_version":"v1","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"a","attempt":1,"status":"success","latency_ms":100}`,
		`{"commit":"abc123","prompt_version":"v1","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"b","attempt":1,"status":"repair","latency_ms":100}`,
		`{"commit":"abc123","prompt_version":"v1","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"b","attempt":2,"status":"success","latency_ms":200}`,
	}, "\n") + "\n"
	if err := os.WriteFile(tracePath, []byte(trace), 0o600); err != nil {
		t.Fatalf("write trace: %v", err)
	}

	metricsPath := filepath.Join(dir, "metrics.json")
	cmd := exec.CommandContext(t.Context(), node, "report.mjs", resultsPath, ledgerPath,
		`{"template_id":"fifth_character_v1","kind":"character","model":"deepseek-v4.1-flash","prompt_version":"v1"}`, "1.00", tracePath, metricsPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run report: %v\n%s", err, out)
	}
	metricsRaw, err := os.ReadFile(metricsPath)
	requireNoError(t, err)
	var metrics map[string]any
	requireNoError(t, json.Unmarshal(metricsRaw, &metrics))
	if metrics["cost_usd"] != 0.02 {
		t.Fatalf("metrics cost = %v, want 0.02", metrics["cost_usd"])
	}
	if metrics["latency_p50_ms"] != float64(100) {
		t.Fatalf("metrics p50 = %v, want 100", metrics["latency_p50_ms"])
	}

	report := string(out)
	for _, want := range []string{
		`| Cost per sheet (USD) | 0.0100 |`,
		`| Latency p50 (ms) | 100 |`,
		`| Latency p95 (ms) | 300 |`,
		`| Repair rate | 50.0% |`,
		`| Final failure rate | 0.0% |`,
		`| Structural legality | 100.0% |`,
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report does not contain %q:\n%s", want, report)
		}
	}
}

func TestReportParametrizedPromptVersions(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	resultsPath := filepath.Join(dir, "results.json")
	writeJSON(t, resultsPath, map[string]any{
		"results": map[string]any{
			"stats": map[string]any{"successes": 2, "failures": 0, "errors": 0},
			"results": []any{
				map[string]any{"success": true, "testCase": map[string]any{"description": "fighter", "metadata": map[string]any{"language": "en"}}},
				map[string]any{"success": true, "testCase": map[string]any{"description": "wizard", "metadata": map[string]any{"language": "en"}}},
			},
		},
	})
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	requireNoError(t, os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1+stable","known":true,"cost_usd":0.01}`+"\n"), 0o600))
	tracePath := filepath.Join(dir, "trace.jsonl")
	trace := strings.Join([]string{
		`{"commit":"abc123","prompt_version":"v1+selection-fighter","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"fighter","attempt":1,"status":"success","mechanical_violations":0,"delivered_violations":0,"latency_ms":100}`,
		`{"commit":"abc123","prompt_version":"v1+selection-wizard","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"wizard","attempt":1,"status":"success","mechanical_violations":0,"delivered_violations":0,"latency_ms":100}`,
	}, "\n") + "\n"
	requireNoError(t, os.WriteFile(tracePath, []byte(trace), 0o600))

	cmd := exec.CommandContext(t.Context(), node, "report.mjs", resultsPath, ledgerPath,
		`{"template_id":"fifth_character_v1","kind":"character","model":"deepseek-v4.1-flash","prompt_version":"v1+stable"}`, "1.00", tracePath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("report should pass with one ledger version and parametrized traces: %v\n%s", err, out)
	}
	report := string(out)
	for _, want := range []string{
		`| v1+stable |`,
		`| Delivered legality | 100.0% |`,
		`| PASS |`,
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report does not contain %q:\n%s", want, report)
		}
	}
}

func TestReportRejectsMixedLedgerPromptVersions(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	resultsPath := filepath.Join(dir, "results.json")
	writeJSON(t, resultsPath, map[string]any{
		"results": map[string]any{
			"stats": map[string]any{"successes": 2, "failures": 0, "errors": 0},
			"results": []any{
				map[string]any{"success": true, "testCase": map[string]any{"description": "one", "metadata": map[string]any{"language": "en"}}},
				map[string]any{"success": true, "testCase": map[string]any{"description": "two", "metadata": map[string]any{"language": "en"}}},
			},
		},
	})
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	ledger := strings.Join([]string{
		`{"model":"deepseek-v4.1-flash","prompt_version":"v1+first","known":true,"cost_usd":0.01}`,
		`{"model":"deepseek-v4.1-flash","prompt_version":"v1+second","known":true,"cost_usd":0.01}`,
	}, "\n") + "\n"
	requireNoError(t, os.WriteFile(ledgerPath, []byte(ledger), 0o600))

	cmd := exec.CommandContext(t.Context(), node, "report.mjs", resultsPath, ledgerPath,
		`{"template_id":"fifth_character_v1","kind":"character","model":"deepseek-v4.1-flash","prompt_version":"v1+first"}`, "1.00")
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("report should reject mixed ledger versions: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "more than one prompt version was recorded") {
		t.Fatalf("report does not explain the mixed versions:\n%s", out)
	}
}

func TestReportMechanicalLegality(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	resultsPath := filepath.Join(dir, "results.json")
	writeJSON(t, resultsPath, map[string]any{
		"results": map[string]any{
			"stats": map[string]any{"successes": 1, "failures": 0, "errors": 0},
			"results": []any{
				map[string]any{"success": true, "testCase": map[string]any{"description": "classic/01", "metadata": map[string]any{"language": "en"}}},
			},
		},
	})
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	requireNoError(t, os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600))
	tracePath := filepath.Join(dir, "trace.jsonl")
	trace := `{"commit":"abc","prompt_version":"v1","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"classic/01","attempt":1,"status":"success","mechanical_violations":1,"delivered_violations":1,"cost_usd":0.01,"latency_ms":1}` + "\n"
	requireNoError(t, os.WriteFile(tracePath, []byte(trace), 0o600))

	cmd := exec.CommandContext(t.Context(), node, "report.mjs", resultsPath, ledgerPath,
		`{"template_id":"fifth_character_v1","kind":"character","model":"deepseek-v4.1-flash","prompt_version":"v1"}`, "1.00", tracePath)
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("report should fail: %v\n%s", err, out)
	}
	report := string(out)
	for _, want := range []string{"| Delivered legality | 0.0% |", "| Model error rate | 100.0% (1/1 sheets, 0 extra attempts) |", "delivered sheet(s) are illegal"} {
		if !strings.Contains(report, want) {
			t.Fatalf("report does not contain %q:\n%s", want, report)
		}
	}
}

func TestReportDeliveredLegalWithModelErrors(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	resultsPath := filepath.Join(dir, "results.json")
	writeJSON(t, resultsPath, map[string]any{
		"results": map[string]any{
			"stats": map[string]any{"successes": 1, "failures": 0, "errors": 0},
			"results": []any{
				map[string]any{"success": true, "testCase": map[string]any{"description": "classic/01", "metadata": map[string]any{"language": "en"}}},
			},
		},
	})
	ledgerPath := filepath.Join(dir, "cost.jsonl")
	requireNoError(t, os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600))
	tracePath := filepath.Join(dir, "trace.jsonl")
	trace := strings.Join([]string{
		`{"commit":"abc","prompt_version":"v1","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"classic/01","attempt":1,"status":"repair","raw_output":"{}","mechanical_violations":3,"latency_ms":100}`,
		`{"commit":"abc","prompt_version":"v1","model":"deepseek-v4.1-flash","template_id":"fifth_character_v1","kind":"character","concept":"classic/01","attempt":2,"status":"success","raw_output":"{}","mechanical_violations":3,"delivered_violations":0,"latency_ms":100}`,
	}, "\n") + "\n"
	requireNoError(t, os.WriteFile(tracePath, []byte(trace), 0o600))

	cmd := exec.CommandContext(t.Context(), node, "report.mjs", resultsPath, ledgerPath,
		`{"template_id":"fifth_character_v1","kind":"character","model":"deepseek-v4.1-flash","prompt_version":"v1"}`, "1.00", tracePath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("report should pass when the delivered sheet is legal: %v\n%s", err, out)
	}
	report := string(out)
	for _, want := range []string{
		"| Delivered legality | 100.0% |",
		"| Model error rate | 100.0% (1/1 sheets, 1 extra attempt) |",
		"| PASS |",
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report does not contain %q:\n%s", want, report)
		}
	}
}
