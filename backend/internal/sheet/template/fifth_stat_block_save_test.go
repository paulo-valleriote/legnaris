package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fifthStatBlockSaveDCKeyPath = "actions." + fifthTestRecordID + ".saveDC"

func TestFifthStatBlock_ActionSaveDC(t *testing.T) {
	statBlock := fifthTemplateByID(t, fifthStatBlockID)

	t.Run("Edge: an action without a save ability has a DC of 0 even with a misc adjustment", func(t *testing.T) {
		data := fifthSheet(t, statBlock, map[string]any{
			"identity.challengeRating":                   float64(5),
			"actions." + fifthTestRecordID + ".name":     "Bite",
			"actions." + fifthTestRecordID + ".saveMisc": float64(2),
		})
		assert.InDelta(t, 0.0, fifthValue(t, data, fifthStatBlockSaveDCKeyPath), 1e-9)
	})

	t.Run("Edge: a save with no action ability uses modifier 0", func(t *testing.T) {
		data := fifthSheet(t, statBlock, map[string]any{
			"identity.challengeRating":                        float64(5),
			"abilities.dexterity.score":                       float64(16),
			"actions." + fifthTestRecordID + ".saveDexterity": 1.0,
		})
		assert.InDelta(t, 11.0, fifthValue(t, data, fifthStatBlockSaveDCKeyPath), 1e-9)
	})

	t.Run("Happy path: the DC is 8 plus proficiency plus the action ability modifier plus the misc adjustment", func(t *testing.T) {
		data := fifthSheet(t, statBlock, map[string]any{
			"identity.challengeRating":                              float64(5),
			"abilities.constitution.score":                          float64(14),
			"actions." + fifthTestRecordID + ".abilityStrength":     0.0,
			"actions." + fifthTestRecordID + ".abilityConstitution": 1.0,
			"actions." + fifthTestRecordID + ".saveDexterity":       1.0,
			"actions." + fifthTestRecordID + ".saveMisc":            float64(-1),
		})
		assert.InDelta(t, 8+3+2-1, fifthValue(t, data, fifthStatBlockSaveDCKeyPath), 1e-9)
	})

	t.Run("Happy path: the proficiency bonus counts without the attack proficient flag", func(t *testing.T) {
		data := fifthSheet(t, statBlock, map[string]any{
			"identity.challengeRating":                     float64(17),
			"actions." + fifthTestRecordID + ".proficient": 0.0,
			"actions." + fifthTestRecordID + ".saveWisdom": 1.0,
		})
		assert.InDelta(t, 8+6, fifthValue(t, data, fifthStatBlockSaveDCKeyPath), 1e-9)
	})

	t.Run("Happy path: a challenge rating change recalculates the DC", func(t *testing.T) {
		low := fifthSheet(t, statBlock, map[string]any{
			"identity.challengeRating":                     float64(1),
			"actions." + fifthTestRecordID + ".saveWisdom": 1.0,
		})
		high := fifthSheet(t, statBlock, map[string]any{
			"identity.challengeRating":                     float64(17),
			"actions." + fifthTestRecordID + ".saveWisdom": 1.0,
		})
		assert.InDelta(t, 10.0, fifthValue(t, low, fifthStatBlockSaveDCKeyPath), 1e-9)
		assert.InDelta(t, 14.0, fifthValue(t, high, fifthStatBlockSaveDCKeyPath), 1e-9)
	})

	t.Run("Happy path: an ability change recalculates the DC", func(t *testing.T) {
		low := fifthSheet(t, statBlock, map[string]any{
			"identity.challengeRating":                          float64(5),
			"abilities.charisma.score":                          float64(8),
			"actions." + fifthTestRecordID + ".abilityCharisma": 1.0,
			"actions." + fifthTestRecordID + ".saveDexterity":   1.0,
		})
		high := fifthSheet(t, statBlock, map[string]any{
			"identity.challengeRating":                          float64(5),
			"abilities.charisma.score":                          float64(18),
			"actions." + fifthTestRecordID + ".abilityCharisma": 1.0,
			"actions." + fifthTestRecordID + ".saveDexterity":   1.0,
		})
		assert.InDelta(t, 8+3-1, fifthValue(t, low, fifthStatBlockSaveDCKeyPath), 1e-9)
		assert.InDelta(t, 8+3+4, fifthValue(t, high, fifthStatBlockSaveDCKeyPath), 1e-9)
	})

	t.Run("Edge: a save leaves the attack roll, the damage and the to-hit unchanged", func(t *testing.T) {
		base := map[string]any{
			"identity.challengeRating":                          float64(5),
			"abilities.strength.score":                          float64(16),
			"actions." + fifthTestRecordID + ".name":            "Slam",
			"actions." + fifthTestRecordID + ".abilityStrength": 1.0,
			"actions." + fifthTestRecordID + ".proficient":      1.0,
			"actions." + fifthTestRecordID + ".damage":          "1d8 + 3",
		}
		withSave := make(map[string]any, len(base)+1)
		for key, value := range base {
			withSave[key] = value
		}
		withSave["actions."+fifthTestRecordID+".saveConstitution"] = 1.0

		before := fifthSheet(t, statBlock, base)
		after := fifthSheet(t, statBlock, withSave)
		assert.InDelta(t, fifthValue(t, before, "actions."+fifthTestRecordID+".toHit"),
			fifthValue(t, after, "actions."+fifthTestRecordID+".toHit"), 1e-9)
		assert.InDelta(t, 6.0, fifthValue(t, after, "actions."+fifthTestRecordID+".toHit"), 1e-9)
	})

	t.Run("Error: two save abilities at once are refused as one exclusive group", func(t *testing.T) {
		_, err := fifthDAG(t, statBlock).CalculateSave(fifthSeedFields(statBlock.Fields, true), map[string]any{
			"actions." + fifthTestRecordID + ".saveStrength":  1.0,
			"actions." + fifthTestRecordID + ".saveDexterity": 1.0,
		})
		require.Error(t, err)
	})
}

