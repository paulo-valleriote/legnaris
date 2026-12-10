package generation

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepetitionReport(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "cases.json")
	writeJSON(t, manifestPath, map[string]any{
		"cost_cap_usd": 1.0,
		"blocks": []any{
			map[string]any{
				"id":          "character",
				"template_id": "fifth_character_v1",
				"kind":        "character",
				"samples":     2,
				"concepts": []any{
					map[string]any{
						"id":      "concept-01",
						"profile": "specific",
						"concept": "A test adventurer.",
						"fixed": map[string]any{
							"spells":    []string{"Shield"},
							"skills":    []string{},
							"features":  []string{},
							"equipment": []string{"Spellbook"},
						},
					},
				},
			},
			map[string]any{
				"id":          "enemy",
				"template_id": "fifth_stat_block_v1",
				"kind":        "enemy",
				"samples":     2,
				"concepts": []any{
					map[string]any{
						"id":      "enemy-01",
						"profile": "vague",
						"concept": "A test beast.",
						"fixed": map[string]any{
							"skills":    []string{},
							"features":  []string{},
							"actions":   []string{},
							"resources": []string{},
						},
					},
				},
			},
		},
	})

	samplesDir := filepath.Join(dir, "samples")
	conceptDir := filepath.Join(samplesDir, "character", "concept-01")
	require.NoError(t, os.MkdirAll(conceptDir, 0o755))
	writeJSON(t, filepath.Join(conceptDir, "sample-01.json"), map[string]any{
		"spells": map[string]any{"list": map[string]any{
			"a": map[string]any{"name": "Fireball"},
			"b": map[string]any{"name": "Shield"},
		}},
		"skills": map[string]any{
			"arcana":  map[string]any{"rank": 1},
			"stealth": map[string]any{"rank": 0},
		},
		"features": map[string]any{"list": map[string]any{
			"a": map[string]any{"name": "Arcane Recovery"},
		}},
		"inventory": map[string]any{"items": map[string]any{
			"a": map[string]any{"name": "Spellbook"},
			"b": map[string]any{"name": "Dagger"},
		}},
	})
	writeJSON(t, filepath.Join(conceptDir, "sample-02.json"), map[string]any{
		"spells": map[string]any{"list": map[string]any{
			"a": map[string]any{"name": "Fireball"},
			"b": map[string]any{"name": "Magic Missile"},
		}},
		"skills": map[string]any{
			"arcana":  map[string]any{"rank": 0},
			"stealth": map[string]any{"rank": 1},
		},
		"features": map[string]any{"list": map[string]any{
			"a": map[string]any{"name": "Arcane Recovery"},
			"b": map[string]any{"name": "Alert"},
		}},
		"inventory": map[string]any{"items": map[string]any{
			"a": map[string]any{"name": "Spellbook"},
			"b": map[string]any{"name": "Rope"},
		}},
	})

	ledgerPath := filepath.Join(dir, "cost-character.jsonl")
	require.NoError(t, os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600))

	cmd := exec.CommandContext(t.Context(), node, "repetition.mjs", manifestPath, samplesDir, dir, "character", "0.50")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	report := string(out)
	for _, want := range []string{
		`| character | 1 | 2/2 | 0 | 0.0100 | 0.50 |`,
		`| character | Spells | 1 | 0.500 | 33.3% |`,
		`| character | Skills | 1 | 0.000 | 0.0% |`,
		`| character | Features | 1 | 0.500 | 33.3% |`,
		`| character | Equipment | 1 | 0.000 | 0.0% |`,
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report does not contain %q:\n%s", want, report)
		}
	}
	if strings.Contains(report, "| enemy |") {
		t.Fatalf("report included an unselected block:\n%s", report)
	}
	if strings.Count(report, "| Block | Category | Concepts | Mean Jaccard | Repeated names |") != 1 {
		t.Fatalf("report has a duplicated category header:\n%s", report)
	}
	promptTable := strings.Index(report, "| Block | Prompt version | Model |")
	categoryTable := strings.Index(report, "| Block | Category | Concepts | Mean Jaccard | Repeated names |")
	if promptTable < 0 || categoryTable < 0 || promptTable > categoryTable {
		t.Fatalf("the prompt/model table is not before the category table:\n%s", report)
	}

	encoded, err := os.ReadFile(filepath.Join(dir, "repetition-report.json"))
	require.NoError(t, err)
	var result struct {
		Blocks []struct {
			Categories map[string]struct {
				MeanJaccard float64 `json:"mean_jaccard"`
			} `json:"categories"`
		} `json:"blocks"`
	}
	require.NoError(t, json.Unmarshal(encoded, &result))
	require.Len(t, result.Blocks, 1)
	assert.InDelta(t, 0.5, result.Blocks[0].Categories["spells"].MeanJaccard, 1e-9)
	assert.FileExists(t, filepath.Join(dir, "repetition-report.md"))
}

