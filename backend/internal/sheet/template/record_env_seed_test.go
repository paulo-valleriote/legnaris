package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFifthStatBlock_MissingRecordLeafUsesSeedInFormula(t *testing.T) {
	statBlock := fifthTemplateByID(t, fifthStatBlockID)
	dag := fifthDAG(t, statBlock)
	seed := fifthSeedFields(statBlock.Fields, true)

	t.Run("Edge: a Record without the proficient flag reads it as 0 in the to-hit formula", func(t *testing.T) {
		record := map[string]any{fieldNameName: "Bite", fifthAbilityFlagKey(abilityStrength): 1.0}
		calculation, err := dag.CalculateSave(withActionRecord(seed, record), map[string]any{
			"identity.challengeRating": 5.0,
			"abilities.strength.score": 16.0,
		})
		require.NoError(t, err)
		actions := calculation.Merged[fifthStatBlockActionsSection].(map[string]any)
		stored := actions[fifthTestRecordID].(map[string]any)
		assert.NotContains(t, stored, fifthStatBlockRecordProficientKey)
		assert.InDelta(t, 3.0, stored[fifthStatBlockRecordToHitKey], 1e-9)
	})

	t.Run("Happy path: an explicit 0 proficient flag is kept and gives the same to-hit", func(t *testing.T) {
		record := map[string]any{
			fieldNameName:                        "Bite",
			fifthAbilityFlagKey(abilityStrength): 1.0,
			fifthStatBlockRecordProficientKey:    0.0,
		}
		calculation, err := dag.CalculateSave(withActionRecord(seed, record), map[string]any{
			"identity.challengeRating": 5.0,
			"abilities.strength.score": 16.0,
		})
		require.NoError(t, err)
		stored := calculation.Merged[fifthStatBlockActionsSection].(map[string]any)[fifthTestRecordID].(map[string]any)
		assert.InDelta(t, 0.0, stored[fifthStatBlockRecordProficientKey], 1e-9)
		assert.InDelta(t, 3.0, stored[fifthStatBlockRecordToHitKey], 1e-9)
	})

	t.Run("Happy path: a missing save DC leaf reads 0 and the stored Record gains only the derived value", func(t *testing.T) {
		record := map[string]any{fieldNameName: "Bite"}
		calculation, err := dag.CalculateSave(withActionRecord(seed, record), map[string]any{
			"identity.challengeRating": 5.0,
		})
		require.NoError(t, err)
		stored := calculation.Merged[fifthStatBlockActionsSection].(map[string]any)[fifthTestRecordID].(map[string]any)
		assert.NotContains(t, stored, fifthSaveFlagKey(abilityStrength))
		assert.NotContains(t, stored, fifthStatBlockSaveMiscKey)
		assert.InDelta(t, 0.0, stored[fifthStatBlockSaveDCKey], 1e-9)
		assert.InDelta(t, 0.0, stored[fifthStatBlockRecordToHitKey], 1e-9)
	})
}

func TestRecordEngineEnv_ExclusiveGroupSeedsOnlyWithoutAPresentMember(t *testing.T) {
	choice := func(def float64) FieldNode {
		return FieldNode{Schema: &FieldSchema{
			Type: fieldTypeNumber, IsEditable: true, Default: def, ExclusiveGroup: "pick",
		}}
	}
	list := ListSchema{Shape: FieldGroup{
		"first":  choice(1),
		"second": choice(0),
	}}
	d := &DAG{}

	tests := []struct {
		name   string
		record map[string]any
		want   map[string]any
	}{
		{
			name:   "Edge: no member present takes the seed of the default-1 member",
			record: map[string]any{},
			want:   map[string]any{"record_first": 1.0, "record_second": 0.0},
		},
		{
			name:   "Edge: a missing default-1 member is 0 when another member is active",
			record: map[string]any{"second": 1.0},
			want:   map[string]any{"record_first": 0.0, "record_second": 1.0},
		},
		{
			name:   "Edge: an explicit 0 member counts as present and keeps the missing member at 0",
			record: map[string]any{"second": 0.0},
			want:   map[string]any{"record_first": 0.0, "record_second": 0.0},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := make(map[string]any, len(tc.record))
			for key, value := range tc.record {
				before[key] = value
			}
			env := d.recordEngineEnv(map[string]any{}, list, tc.record)
			for key, want := range tc.want {
				assert.Equal(t, want, env[key], key)
			}
			assert.Equal(t, before, tc.record, "the stored Record is not written")
		})
	}
}

func withActionRecord(seed map[string]any, record map[string]any) map[string]any {
	copied := make(map[string]any, len(seed))
	for key, value := range seed {
		copied[key] = value
	}
	copied[fifthStatBlockActionsSection] = map[string]any{fifthTestRecordID: record}
	return copied
}

func TestFifthCharacter_ResetOnRecordMissingALeaf(t *testing.T) {
	tmpl := fifthTemplateByID(t, fifthCharacterID)
	dag := fifthCharacterResetDAG(t)
	data := fifthSheet(t, tmpl, fifthSpentCharacterUpdates())
	resources := data["resources"].(map[string]any)["list"].(map[string]any)
	delete(resources[validRecordID].(map[string]any), "used")

	t.Run("Edge: a long rest on a Record without used reads it as 0 and restores it", func(t *testing.T) {
		calculation, err := dag.CalculateReset(fifthLongRestActionID, data)
		require.NoError(t, err)
		assert.InDelta(t, 0.0, fifthValue(t, calculation.Merged, "resources.list."+validRecordID+".used"), 1e-9)
	})
}
