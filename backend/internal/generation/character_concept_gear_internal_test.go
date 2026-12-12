package generation

import (
	"testing"

	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterAffordableArmorChoosesWithinStrengthAndGold(t *testing.T) {
	fighter := conceptGearTestClass(t, "Fighter")

	t.Run("Happy path: strength 13 and 75 GP buy the chain mail", func(t *testing.T) {
		armor, ok := characterAffordableArmor(fighter, 13, 7500)
		require.True(t, ok)
		assert.Equal(t, "Chain Mail", armor.Name)
	})

	t.Run("Edge: strength 12 skips the chain mail and takes the best armor it can wear", func(t *testing.T) {
		armor, ok := characterAffordableArmor(fighter, 12, 7500)
		require.True(t, ok)
		assert.Equal(t, "Ring Mail", armor.Name)
	})

	t.Run("Edge: a purse too small for any armor buys none", func(t *testing.T) {
		_, ok := characterAffordableArmor(fighter, 13, 100)
		assert.False(t, ok)
	})
}

func conceptGearTestClass(t *testing.T, name string) catalog.Class {
	t.Helper()
	for _, class := range catalog.MustLoad().Classes {
		if class.Name == name {
			return class
		}
	}
	require.FailNow(t, "class not found", name)
	return catalog.Class{}
}
