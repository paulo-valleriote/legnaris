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

func fallbackDeliveredViolations(t *testing.T, name string) []string {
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
	return generation.DeliveredSheetViolations(plan.KindCharacter, assembled)
}

func TestFallbackFillDeliversLegalSheetsForRecordedCases(t *testing.T) {
	for _, name := range []string{"ranger_level15_human"} {
		t.Run(name, func(t *testing.T) {
			assert.Empty(t, fallbackDeliveredViolations(t, name))
		})
	}
}
