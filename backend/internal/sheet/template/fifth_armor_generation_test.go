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

	t.Run("Happy path: mending armor is not wearing armor", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A dwarven cleric of the forge who mends armor", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: keeping armor in repair is not wearing armor", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 16)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A fighter who keeps his armor in good repair", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: half plate wins over the inner plate armor phrase", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 0)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A knight in half plate armor", values)
		assert.InDelta(t, 15.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceMediumKey), 0)
	})

	t.Run("Happy path: a generic armor mention needs a wearing phrase", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 0)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A mercenary wearing armor", values)
		assert.InDelta(t, 16.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceHeavyKey), 0)
	})

	t.Run("Happy path: a suit of black armor selects heavy armor", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 0)
		values = normalizeArmorUpdates(&statBlock, plan.KindEnemy, "A hollow knight, an empty suit of black armor animated by a spirit", values)
		assert.InDelta(t, 16.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceHeavyKey), 0)
	})

	t.Run("Happy path: mending black armor is not wearing it", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A smith who mends black armor", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: not wearing armor clears the base", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A duelist who is not wearing armor", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: Portuguese no-armor phrase clears the base", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "Um duelista que nao veste armadura", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: a barbarian without armor selects unarmored defense", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A barbarian who wears no armor", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceBarbarianKey), 0)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: a monk without armor selects unarmored defense", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A monk who does not wear armor", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceMonkKey), 0)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: a denied shield clears a generated shield", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values[fifthArmorSection].(map[string]any)[fifthArmorShieldKey] = 1.0
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A duelist without a shield", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorShieldKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: a Portuguese denied shield clears a generated shield", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values[fifthArmorSection].(map[string]any)[fifthArmorShieldKey] = 1.0
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "Um duelista sem escudo", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorShieldKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorChoiceNoneKey), 0)
	})

	t.Run("Happy path: a plural shield mention turns the shield on", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "A guard carrying two shields", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
		assert.InDelta(t, 1.0, armorValue(values, fifthArmorShieldKey), 0)
	})

	t.Run("Happy path: a Portuguese plural shield mention turns the shield on", func(t *testing.T) {
		values := armorValues(fifthArmorChoiceNoneKey, 17)
		values = normalizeArmorUpdates(&character, plan.KindCharacter, "Uma guarda carregando dois escudos", values)
		assert.InDelta(t, 0.0, armorValue(values, fifthArmorBaseKey), 0)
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

	t.Run("Happy path: a denied shield clears a generated shield in the merged sheet", func(t *testing.T) {
		values := fifthSheet(t, character, nil)
		armor := values[fifthArmorSection].(map[string]any)
		armor[fifthArmorBaseKey] = 17.0
		armor[fifthArmorShieldKey] = 1.0
		normalized, err := NormalizeGenerated(&character, fifthDAG(t, character), plan.KindCharacter, "A duelist without a shield", values)
		require.NoError(t, err)
		armor = normalized[fifthArmorSection].(map[string]any)
		assert.InDelta(t, 0.0, armor[fifthArmorShieldKey], 0)
		assert.InDelta(t, 0.0, armor[fifthArmorBaseKey], 0)
		assert.InDelta(t, 1.0, armor[fifthArmorChoiceNoneKey], 0)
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
