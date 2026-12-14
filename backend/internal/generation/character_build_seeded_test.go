//go:build !race

package generation_test

import (
	"testing"

	"legnaris/backend/internal/generation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterBuildSeededFillVariesFreeChoices(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	base := characterBuildFromSchema(t, selection)
	base.Skillful = ""
	base.VersatileFeat = ""
	base.Size = ""
	base.VersatileMagicInitiateList = ""
	base.VersatileMagicInitiateCantrips = nil
	base.VersatileMagicInitiateSpell = ""
	base.VersatileMagicInitiateAbility = ""
	run := func(seed int64) generation.CharacterBuild {
		build := base
		selection.Seed = seed
		order := generation.CharacterOrder{Name: "Probe", Species: selection.Species,
			Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
		_, violations, err := generation.BuildCharacterWithChoices(selection, order)
		require.NoError(t, err)
		assert.Zero(t, violations)
		return build
	}
	first := run(1)
	again := run(1)
	assert.Equal(t, first.Skillful, again.Skillful)
	assert.Equal(t, first.VersatileFeat, again.VersatileFeat)
	assert.Equal(t, first.Size, again.Size)
	seen := map[string]bool{}
	for seed := int64(1); seed <= 20; seed++ {
		build := run(seed)
		seen[build.Skillful+"|"+build.VersatileFeat+"|"+build.Size] = true
	}
	assert.Greater(t, len(seen), 1)
}

func TestCharacterBuildSeededEquipmentFill(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	base := characterBuildFromSchema(t, selection)
	base.ClassEquipment = ""
	base.BackgroundEquipment = ""
	run := func(seed int64) generation.CharacterBuild {
		build := base
		selection.Seed = seed
		order := generation.CharacterOrder{Name: "Probe", Species: selection.Species,
			Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
		_, violations, err := generation.BuildCharacterWithChoicesFill(selection, order)
		require.NoError(t, err)
		assert.LessOrEqual(t, violations, 2)
		assert.NotEmpty(t, build.ClassEquipment)
		assert.NotEmpty(t, build.BackgroundEquipment)
		return build
	}
	first := run(1)
	again := run(1)
	assert.Equal(t, first.ClassEquipment, again.ClassEquipment)
	assert.Equal(t, first.BackgroundEquipment, again.BackgroundEquipment)
	seen := map[string]bool{}
	for seed := int64(1); seed <= 20; seed++ {
		build := run(seed)
		seen[build.ClassEquipment+"|"+build.BackgroundEquipment] = true
	}
	assert.Greater(t, len(seen), 1)
}
