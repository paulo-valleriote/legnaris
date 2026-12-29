package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type suiteManifest struct {
	TemplateID string `json:"template_id"`
	Kind       string `json:"kind"`
	Assertion  string `json:"assertion"`
}

func TestEvalSuites(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	suitesDir := filepath.Join(root, "evals", "generation", "suites")
	entries, err := os.ReadDir(suitesDir)
	require.NoError(t, err)

	type evalSuite struct {
		name     string
		manifest suiteManifest
		dataset  []map[string]any
	}
	suites := make([]evalSuite, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(suitesDir, entry.Name())
		suites = append(suites, evalSuite{
			name:     entry.Name(),
			manifest: readSuiteManifest(t, dir),
			dataset:  readDataset(t, filepath.Join(dir, "dataset.json")),
		})
	}

	templates := template.DefaultTemplates()
	known := make(map[string]template.Template, len(templates))
	for _, tmpl := range templates {
		known[tmpl.ID] = tmpl
		if tmpl.State != template.StateActive || !templateHasGeneratableFields(tmpl) {
			continue
		}
		found := false
		for _, suite := range suites {
			if suite.manifest.TemplateID != tmpl.ID {
				continue
			}
			found = true
			assert.Truef(t, tmpl.AcceptsKind(plan.SheetKind(suite.manifest.Kind)), "suite %q kind %q is not accepted by template %q", suite.name, suite.manifest.Kind, tmpl.ID)
			assert.NotEmptyf(t, suite.dataset, "suite %q has an empty eval dataset", suite.name)
			assert.FileExistsf(t, filepath.Join(suitesDir, suite.name, suite.manifest.Assertion), "suite %q assertion is missing", suite.name)
		}
		if !found {
			t.Errorf("template %q has generatable fields but no eval suite", tmpl.ID)
		}
	}

	for _, suite := range suites {
		if _, ok := known[suite.manifest.TemplateID]; !ok {
			t.Errorf("eval suite %q has no template", suite.name)
		}
		assertLanguageCoverage(t, suite.name, suite.dataset)
	}

	character := datasetByName(t, suitesDir, "fifth_character_v1")
	assert.Len(t, character, 79)
	statBlock := datasetByName(t, suitesDir, "fifth_stat_block_v1")
	assert.Len(t, statBlock, 17)
	assertChallengeRatingExpectations(t, statBlock)
	enemy := datasetByName(t, suitesDir, "fifth_enemy_v1")
	assert.Len(t, enemy, 13)
	assertChallengeRatingExpectations(t, enemy)
	statBlockTemplate, _, err := loadTemplate("fifth_stat_block_v1")
	require.NoError(t, err)
	assertChallengeRatingCoherence(t, statBlockTemplate, statBlock)
	assertChallengeRatingCoherence(t, statBlockTemplate, enemy)
	categories := map[string]int{}
	for _, testCase := range enemy {
		metadata, ok := testCase["metadata"].(map[string]any)
		require.True(t, ok)
		category, ok := metadata["category"].(string)
		require.True(t, ok)
		categories[category]++
	}
	assert.Equal(t, 4, categories["srd"])
	assert.Equal(t, 4, categories["nonsrd"])
	assert.Equal(t, 5, categories["original"])
}

func datasetByName(t *testing.T, suitesDir, name string) []map[string]any {
	t.Helper()
	return readDataset(t, filepath.Join(suitesDir, name, "dataset.json"))
}

func assertLanguageCoverage(t *testing.T, name string, dataset []map[string]any) {
	t.Helper()
	require.NotEmpty(t, dataset)
	ptbr := 0
	for _, testCase := range dataset {
		metadata, ok := testCase["metadata"].(map[string]any)
		require.True(t, ok, "suite %q case %v has no metadata", name, testCase["description"])
		language, ok := metadata["language"].(string)
		require.True(t, ok && language != "", "suite %q case %v has no language", name, testCase["description"])
		if language == "pt-BR" {
			ptbr++
		}
	}
	share := float64(ptbr) / float64(len(dataset))
	assert.GreaterOrEqualf(t, share, 0.2, "suite %q has %.1f%% pt-BR cases", name, share*100)
	assert.LessOrEqualf(t, share, 0.3, "suite %q has %.1f%% pt-BR cases", name, share*100)
}

func assertChallengeRatingExpectations(t *testing.T, dataset []map[string]any) {
	t.Helper()
	for _, testCase := range dataset {
		metadata, ok := testCase["metadata"].(map[string]any)
		require.True(t, ok)
		expected, ok := metadata["expected"].(map[string]any)
		require.True(t, ok)
		_, exact := expected["challengeRating"]
		_, min := expected["challengeRatingMin"]
		_, max := expected["challengeRatingMax"]
		assert.True(t, exact || (min && max), "case %v needs a challenge rating expectation", testCase["description"])
	}
}

func readSuiteManifest(t *testing.T, dir string) suiteManifest {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "suite.json"))
	require.NoError(t, err)
	var manifest suiteManifest
	require.NoError(t, json.Unmarshal(raw, &manifest))
	require.NotEmpty(t, manifest.TemplateID)
	require.NotEmpty(t, manifest.Kind)
	require.NotEmpty(t, manifest.Assertion)
	return manifest
}

func readDataset(t *testing.T, path string) []map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var cases []map[string]any
	require.NoError(t, json.Unmarshal(raw, &cases))
	return cases
}

func templateHasGeneratableFields(tmpl template.Template) bool {
	for _, kind := range tmpl.Kinds {
		if groupHasGeneratableFields(tmpl.Fields, kind) {
			return true
		}
	}
	return false
}

