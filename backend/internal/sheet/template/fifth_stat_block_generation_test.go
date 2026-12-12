package template

import (
	"testing"

	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func statBlockNormalizeValues() map[string]any {
	return map[string]any{
		"abilities": map[string]any{
			"strength":     map[string]any{"mod": 3.0, "score": 16.0},
			"dexterity":    map[string]any{"mod": 2.0, "score": 14.0},
			"constitution": map[string]any{"mod": 1.0, "score": 12.0},
			"intelligence": map[string]any{"mod": 0.0, "score": 10.0},
			"wisdom":       map[string]any{"mod": 0.0, "score": 10.0},
			"charisma":     map[string]any{"mod": -1.0, "score": 8.0},
		},
		fifthStatBlockHitPointsSection: map[string]any{
			fifthStatBlockHitPointsMaximumKey: 58.0,
			fifthStatBlockHitPointsCurrentKey: 0.0,
		},
		fifthStatBlockActionsSection: map[string]any{},
	}
}

func statBlockAction(values map[string]any, id string) map[string]any {
	return values[fifthStatBlockActionsSection].(map[string]any)[id].(map[string]any)
}

func TestNormalizeStatBlockValues(t *testing.T) {
	t.Run("Happy path: zero current hit points become the maximum", func(t *testing.T) {
		values := statBlockNormalizeValues()
		normalizeStatBlockValues(values)
		hp := values[fifthStatBlockHitPointsSection].(map[string]any)
		assert.InDelta(t, 58.0, hp[fifthStatBlockHitPointsCurrentKey], 0)
	})

	t.Run("Happy path: a wounded creature keeps its current hit points", func(t *testing.T) {
		values := statBlockNormalizeValues()
		values[fifthStatBlockHitPointsSection].(map[string]any)[fifthStatBlockHitPointsCurrentKey] = 12.0
		normalizeStatBlockValues(values)
		hp := values[fifthStatBlockHitPointsSection].(map[string]any)
		assert.InDelta(t, 12.0, hp[fifthStatBlockHitPointsCurrentKey], 0)
	})

	t.Run("Happy path: an unarmed strike is 1d4 whatever the model wrote", func(t *testing.T) {
		values := statBlockNormalizeValues()
		values[fifthStatBlockActionsSection] = map[string]any{
			"a": map[string]any{
				fifthStatBlockRecordNameKey: "Unarmed Strike", fifthStatBlockRecordDamageKey: "1d6 bludgeoning",
				fifthStatBlockRecordNotesKey: "Melee attack.",
			},
		}
		normalizeStatBlockValues(values)
		assert.Equal(t, "1d4 bludgeoning", statBlockAction(values, "a")[fifthStatBlockRecordDamageKey])
	})

	t.Run("Happy path: the catalog die overrides a wrong weapon die", func(t *testing.T) {
		values := statBlockNormalizeValues()
		values[fifthStatBlockActionsSection] = map[string]any{
			"a": map[string]any{
				fifthStatBlockRecordNameKey: "Dagger", fifthStatBlockRecordDamageKey: "1d6+3",
				fifthStatBlockRecordNotesKey: "Melee attack.", "abilityDexterity": 1.0,
			},
		}
		normalizeStatBlockValues(values)
		assert.Equal(t, "1d4+2 piercing", statBlockAction(values, "a")[fifthStatBlockRecordDamageKey])
	})

	t.Run("Happy path: versatile damage in the notes wins over the base die", func(t *testing.T) {
		values := statBlockNormalizeValues()
		values[fifthStatBlockActionsSection] = map[string]any{
			"a": map[string]any{
				fifthStatBlockRecordNameKey: "Warhammer", fifthStatBlockRecordDamageKey: "1d6+3",
				fifthStatBlockRecordNotesKey: "Melee attack; 1d10+3 when wielded with two hands.", "abilityStrength": 1.0,
			},
		}
		normalizeStatBlockValues(values)
		assert.Equal(t, "1d10+3 bludgeoning", statBlockAction(values, "a")[fifthStatBlockRecordDamageKey])
	})

	t.Run("Happy path: a custom action keeps its die and gains the ability bonus", func(t *testing.T) {
		values := statBlockNormalizeValues()
		values[fifthStatBlockActionsSection] = map[string]any{
			"a": map[string]any{
				fifthStatBlockRecordNameKey: "Carrying Pole", fifthStatBlockRecordDamageKey: "5 (1d6 + 2) bludgeoning",
				fifthStatBlockRecordNotesKey: "Melee attack.", "abilityStrength": 1.0,
			},
		}
		normalizeStatBlockValues(values)
		assert.Equal(t, "1d6+3 bludgeoning", statBlockAction(values, "a")[fifthStatBlockRecordDamageKey])
	})

	t.Run("Happy path: a custom action without an ability is left alone", func(t *testing.T) {
		values := statBlockNormalizeValues()
		values[fifthStatBlockActionsSection] = map[string]any{
			"a": map[string]any{
				fifthStatBlockRecordNameKey: "Shove", fifthStatBlockRecordDamageKey: "1d4",
				fifthStatBlockRecordNotesKey: "Contest to push or knock prone a target.",
			},
		}
		normalizeStatBlockValues(values)
		assert.Equal(t, "1d4", statBlockAction(values, "a")[fifthStatBlockRecordDamageKey])
	})

	t.Run("Happy path: a spell action without an ability is left alone", func(t *testing.T) {
		values := statBlockNormalizeValues()
		values[fifthStatBlockActionsSection] = map[string]any{
			"a": map[string]any{
				fifthStatBlockRecordNameKey: "Fire Bolt", fifthStatBlockRecordDamageKey: "1d10 fire",
				fifthStatBlockRecordNotesKey: "Ranged spell attack.",
			},
		}
		normalizeStatBlockValues(values)
		assert.Equal(t, "1d10 fire", statBlockAction(values, "a")[fifthStatBlockRecordDamageKey])
	})
}

func TestNormalizeGeneratedNormalizesStatBlocks(t *testing.T) {
	statBlock := fifthTemplateByID(t, "fifth_stat_block_v1")
	dag := fifthDAG(t, statBlock)
	values := statBlockNormalizeValues()
	values[fifthStatBlockActionsSection] = map[string]any{
		"a": map[string]any{
			fifthStatBlockRecordNameKey: "Dagger", fifthStatBlockRecordDamageKey: "1d6+3",
			fifthStatBlockRecordNotesKey: "Melee attack.", "abilityDexterity": 1.0,
		},
	}
	normalized, err := NormalizeGenerated(&statBlock, dag, plan.KindNPC, "A veteran with a dagger", values)
	require.NoError(t, err)
	hp := normalized[fifthStatBlockHitPointsSection].(map[string]any)
	assert.InDelta(t, 58.0, hp[fifthStatBlockHitPointsCurrentKey], 0)
	row := normalized[fifthStatBlockActionsSection].(map[string]any)["a"].(map[string]any)
	assert.Equal(t, "1d4+2 piercing", row[fifthStatBlockRecordDamageKey])
}
