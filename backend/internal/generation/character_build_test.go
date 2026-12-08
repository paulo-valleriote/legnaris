package generation_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"legnaris/backend/internal/generation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterBuildCoverage(t *testing.T) {
	extra := []string{
		"Cantrips", "Prepared spells", "Spellbook contents", "Magic Initiate",
		"Circle of the Land terrain", "Species lineage/ancestry/legacy", "Class skills",
		"Tools", "Languages", "Size", "Ability Score Improvement",
	}
	expected := append(generation.CharacterChoiceNames(), extra...)
	coverage := generation.CharacterBuildCoverage()
	for _, name := range expected {
		entry, ok := coverage[name]
		require.True(t, ok, "choice %q has no C5 coverage", name)
		assert.Contains(t, []string{"resolved", "out_of_scope"}, entry.Status, name)
		assert.NotEmpty(t, entry.Detail, name)
	}
	assert.Len(t, coverage, len(expected))
}

func TestCharacterBuildSchemaAndChoices(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	schema, err := generation.CharacterBuildSchema(selection)
	require.NoError(t, err)
	var object map[string]any
	require.NoError(t, json.Unmarshal(schema, &object))
	properties := object["properties"].(map[string]any)
	assert.Contains(t, properties, "build")
	assert.NotContains(t, properties, "class")
	assert.NotContains(t, properties, "spellcasting")
	build := properties["build"].(map[string]any)
	assert.Contains(t, build, "anyOf")

	order := generation.CharacterOrder{
		Name: "Bran", Species: "Human",
		Order: []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"},
		Build: &generation.CharacterBuild{
			Class: "Fighter", Skills: []string{"acrobatics", "insight"},
			FightingStyle: "Archery", WeaponMastery: []string{"Flail", "Greatsword", "Javelin", "Spear"},
			AbilityScoreImprovements: []generation.CharacterAbilityChoice{{Feat: "Ability Score Improvement", Ability: "strength"}},
			ClassEquipment:           "A", BackgroundEquipment: "A", Size: "medium",
			Skillful: "perception", VersatileFeat: "Alert", Languages: []string{"Dwarvish", "Elvish"},
			Tools: []string{"Gaming Set"},
		},
	}
	values, violations, err := generation.BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Zero(t, violations)
	identity := values["identity"].(map[string]any)
	assert.Empty(t, identity["pendingChoices"])
	assert.Contains(t, identity["languages"], "Dwarvish")
	assert.Contains(t, identity["tools"], "Gaming Set")
	assert.InDelta(t, 1.0, values["skills"].(map[string]any)["acrobatics"].(map[string]any)["rank"], 1e-9)
	assert.InDelta(t, 1.0, values["skills"].(map[string]any)["insight"].(map[string]any)["rank"], 1e-9)
	assert.InDelta(t, 1.0, values["skills"].(map[string]any)["perception"].(map[string]any)["rank"], 1e-9)
	features := values["features"].(map[string]any)["list"].([]any)
	names := make([]string, 0, len(features))
	for _, raw := range features {
		if record, ok := raw.(map[string]any); ok {
			names = append(names, record["name"].(string))
		}
	}
	assert.Contains(t, names, "Archery")
	assert.Contains(t, names, "Alert")
	assert.InDelta(t, 19.0, values["abilities"].(map[string]any)["strength"].(map[string]any)["score"], 1e-9)
	attacks := values["attacks"].(map[string]any)["list"].([]any)
	var flail string
	for _, raw := range attacks {
		attack := raw.(map[string]any)
		if attack["name"] == "Flail" {
			flail, _ = attack["notes"].(string)
		}
	}
	assert.Contains(t, flail, "Mastery: sap")
}

func TestCharacterBuildCorrectsIllegalChoicesAndCounts(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	order := generation.CharacterOrder{
		Name: "Bran", Species: "Human",
		Order: []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"},
		Build: &generation.CharacterBuild{
			Class: "Wizard", Skills: []string{"arcana"}, FightingStyle: "Fireball",
			WeaponMastery: []string{"Flail"}, Size: "huge", Languages: []string{"Dwarvish"},
			Skillful: "not-a-skill",
		},
	}
	values, violations, err := generation.BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Positive(t, violations)
	assert.Equal(t, "Fighter", values["identity"].(map[string]any)["class"])
	assert.InDelta(t, 1.0, values["skills"].(map[string]any)["acrobatics"].(map[string]any)["rank"], 1e-9)
}

func TestCharacterBuildCoverageReviewSample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("review", "character_build_coverage.txt"))
	require.NoError(t, err)
	text := string(raw)
	for name := range generation.CharacterBuildCoverage() {
		assert.Contains(t, text, name)
	}
}

