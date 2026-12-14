package generation_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterBuildCoverage(t *testing.T) {
	extra := []string{
		"Cantrips", "Prepared spells", "Spellbook contents", "Magic Initiate",
		"Circle of the Land terrain", "Species lineage/ancestry/legacy", "Class skills",
		"Tools", "Languages", "Size", "Ability Score Improvement",
		"Agonizing Blast (repeatable)", "Eldritch Spear (repeatable)", "Lessons of the First Ones (repeatable)",
		"Repelling Blast (repeatable)",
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
	for _, name := range []string{"Agonizing Blast (repeatable)", "Eldritch Spear (repeatable)", "Lessons of the First Ones (repeatable)", "Repelling Blast (repeatable)"} {
		assert.Equal(t, "out_of_scope", coverage[name].Status, name)
	}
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
			Tools: []string{"Dice"},
		},
	}
	values, violations, err := generation.BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Zero(t, violations)
	identity := values["identity"].(map[string]any)
	assert.Empty(t, identity["pendingChoices"])
	assert.Contains(t, identity["languages"], "Dwarvish")
	assert.Contains(t, identity["tools"], "Dice")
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
	assert.NotContains(t, text, "outofscope")
	assert.Contains(t, text, "out_of_scope")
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
	selection := generation.Selection{Class: "Wizard", Species: "Human", Background: "Sage", Level: 3, Subclass: "Evoker", Seed: 7}
	order := generation.CharacterOrder{
		Name: "Iria", Species: "Human",
		Order: []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"},
		Build: &generation.CharacterBuild{
			Class: "Wizard", Skills: []string{"insight", "investigation"},
			Cantrips:       []string{"Acid Splash", "Chill Touch", "Dancing Lights"},
			PreparedSpells: []string{"Alarm", "Blur", "Color Spray", "Detect Magic", "Dragon's Breath", "Thunderwave"},
			Scholar:        "investigation", Size: "medium", Skillful: "perception", VersatileFeat: "Alert",
			Languages:      []string{"Dwarvish", "Elvish"},
			ClassEquipment: "A", BackgroundEquipment: "A",
			MagicInitiateCantrips: []string{"Light", "Mage Hand"}, MagicInitiateSpell: "Find Familiar",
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
	assert.Contains(t, names, "Dancing Lights")
	assert.Contains(t, names, "Thunderwave")
	assert.Contains(t, names, "Find Familiar")
	assert.InDelta(t, 2.0, values["skills"].(map[string]any)["investigation"].(map[string]any)["rank"], 1e-9)
	assert.InDelta(t, 1.0, values["skills"].(map[string]any)["history"].(map[string]any)["rank"], 1e-9)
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
	assert.Contains(t, text, "Shortbow +6 (Archery +2)")
	assert.NotContains(t, text, "C5/C6")
}

func TestCharacterBuildSchemaProducesValidBuilds(t *testing.T) {
	classes := catalog.MustLoad().Classes
	for _, class := range classes {
		for _, level := range []int{1, 5, 20} {
			t.Run(fmt.Sprintf("%s/%d", class.Name, level), func(t *testing.T) {
				selection := generation.Selection{Class: class.Name, Species: "Human", Background: "Acolyte", Level: level}
				build := characterBuildFromSchema(t, selection)
				order := generation.CharacterOrder{Name: "Probe", Species: "Human", Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
				_, violations, err := generation.BuildCharacterWithChoices(selection, order)
				require.NoError(t, err)
				assert.Zero(t, violations)
			})
		}
	}
}

func characterBuildFromSchema(t *testing.T, selection generation.Selection) generation.CharacterBuild {
	t.Helper()
	raw, err := generation.CharacterBuildSchema(selection)
	require.NoError(t, err)
	var object map[string]any
	require.NoError(t, json.Unmarshal(raw, &object))
	branch := object["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	properties := branch["properties"].(map[string]any)
	build := map[string]any{}
	usedSpells := map[string]bool{}
	usedSkills := map[string]bool{}
	usedLanguages := map[string]bool{"Common": true}
	for _, background := range catalog.MustLoadBackgrounds().Backgrounds {
		if strings.EqualFold(background.Name, selection.Background) {
			for _, skill := range background.Skills {
				usedSkills[skill] = true
			}
		}
	}
	pick := func(enum []any, used map[string]bool) any {
		for _, raw := range enum {
			value := raw.(string)
			if !used[value] {
				used[value] = true
				return raw
			}
		}
		if len(enum) > 0 {
			return enum[0]
		}
		return nil
	}
	addEnum := func(name string, property map[string]any, used map[string]bool) {
		enum, _ := property["enum"].([]any)
		if len(enum) == 0 {
			return
		}
		build[name] = pick(enum, used)
	}
	addArray := func(name string, property map[string]any, used map[string]bool) {
		count := int(numberAsFloat(property["minItems"]))
		if count <= 0 {
			return
		}
		items := property["items"].(map[string]any)
		if itemProperties, ok := items["properties"].(map[string]any); ok {
			entries := make([]any, 0, count)
			for index := 0; index < count; index++ {
				entry := map[string]any{"feat": firstEnum(itemProperties["feat"].(map[string]any))}
				if ability, ok := itemProperties["ability"].(map[string]any); ok {
					entry["ability"] = firstEnum(ability)
				}
				entries = append(entries, entry)
			}
			build[name] = entries
			return
		}
		enum, _ := items["enum"].([]any)
		values := make([]any, 0, count)
		for _, raw := range enum {
			if len(values) >= count {
				break
			}
			value := raw.(string)
			if used[value] {
				continue
			}
			used[value] = true
			values = append(values, raw)
		}
		if len(values) > 0 {
			build[name] = values
		}
	}
	processed := map[string]bool{}
	process := func(name string) {
		if processed[name] {
			return
		}
		rawProperty, ok := properties[name]
		if !ok {
			return
		}
		processed[name] = true
		property := rawProperty.(map[string]any)
		switch name {
		case "class":
			build[name] = firstEnum(property)
		case "skills":
			addArray(name, property, usedSkills)
		case "skillful", "keenSenses", "primalKnowledge":
			addEnum(name, property, usedSkills)
		case "scholar", "deftExplorerSkill":
			enum, _ := property["enum"].([]any)
			for _, raw := range enum {
				if usedSkills[raw.(string)] {
					build[name] = raw
					break
				}
			}
		case "expertise":
			count := int(numberAsFloat(property["minItems"]))
			enum, _ := property["items"].(map[string]any)["enum"].([]any)
			values := make([]any, 0, count)
			for _, raw := range enum {
				if len(values) >= count {
					break
				}
				if usedSkills[raw.(string)] {
					values = append(values, raw)
				}
			}
			if len(values) > 0 {
				build[name] = values
			}
		case "elvenLineage", "gnomishLineage", "fiendishLegacy":
			addEnum(name, property, usedSpells)
			selected, _ := build[name].(string)
			for _, lineage := range catalog.MustLoadSpecies().Lineages {
				if !strings.EqualFold(lineage.Name, selected) {
					continue
				}
				for _, granted := range lineage.Spells {
					if granted.Level <= selection.Level {
						usedSpells[granted.Name] = true
					}
				}
			}
		case "circleTerrain":
			enum, _ := property["enum"].([]any)
			if len(enum) == 0 {
				return
			}
			build[name] = enum[0]
			terrain := enum[0].(string)
			for _, subclass := range catalog.MustLoadSubclasses().Subclasses {
				if subclass.ClassID != strings.ToLower(selection.Class) {
					continue
				}
				for _, prepared := range subclass.PreparedSpells {
					if prepared.ClassLevel <= selection.Level && strings.EqualFold(prepared.Option, terrain) {
						usedSpells[prepared.Name] = true
					}
				}
			}
		case "cantrips", "preparedSpells", "magicInitiateCantrips":
			addArray(name, property, usedSpells)
		case "versatileMagicInitiateCantrips":
			if build["versatileFeat"] == "Magic Initiate" {
				addArray(name, property, usedSpells)
			}
		case "magicInitiateSpell", "versatileFeat":
			addEnum(name, property, usedSpells)
		case "versatileMagicInitiateSpell", "versatileMagicInitiateList", "versatileMagicInitiateAbility":
			if build["versatileFeat"] == "Magic Initiate" {
				addEnum(name, property, usedSpells)
			}
		case "languages", "deftExplorerLanguages":
			addArray(name, property, usedLanguages)
		case "thievesCantLanguage":
			addEnum(name, property, usedLanguages)
		default:
			if enum, ok := property["enum"].([]any); ok && len(enum) > 0 {
				build[name] = enum[0]
			} else if property["type"] == "array" {
				addArray(name, property, map[string]bool{})
			} else if property["type"] == "object" {
				items := property["items"].(map[string]any)
				itemProperties := items["properties"].(map[string]any)
				entry := map[string]any{"feat": firstEnum(itemProperties["feat"].(map[string]any))}
				if ability, ok := itemProperties["ability"].(map[string]any); ok {
					entry["ability"] = firstEnum(ability)
				}
				build[name] = []any{entry}
			}
		}
	}
	order := []string{
		"class", "skills", "skillful", "keenSenses", "primalKnowledge", "expertise",
		"scholar", "deftExplorerSkill", "elvenLineage", "gnomishLineage", "fiendishLegacy",
		"circleTerrain", "cantrips", "preparedSpells", "versatileFeat",
		"magicInitiateCantrips", "magicInitiateSpell", "versatileMagicInitiateList",
		"versatileMagicInitiateCantrips", "versatileMagicInitiateSpell", "versatileMagicInitiateAbility",
		"languages", "thievesCantLanguage", "deftExplorerLanguages", "tools",
	}
	for _, name := range order {
		process(name)
	}
	remaining := make([]string, 0, len(properties))
	for name := range properties {
		remaining = append(remaining, name)
	}
	sort.Strings(remaining)
	for _, name := range remaining {
		process(name)
	}
	encoded, err := json.Marshal(build)
	require.NoError(t, err)
	var result generation.CharacterBuild
	require.NoError(t, json.Unmarshal(encoded, &result))
	return result
}

func firstEnum(property map[string]any) any {
	enum, _ := property["enum"].([]any)
	if len(enum) == 0 {
		return nil
	}
	return enum[0]
}

func TestCharacterBuildRejectsUnproficientScholarAndFillsDeftExplorer(t *testing.T) {
	wizard := generation.Selection{Class: "Wizard", Species: "Human", Background: "Sage", Level: 3, Subclass: "Evoker"}
	raw, err := generation.CharacterBuildSchema(wizard)
	require.NoError(t, err)
	var object map[string]any
	require.NoError(t, json.Unmarshal(raw, &object))
	branch := object["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	scholar := branch["properties"].(map[string]any)["scholar"].(map[string]any)["enum"].([]any)
	scholarOptions := make([]string, 0, len(scholar))
	for _, raw := range scholar {
		scholarOptions = append(scholarOptions, raw.(string))
	}
	assert.Contains(t, scholarOptions, "investigation")
	assert.Contains(t, scholarOptions, "medicine")
	assert.NotContains(t, scholarOptions, "acrobatics")

	build := characterBuildFromSchema(t, wizard)
	build.Scholar = "medicine"
	order := generation.CharacterOrder{Name: "Iria", Species: "Human", Order: []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"}, Build: &build}
	values, violations, err := generation.BuildCharacterWithChoices(wizard, order)
	require.NoError(t, err)
	assert.Positive(t, violations)
	assert.InDelta(t, 0.0, values["skills"].(map[string]any)["medicine"].(map[string]any)["rank"], 1e-9)

	ranger := generation.Selection{Class: "Ranger", Species: "Human", Background: "Sage", Level: 5, Subclass: "Hunter"}
	raw, err = generation.CharacterBuildSchema(ranger)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &object))
	branch = object["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	deft := branch["properties"].(map[string]any)["deftExplorerSkill"].(map[string]any)["enum"].([]any)
	deftOptions := make([]string, 0, len(deft))
	for _, raw := range deft {
		deftOptions = append(deftOptions, raw.(string))
	}
	assert.Contains(t, deftOptions, "stealth")
	assert.Contains(t, deftOptions, "survival")
	assert.NotContains(t, deftOptions, "acrobatics")

	build = characterBuildFromSchema(t, ranger)
	build.DeftExplorerSkill = "stealth"
	order = generation.CharacterOrder{Name: "Rin", Species: "Human", Order: []string{"dexterity", "wisdom", "constitution", "strength", "intelligence", "charisma"}, Build: &build}
	values, violations, err = generation.BuildCharacterWithChoices(ranger, order)
	require.NoError(t, err)
	assert.Zero(t, violations)
	assert.NotEqual(t, "stealth", build.DeftExplorerSkill)
	assert.InDelta(t, 0.0, values["skills"].(map[string]any)["stealth"].(map[string]any)["rank"], 1e-9)
	assert.InDelta(t, 2.0, values["skills"].(map[string]any)[build.DeftExplorerSkill].(map[string]any)["rank"], 1e-9)
}

func TestCharacterBuildInvocationPrerequisites(t *testing.T) {
	selection := generation.Selection{Class: "Warlock", Species: "Human", Background: "Acolyte", Level: 5, Themes: []string{"poison"}}
	raw, err := generation.CharacterBuildSchema(selection)
	require.NoError(t, err)
	var object map[string]any
	require.NoError(t, json.Unmarshal(raw, &object))
	branch := object["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	invocations := branch["properties"].(map[string]any)["invocations"].(map[string]any)["items"].(map[string]any)["enum"].([]any)
	names := make([]string, 0, len(invocations))
	for _, name := range invocations {
		names = append(names, name.(string))
	}
	assert.Contains(t, names, "Thirsting Blade")
	assert.Contains(t, names, "Agonizing Blast")
	assert.Contains(t, names, "Eldritch Mind")

	for _, invocation := range []string{"Thirsting Blade", "Agonizing Blast"} {
		build := characterBuildFromSchema(t, selection)
		build.Invocations = []string{invocation}
		if invocation == "Agonizing Blast" {
			build.Cantrips = nil
		}
		order := generation.CharacterOrder{Name: "Vex", Species: "Human", Order: []string{"charisma", "constitution", "dexterity", "wisdom", "intelligence", "strength"}, Build: &build}
		values, violations, err := generation.BuildCharacterWithChoices(selection, order)
		require.NoError(t, err)
		assert.Positive(t, violations)
		for _, raw := range values["features"].(map[string]any)["list"].([]any) {
			assert.NotEqual(t, invocation, raw.(map[string]any)["name"])
		}
	}

	legal := []struct {
		name        string
		invocations []string
		cantrips    []string
		want        []string
	}{
		{
			name:        "Happy path: Pact of the Blade unlocks Thirsting Blade",
			invocations: []string{"Thirsting Blade", "Pact of the Blade", "Armor of Shadows", "Devil's Sight", "Eldritch Mind"},
			want:        []string{"Pact of the Blade", "Thirsting Blade"},
		},
		{
			name:        "Happy path: Eldritch Blast unlocks Agonizing Blast",
			invocations: []string{"Agonizing Blast", "Armor of Shadows", "Devil's Sight", "Eldritch Mind", "Fiendish Vigor"},
			cantrips:    []string{"Chill Touch", "Eldritch Blast", "Prestidigitation"},
			want:        []string{"Agonizing Blast"},
		},
	}
	for _, tc := range legal {
		t.Run(tc.name, func(t *testing.T) {
			build := characterBuildFromSchema(t, selection)
			build.Invocations = append([]string{}, tc.invocations...)
			if len(tc.cantrips) > 0 {
				build.Cantrips = append([]string{}, tc.cantrips...)
			}
			order := generation.CharacterOrder{Name: "Vex", Species: "Human", Order: []string{"charisma", "constitution", "dexterity", "wisdom", "intelligence", "strength"}, Build: &build}
			values, violations, err := generation.BuildCharacterWithChoices(selection, order)
			require.NoError(t, err)
			assert.Zero(t, violations)
			featureNames := map[string]bool{}
			for _, raw := range values["features"].(map[string]any)["list"].([]any) {
				featureNames[raw.(map[string]any)["name"].(string)] = true
			}
			for _, name := range tc.want {
				assert.True(t, featureNames[name], name)
			}
		})
	}
}

func TestCharacterBuildVersatileMagicInitiate(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	raw, err := generation.CharacterBuildSchema(selection)
	require.NoError(t, err)
	var object map[string]any
	require.NoError(t, json.Unmarshal(raw, &object))
	branch := object["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	properties := branch["properties"].(map[string]any)
	feats := properties["versatileFeat"].(map[string]any)["enum"].([]any)
	featNames := make([]string, 0, len(feats))
	for _, raw := range feats {
		featNames = append(featNames, raw.(string))
	}
	assert.Contains(t, featNames, "Magic Initiate")
	assert.NotContains(t, featNames, "Skilled")
	for _, name := range []string{"versatileMagicInitiateList", "versatileMagicInitiateCantrips", "versatileMagicInitiateSpell", "versatileMagicInitiateAbility"} {
		assert.Contains(t, properties, name)
	}

	build := characterBuildFromSchema(t, selection)
	build.VersatileFeat = "Magic Initiate"
	build.VersatileMagicInitiateList = "wizard"
	build.VersatileMagicInitiateCantrips = []string{"Fire Bolt", "Light"}
	build.VersatileMagicInitiateSpell = "Shield"
	build.VersatileMagicInitiateAbility = "intelligence"
	order := generation.CharacterOrder{Name: "Bran", Species: "Human", Order: []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"}, Build: &build}
	values, violations, err := generation.BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Zero(t, violations)
	names := map[string]bool{}
	for _, raw := range values["spells"].(map[string]any)["list"].([]any) {
		names[raw.(map[string]any)["name"].(string)] = true
	}
	assert.True(t, names["Fire Bolt"])
	assert.True(t, names["Shield"])
	resources := map[string]bool{}
	for _, raw := range values["resources"].(map[string]any)["list"].([]any) {
		resources[raw.(map[string]any)["name"].(string)] = true
	}
	assert.True(t, resources["Magic Initiate"])

	incomplete := characterBuildFromSchema(t, selection)
	incomplete.VersatileFeat = "Magic Initiate"
	incomplete.VersatileMagicInitiateList = ""
	incomplete.VersatileMagicInitiateCantrips = nil
	incomplete.VersatileMagicInitiateSpell = ""
	incomplete.VersatileMagicInitiateAbility = ""
	incompleteOrder := generation.CharacterOrder{Name: "Bran", Species: "Human", Order: []string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"}, Build: &incomplete}
	values, violations, err = generation.BuildCharacterWithChoices(selection, incompleteOrder)
	require.NoError(t, err)
	assert.Zero(t, violations)
	assert.Len(t, incomplete.VersatileMagicInitiateCantrips, 2)
	assert.NotEmpty(t, incomplete.VersatileMagicInitiateSpell)
	names = map[string]bool{}
	for _, raw := range values["spells"].(map[string]any)["list"].([]any) {
		names[raw.(map[string]any)["name"].(string)] = true
	}
	for _, name := range incomplete.VersatileMagicInitiateCantrips {
		assert.True(t, names[name], name)
	}
	assert.True(t, names[incomplete.VersatileMagicInitiateSpell], incomplete.VersatileMagicInitiateSpell)
}

func TestCharacterBuildBardTools(t *testing.T) {
	selection := generation.Selection{Class: "Bard", Species: "Human", Background: "Acolyte", Level: 5}
	raw, err := generation.CharacterBuildSchema(selection)
	require.NoError(t, err)
	var object map[string]any
	require.NoError(t, json.Unmarshal(raw, &object))
	branch := object["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	tools := branch["properties"].(map[string]any)["tools"].(map[string]any)
	assert.InDelta(t, 3.0, tools["minItems"].(float64), 1e-9)
	assert.InDelta(t, 3.0, tools["maxItems"].(float64), 1e-9)
	assert.Equal(t, true, tools["uniqueItems"])
	enum := tools["items"].(map[string]any)["enum"].([]any)
	seen := map[string]bool{}
	for _, raw := range enum {
		name := raw.(string)
		assert.NotEqual(t, "Musical Instrument", name)
		assert.False(t, seen[name], "duplicate tool option %s", name)
		seen[name] = true
	}
	assert.GreaterOrEqual(t, len(seen), 3)

	build := characterBuildFromSchema(t, selection)
	order := generation.CharacterOrder{Name: "Lyra", Species: "Human", Order: []string{"charisma", "dexterity", "constitution", "wisdom", "intelligence", "strength"}, Build: &build}
	values, violations, err := generation.BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Zero(t, violations)
	assert.Len(t, build.Tools, 3)
	toolsText := values["identity"].(map[string]any)["tools"].(string)
	for _, tool := range build.Tools {
		assert.Contains(t, toolsText, tool)
	}
	assert.Contains(t, toolsText, "Calligrapher's Supplies")
}

func TestCharacterBuildOpenSpeciesFillsMissingChoices(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "", Background: "Soldier", Level: 5}
	build := characterBuildFromSchema(t, selection)
	build.Skillful = ""
	build.VersatileFeat = ""
	build.Size = ""
	order := generation.CharacterOrder{Name: "Probe", Species: "Human", Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
	_, violations, err := generation.BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Zero(t, violations)

	elf := generation.Selection{Class: "Fighter", Species: "", Background: "Soldier", Level: 5}
	build = characterBuildFromSchema(t, elf)
	build.ElvenLineage = ""
	order = generation.CharacterOrder{Name: "Probe", Species: "Elf", Order: []string{"dexterity", "strength", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
	_, violations, err = generation.BuildCharacterWithChoices(elf, order)
	require.NoError(t, err)
	assert.Zero(t, violations)
}

func TestCharacterBuildOpenSpeciesSchema(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "", Background: "Soldier", Level: 5}
	raw, err := generation.CharacterBuildSchema(selection)
	require.NoError(t, err)
	var object map[string]any
	require.NoError(t, json.Unmarshal(raw, &object))
	branch := object["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
	properties := branch["properties"].(map[string]any)
	for _, name := range []string{"size", "skillful", "versatileFeat", "versatileMagicInitiateList", "versatileMagicInitiateCantrips", "versatileMagicInitiateSpell", "versatileMagicInitiateAbility", "keenSenses", "draconicAncestry", "elvenLineage", "gnomishLineage", "fiendishLegacy", "giantAncestry"} {
		assert.Contains(t, properties, name)
	}
	build := characterBuildFromSchema(t, selection)
	build.KeenSenses = ""
	build.ElvenLineage = ""
	build.GnomishLineage = ""
	build.FiendishLegacy = ""
	build.DraconicAncestry = ""
	build.GiantAncestry = ""
	order := generation.CharacterOrder{Name: "Probe", Species: "Human", Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
	_, violations, err := generation.BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Zero(t, violations)
}

func TestCharacterBuildInvocationCantripPrerequisites(t *testing.T) {
	selection := generation.Selection{Class: "Warlock", Species: "Human", Background: "Acolyte", Level: 5}
	cases := []struct {
		name       string
		invocation string
		cantrips   []string
		legal      bool
	}{
		{"Happy path: Agonizing Blast accepts a damage save cantrip", "Agonizing Blast", []string{"Poison Spray", "Mage Hand", "Prestidigitation"}, true},
		{"Edge: Repelling Blast rejects a damage save cantrip", "Repelling Blast", []string{"Poison Spray", "Mage Hand", "Prestidigitation"}, false},
		{"Happy path: Repelling Blast accepts an attack cantrip", "Repelling Blast", []string{"Chill Touch", "Mage Hand", "Prestidigitation"}, true},
		{"Edge: Eldritch Spear rejects a touch cantrip", "Eldritch Spear", []string{"Chill Touch", "Mage Hand", "Prestidigitation"}, false},
		{"Happy path: Eldritch Spear accepts a ranged damage cantrip", "Eldritch Spear", []string{"Eldritch Blast", "Mage Hand", "Prestidigitation"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			build := characterBuildFromSchema(t, selection)
			build.Cantrips = append([]string{}, tc.cantrips...)
			build.Invocations = []string{tc.invocation, "Armor of Shadows", "Devil's Sight", "Eldritch Mind", "Fiendish Vigor"}
			order := generation.CharacterOrder{Name: "Vex", Species: "Human", Order: []string{"charisma", "constitution", "dexterity", "wisdom", "intelligence", "strength"}, Build: &build}
			values, violations, err := generation.BuildCharacterWithChoices(selection, order)
			require.NoError(t, err)
			featureNames := map[string]bool{}
			for _, raw := range values["features"].(map[string]any)["list"].([]any) {
				featureNames[raw.(map[string]any)["name"].(string)] = true
			}
			if tc.legal {
				assert.Zero(t, violations)
				assert.True(t, featureNames[tc.invocation])
				return
			}
			assert.Positive(t, violations)
			assert.False(t, featureNames[tc.invocation])
		})
	}
}

func TestCharacterBuildDruidHasDruidic(t *testing.T) {
	selection := generation.Selection{Class: "Druid", Species: "Human", Background: "Acolyte", Level: 1}
	build := characterBuildFromSchema(t, selection)
	order := generation.CharacterOrder{Name: "Probe", Species: "Human", Order: []string{"wisdom", "constitution", "dexterity", "intelligence", "charisma", "strength"}, Build: &build}
	values, violations, err := generation.BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Zero(t, violations)
	languages := values["identity"].(map[string]any)["languages"].(string)
	assert.Contains(t, languages, "Druidic")
	assertUniqueList(t, languages)
}

func TestCharacterBuildReplenishesDuplicateChoices(t *testing.T) {
	t.Run("Happy path: duplicate Skillful is replaced", func(t *testing.T) {
		selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
		build := characterBuildFromSchema(t, selection)
		build.Skillful = build.Skills[0]
		order := generation.CharacterOrder{Name: "Bran", Species: "Human", Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
		values, violations, err := generation.BuildCharacterWithChoices(selection, order)
		require.NoError(t, err)
		assert.Zero(t, violations)
		proficient := 0
		for _, raw := range values["skills"].(map[string]any) {
			if raw.(map[string]any)["rank"].(int) > 0 {
				proficient++
			}
		}
		assert.Equal(t, 5, proficient)
	})

	t.Run("Happy path: duplicate Thieves' Cant language is replaced", func(t *testing.T) {
		selection := generation.Selection{Class: "Rogue", Species: "Halfling", Background: "Criminal", Level: 5, Subclass: "Thief"}
		build := characterBuildFromSchema(t, selection)
		build.Languages = []string{"Dwarvish", "Elvish"}
		build.ThievesCantLanguage = "Dwarvish"
		order := generation.CharacterOrder{Name: "Nix", Species: "Halfling", Order: []string{"dexterity", "constitution", "wisdom", "charisma", "intelligence", "strength"}, Build: &build}
		values, violations, err := generation.BuildCharacterWithChoices(selection, order)
		require.NoError(t, err)
		assert.Positive(t, violations)
		assertUniqueList(t, values["identity"].(map[string]any)["languages"].(string))
	})

	t.Run("Happy path: fixed tool is not chosen twice", func(t *testing.T) {
		selection := generation.Selection{Class: "Monk", Species: "Human", Background: "Acolyte", Level: 5, Subclass: "Warrior of the Open Hand"}
		build := characterBuildFromSchema(t, selection)
		build.Tools = []string{"Calligrapher's Supplies"}
		order := generation.CharacterOrder{Name: "Kai", Species: "Human", Order: []string{"dexterity", "wisdom", "constitution", "strength", "charisma", "intelligence"}, Build: &build}
		values, violations, err := generation.BuildCharacterWithChoices(selection, order)
		require.NoError(t, err)
		assert.Positive(t, violations)
		assertUniqueList(t, values["identity"].(map[string]any)["tools"].(string))
	})

	t.Run("Happy path: duplicate background feat is counted", func(t *testing.T) {
		selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
		build := characterBuildFromSchema(t, selection)
		build.VersatileFeat = "Savage Attacker"
		order := generation.CharacterOrder{Name: "Bran", Species: "Human", Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
		_, violations, err := generation.BuildCharacterWithChoices(selection, order)
		require.NoError(t, err)
		assert.Zero(t, violations)
		assert.NotEqual(t, "Savage Attacker", build.VersatileFeat)
	})
}

func assertUniqueList(t *testing.T, value string) {
	t.Helper()
	seen := map[string]bool{}
	for _, part := range strings.Split(value, ", ") {
		require.False(t, seen[part], "duplicate entry %s", part)
		seen[part] = true
	}
}

func TestCharacterBuildCountsMissingRequiredSelections(t *testing.T) {
	tests := []struct {
		name      string
		selection generation.Selection
		clear     func(*generation.CharacterBuild)
	}{
		{
			name:      "Happy path: Rogue without Thieves' Cant language",
			selection: generation.Selection{Class: "Rogue", Species: "Halfling", Background: "Criminal", Level: 5, Subclass: "Thief"},
			clear:     func(build *generation.CharacterBuild) { build.ThievesCantLanguage = "" },
		},
		{
			name:      "Happy path: Ranger without Deft Explorer languages",
			selection: generation.Selection{Class: "Ranger", Species: "Human", Background: "Sage", Level: 5, Subclass: "Hunter"},
			clear:     func(build *generation.CharacterBuild) { build.DeftExplorerLanguages = nil },
		},
		{
			name:      "Happy path: Cleric without Blessed Strikes",
			selection: generation.Selection{Class: "Cleric", Species: "Human", Background: "Acolyte", Level: 7, Subclass: "Life Domain"},
			clear:     func(build *generation.CharacterBuild) { build.BlessedStrike = "" },
		},
		{
			name:      "Happy path: Circle of the Land without terrain",
			selection: generation.Selection{Class: "Druid", Species: "Human", Background: "Sage", Level: 3, Subclass: "Circle of the Land"},
			clear:     func(build *generation.CharacterBuild) { build.CircleTerrain = "" },
		},
		{
			name:      "Happy path: level 19 without Epic Boon",
			selection: generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 19, Subclass: "Champion"},
			clear:     func(build *generation.CharacterBuild) { build.EpicBoon = "" },
		},
		{
			name:      "Happy path: Barbarian without Primal Knowledge",
			selection: generation.Selection{Class: "Barbarian", Species: "Human", Background: "Soldier", Level: 3, Subclass: "Path of the Berserker"},
			clear:     func(build *generation.CharacterBuild) { build.PrimalKnowledge = "" },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			build := characterBuildFromSchema(t, tc.selection)
			tc.clear(&build)
			order := generation.CharacterOrder{Name: "Probe", Species: tc.selection.Species, Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
			_, violations, err := generation.BuildCharacterWithChoices(tc.selection, order)
			require.NoError(t, err)
			assert.Positive(t, violations)
		})
	}
}
