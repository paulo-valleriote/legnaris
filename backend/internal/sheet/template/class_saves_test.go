package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func classSavesSystem() GameSystem {
	system := gameSystemFixture(GameSystemFifth)
	system.AllowedNames = GameSystemNames{Classes: []string{"Barbarian", "Bard"}}
	system.ClassSaves = map[string][]string{
		"Barbarian": {abilityStrength, abilityConstitution},
		"Bard":      {abilityDexterity, abilityCharisma},
	}
	return system
}

func buildClassSavesSystem(t *testing.T, system GameSystem) error {
	t.Helper()
	_, err := BuildGameSystems([]GameSystem{system})
	return err
}

func TestBuildGameSystems_ClassSaves(t *testing.T) {
	t.Run("Happy path: every class with a pair of distinct abilities is valid", func(t *testing.T) {
		require.NoError(t, buildClassSavesSystem(t, classSavesSystem()))
	})
	t.Run("Happy path: a system without class saves is valid", func(t *testing.T) {
		require.NoError(t, buildClassSavesSystem(t, gameSystemFixture(GameSystemFifth)))
	})
	t.Run("Error: a missing class pair is refused", func(t *testing.T) {
		system := classSavesSystem()
		delete(system.ClassSaves, "Bard")
		require.ErrorIs(t, buildClassSavesSystem(t, system), ErrGameSystemClassSavesInvalid)
	})
	t.Run("Error: three saving throws are refused", func(t *testing.T) {
		system := classSavesSystem()
		system.ClassSaves["Bard"] = []string{abilityDexterity, abilityCharisma, abilityWisdom}
		require.ErrorIs(t, buildClassSavesSystem(t, system), ErrGameSystemClassSavesInvalid)
	})
	t.Run("Error: a repeated ability is refused", func(t *testing.T) {
		system := classSavesSystem()
		system.ClassSaves["Bard"] = []string{abilityDexterity, abilityDexterity}
		require.ErrorIs(t, buildClassSavesSystem(t, system), ErrGameSystemClassSavesInvalid)
	})
	t.Run("Error: an unknown ability is refused", func(t *testing.T) {
		system := classSavesSystem()
		system.ClassSaves["Bard"] = []string{abilityDexterity, "luck"}
		require.ErrorIs(t, buildClassSavesSystem(t, system), ErrGameSystemClassSavesInvalid)
	})
	t.Run("Error: a class outside the class list is refused", func(t *testing.T) {
		system := classSavesSystem()
		system.ClassSaves["Wizard"] = []string{abilityIntelligence, abilityWisdom}
		require.ErrorIs(t, buildClassSavesSystem(t, system), ErrGameSystemClassSavesInvalid)
	})
}

func TestFifthGameSystem_ClassSaves(t *testing.T) {
	system, ok := DefaultGameSystems().Fetch(GameSystemFifth)
	require.True(t, ok)
	assert.Len(t, system.ClassSaves, len(system.AllowedNames.Classes))
	assert.Equal(t, []string{abilityWisdom, abilityCharisma}, system.ClassSaves["Cleric"])
	assert.Equal(t, []string{abilityStrength, abilityConstitution}, system.ClassSaves["Fighter"])
}