func TestRepetitionCases(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("repetition", "cases.json"))
	require.NoError(t, err)
	var manifest struct {
		CostCapUSD float64 `json:"cost_cap_usd"`
		Blocks     []struct {
			ID         string `json:"id"`
			TemplateID string `json:"template_id"`
			Kind       string `json:"kind"`
			Samples    int    `json:"samples"`
			Concepts   []struct {
				ID       string         `json:"id"`
				Profile  string         `json:"profile"`
				Concept  string         `json:"concept"`
				Language string         `json:"language"`
				Fixed    map[string]any `json:"fixed"`
			} `json:"concepts"`
		} `json:"blocks"`
	}
	require.NoError(t, json.Unmarshal(raw, &manifest))
	assert.InDelta(t, 1.0, manifest.CostCapUSD, 1e-9)

	expected := map[string]struct {
		template string
		kind     string
		concepts int
		samples  int
	}{
		"character": {template: "fifth_character_v1", kind: "character", concepts: 10, samples: 10},
		"npc":       {template: "fifth_stat_block_v1", kind: "npc", concepts: 5, samples: 20},
		"enemy":     {template: "fifth_stat_block_v1", kind: "enemy", concepts: 5, samples: 20},
	}
	require.Len(t, manifest.Blocks, len(expected))
	for _, block := range manifest.Blocks {
		want, ok := expected[block.ID]
		require.True(t, ok, "unexpected block %q", block.ID)
		assert.Equal(t, want.template, block.TemplateID)
		assert.Equal(t, want.kind, block.Kind)
		assert.Equal(t, want.samples, block.Samples)
		require.Len(t, block.Concepts, want.concepts)
		vague := 0
		for _, concept := range block.Concepts {
			assert.NotEmpty(t, concept.ID)
			assert.NotEmpty(t, concept.Concept)
			assert.NotEmpty(t, concept.Language)
			assert.NotNil(t, concept.Fixed)
			if concept.Profile == "vague" {
				vague++
			}
		}
		if block.ID == "character" {
			assert.Equal(t, 5, vague)
			assert.Equal(t, 5, len(block.Concepts)-vague)
		}
	}
}

