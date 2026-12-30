package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/sheet/catalog"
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
		require.NotNil(t, rangeErr.Max)
		assert.InDelta(t, 1000000.0, *rangeErr.Max, 0)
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

	t.Run("Edge: an inventory weight of 0 and a fractional weight are accepted", func(t *testing.T) {
		require.NoError(t, recordRangeErr(dag, "inventory.items", "r00000000000000000000000000000001", "weight", 0.0))
		require.NoError(t, recordRangeErr(dag, "inventory.items", "r00000000000000000000000000000001", "weight", 0.5))
	})

	t.Run("Error: an inventory weight below zero or above 1000 is refused", func(t *testing.T) {
		const recordID = "r00000000000000000000000000000001"
		for _, value := range []float64{-1, 1001} {
			requireOutOfRange(t, recordRangeErr(dag, "inventory.items", recordID, "weight", value), "inventory.items."+recordID+".weight")
		}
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

func requireNotWhole(t *testing.T, err error, key string) {
	t.Helper()
	require.Error(t, err)
	var notWhole *ValueNotWholeError
	require.ErrorAs(t, err, &notWhole)
	assert.Equal(t, key, notWhole.Key)
}

func requireNotAllowed(t *testing.T, err error, key string) {
	t.Helper()
	require.Error(t, err)
	var notAllowed *ValueNotAllowedError
	require.ErrorAs(t, err, &notAllowed)
	assert.Equal(t, key, notAllowed.Key)
	assert.Equal(t, []float64{6, 8, 10, 12}, notAllowed.Allowed)
}

func TestFifthCharacterWholeAndAllowedLimits(t *testing.T) {
	_, dag := fifthLimitsDAG(t, fifthCharacterID)

	t.Run("Happy path: the five hit die sizes 4, 6, 8, 10 and 12 are accepted", func(t *testing.T) {
		for _, size := range []float64{6, 8, 10, 12} {
			require.NoError(t, dag.ValidateNumberRanges(map[string]any{"hitDice.primary.size": size}))
		}
	})

	t.Run("Error: a hit die size of 7 is refused, 13 is outside the bounds", func(t *testing.T) {
		requireNotAllowed(t, dag.ValidateNumberRanges(map[string]any{"hitDice.primary.size": 7.0}), "hitDice.primary.size")
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"hitDice.primary.size": 13.0}), "hitDice.primary.size")
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"hitDice.primary.size": 4.0}), "hitDice.primary.size")
	})

	t.Run("Error: a fractional level is refused, a whole level is accepted", func(t *testing.T) {
		requireNotWhole(t, dag.ValidateNumberRanges(map[string]any{"identity.level": 1.5}), "identity.level")
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"identity.level": 5.0}))
	})

	t.Run("Edge: current and temporary hit points at 0 and 1000 are accepted", func(t *testing.T) {
		for _, key := range []string{"combat.hp.current", "combat.hp.temp"} {
			require.NoError(t, dag.ValidateNumberRanges(map[string]any{key: 0.0}))
			require.NoError(t, dag.ValidateNumberRanges(map[string]any{key: 1000.0}))
		}
	})

	t.Run("Error: current and temporary hit points above 1000 are refused", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"combat.hp.current": 999999999999.0}), "combat.hp.current")
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"combat.hp.temp": 1001.0}), "combat.hp.temp")
	})

	t.Run("Error: a fractional amount of temporary hit points is refused", func(t *testing.T) {
		requireNotWhole(t, dag.ValidateNumberRanges(map[string]any{"combat.hp.temp": 2.5}), "combat.hp.temp")
	})

	t.Run("Error: hit point misc outside -100 to 500 is refused", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"combat.hp.misc": 501.0}), "combat.hp.misc")
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"combat.hp.misc": -100.0}))
	})

	t.Run("Error: a spell slot total above 4 is refused, 4 is accepted", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"spellcasting.slot1.total": 5.0}), "spellcasting.slot1.total")
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"spellcasting.slot1.total": 4.0}))
	})

	t.Run("Error: a pact magic slot level above 5 is refused", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"spellcasting.pact.level": 6.0}), "spellcasting.pact.level")
	})

	t.Run("Error: a choice other than 0 or 1 is refused", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"passive.choiceNone": 2.0}), "passive.choiceNone")
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"passive.choiceNone": 1.0}))
	})

	t.Run("Error: a hit dice extra count above 20 is refused", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"hitDice.d8.extra": 21.0}), "hitDice.d8.extra")
	})

	t.Run("Error: a spell level above 9 and an attack misc above 20 are refused", func(t *testing.T) {
		const recordID = "r00000000000000000000000000000001"
		requireOutOfRange(t, recordRangeErr(dag, "spells.list", recordID, "level", 10.0), "spells.list."+recordID+".level")
		requireOutOfRange(t, recordRangeErr(dag, "attacks.list", recordID, "misc", 21.0), "attacks.list."+recordID+".misc")
	})

	t.Run("Error: a resource maximum or use above 100 is refused", func(t *testing.T) {
		const recordID = "r00000000000000000000000000000001"
		requireOutOfRange(t, recordRangeErr(dag, "resources.list", recordID, "max", 101.0), "resources.list."+recordID+".max")
		requireOutOfRange(t, recordRangeErr(dag, "resources.list", recordID, "used", 101.0), "resources.list."+recordID+".used")
	})

	t.Run("Edge: every class resource of the catalog fits at every level", func(t *testing.T) {
		const recordID = "r00000000000000000000000000000001"
		scores := map[string]int{"strength": 30, "dexterity": 30, "constitution": 30, "intelligence": 30, "wisdom": 30, "charisma": 30}
		for _, class := range catalog.MustLoad().Classes {
			for level := 1; level <= 20; level++ {
				for _, resource := range catalog.CharacterResources(class, catalog.Species{}, scores, level) {
					for _, field := range []string{"max", "used"} {
						require.NoError(t, recordRangeErr(dag, "resources.list", recordID, field, float64(resource.Max)),
							"%s %d %s", class.Name, level, resource.Name)
					}
				}
			}
		}
	})
}