func groupHasGeneratableFields(group template.FieldGroup, kind plan.SheetKind) bool {
	for _, node := range group {
		if node.Schema != nil && node.Schema.GeneratableFor(kind) {
			return true
		}
		if groupHasGeneratableFields(node.Children, kind) {
			return true
		}
		if node.List != nil && groupHasGeneratableFields(node.List.Shape, kind) {
			return true
		}
	}
	return false
}

func assertChallengeRatingCoherence(t *testing.T, tmpl *template.Template, dataset []map[string]any) {
	t.Helper()
	for _, testCase := range dataset {
		description := testCase["description"]
		vars, ok := testCase["vars"].(map[string]any)
		require.True(t, ok, "case %v has no vars", description)
		concept, ok := vars["concept"].(string)
		require.True(t, ok, "case %v has no concept", description)
		metadata, ok := testCase["metadata"].(map[string]any)
		require.True(t, ok, "case %v has no metadata", description)
		expected, ok := metadata["expected"].(map[string]any)
		require.True(t, ok, "case %v has no expected value", description)

		_, explicit := catalog.ExplicitChallengeRating(concept)
		level, hasLevel := partyLevelOf(t, description, metadata)
		threat, _ := metadata["threat"].(string)
		if threat != "" && !generation.ValidStatBlockThreat(threat) {
			t.Errorf("case %v has an unknown threat %q", description, threat)
			continue
		}
		if !explicit && !hasLevel && threat == "" {
			t.Errorf("case %v needs a partyLevel, a threat or a CR in the concept", description)
			continue
		}

		value := ruleChallengeValue(t, tmpl, concept, levelPointer(level, hasLevel), threat)
		flagged, _ := metadata["crUnreachable"].(bool)
		if !flagged {
			assert.Truef(t, satisfiesChallengeExpectation(expected, value),
				"case %v: the rule gives CR %v, the expectation is %v", description, value, expected)
			continue
		}
		reason, _ := metadata["crUnreachableReason"].(string)
		assert.NotEmptyf(t, reason, "case %v is flagged unreachable without a reason", description)
		assert.Falsef(t, satisfiesChallengeExpectation(expected, value),
			"case %v is flagged unreachable but the rule gives the expected CR at its party level", description)
		scope, _ := metadata["crUnreachableScope"].(string)
		probeLevels := unreachableProbeLevels(t, description, scope, level, hasLevel)
		for _, probe := range []string{concept, concept + " weak"} {
			for _, candidate := range suiteThreats {
				for _, probeLevel := range probeLevels {
					reached := ruleChallengeValue(t, tmpl, probe, probeLevel, candidate)
					assert.Falsef(t, satisfiesChallengeExpectation(expected, reached),
						"case %v is flagged unreachable (scope %s) but threat %s with %q gives CR %v at party level %v",
						description, scope, candidate, probe, reached, levelLabel(probeLevel))
				}
			}
		}
	}
}

func unreachableProbeLevels(t *testing.T, description any, scope string, level int, hasLevel bool) []*int {
	t.Helper()
	switch scope {
	case "", "all-levels":
		probes := make([]*int, 0, generation.MaxPartyLevel)
		for lvl := generation.MinPartyLevel; lvl <= generation.MaxPartyLevel; lvl++ {
			probes = append(probes, levelPointer(lvl, true))
		}
		return probes
	case "party-level":
		require.Truef(t, hasLevel, "case %v is flagged party-level without a partyLevel", description)
		return []*int{levelPointer(level, true)}
	default:
		t.Errorf("case %v has an unknown crUnreachableScope %q", description, scope)
		return nil
	}
}

func levelLabel(level *int) string {
	if level == nil {
		return "none"
	}
	return strconv.Itoa(*level)
}

func partyLevelOf(t *testing.T, description any, metadata map[string]any) (int, bool) {
	t.Helper()
	raw, ok := metadata["partyLevel"]
	if !ok {
		return 0, false
	}
	number, ok := raw.(float64)
	require.True(t, ok, "case %v partyLevel is not a number", description)
	level := int(number)
	assert.InDeltaf(t, number, float64(level), 1e-9, "case %v partyLevel is not an integer", description)
	assert.GreaterOrEqualf(t, level, generation.MinPartyLevel, "case %v partyLevel is below 1", description)
	assert.LessOrEqualf(t, level, generation.MaxPartyLevel, "case %v partyLevel is above 20", description)
	return level, true
}

func levelPointer(level int, set bool) *int {
	if !set {
		return nil
	}
	return &level
}

var suiteThreats = []string{
	generation.ThreatCivilian,
	generation.ThreatStandard,
	generation.ThreatStrong,
	generation.ThreatLegendary,
}

func ruleChallengeValue(t *testing.T, tmpl *template.Template, concept string, partyLevel *int, threat string) float64 {
	t.Helper()
	selection, err := generation.StatBlockSelection(tmpl, concept, 0, partyLevel, threat)
	require.NoError(t, err)
	value, ok := catalog.ChallengeRatingValue(selection.Challenge.CR)
	require.True(t, ok, "the rule gave no challenge rating for %q", concept)
	return value
}

func satisfiesChallengeExpectation(expected map[string]any, value float64) bool {
	const tolerance = 1e-9
	if exact, ok := expected["challengeRating"].(float64); ok {
		return value > exact-tolerance && value < exact+tolerance
	}
	low, lowOK := expected["challengeRatingMin"].(float64)
	high, highOK := expected["challengeRatingMax"].(float64)
	return lowOK && highOK && value >= low-tolerance && value <= high+tolerance
}