func TestRepetitionStatBlockReport(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "cases.json")
	writeJSON(t, manifestPath, map[string]any{
		"cost_cap_usd": 1.0,
		"blocks": []any{
			map[string]any{
				"id":          "enemy",
				"template_id": "fifth_stat_block_v1",
				"kind":        "enemy",
				"samples":     2,
				"concepts": []any{
					map[string]any{
						"id":      "enemy-01",
						"profile": "specific",
						"concept": "A test beast.",
						"fixed": map[string]any{
							"skills":    []string{},
							"features":  []string{},
							"actions":   []string{"Bite"},
							"resources": []string{},
						},
					},
				},
			},
		},
	})

	conceptDir := filepath.Join(dir, "samples", "enemy", "enemy-01")
	require.NoError(t, os.MkdirAll(conceptDir, 0o755))
	writeJSON(t, filepath.Join(conceptDir, "sample-01.json"), map[string]any{
		"skills":    map[string]any{"perception": map[string]any{"rank": 1}},
		"traits":    map[string]any{"a": map[string]any{"name": "Keen Smell"}},
		"actions":   map[string]any{"a": map[string]any{"name": "Bite"}, "b": map[string]any{"name": "Claw"}},
		"resources": map[string]any{"a": map[string]any{"name": "Rampage"}},
	})
	writeJSON(t, filepath.Join(conceptDir, "sample-02.json"), map[string]any{
		"skills":    map[string]any{"perception": map[string]any{"rank": 1}},
		"traits":    map[string]any{"a": map[string]any{"name": "Keen Smell"}},
		"actions":   map[string]any{"a": map[string]any{"name": "Bite"}, "b": map[string]any{"name": "Tail"}},
		"resources": map[string]any{"a": map[string]any{"name": "Rampage"}, "b": map[string]any{"name": "Relentless"}},
	})

	cmd := exec.CommandContext(t.Context(), node, "repetition.mjs", manifestPath, filepath.Join(dir, "samples"), dir)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	report := string(out)
	for _, want := range []string{
		`| enemy | Skills | 1 | 1.000 | 50.0% |`,
		`| enemy | Features | 1 | 1.000 | 50.0% |`,
		`| enemy | Actions | 1 | 0.000 | 0.0% |`,
		`| enemy | Resources | 1 | 0.500 | 33.3% |`,
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("report does not contain %q:\n%s", want, report)
		}
	}
}

func TestRepetitionBaselineReport(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	type metric struct {
		Average float64 `json:"average"`
		Noise   float64 `json:"noise"`
	}
	type categoryMetric struct {
		MeanJaccard      metric `json:"mean_jaccard"`
		RepeatedNameRate metric `json:"repeated_name_rate"`
	}
	type blockResult struct {
		Categories map[string]categoryMetric `json:"categories"`
		Languages  map[string]struct {
			Categories map[string]categoryMetric `json:"categories"`
		} `json:"languages"`
	}

	dir := t.TempDir()
	round1 := filepath.Join(dir, "round-1")
	round2 := filepath.Join(dir, "round-2")
	out := filepath.Join(dir, "baseline")
	require.NoError(t, os.MkdirAll(round1, 0o755))
	require.NoError(t, os.MkdirAll(round2, 0o755))
	report := func(jaccard, repeated float64, cost float64) map[string]any {
		return map[string]any{
			"schema_version": 1,
			"commit":         "abc123",
			"cost_cap_usd":   1.0,
			"blocks": []any{
				map[string]any{
					"id":               "character",
					"template_id":      "fifth_character_v1",
					"kind":             "character",
					"samples":          10,
					"concepts":         10,
					"expected_samples": 100,
					"valid_samples":    100,
					"failures":         0,
					"cost":             map[string]any{"known": 100, "unknown": 0, "total": cost},
					"prompt_version":   "v1+abc",
					"model":            "deepseek-v4.1-flash",
					"categories": map[string]any{
						"spells": map[string]any{"concepts": 10, "mean_jaccard": jaccard, "repeated_name_rate": repeated},
					},
					"languages": map[string]any{
						"en": map[string]any{
							"concepts": 10,
							"categories": map[string]any{
								"spells": map[string]any{"concepts": 10, "mean_jaccard": jaccard, "repeated_name_rate": repeated},
							},
						},
					},
					"details": []any{},
				},
			},
		}
	}
	writeJSON(t, filepath.Join(round1, "repetition-report.json"), report(0.4, 0.2, 0.09))
	writeJSON(t, filepath.Join(round2, "repetition-report.json"), report(0.6, 0.4, 0.11))

	cmd := exec.CommandContext(t.Context(), node, "repetition-baseline.mjs", round1, round2, out)
	stdout, err := cmd.CombinedOutput()
	require.NoError(t, err, string(stdout))

	encoded, err := os.ReadFile(filepath.Join(out, "baseline.json"))
	require.NoError(t, err)
	var baseline struct {
		Commit         string                 `json:"commit"`
		Model          string                 `json:"model"`
		PromptVersions map[string]string      `json:"prompt_versions"`
		Blocks         map[string]blockResult `json:"blocks"`
	}
	require.NoError(t, json.Unmarshal(encoded, &baseline))
	assert.Equal(t, "abc123", baseline.Commit)
	assert.Equal(t, "deepseek-v4.1-flash", baseline.Model)
	assert.Equal(t, "v1+abc", baseline.PromptVersions["character"])
	character := baseline.Blocks["character"]
	assert.InDelta(t, 0.5, character.Categories["spells"].MeanJaccard.Average, 1e-9)
	assert.InDelta(t, 0.2, character.Categories["spells"].MeanJaccard.Noise, 1e-9)
	assert.InDelta(t, 0.3, character.Categories["spells"].RepeatedNameRate.Average, 1e-9)
	assert.InDelta(t, 0.2, character.Categories["spells"].RepeatedNameRate.Noise, 1e-9)
	assert.InDelta(t, 0.5, character.Languages["en"].Categories["spells"].MeanJaccard.Average, 1e-9)
	assert.FileExists(t, filepath.Join(out, "baseline.md"))
	assert.FileExists(t, filepath.Join(out, "round-1.json"))
	assert.FileExists(t, filepath.Join(out, "round-2.json"))
	assert.Contains(t, string(stdout), `| character | spells | 0.500 | 0.200 | 30.0% | 20.0% |`)
}

