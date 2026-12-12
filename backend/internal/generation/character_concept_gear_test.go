package generation_test

import (
	"testing"

	"legnaris/backend/internal/generation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConceptGearEntersTheDeterministicBuild(t *testing.T) {
	t.Run("Happy path: a fighter who favors a longsword and shield gets them from the gold option", func(t *testing.T) {
		concept := "A disciplined human fighter who served in a city guard, favors a longsword and shield, and keeps his armor in good repair."
		selection := generation.ReadSelection(concept, 7)
		require.Equal(t, []string{"Longsword", "Shield"}, selection.Gear)
		build := characterBuildFromSchema(t, selection)
		build.ClassEquipment = "A"
		values, violations, err := generation.BuildCharacterWithChoices(selection, characterOrderFor(selection, build))
		require.NoError(t, err)
		assert.Zero(t, violations)
		assert.Contains(t, conceptGearNames(t, values), "Longsword")
		assert.Contains(t, conceptGearNames(t, values), "Shield")
		assert.Contains(t, conceptGearNames(t, values), "Chain Mail")
		assert.Contains(t, conceptAttackNames(t, values), "Longsword")
		assert.Equal(t, coinsWithoutGear(t, selection, optionBuild(build, "C"))-25, coinsOf(t, values))
	})

	t.Run("Happy path: a concept item already in a starting option keeps that option without buying", func(t *testing.T) {
		concept := "A human fighter in chain mail who guards the city gate with a greatsword."
		selection := generation.ReadSelection(concept, 7)
		require.Equal(t, []string{"Chain Mail", "Greatsword"}, selection.Gear)
		build := characterBuildFromSchema(t, selection)
		build.ClassEquipment = "C"
		values, violations, err := generation.BuildCharacterWithChoices(selection, characterOrderFor(selection, build))
		require.NoError(t, err)
		assert.Zero(t, violations)
		assert.Contains(t, conceptGearNames(t, values), "Chain Mail")
		assert.Contains(t, conceptGearNames(t, values), "Flail")
		assert.Equal(t, coinsWithoutGear(t, selection, optionBuild(build, "A")), coinsOf(t, values))
	})

	t.Run("Edge: a cited item that the gold cannot cover stays out of the inventory", func(t *testing.T) {
		concept := "A dragonborn paladin protector who swears to guard travelers, carries a greatsword and wears a breastplate."
		selection := generation.ReadSelection(concept, 7)
		require.Equal(t, []string{"Greatsword", "Breastplate"}, selection.Gear)
		build := characterBuildFromSchema(t, selection)
		build.ClassEquipment = "A"
		values, violations, err := generation.BuildCharacterWithChoices(selection, characterOrderFor(selection, build))
		require.NoError(t, err)
		assert.Zero(t, violations)
		assert.Contains(t, conceptGearNames(t, values), "Greatsword")
		assert.Contains(t, conceptGearNames(t, values), "Chain Mail")
		assert.NotContains(t, conceptGearNames(t, values), "Breastplate")
		assert.Equal(t, coinsWithoutGear(t, selection, optionBuild(build, "B"))-50, coinsOf(t, values))
	})

	t.Run("Edge: a cited item the class cannot use keeps the model's starting option", func(t *testing.T) {
		concept := "A human wizard who studies arcane lore and carries a longsword as a family heirloom."
		selection := generation.ReadSelection(concept, 7)
		require.Equal(t, []string{"Longsword"}, selection.Gear)
		wizard := selection
		wizard.Class = "Wizard"
		build := characterBuildFromSchema(t, wizard)
		values, _, err := generation.BuildCharacterWithChoices(wizard, characterOrderFor(wizard, build))
		require.NoError(t, err)
		assert.NotContains(t, conceptGearNames(t, values), "Longsword")
	})
}

func TestConceptGearReadsWholeWordsInConceptOrder(t *testing.T) {
	t.Run("Happy path: plural and capitalized names are read in the order the concept gives them", func(t *testing.T) {
		selection := generation.ReadSelection("A soldier who throws Javelins, swings a Longsword and keeps shields ready.", 7)
		assert.Equal(t, []string{"Javelin", "Longsword", "Shield"}, selection.Gear)
	})

	t.Run("Edge: a name inside a longer word is not read as gear", func(t *testing.T) {
		selection := generation.ReadSelection("A shielded dwarf who keeps a magnet in a magnetic pouch.", 7)
		assert.Empty(t, selection.Gear)
	})
}

func optionBuild(build generation.CharacterBuild, label string) generation.CharacterBuild {
	build.ClassEquipment = label
	return build
}

func coinsWithoutGear(t *testing.T, selection generation.Selection, build generation.CharacterBuild) int {
	t.Helper()
	selection.Gear = nil
	values, _, err := generation.BuildCharacterWithChoices(selection, characterOrderFor(selection, build))
	require.NoError(t, err)
	return coinsOf(t, values)
}

func coinsOf(t *testing.T, values map[string]any) int {
	t.Helper()
	return values["coins"].(map[string]any)["gp"].(int)
}

func conceptGearNames(t *testing.T, values map[string]any) []string {
	t.Helper()
	items := values["inventory"].(map[string]any)["items"].([]any)
	names := make([]string, 0, len(items))
	for _, raw := range items {
		names = append(names, raw.(map[string]any)["name"].(string))
	}
	return names
}

func conceptAttackNames(t *testing.T, values map[string]any) []string {
	t.Helper()
	attacks := values["attacks"].(map[string]any)["list"].([]any)
	names := make([]string, 0, len(attacks))
	for _, raw := range attacks {
		names = append(names, raw.(map[string]any)["name"].(string))
	}
	return names
}
