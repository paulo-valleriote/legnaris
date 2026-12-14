//go:build !race

package generation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterSpellChoicesFitEveryClassLevelAndTheme(t *testing.T) {
	themes := [][]string{nil, {"fire"}, {"holy"}, {"shadow"}, {"arcane"}, {"common"}}
	for _, class := range catalog.MustLoad().Classes {
		for level := 1; level <= 20; level++ {
			for _, theme := range themes {
				selection := Selection{Class: class.Name, Species: "Human", Background: "Acolyte", Level: level, Themes: theme, Seed: 7}
				options := characterBuildOptionsFor(selection, class)
				subclass := characterSubclass(selection, class, level)
				blocked := characterFixedSpellChoices(options.species, subclass, level)
				checkSpellChoiceFit(t, options.cantrips, options.cantripCount, characterLegalCantrips, class, level, theme, blocked)
				checkSpellChoiceFit(t, options.prepared, options.preparedCount, characterLegalPrepared, class, level, theme, blocked)
			}
		}
	}
}

func checkSpellChoiceFit(t *testing.T, actual []string, required int, legal func(catalog.Class, int) ([]string, int), class catalog.Class, level int, themes []string, blocked map[string]bool) {
	t.Helper()
	if required == 0 {
		assert.Empty(t, actual)
		return
	}
	assert.GreaterOrEqual(t, len(actual), required)
	seen := map[string]bool{}
	for _, name := range actual {
		require.False(t, seen[name], "duplicate spell %s", name)
		seen[name] = true
	}
	full, _ := legal(class, level)
	themeSet := map[string]bool{}
	for _, theme := range themes {
		if theme != "" && theme != "common" {
			themeSet[theme] = true
		}
	}
	for _, name := range full {
		if blocked[name] {
			continue
		}
		spell, ok := characterSpellByName(name)
		require.True(t, ok, name)
		if characterSpellMatchesTheme(spell, themeSet) {
			assert.True(t, seen[name], "theme match %s is missing", name)
		}
	}
	corrected, _ := characterCorrectList([]string{"invalid-choice"}, actual, required)
	assert.Len(t, corrected, required)
}

func TestCharacterSpellChoicesAreStableForTheSameSeed(t *testing.T) {
	selection := Selection{Class: "Wizard", Species: "Human", Background: "Sage", Level: 10, Subclass: "Evoker", Seed: 7}
	class, _ := findClass(catalog.MustLoad().Classes, selection.Class)
	first := characterBuildOptionsFor(selection, class)
	second := characterBuildOptionsFor(selection, class)
	assert.Equal(t, first.cantrips, second.cantrips)
	assert.Equal(t, first.prepared, second.prepared)

	selection.Seed = 8
	other := characterBuildOptionsFor(selection, class)
	assert.NotEqual(t, first.prepared, other.prepared)
}

func TestCharacterSpellChoicesSchemaPromptAndCorrectionShareTheCrop(t *testing.T) {
	selection := Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 5, Subclass: "Life Domain", Themes: []string{"holy"}, Seed: 7}
	class, _ := findClass(catalog.MustLoad().Classes, selection.Class)
	options := characterBuildOptionsFor(selection, class)

	raw, err := CharacterBuildSchema(selection)
	require.NoError(t, err)
	var schema map[string]any
	require.NoError(t, json.Unmarshal(raw, &schema))
	branch := schema["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	properties := branch["properties"].(map[string]any)
	assert.Equal(t, options.cantrips, enumStrings(properties["cantrips"].(map[string]any)["items"].(map[string]any)))
	assert.Equal(t, options.prepared, enumStrings(properties["preparedSpells"].(map[string]any)["items"].(map[string]any)))
	prompt := CharacterBuildPrompt(selection)
	assert.Contains(t, prompt, strings.Join(options.prepared, ", "))

	build := CharacterBuild{Class: "Cleric", Cantrips: []string{"Fireball"}, PreparedSpells: []string{"Fireball"}}
	order := CharacterOrder{Name: "Dara", Species: "Dwarf", Order: []string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"}, Build: &build}
	values, violations, err := BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Positive(t, violations)
	for _, raw := range values["spells"].(map[string]any)["list"].([]any) {
		assert.NotEqual(t, "Fireball", raw.(map[string]any)["name"])
	}
}

func enumStrings(value map[string]any) []string {
	raw := value["enum"].([]any)
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		out = append(out, item.(string))
	}
	return out
}

