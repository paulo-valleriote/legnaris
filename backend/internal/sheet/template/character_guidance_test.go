package template

import (
	"testing"

	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterGuidance(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Template)
		want    []string
		notWant []string
	}{
		{
			name:    "Happy path: the subclass level drives the subclass rule",
			mutate:  func(tmpl *Template) { tmpl.ClassSubclass.SubclassLevel = 4 },
			want:    []string{"Below level 4, leave identity.subclass empty", "at level 4 or higher"},
			notWant: []string{"Below level 3"},
		},
		{
			name:   "Happy path: the save count drives the save rule",
			mutate: func(tmpl *Template) { tmpl.SaveProficiencies.Required = 3 },
			want:   []string{"Set exactly three save proficiencies to 1", "the other three to 0"},
		},
		{
			name:   "Happy path: the proficiency rule drives the bands",
			mutate: func(tmpl *Template) { tmpl.ProficiencyBonus.Step = 5 },
			want:   []string{"2 at levels 1-5", "3 at 6-10", "4 at 11-15", "5 at 16-20"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmpl := cloneTemplate(fifthCharacterTemplate)
			tc.mutate(&tmpl)
			guidance, err := tmpl.CharacterGuidance(defaultGameSystems)
			require.NoError(t, err)
			for _, want := range tc.want {
				assert.Contains(t, guidance, want)
			}
			for _, notWant := range tc.notWant {
				assert.NotContains(t, guidance, notWant)
			}
		})
	}
}

func TestCharacterGuidance_ClassSaves(t *testing.T) {
	system, ok := defaultGameSystems.Fetch(GameSystemFifth)
	require.True(t, ok)
	system.ClassSaves["Cleric"] = []string{abilityWisdom, abilityConstitution}
	systems, err := BuildGameSystems([]GameSystem{system})
	require.NoError(t, err)

	guidance, err := fifthCharacterTemplate.CharacterGuidance(systems)
	require.NoError(t, err)
	assert.Contains(t, guidance, "Cleric Wisdom and Constitution")
	assert.NotContains(t, guidance, "Cleric Wisdom and Charisma")
}

func TestCharacterGuidance_NewTemplateReusesRules(t *testing.T) {
	tmpl := cloneTemplate(fifthCharacterTemplate)
	tmpl.ID = "fifth_character_v2"

	guidance, err := tmpl.CharacterGuidance(defaultGameSystems)
	require.NoError(t, err)
	assert.Equal(t, fifthCharacterTemplate.GuidanceFor(plan.KindCharacter), guidance)
}

func TestCharacterGuidance_Errors(t *testing.T) {
	t.Run("Error: a template without the class rule is refused", func(t *testing.T) {
		tmpl := cloneTemplate(fifthCharacterTemplate)
		tmpl.ClassSubclass = nil
		_, err := tmpl.CharacterGuidance(defaultGameSystems)
		require.ErrorIs(t, err, ErrCharacterGuidanceInvalid)
	})
	t.Run("Error: a template without the save rule is refused", func(t *testing.T) {
		tmpl := cloneTemplate(fifthCharacterTemplate)
		tmpl.SaveProficiencies = nil
		_, err := tmpl.CharacterGuidance(defaultGameSystems)
		require.ErrorIs(t, err, ErrCharacterGuidanceInvalid)
	})
	t.Run("Error: a template without the proficiency rule is refused", func(t *testing.T) {
		tmpl := cloneTemplate(fifthCharacterTemplate)
		tmpl.ProficiencyBonus = nil
		_, err := tmpl.CharacterGuidance(defaultGameSystems)
		require.ErrorIs(t, err, ErrCharacterGuidanceInvalid)
	})
	t.Run("Error: an unknown game system is refused", func(t *testing.T) {
		tmpl := cloneTemplate(fifthCharacterTemplate)
		tmpl.GameSystemID = "unknown"
		_, err := tmpl.CharacterGuidance(defaultGameSystems)
		require.ErrorIs(t, err, ErrCharacterGuidanceInvalid)
	})
}
