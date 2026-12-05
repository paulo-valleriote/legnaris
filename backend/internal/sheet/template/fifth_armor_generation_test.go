package template

import (
	"testing"

	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeGeneratedArmor(t *testing.T) {
	character, ok := templateByID("fifth_character_v1")
	require.True(t, ok)
	statBlock, ok := templateByID("fifth_stat_block_v1")
	require.True(t, ok)

	t.Run("Happy path: no armor clears the base and keeps none", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A veteran with a longsword", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: unarmored defense keeps its choice and clears the base", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceBarbarianKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A barbarian with no armor", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceBarbarianKey), 0)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: English chain mail selects heavy armor", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 0)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A guard who wears chain mail and carries a shield", values)
		assert.InDelta(t, 16.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceHeavyKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorShieldKey), 0)
	})

	t.Run("Happy path: Portuguese chain mail selects heavy armor", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 0)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "Uma guarda que veste cota de malha", values)
		assert.InDelta(t, 16.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceHeavyKey), 0)
	})

	t.Run("Happy path: leather armor selects light armor", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 0)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A scout in leather armor", values)
		assert.InDelta(t, 11.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceLightKey), 0)
	})

	t.Run("Happy path: natural armor preserves a positive base", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 18)
		values = normalizeArmorUpdates(&statBlock, plan.KindEnemy, "A creature with natural armor", values)
		assert.InDelta(t, 18.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNaturalKey), 0)
	})

	t.Run("Happy path: a shield without armor adds the shield only", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 15)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A duelist with a shield", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorShieldKey), 0)
	})
}

func templateByID(id string) (Template, bool) {
	for _, tmpl := range DefaultTemplates() {
		if tmpl.ID == id {
			return tmpl, true
		}
	}
	return Template{}, false
}

func armorValues(choice string, base float64) map[string]any {
	armor := map[string]any{
		fifthArmorChoiceNoneKey: 0.0, fifthArmorChoiceLightKey: 0.0,
		fifthArmorChoiceMediumKey: 0.0, fifthArmorChoiceHeavyKey: 0.0,
		fifthArmorChoiceBarbarianKey: 0.0, fifthArmorChoiceMonkKey: 0.0,
		fifthArmorChoiceNaturalKey: 0.0, fifthArmorBaseKey: base,
		fifthArmorShieldKey: 0.0, fifthArmorMiscKey: 0.0,
	}
	armor[choice] = 1.0
	return map[string]any{fifthArmorSection: armor}
}

func armorValue(values map[string]any, key string) float64 {
	armor, ok := values[fifthArmorSection].(map[string]any)
	if !ok {
		return -1
	}
	value, ok := armor[key].(float64)
	if !ok {
		return -1
	}
	return value
}
