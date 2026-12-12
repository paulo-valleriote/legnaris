package generation_test

import (
	"strings"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterBuildWritesConceptNotes(t *testing.T) {
	t.Run("Happy path: explicit fighter records the concept gear in the free field", func(t *testing.T) {
		concept := "A disciplined human fighter who served in a city guard, favors a longsword and shield, and keeps his armor in good repair."
		selection := generation.ReadSelection(concept, 7)
		build := characterBuildFromSchema(t, selection)
		build.ConceptNotes = "Longsword and shield; served in the city guard and keeps the armor in repair."
		values, violations, err := generation.BuildCharacterWithChoices(selection, characterOrderFor(selection, build))
		require.NoError(t, err)
		assert.Zero(t, violations)
		assert.Equal(t, "Fighter", values["identity"].(map[string]any)["class"])
		assert.Equal(t, build.ConceptNotes, values["identity"].(map[string]any)["conceptNotes"])
		assertLegalConceptNotesSheet(t, values)
	})

	t.Run("Happy path: a transition can choose the later class and keep the history", func(t *testing.T) {
		concept := "A human who started as a fighter and later became a wizard, wearing light armor and protection spells."
		open := generation.ReadSelection(concept, 7)
		require.Empty(t, open.Class)
		require.Equal(t, []string{"Fighter", "Wizard"}, open.Classes)
		wizard := open
		wizard.Class = "Wizard"
		build := characterBuildFromSchema(t, wizard)
		build.ConceptNotes = "Started as a fighter and now a wizard; wears light armor and protection spells."
		values, violations, err := generation.BuildCharacterWithChoices(open, characterOrderFor(open, build))
		require.NoError(t, err)
		assert.Zero(t, violations)
		assert.Equal(t, "Wizard", values["identity"].(map[string]any)["class"])
		assert.Equal(t, build.ConceptNotes, values["identity"].(map[string]any)["conceptNotes"])
		assertLegalConceptNotesSheet(t, values)
	})

	t.Run("Edge: concept notes are capped at 600 runes", func(t *testing.T) {
		concept := "A disciplined human fighter who served in a city guard."
		selection := generation.ReadSelection(concept, 7)
		build := characterBuildFromSchema(t, selection)
		build.ConceptNotes = strings.Repeat("a", 700)
		values, violations, err := generation.BuildCharacterWithChoices(selection, characterOrderFor(selection, build))
		require.NoError(t, err)
		assert.Zero(t, violations)
		assert.Len(t, []rune(values["identity"].(map[string]any)["conceptNotes"].(string)), 600)
	})

	t.Run("Happy path: a vague concept keeps the role in the free field", func(t *testing.T) {
		concept := "A tiefling who reads fortunes for travelers and hides a dagger under the tavern counter."
		open := generation.ReadSelection(concept, 7)
		require.Empty(t, open.Class)
		rogue := open
		rogue.Class = "Rogue"
		build := characterBuildFromSchema(t, rogue)
		build.ConceptNotes = "Reads fortunes for travelers and hides a dagger under the tavern counter."
		values, violations, err := generation.BuildCharacterWithChoices(open, characterOrderFor(open, build))
		require.NoError(t, err)
		assert.Zero(t, violations)
		assert.Equal(t, "Rogue", values["identity"].(map[string]any)["class"])
		assert.Equal(t, build.ConceptNotes, values["identity"].(map[string]any)["conceptNotes"])
		assertLegalConceptNotesSheet(t, values)
	})
}

func characterOrderFor(selection generation.Selection, build generation.CharacterBuild) generation.CharacterOrder {
	return generation.CharacterOrder{
		Name:    "Probe",
		Species: selection.Species,
		Order:   []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"},
		Build:   &build,
	}
}

func assertLegalConceptNotesSheet(t *testing.T, values map[string]any) {
	t.Helper()
	tmpl := fifthTemplateFixture(t, "fifth_character_v1")
	assembled, err := generation.AssembleCharacter(tmpl, fixtureDAG(t, tmpl), plan.KindCharacter, values)
	require.NoError(t, err)
	assert.Empty(t, generation.CharacterSheetViolations(assembled))
	assert.NotEmpty(t, assembled["identity"].(map[string]any)["conceptNotes"])
}
