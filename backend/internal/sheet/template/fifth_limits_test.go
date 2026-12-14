package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/engine"
)

func fifthLimitsDAG(t *testing.T, id string) (*Template, *DAG) {
	t.Helper()
	tmpl := fifthTemplateByID(t, id)
	dag, err := BuildDAG(tmpl.ID, tmpl.Fields, engine.NewFormulaEngine())
	require.NoError(t, err)
	return &tmpl, dag
}

func asOutOfRange(t *testing.T, err error) *ValueOutOfRangeError {
	t.Helper()
	require.Error(t, err)
	var rangeErr *ValueOutOfRangeError
	require.ErrorAs(t, err, &rangeErr)
	return rangeErr
}

func requireOutOfRange(t *testing.T, err error, key string) {
	t.Helper()
	assert.Equal(t, key, asOutOfRange(t, err).Key)
}

func TestFifthCharacterNumericLimits(t *testing.T) {
	_, dag := fifthLimitsDAG(t, fifthCharacterID)

	t.Run("Happy path: attributes at the declared bounds 1 and 30 are accepted", func(t *testing.T) {
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"abilities.strength.score": 1.0}))
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"abilities.strength.score": 30.0}))
	})

	t.Run("Error: attributes outside 1 to 30 are refused with the declared bounds", func(t *testing.T) {
		for _, value := range []float64{0, 31, 999, -5} {
			rangeErr := asOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"abilities.strength.score": value}))
			assert.Equal(t, "abilities.strength.score", rangeErr.Key)
			require.NotNil(t, rangeErr.Min)
			require.NotNil(t, rangeErr.Max)
			assert.InDelta(t, 1.0, *rangeErr.Min, 0)
			assert.InDelta(t, 30.0, *rangeErr.Max, 0)
		}
	})

	t.Run("Edge: level 1 and 20 are accepted, 0, 21 and 100000000 are refused", func(t *testing.T) {
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"identity.level": 1.0}))
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"identity.level": 20.0}))
		for _, value := range []float64{0, 21, 100000000} {
			requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"identity.level": value}), "identity.level")
		}
	})

	t.Run("Error: experience below zero is refused, zero is accepted", func(t *testing.T) {
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"status.xp": 0.0}))
		rangeErr := asOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"status.xp": -1.0}))
		assert.Equal(t, "status.xp", rangeErr.Key)
		require.NotNil(t, rangeErr.Min)
		assert.InDelta(t, 0.0, *rangeErr.Min, 0)
	})

	t.Run("Error: gold below zero is refused, zero is accepted", func(t *testing.T) {
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"coins.gp": 0.0}))
		rangeErr := asOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"coins.gp": -10.0}))
		assert.Equal(t, "coins.gp", rangeErr.Key)
		assert.Nil(t, rangeErr.Max)
	})

	t.Run("Error: hit dice spent below zero is refused", func(t *testing.T) {
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"hitDice.primary.spent": 0.0}))
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"hitDice.primary.spent": -1.0}), "hitDice.primary.spent")
	})

	t.Run("Edge: a field the template does not bound at zero still accepts a negative value", func(t *testing.T) {
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"armor.misc": -5.0}))
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"combat.initiative.misc": -2.0}))
	})
}

func recordRangeErr(dag *DAG, listPath, recordID, field string, value any) error {
	return dag.ValidateRecordNumberRanges([]RecordUpdate{{ListPath: listPath, RecordID: recordID, Fields: map[string]any{field: value}}})
}

func TestFifthCharacterRecordLimits(t *testing.T) {
	tmpl, dag := fifthLimitsDAG(t, fifthCharacterID)
	inventory := tmpl.Fields["inventory"].Children["items"].List
	require.NotNil(t, inventory)

	t.Run("Happy path: an inventory quantity of 0 is accepted", func(t *testing.T) {
		require.NoError(t, recordRangeErr(dag, "inventory.items", "r00000000000000000000000000000001", "quantity", 0.0))
	})

	t.Run("Error: an inventory quantity below zero is refused", func(t *testing.T) {
		err := recordRangeErr(dag, "inventory.items", "r00000000000000000000000000000001", "quantity", -1.0)
		requireOutOfRange(t, err, "inventory.items.r00000000000000000000000000000001.quantity")
	})

	t.Run("Edge: an inventory weight below zero is still accepted", func(t *testing.T) {
		require.NoError(t, recordRangeErr(dag, "inventory.items", "r00000000000000000000000000000001", "weight", -2.0))
	})
}

func TestFifthStatBlockNumericLimits(t *testing.T) {
	tmpl, dag := fifthLimitsDAG(t, fifthStatBlockID)

	t.Run("Error: a hit point die count outside 1 to 20 is refused", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"hitPoints.count": 0.0}), "hitPoints.count")
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"hitPoints.count": 20.0}))
	})

	t.Run("Error: a resource maximum below zero is refused, zero is accepted", func(t *testing.T) {
		resources := tmpl.Fields["resources"].List
		require.NotNil(t, resources)
		require.NoError(t, recordRangeErr(dag, "resources", "r00000000000000000000000000000002", "max", 0.0))
		err := recordRangeErr(dag, "resources", "r00000000000000000000000000000002", "max", -1.0)
		requireOutOfRange(t, err, "resources.r00000000000000000000000000000002.max")
	})
}