func TestCharacterBuildSchemaExactCounts(t *testing.T) {
	tests := []struct {
		name      string
		selection generation.Selection
		arrays    map[string]float64
		enums     []string
	}{
		{"Fighter", generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}, map[string]float64{"skills": 2, "weaponMastery": 4, "abilityScoreImprovements": 1}, []string{"fightingStyle", "classEquipment", "backgroundEquipment", "languages", "size", "skillful", "versatileFeat", "tools"}},
		{"Wizard", generation.Selection{Class: "Wizard", Species: "Elf", Background: "Sage", Level: 3, Subclass: "Evoker"}, map[string]float64{"skills": 2, "cantrips": 3, "preparedSpells": 6, "languages": 2, "magicInitiateCantrips": 2}, []string{"scholar", "keenSenses", "elvenLineage", "magicInitiateSpell", "magicInitiateAbility"}},
		{"Sorcerer", generation.Selection{Class: "Sorcerer", Species: "Human", Background: "Sage", Level: 3, Subclass: "Draconic Sorcery"}, map[string]float64{"skills": 2, "cantrips": 4, "preparedSpells": 6, "metamagic": 2, "abilityScoreImprovements": 0}, []string{"metamagic"}},
		{"Warlock", generation.Selection{Class: "Warlock", Species: "Human", Background: "Acolyte", Level: 5}, map[string]float64{"skills": 2, "cantrips": 3, "preparedSpells": 6, "invocations": 5, "abilityScoreImprovements": 1}, []string{"invocations"}},
		{"Rogue", generation.Selection{Class: "Rogue", Species: "Halfling", Background: "Criminal", Level: 5, Subclass: "Thief"}, map[string]float64{"skills": 4, "weaponMastery": 2, "expertise": 2, "abilityScoreImprovements": 1}, []string{"thievesCantLanguage"}},
		{"Cleric", generation.Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 3, Subclass: "Life Domain"}, map[string]float64{"skills": 2, "cantrips": 3, "preparedSpells": 6}, []string{"divineOrder"}},
		{"Druid", generation.Selection{Class: "Druid", Species: "Elf", Background: "Sage", Level: 3, Subclass: "Circle of the Land"}, map[string]float64{"skills": 2, "cantrips": 2, "preparedSpells": 6}, []string{"primalOrder", "circleTerrain"}},
	}
	for _, tc := range tests {
		t.Run("Happy path: "+tc.name, func(t *testing.T) {
			raw, err := generation.CharacterBuildSchema(tc.selection)
			require.NoError(t, err)
			var object map[string]any
			require.NoError(t, json.Unmarshal(raw, &object))
			build := object["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
			properties := build["properties"].(map[string]any)
			for name, count := range tc.arrays {
				property, ok := properties[name].(map[string]any)
				if count == 0 {
					assert.False(t, ok, name)
					continue
				}
				require.True(t, ok, name)
				assert.InDelta(t, count, property["minItems"], 1e-9, name)
				assert.InDelta(t, count, property["maxItems"], 1e-9, name)
			}
			for _, name := range tc.enums {
				require.Contains(t, properties, name)
			}
		})
	}
}

func TestCharacterBuildAppliesSpellAndScholarChoices(t *testing.T) {
	selection := generation.Selection{Class: "Wizard", Species: "Human", Background: "Sage", Level: 3, Subclass: "Evoker"}
	order := generation.CharacterOrder{
		Name: "Iria", Species: "Human",
		Order: []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"},
		Build: &generation.CharacterBuild{
			Class: "Wizard", Skills: []string{"insight", "investigation"},
			Cantrips:       []string{"Fire Bolt", "Light", "Mage Hand"},
			PreparedSpells: []string{"Magic Missile", "Shield", "Sleep", "Thunderwave", "Detect Magic", "Feather Fall"},
			Scholar:        "insight", Size: "medium", Skillful: "perception", VersatileFeat: "Alert",
			Languages:      []string{"Dwarvish", "Elvish"},
			ClassEquipment: "A", BackgroundEquipment: "A",
			MagicInitiateCantrips: []string{"Acid Splash", "Chill Touch"}, MagicInitiateSpell: "Find Familiar",
			MagicInitiateAbility: "intelligence",
		},
	}
	values, violations, err := generation.BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Zero(t, violations)
	spells := values["spells"].(map[string]any)["list"].([]any)
	names := make([]string, 0, len(spells))
	for _, raw := range spells {
		names = append(names, raw.(map[string]any)["name"].(string))
	}
	assert.Contains(t, names, "Fire Bolt")
	assert.Contains(t, names, "Magic Missile")
	assert.Contains(t, names, "Find Familiar")
	assert.InDelta(t, 2.0, values["skills"].(map[string]any)["insight"].(map[string]any)["rank"], 1e-9)
	assert.InDelta(t, 1.0, values["skills"].(map[string]any)["perception"].(map[string]any)["rank"], 1e-9)
}

func TestCharacterBuildSheetsReviewSample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("review", "character_build_sheets.txt"))
	require.NoError(t, err)
	text := string(raw)
	for _, name := range []string{"Bran", "Iria", "Dara", "Sora", "Nix"} {
		assert.Contains(t, text, name)
	}
	assert.Contains(t, text, "violations 0")
	assert.NotContains(t, text, "C5/C6")
}
