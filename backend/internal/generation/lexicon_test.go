package generation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadSelection(t *testing.T) {
	tests := []struct {
		name       string
		concept    string
		class      string
		species    string
		background string
		level      int
		subclass   string
		themes     []string
	}{
		{
			name:    "Happy path: a guardian is a ranger and an elf",
			concept: "Uma guardiã élfica das florestas",
			class:   "Ranger", species: "Elf", level: 1, themes: []string{"nature"},
		},
		{
			name:    "Happy path: a wise woman is a sage",
			concept: "Uma sábia humana que estuda magia",
			species: "Human", background: "Sage", level: 1, themes: []string{"arcane"},
		},
		{
			name:    "Happy path: a child of a human is human",
			concept: "Um filho de um humano que odeia magia",
			species: "Human", level: 1,
		},
		{
			name:    "Happy path: the accented dwarf word is read",
			concept: "Ana, uma anã guerreira de nível 5",
			class:   "Fighter", species: "Dwarf", level: 5, subclass: "Champion", themes: []string{"martial"},
		},
		{
			name:    "Edge: Ana as a name is not the dwarf word",
			concept: "Ana",
			level:   1,
		},
		{
			name:    "Happy path: a level 3 wizard gets its subclass",
			concept: "Um mago anão de nível 3",
			class:   "Wizard", species: "Dwarf", level: 3, subclass: "Evoker",
		},
		{
			name:    "Happy path: a second-level cleric has no subclass",
			concept: "Uma clériga de nível 2",
			class:   "Cleric", level: 2,
		},
		{
			name:    "Happy path: negation removes the second class",
			concept: "Um ladino que não é um bruxo",
			class:   "Rogue", level: 1,
		},
		{
			name:    "Happy path: negation removes the theme",
			concept: "Um guerreiro que odeia fogo",
			class:   "Fighter", level: 1, themes: []string{"martial"},
		},
		{
			name:    "Happy path: an explicit subclass is kept",
			concept: "Uma feiticeira dracônica de nível 4",
			class:   "Sorcerer", level: 4, subclass: "Draconic Sorcery", themes: []string{"arcane"},
		},
		{
			name:    "Happy path: an animal word is nature",
			concept: "Um bardo que se transforma em urso",
			class:   "Bard", level: 1, themes: []string{"nature"},
		},
		{
			name:    "Happy path: English level and elf ranger",
			concept: "A level 6 elven ranger who hunts in the woods",
			class:   "Ranger", species: "Elf", level: 6, subclass: "Hunter", themes: []string{"nature"},
		},
		{
			name:    "Happy path: English human sage",
			concept: "A human sage who studies the arcane",
			species: "Human", background: "Sage", level: 1, themes: []string{"arcane"},
		},
		{
			name:    "Happy path: English dwarf cleric of the light",
			concept: "A dwarf cleric of the light",
			class:   "Cleric", species: "Dwarf", level: 1, themes: []string{"holy"},
		},
		{
			name:    "Happy path: shadowy is a shadow theme",
			concept: "A halfling rogue with a shadowy past",
			class:   "Rogue", species: "Halfling", level: 1, themes: []string{"shadow"},
		},
		{
			name:    "Happy path: level 20 keeps the subclass",
			concept: "A goliath barbarian level 20",
			class:   "Barbarian", species: "Goliath", level: 20, subclass: "Path of the Berserker",
		},
		{
			name:    "Happy path: a druid guardian of the grove",
			concept: "Um druida guardião do bosque de nível 7",
			class:   "Druid", level: 7, subclass: "Circle of the Land", themes: []string{"nature"},
		},
		{
			name:    "Edge: level 25 is clamped",
			concept: "Um guerreiro de nível 25",
			class:   "Fighter", level: 20, subclass: "Champion", themes: []string{"martial"},
		},
		{
			name:    "Edge: no class or species defers to the model",
			concept: "Uma pessoa comum sem classe",
			level:   1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			selection := ReadSelection(test.concept, 7)
			assert.Equal(t, test.class, selection.Class)
			assert.Equal(t, test.species, selection.Species)
			if test.background != "" {
				assert.Equal(t, test.background, selection.Background)
			}
			assert.Equal(t, test.level, selection.Level)
			assert.Equal(t, test.subclass, selection.Subclass)
			assert.Equal(t, test.themes, selection.Themes)
			assert.NotEmpty(t, selection.Background)
			assert.Contains(t, []string{"concept", "hint", "model"}, selection.ClassSource)
		})
	}
}

