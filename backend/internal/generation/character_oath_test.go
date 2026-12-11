package generation_test

import (
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOathOfDevotionSpellsTextOnSheet(t *testing.T) {
	selection := generation.Selection{Class: "Paladin", Subclass: "Oath of Devotion", Species: "Human", Background: "Soldier", Level: 5, Seed: 42}
	order := generation.CharacterOrder{Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}}
	values, _, err := generation.BuildCharacterWithChoicesFill(selection, order)
	require.NoError(t, err)
	tmpl := fifthTemplateFixture(t, "fifth_character_v1")
	dag := fixtureDAG(t, tmpl)
	sheet, err := generation.AssembleCharacter(tmpl, dag, plan.KindCharacter, values)
	require.NoError(t, err)
	features := sheet["features"].(map[string]any)["list"].(map[string]any)
	found := false
	for _, raw := range features {
		feature := raw.(map[string]any)
		switch feature["name"] {
		case "Oath of Devotion Spells":
			found = true
			assert.Equal(t, "You always have the following spells prepared: Protection from Evil and Good and Shield of Faith (Paladin level 3); Aid and Zone of Truth (level 5); Beacon of Hope and Dispel Magic (level 9). These spells are always prepared and do not count against the number of spells you can prepare.", feature["text"])
		case "Sacred Weapon":
			assert.Equal(t, "", feature["text"])
		}
	}
	assert.True(t, found, "Oath of Devotion Spells feature missing")
}