func TestFifthStatBlock_ConditionsSection(t *testing.T) {
	statBlock := fifthTemplateByID(t, fifthStatBlockID)

	t.Run("Happy path: the conditions hold the 14 SRD flags in the character order", func(t *testing.T) {
		section := statBlock.Fields[fifthStatBlockConditionsSection]
		require.Len(t, section.Children, len(fifthConditions))
		assert.Equal(t, fifthConditionOrder(), section.Order)
		for _, condition := range fifthConditions {
			node, ok := section.Children[condition.key]
			require.True(t, ok, condition.key)
			require.NotNil(t, node.Schema)
			assert.Equal(t, fieldTypeNumber, node.Schema.Type, condition.key)
			assert.True(t, node.Schema.Flag, condition.key)
			assert.True(t, node.Schema.IsEditable, condition.key)
			assert.Equal(t, condition.label, node.Schema.Label, condition.key)
		}
	})

	t.Run("Edge: a new stat block starts with every condition off", func(t *testing.T) {
		data := fifthSheet(t, statBlock, nil)
		for _, condition := range fifthConditions {
			assert.InDelta(t, 0.0, fifthValue(t, data, fifthStatBlockConditionsSection+"."+condition.key), 1e-9, condition.key)
		}
	})

	t.Run("Happy path: a condition flag is stored as 1", func(t *testing.T) {
		data := fifthSheet(t, statBlock, map[string]any{"conditions.poisoned": 1.0})
		assert.InDelta(t, 1.0, fifthValue(t, data, "conditions.poisoned"), 1e-9)
		assert.InDelta(t, 0.0, fifthValue(t, data, "conditions.prone"), 1e-9)
	})

	t.Run("Error: a condition flag other than 0 or 1 is refused", func(t *testing.T) {
		dag := fifthDAG(t, statBlock)
		_, err := dag.Recalculate(fifthSeedFields(statBlock.Fields, false), map[string]any{"conditions.poisoned": 2.0})
		var invalid *FlagValueError
		require.ErrorAs(t, err, &invalid)
		assert.Equal(t, "conditions.poisoned", invalid.Key)
	})

	t.Run("Edge: conditions never enter the generation contract", func(t *testing.T) {
		for _, condition := range fifthConditions {
			node := statBlock.Fields[fifthStatBlockConditionsSection].Children[condition.key]
			assert.False(t, node.Schema.Generatable, condition.key)
		}
	})
}
