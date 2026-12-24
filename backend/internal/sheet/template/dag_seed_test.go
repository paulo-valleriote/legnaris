package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFifthStatBlock_LegacySheetSeedsMissingLeaves(t *testing.T) {
	statBlock := fifthTemplateByID(t, fifthStatBlockID)
	dag := fifthDAG(t, statBlock)
	seeded := fifthSeedFields(statBlock.Fields, true)
	legacy := map[string]any{}
	for key, value := range seeded {
		legacy[key] = value
	}
	delete(legacy, fifthStatBlockConditionsSection)
	legacy[fifthStatBlockActionsSection] = map[string]any{
		fifthTestRecordID: map[string]any{fieldNameName: "Bite", fifthStatBlockRecordToHitKey: 0.0},
	}

	t.Run("Edge: a Record without save fields and a sheet without conditions recalculate with the seeded defaults", func(t *testing.T) {
		calculation, err := dag.CalculateSave(legacy, map[string]any{"identity.challengeRating": 5.0})
		require.NoError(t, err)
		result := calculation.Merged
		assert.InDelta(t, 0.0, fifthValue(t, result, "conditions.poisoned"), 1e-9)
		assert.InDelta(t, 0.0, fifthValue(t, result, "actions."+fifthTestRecordID+".saveDC"), 1e-9)
	})
}
