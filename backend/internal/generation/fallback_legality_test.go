package generation_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fallbackFixture struct {
	Concept string   `json:"concept"`
	Seed    int64    `json:"seed"`
	Outputs []string `json:"outputs"`
}

func fallbackAssembledSheet(t *testing.T, name string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "fallback_legality", name+".json"))
	require.NoError(t, err)
	var fixture fallbackFixture
	require.NoError(t, json.Unmarshal(raw, &fixture))
	var order generation.CharacterOrder
	parsed := false
	for _, output := range fixture.Outputs {
		candidate, err := generation.ParseCharacterBuild(json.RawMessage(output))
		if err == nil {
			order = candidate
			parsed = true
		}
	}
	require.True(t, parsed, "no recorded output parses")
	selection := generation.ReadSelection(fixture.Concept, 0)
	selection.Seed = fixture.Seed
	values, _, err := generation.BuildCharacterWithChoicesFill(selection, order)
	require.NoError(t, err)
	tmpl := fifthTemplateFixture(t, "fifth_character_v1")
	dag := fixtureDAG(t, tmpl)
	assembled, err := generation.AssembleCharacter(tmpl, dag, plan.KindCharacter, values)
	require.NoError(t, err)
	return assembled
}

func fallbackDeliveredViolations(t *testing.T, name string) []string {
	t.Helper()
	return generation.DeliveredSheetViolations(plan.KindCharacter, fallbackAssembledSheet(t, name))
}

func TestFallbackFillDeliversLegalSheetsForRecordedCases(t *testing.T) {
	for _, name := range []string{"ranger_level15_human", "nomad_level1_elf"} {
		t.Run(name, func(t *testing.T) {
			assert.Empty(t, fallbackDeliveredViolations(t, name))
		})
	}
}

func TestKeenSensesChoiceIsRecordedOnTheSheet(t *testing.T) {
	sheet := fallbackAssembledSheet(t, "nomad_level1_elf")
	features := sheet["features"].(map[string]any)["list"].(map[string]any)
	found := false
	for _, raw := range features {
		feature := raw.(map[string]any)
		if feature["name"] == "Keen Senses" {
			found = true
			assert.Regexp(t, `^Chosen: (insight|perception|survival)$`, feature["text"])
		}
	}
	assert.True(t, found, "Keen Senses feature missing")
}
