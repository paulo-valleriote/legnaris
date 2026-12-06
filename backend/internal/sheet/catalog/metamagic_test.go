package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadMetamagic(t *testing.T) {
	data := MustLoadMetamagic()
	require.Equal(t, Version, data.Version)
	require.Equal(t, "System Reference Document 5.2.1", data.Source)
	require.Equal(t, "CC-BY-4.0", data.License)
	require.Len(t, data.Metamagic, 10)
	assert.Equal(t, []string{
		"Careful Spell", "Distant Spell", "Empowered Spell", "Extended Spell",
		"Heightened Spell", "Quickened Spell", "Seeking Spell", "Subtle Spell",
		"Transmuted Spell", "Twinned Spell",
	}, data.MetamagicNames())
}

func TestMetamagicTable(t *testing.T) {
	data := MustLoadMetamagic()
	tests := []struct {
		id    string
		cost  int
		check func(t *testing.T, mechanics *MetamagicMechanics)
	}{
		{
			id: "careful_spell", cost: 1,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.Equal(t, "charisma_modifier", mechanics.ProtectCreatures)
				assert.Equal(t, 1, mechanics.ProtectCreaturesMinimum)
			},
		},
		{
			id: "distant_spell", cost: 1,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.Equal(t, 2, mechanics.RangeMultiplier)
				assert.Equal(t, 30, mechanics.TouchRangeFt)
			},
		},
		{
			id: "empowered_spell", cost: 1,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.Equal(t, "charisma_modifier", mechanics.RerollDamageDice)
				assert.Equal(t, 1, mechanics.RerollDamageDiceMinimum)
				assert.True(t, mechanics.AllowWithOther)
			},
		},
		{
			id: "extended_spell", cost: 1,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.Equal(t, 2, mechanics.DurationMultiplier)
				assert.Equal(t, 24, mechanics.MaxDurationHours)
				assert.True(t, mechanics.ConcentrationAdvantage)
			},
		},
		{
			id: "heightened_spell", cost: 2,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.True(t, mechanics.SaveDisadvantage)
				assert.Equal(t, 1, mechanics.Targets)
			},
		},
		{
			id: "quickened_spell", cost: 2,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.Equal(t, "bonus_action", mechanics.CastingTime)
				assert.True(t, mechanics.NoLeveledSpellSameTurn)
			},
		},
		{
			id: "seeking_spell", cost: 1,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.True(t, mechanics.RerollAttack)
				assert.True(t, mechanics.AllowWithOther)
			},
		},
		{
			id: "subtle_spell", cost: 1,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.True(t, mechanics.Componentless)
				assert.True(t, mechanics.ExceptCostlyMaterials)
			},
		},
		{
			id: "transmuted_spell", cost: 1,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.Equal(t, []string{"acid", "cold", "fire", "lightning", "poison", "thunder"}, mechanics.DamageTypes)
			},
		},
		{
			id: "twinned_spell", cost: 1,
			check: func(t *testing.T, mechanics *MetamagicMechanics) {
				require.NotNil(t, mechanics)
				assert.Equal(t, 1, mechanics.EffectiveLevelIncrease)
			},
		},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			option := metamagicByID(t, data, test.id)
			assert.Equal(t, test.cost, option.SorceryPoints)
			test.check(t, option.Mechanics)
		})
	}
}

func TestValidateMetamagicMechanicsRejectsIncompleteValues(t *testing.T) {
	t.Run("Error: protect creatures without a minimum", func(t *testing.T) {
		err := validateMetamagicMechanics(MetamagicMechanics{ProtectCreatures: valueCharismaModifier})
		require.Error(t, err)
	})
	t.Run("Error: reroll damage dice without a minimum", func(t *testing.T) {
		err := validateMetamagicMechanics(MetamagicMechanics{RerollDamageDice: valueCharismaModifier})
		require.Error(t, err)
	})
}

func TestMetamagicByIDRejectsUnknown(t *testing.T) {
	data := MustLoadMetamagic()
	_, ok := data.MetamagicByID("careful_spell")
	assert.True(t, ok)
	_, ok = data.MetamagicByID("maximized_spell")
	assert.False(t, ok)
}

func metamagicByID(t *testing.T, data *MetamagicData, id string) MetamagicOption {
	t.Helper()
	option, ok := data.MetamagicByID(id)
	require.True(t, ok, id)
	return option
}
