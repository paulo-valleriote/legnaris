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
			assert.Equal(t, "Always prepared, not counted against your prepared limit: Protection from Evil and Good, Shield of Faith (3); Aid, Zone of Truth (5); Beacon of Hope, Dispel Magic (9); Freedom of Movement, Guardian of Faith (13); Commune, Flame Strike (17).", feature["text"])
		case "Sacred Weapon":
			assert.Empty(t, feature["text"])
		}
	}
	assert.True(t, found, "Oath of Devotion Spells feature missing")
}