func TestRepetitionCatalogFixedExclusion(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "cases.json")
	writeJSON(t, manifestPath, map[string]any{
		"cost_cap_usd": 1.0,
		"blocks": []any{map[string]any{
			"id": "character", "template_id": "fifth_character_v1", "kind": "character", "samples": 2,
			"concepts": []any{map[string]any{
				"id": "concept-01", "profile": "specific", "concept": "A test fighter.",
				"fixed": map[string]any{"spells": []string{}, "skills": []string{}, "features": []string{}, "equipment": []string{}},
			}},
		}},
	})
	samplesDir := filepath.Join(dir, "samples")
	conceptDir := filepath.Join(samplesDir, "character", "concept-01")
	require.NoError(t, os.MkdirAll(conceptDir, 0o755))
	identity := map[string]any{"class": "Fighter", "subclass": "Champion", "species": "Human", "background": "Soldier", "level": 5}
	writeJSON(t, filepath.Join(conceptDir, "sample-01.json"), map[string]any{
		"identity": identity,
		"features": map[string]any{"list": map[string]any{
			"a": map[string]any{"name": "Second Wind"}, "b": map[string]any{"name": "Alert"}, "c": map[string]any{"name": "Custom Gift"},
		}},
		"inventory": map[string]any{"items": map[string]any{
			"a": map[string]any{"name": "Chain Mail"}, "b": map[string]any{"name": "Greatsword"}, "c": map[string]any{"name": "Rope"},
		}},
	})
	writeJSON(t, filepath.Join(conceptDir, "sample-02.json"), map[string]any{
		"identity": identity,
		"features": map[string]any{"list": map[string]any{
			"a": map[string]any{"name": "Second Wind"}, "b": map[string]any{"name": "Alert"}, "c": map[string]any{"name": "Other Gift"},
		}},
		"inventory": map[string]any{"items": map[string]any{
			"a": map[string]any{"name": "Chain Mail"}, "b": map[string]any{"name": "Greatsword"}, "c": map[string]any{"name": "Torch"},
		}},
	})
	ledgerPath := filepath.Join(dir, "cost-character.jsonl")
	require.NoError(t, os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600))
	cmd := exec.CommandContext(t.Context(), node, "repetition.mjs", manifestPath, samplesDir, dir, "character", "0.50")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	t.Log(string(out))
	encoded, err := os.ReadFile(filepath.Join(dir, "repetition-report.json"))
	require.NoError(t, err)
	var result struct {
		Blocks []struct {
			Categories map[string]struct {
				MeanJaccard     float64 `json:"mean_jaccard"`
				FullMeanJaccard float64 `json:"full_mean_jaccard"`
			} `json:"categories"`
		} `json:"blocks"`
	}
	require.NoError(t, json.Unmarshal(encoded, &result))
	require.Len(t, result.Blocks, 1)
	assert.InDelta(t, 0.0, result.Blocks[0].Categories["features"].MeanJaccard, 1e-9)
	assert.InDelta(t, 0.5, result.Blocks[0].Categories["features"].FullMeanJaccard, 1e-9)
	assert.InDelta(t, 0.0, result.Blocks[0].Categories["equipment"].MeanJaccard, 1e-9)
	assert.InDelta(t, 0.5, result.Blocks[0].Categories["equipment"].FullMeanJaccard, 1e-9)
}