func TestCharacterSpellChoiceSamplesReview(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("review", "spell_choice_samples.txt"))
	require.NoError(t, err)
	text := string(raw)
	for _, value := range []string{"LGN-594", "Seed 7", "no theme", "Themes: holy", "Themes: fire, lightning", "Schema bytes", "Prompt bytes", "Total options"} {
		assert.Contains(t, text, value)
	}
}

func TestCharacterSpellChoicesCorrectionDoesNotDuplicateGrants(t *testing.T) {
	cases := []struct {
		name      string
		selection Selection
		build     CharacterBuild
	}{
		{
			name:      "Happy path: Magic Initiate spell is not prepared twice",
			selection: Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 5, Subclass: "Life Domain", Themes: []string{"holy"}, Seed: 7},
			build:     CharacterBuild{Class: "Cleric", MagicInitiateSpell: "Detect Evil and Good", PreparedSpells: []string{"Detect Evil and Good"}},
		},
		{
			name:      "Happy path: lineage spell is not prepared twice",
			selection: Selection{Class: "Wizard", Species: "Elf", Background: "Sage", Level: 5, Subclass: "Evoker", Seed: 7},
			build:     CharacterBuild{Class: "Wizard", ElvenLineage: "High Elf", PreparedSpells: []string{"Detect Magic"}},
		},
		{
			name:      "Happy path: terrain spell is not prepared twice",
			selection: Selection{Class: "Druid", Species: "Human", Background: "Sage", Level: 5, Subclass: "Circle of the Land", Seed: 7},
			build:     CharacterBuild{Class: "Druid", CircleTerrain: "polar", PreparedSpells: []string{"Fog Cloud"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			order := CharacterOrder{Name: "Probe", Species: tc.selection.Species, Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &tc.build}
			values, violations, err := buildCharacterWithChoices(tc.selection, order, true)
			require.NoError(t, err)
			assert.Positive(t, violations)
			seen := map[string]bool{}
			for _, raw := range values["spells"].(map[string]any)["list"].([]any) {
				name := raw.(map[string]any)["name"].(string)
				require.False(t, seen[name], "duplicate spell %s", name)
				seen[name] = true
			}
		})
	}
}

func TestCharacterSpellChoicesPoolOnlyRemovesFixedGrants(t *testing.T) {
	backgrounds := catalog.MustLoadBackgrounds().Backgrounds
	for _, class := range catalog.MustLoad().Classes {
		for level := 1; level <= 20; level++ {
			for _, background := range backgrounds {
				selection := Selection{Class: class.Name, Species: "Human", Background: background.Name, Level: level, Seed: 7}
				options := characterBuildOptionsForMode(selection, class, false)
				subclass := characterSubclass(selection, class, level)
				blocked := characterFixedSpellChoices(options.species, subclass, level)
				fullCantrips, _ := characterLegalCantrips(class, level)
				fullPrepared, _ := characterLegalPrepared(class, level)
				assert.ElementsMatch(t, characterSpellsWithout(fullCantrips, blocked), options.cantrips, class.Name+"/"+background.Name+"/"+itoa(level))
				assert.ElementsMatch(t, characterSpellsWithout(fullPrepared, blocked), options.prepared, class.Name+"/"+background.Name+"/"+itoa(level))
			}
		}
	}
}

func TestCharacterSpellCropSeed(t *testing.T) {
	t.Run("Happy path: the same seed reproduces the crop", func(t *testing.T) {
		options := []string{"Acid Splash", "Chill Touch", "Dancing Lights", "Fire Bolt", "Light", "Mage Hand", "Minor Illusion", "Poison Spray", "Prestidigitation", "Ray of Frost", "Shocking Grasp", "True Strike"}
		first := characterFilterSpellChoices(options, nil, 11, 3, nil)
		again := characterFilterSpellChoices(options, nil, 11, 3, nil)
		assert.Equal(t, first, again)
	})
	t.Run("Happy path: a different seed varies the crop", func(t *testing.T) {
		options := []string{"Acid Splash", "Chill Touch", "Dancing Lights", "Fire Bolt", "Light", "Mage Hand", "Minor Illusion", "Poison Spray", "Prestidigitation", "Ray of Frost", "Shocking Grasp", "True Strike"}
		first := characterFilterSpellChoices(options, nil, 11, 3, nil)
		second := characterFilterSpellChoices(options, nil, 12, 3, nil)
		assert.NotEqual(t, first, second)
	})
}