func TestReadSelectionSources(t *testing.T) {
	t.Run("Happy path: explicit class and species", func(t *testing.T) {
		selection := ReadSelection("Uma guardiã élfica das florestas", 7)
		assert.Equal(t, "concept", selection.ClassSource)
		assert.Equal(t, "concept", selection.SpeciesSource)
		assert.Equal(t, "random", selection.BackgroundSource)
		assert.Equal(t, "default", selection.LevelSource)
	})
	t.Run("Happy path: a hint selects the class", func(t *testing.T) {
		selection := ReadSelection("Um selvagem das ilhas do norte", 7)
		assert.Equal(t, "Barbarian", selection.Class)
		assert.Equal(t, "hint", selection.ClassSource)
	})
	t.Run("Happy path: the same seed gives the same random background", func(t *testing.T) {
		first := ReadSelection("Uma pessoa comum", 42)
		second := ReadSelection("Uma pessoa comum", 42)
		assert.Equal(t, first.Background, second.Background)
		assert.Equal(t, first.Subclass, second.Subclass)
	})
}

func TestSelectionPrompt(t *testing.T) {
	selection := Selection{
		Class: "Ranger", Subclass: "Hunter", Species: "Elf", Background: "Sage",
		Level: 6, Themes: []string{"nature", "martial"},
	}
	prompt := UserPromptWithSelection(plan.KindCharacter, "A scout", nil, selection)
	assert.Contains(t, prompt, "The code resolved these values from the concept; use them exactly:")
	assert.Contains(t, prompt, "- Class: Ranger")
	assert.Contains(t, prompt, "- Subclass: Hunter")
	assert.Contains(t, prompt, "- Species: Elf")
	assert.Contains(t, prompt, "- Background: Sage")
	assert.Contains(t, prompt, "- Level: 6")
	assert.Contains(t, prompt, "- Themes: nature, martial")
	assert.Equal(t, prompt, UserPromptWithSelection(plan.KindCharacter, "A scout", nil, selection))
	assert.NotContains(t, UserPrompt(plan.KindCharacter, "A scout", nil), "The code resolved")
}

func TestApplySelection(t *testing.T) {
	t.Run("Happy path: identity fields are overridden", func(t *testing.T) {
		values := map[string]any{"identity": map[string]any{
			"class": "Wizard", "subclass": "Evoker", "species": "Human", "background": "Acolyte", "level": 1,
		}}
		applySelection(values, Selection{Class: "Ranger", Subclass: "Hunter", Species: "Elf", Background: "Sage", Level: 6})
		identity := values["identity"].(map[string]any)
		assert.Equal(t, "Ranger", identity["class"])
		assert.Equal(t, "Hunter", identity["subclass"])
		assert.Equal(t, "Elf", identity["species"])
		assert.Equal(t, "Sage", identity["background"])
		assert.Equal(t, json.Number("6"), identity["level"])
	})
	t.Run("Happy path: a low level clears the subclass", func(t *testing.T) {
		values := map[string]any{"identity": map[string]any{"subclass": "Evoker", "level": 1}}
		applySelection(values, Selection{Class: "Wizard", Level: 1})
		assert.Empty(t, values["identity"].(map[string]any)["subclass"])
	})
	t.Run("Edge: a template without identity is unchanged", func(t *testing.T) {
		values := map[string]any{"name": "Probe"}
		applySelection(values, Selection{Class: "Ranger", Level: 3})
		assert.Equal(t, map[string]any{"name": "Probe"}, values)
	})
}

func TestLexiconReviewSample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("review", "lexicon.txt"))
	require.NoError(t, err)
	text := string(raw)
	for _, phrase := range []string{
		"Uma guardiã élfica das florestas",
		"Uma sábia humana que estuda magia",
		"Um filho de um humano que odeia magia",
		"Ana, uma anã guerreira de nível 5",
		"Ana",
		"A level 6 elven ranger who hunts in the woods",
	} {
		assert.Contains(t, text, phrase)
	}
}