func TestRepetitionCatalogFixedSpells(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "cases.json")
	writeJSON(t, manifestPath, map[string]any{
		"cost_cap_usd": 1.0,
		"blocks": []any{map[string]any{
			"id": "character", "template_id": "fifth_character_v1", "kind": "character", "samples": 2,
			"concepts": []any{map[string]any{
				"id": "concept-01", "profile": "specific", "concept": "A test cleric.",
				"fixed": map[string]any{"spells": []string{}, "skills": []string{}, "features": []string{}, "equipment": []string{}},
			}},
		}},
	})
	conceptDir := filepath.Join(dir, "samples", "character", "concept-01")
	require.NoError(t, os.MkdirAll(conceptDir, 0o755))
	identity := map[string]any{"class": "Cleric", "subclass": "Life Domain", "species": "Dwarf", "background": "Acolyte", "level": 3}
	writeJSON(t, filepath.Join(conceptDir, "sample-01.json"), map[string]any{
		"identity": identity, "spells": map[string]any{"list": map[string]any{
			"a": map[string]any{"name": "Aid"}, "b": map[string]any{"name": "Bless"}, "c": map[string]any{"name": "Custom Spell"},
		}},
	})
	writeJSON(t, filepath.Join(conceptDir, "sample-02.json"), map[string]any{
		"identity": identity, "spells": map[string]any{"list": map[string]any{
			"a": map[string]any{"name": "Aid"}, "b": map[string]any{"name": "Bless"}, "c": map[string]any{"name": "Other Spell"},
		}},
	})
	ledgerPath := filepath.Join(dir, "cost-character.jsonl")
	require.NoError(t, os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600))
	cmd := exec.CommandContext(t.Context(), node, "repetition.mjs", manifestPath, filepath.Join(dir, "samples"), dir, "character", "0.50")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	raw, err := os.ReadFile(filepath.Join(dir, "repetition-report.json"))
	require.NoError(t, err)
	var result struct {
		Blocks []struct {
			Categories map[string]struct {
				MeanJaccard     float64 `json:"mean_jaccard"`
				FullMeanJaccard float64 `json:"full_mean_jaccard"`
			} `json:"categories"`
		} `json:"blocks"`
	}
	require.NoError(t, json.Unmarshal(raw, &result))
	require.Len(t, result.Blocks, 1)
	assert.InDelta(t, 0.0, result.Blocks[0].Categories["spells"].MeanJaccard, 1e-9)
	assert.InDelta(t, 0.5, result.Blocks[0].Categories["spells"].FullMeanJaccard, 1e-9)
}