func TestFifthStatBlockWholeAndBoundLimits(t *testing.T) {
	_, dag := fifthLimitsDAG(t, fifthStatBlockID)

	t.Run("Edge: stat block hit points at 0 and 1000 are accepted", func(t *testing.T) {
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"hitPoints.current": 0.0}))
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"hitPoints.temp": 1000.0}))
	})

	t.Run("Error: stat block hit points above 1000 are refused", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"hitPoints.current": 1001.0}), "hitPoints.current")
	})

	t.Run("Error: an initiative modifier outside -20 to 20 is refused", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"initiative.modifier": 21.0}), "initiative.modifier")
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"initiative.modifier": -21.0}), "initiative.modifier")
	})

	t.Run("Error: a choice other than 0 or 1 is refused", func(t *testing.T) {
		requireOutOfRange(t, dag.ValidateNumberRanges(map[string]any{"armor.choiceLight": 2.0}), "armor.choiceLight")
	})
}

func TestFifthCharacterIntegerFieldsRefuseFractions(t *testing.T) {
	_, dag := fifthLimitsDAG(t, fifthCharacterID)

	t.Run("Error: an attribute of 1.5 is refused as not a whole number", func(t *testing.T) {
		requireNotWhole(t, dag.ValidateNumberRanges(map[string]any{"abilities.strength.score": 1.5}), "abilities.strength.score")
	})

	t.Run("Error: a level of 1.5 is refused as not a whole number", func(t *testing.T) {
		requireNotWhole(t, dag.ValidateNumberRanges(map[string]any{"identity.level": 1.5}), "identity.level")
	})

	t.Run("Error: a fractional skill rank, save misc and speed are refused", func(t *testing.T) {
		requireNotWhole(t, dag.ValidateNumberRanges(map[string]any{"skills.arcana.rank": 0.5}), "skills.arcana.rank")
		requireNotWhole(t, dag.ValidateNumberRanges(map[string]any{"saves.wisdom.misc": 2.5}), "saves.wisdom.misc")
		requireNotWhole(t, dag.ValidateNumberRanges(map[string]any{"combat.speed.base": 32.5}), "combat.speed.base")
	})

	t.Run("Edge: a whole attribute of 15 is accepted", func(t *testing.T) {
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"abilities.strength.score": 15.0}))
	})
}

func TestFifthStatBlockChallengeRatingKeepsFractions(t *testing.T) {
	_, dag := fifthLimitsDAG(t, fifthStatBlockID)

	t.Run("Happy path: a fractional challenge rating of 1/2 (0.5) is accepted", func(t *testing.T) {
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"identity.challengeRating": 0.5}))
		require.NoError(t, dag.ValidateNumberRanges(map[string]any{"identity.challengeRating": 0.125}))
	})

	t.Run("Error: a fractional attribute on the stat block is refused as not a whole number", func(t *testing.T) {
		requireNotWhole(t, dag.ValidateNumberRanges(map[string]any{"abilities.dexterity.score": 1.5}), "abilities.dexterity.score")
	})
}
