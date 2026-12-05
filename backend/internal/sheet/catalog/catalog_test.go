package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadClasses(t *testing.T) {
	data := MustLoad()
	require.Equal(t, Version, data.Version)
	require.Len(t, data.Classes, 12)
	assert.Equal(t, []string{
		"Barbarian", "Bard", "Cleric", "Druid", "Fighter", "Monk",
		"Paladin", "Ranger", "Rogue", "Sorcerer", "Warlock", "Wizard",
	}, data.ClassNames())

	barbarian, ok := data.ClassByID("barbarian")
	require.True(t, ok)
	assert.Equal(t, 12, barbarian.HitDie)
	assert.Equal(t, []string{"strength", "constitution"}, barbarian.Saves)
	assert.Equal(t, "and", barbarian.PrimaryAbilityMode)
	assert.Equal(t, 2, barbarian.SkillChoices.Count)
	assert.Equal(t, []string{"simple", "martial"}, barbarian.WeaponTraining)
	assert.Equal(t, []string{"light", "medium", "shields"}, barbarian.ArmorTraining)
	require.Len(t, barbarian.Resources, 1)
	assert.Equal(t, "rages", barbarian.Resources[0].ID)
	assert.Equal(t, 2, barbarian.Resources[0].MaxByLevel[0])
	assert.Equal(t, 6, barbarian.Resources[0].MaxByLevel[19])
	assert.Equal(t, Recharge{ShortRest: "one", LongRest: "all"}, barbarian.Resources[0].Recharge)

	fighter, ok := data.ClassByID("fighter")
	require.True(t, ok)
	assert.Equal(t, "or", fighter.PrimaryAbilityMode)

	monk, ok := data.ClassByID("monk")
	require.True(t, ok)
	assert.Equal(t, WeaponRestriction{Properties: []string{"light"}, Match: "all"}, monk.WeaponRestrictions["martial"])
	require.Len(t, monk.Resources, 1)
	assert.Equal(t, Recharge{ShortRest: "all", LongRest: "all"}, monk.Resources[0].Recharge)

	wizard, ok := data.ClassByID("wizard")
	require.True(t, ok)
	assert.Equal(t, "intelligence", wizard.SpellcastingAbility)
	require.Len(t, wizard.Levels, 20)
	assert.Equal(t, 2, wizard.Levels[0].SpellSlots["1"])
	assert.Equal(t, 1, wizard.Levels[19].SpellSlots["9"])
	assert.Equal(t, 4, wizard.Levels[19].SpellSlots["1"])

	warlock, ok := data.ClassByID("warlock")
	require.True(t, ok)
	assert.Equal(t, 1, warlock.Levels[0].PactSlots)
	assert.Equal(t, 1, warlock.Levels[0].SlotLevel)
	assert.Equal(t, 2, warlock.Levels[4].PactSlots)
	assert.Equal(t, 3, warlock.Levels[4].SlotLevel)

	sorcerer, ok := data.ClassByID("sorcerer")
	require.True(t, ok)
	assert.Equal(t, Recharge{ShortRest: "none", LongRest: "all"}, sorcerer.Resources[0].Recharge)

	for _, class := range data.Classes {
		require.Len(t, class.Levels, 20, class.ID)
		for index, level := range class.Levels {
			assert.Equal(t, index+1, level.Level, class.ID)
		}
		for _, resource := range class.Resources {
			assert.Len(t, resource.MaxByLevel, 20, class.ID)
		}
	}
}

func TestClassByIDRejectsUnknown(t *testing.T) {
	data := MustLoad()
	_, ok := data.ClassByID("artificer")
	assert.False(t, ok)
}