func TestRepetitionStemsPluralPackageItems(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "cases.json")
	writeJSON(t, manifestPath, map[string]any{
		"cost_cap_usd": 1.0,
		"blocks": []any{map[string]any{
			"id": "character", "template_id": "fifth_character_v1", "kind": "character", "samples": 2,
			"concepts": []any{map[string]any{
				"id": "concept-01", "profile": "specific", "concept": "A test barbarian.",
				"fixed": map[string]any{"spells": []string{}, "skills": []string{}, "features": []string{}, "equipment": []string{}},
			}},
		}},
	})
	conceptDir := filepath.Join(dir, "samples", "character", "concept-01")
	require.NoError(t, os.MkdirAll(conceptDir, 0o755))
	identity := map[string]any{"class": "Barbarian", "species": "Human", "background": "Sage", "level": 3}
	writeJSON(t, filepath.Join(conceptDir, "sample-01.json"), map[string]any{
		"identity":  identity,
		"inventory": map[string]any{"items": map[string]any{"a": map[string]any{"name": "Handaxe"}, "b": map[string]any{"name": "Rope"}}},
	})
	writeJSON(t, filepath.Join(conceptDir, "sample-02.json"), map[string]any{
		"identity":  identity,
		"inventory": map[string]any{"items": map[string]any{"a": map[string]any{"name": "Handaxe"}, "b": map[string]any{"name": "Torch"}}},
	})
	ledgerPath := filepath.Join(dir, "cost-character.jsonl")
	require.NoError(t, os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600))
	cmd := exec.CommandContext(t.Context(), node, "repetition.mjs", manifestPath, filepath.Join(dir, "samples"), dir, "character", "0.50")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	encoded, err := os.ReadFile(filepath.Join(dir, "repetition-report.json"))
	require.NoError(t, err)
	var result struct {
		Blocks []struct {
			Categories map[string]struct {
				MeanJaccard     float64 `json:"mean_jaccard"`
				FullMeanJaccard float64 `json:"full_mean_jaccard"`
			} `json:"categories"`
		} `json:"blocks"`
	}
	require.NoError(t, json.Unmarshal(encoded, &result))
	require.Len(t, result.Blocks, 1)
	assert.InDelta(t, 0.0, result.Blocks[0].Categories["equipment"].MeanJaccard, 1e-9)
	assert.InDelta(t, 0.333333, result.Blocks[0].Categories["equipment"].FullMeanJaccard, 1e-6)
}

func TestRepetitionToolAliasExclusion(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "cases.json")
	writeJSON(t, manifestPath, map[string]any{
		"cost_cap_usd": 1.0,
		"blocks": []any{map[string]any{
			"id": "character", "template_id": "fifth_character_v1", "kind": "character", "samples": 2,
			"concepts": []any{map[string]any{
				"id": "concept-01", "profile": "specific", "concept": "A test soldier.",
				"fixed": map[string]any{"spells": []string{}, "skills": []string{}, "features": []string{}, "equipment": []string{}},
			}},
		}},
	})
	conceptDir := filepath.Join(dir, "samples", "character", "concept-01")
	require.NoError(t, os.MkdirAll(conceptDir, 0o755))
	identity := map[string]any{"class": "Fighter", "species": "Human", "background": "Soldier", "level": 1, "tools": "Dice"}
	writeJSON(t, filepath.Join(conceptDir, "sample-01.json"), map[string]any{
		"identity":  identity,
		"inventory": map[string]any{"items": map[string]any{"a": map[string]any{"name": "Dice"}, "b": map[string]any{"name": "Rope"}}},
	})
	writeJSON(t, filepath.Join(conceptDir, "sample-02.json"), map[string]any{
		"identity":  identity,
		"inventory": map[string]any{"items": map[string]any{"a": map[string]any{"name": "Dice"}, "b": map[string]any{"name": "Torch"}}},
	})
	ledgerPath := filepath.Join(dir, "cost-character.jsonl")
	require.NoError(t, os.WriteFile(ledgerPath, []byte(`{"model":"deepseek-v4.1-flash","prompt_version":"v1","known":true,"cost_usd":0.01}`+"\n"), 0o600))
	cmd := exec.CommandContext(t.Context(), node, "repetition.mjs", manifestPath, filepath.Join(dir, "samples"), dir, "character", "0.50")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	encoded, err := os.ReadFile(filepath.Join(dir, "repetition-report.json"))
	require.NoError(t, err)
	var result struct {
		Blocks []struct {
			Categories map[string]struct {
				MeanJaccard     float64 `json:"mean_jaccard"`
				FullMeanJaccard float64 `json:"full_mean_jaccard"`
			} `json:"categories"`
		} `json:"blocks"`
	}
	require.NoError(t, json.Unmarshal(encoded, &result))
	require.Len(t, result.Blocks, 1)
	assert.InDelta(t, 0.0, result.Blocks[0].Categories["equipment"].MeanJaccard, 1e-9)
	assert.InDelta(t, 0.333333, result.Blocks[0].Categories["equipment"].FullMeanJaccard, 1e-6)
}
