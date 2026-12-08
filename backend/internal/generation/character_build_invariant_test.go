//go:build !race

package generation

import (
	"strings"
	"testing"

	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterBuildSpellChoicesDoNotDuplicateGrants(t *testing.T) {
	for _, class := range catalog.MustLoad().Classes {
		subclasses := []string{""}
		for _, candidate := range catalog.MustLoadSubclasses().Subclasses {
			if candidate.ClassID == class.ID {
				subclasses = append(subclasses, candidate.Name)
			}
		}
		for _, subclass := range subclasses {
			for _, level := range []int{1, 5, 20} {
				if subclass != "" && level < 3 {
					continue
				}
				t.Run(class.Name+"/"+subclass+"/"+itoa(level), func(t *testing.T) {
					selection := Selection{Class: class.Name, Species: "Human", Background: "Acolyte", Level: level, Subclass: subclass}
					resolved := characterSubclass(selection, class, level)
					build, blocked := characterInvariantBuild(t, selection, class, resolved)
					order := CharacterOrder{
						Name: "Probe", Species: "Human",
						Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"},
						Build: &build,
					}
					values, violations, err := BuildCharacterWithChoices(selection, order)
					require.NoError(t, err)
					_ = violations
					actual := map[string]bool{}
					list := values["spells"].(map[string]any)["list"].([]any)
					for _, raw := range list {
						name := raw.(map[string]any)["name"].(string)
						require.False(t, actual[name], "duplicate spell %s", name)
						actual[name] = true
					}
					for name := range blocked {
						assert.True(t, actual[name], name)
					}
					assert.Len(t, actual, len(blocked))
					total := 0
					for _, raw := range values["skills"].(map[string]any) {
						switch raw.(map[string]any)["rank"].(type) {
						case int:
							if raw.(map[string]any)["rank"].(int) > 0 {
								total++
							}
						case float64:
							if raw.(map[string]any)["rank"].(float64) > 0 {
								total++
							}
						}
					}
					expectedSkills := len(characterBackgroundSkills(selection.Background)) + len(build.Skills) + 1
					if build.PrimalKnowledge != "" {
						expectedSkills++
					}
					assert.Equal(t, expectedSkills, total)
					identity := values["identity"].(map[string]any)
					languages := identity["languages"].(string)
					assertUniqueList(t, languages)
					if class.Name == characterClassNameDruid {
						assert.Contains(t, languages, "Druidic")
					}
					assertUniqueList(t, identity["tools"].(string))
				})
			}
		}
	}
}

func characterInvariantBuild(t *testing.T, selection Selection, class catalog.Class, subclass string) (CharacterBuild, map[string]bool) {
	t.Helper()
	options := characterBuildOptionsFor(selection, class)
	blocked := map[string]bool{}
	for _, raw := range characterSpells(options.species, subclass, selection.Level) {
		blocked[raw.(map[string]any)["name"].(string)] = true
	}
	if terrain := firstValue(options.circleTerrain); terrain != "" {
		for _, candidate := range catalog.MustLoadSubclasses().Subclasses {
			if candidate.Name != subclass {
				continue
			}
			for _, prepared := range candidate.PreparedSpells {
				if prepared.ClassLevel <= selection.Level && strings.EqualFold(prepared.Option, terrain) {
					blocked[prepared.Name] = true
				}
			}
		}
	}
	build := CharacterBuild{
		Class: class.Name, Size: "medium", Skillful: firstUnused(characterSkills, blocked),
		VersatileFeat: "Alert", DivineOrder: firstValue(options.divineOrder), PrimalOrder: firstValue(options.primalOrder),
		BlessedStrike: firstValue(options.blessedStrike), CircleTerrain: firstValue(options.circleTerrain),
		FightingStyle: firstValue(options.fightingStyles), Languages: firstValues(options.languages, 2),
		Tools: firstValues(options.tools, options.toolCount), ClassEquipment: firstValue(options.classEquipment),
		BackgroundEquipment: firstValue(options.backgroundEquipment), EpicBoon: firstValue(options.epicBoons),
	}
	build.MagicInitiateCantrips = firstUnusedValues(options.magicInitiateCantrips, blocked, 2)
	for _, name := range build.MagicInitiateCantrips {
		blocked[name] = true
	}
	build.MagicInitiateSpell = firstUnused(options.magicInitiateSpells, blocked)
	if build.MagicInitiateSpell != "" {
		blocked[build.MagicInitiateSpell] = true
		build.MagicInitiateAbility = characterAbilityIntelligence
	}
	build.Cantrips = firstUnusedValues(options.cantrips, blocked, options.cantripCount)
	for _, name := range build.Cantrips {
		blocked[name] = true
	}
	build.PreparedSpells = firstUnusedValues(options.prepared, blocked, options.preparedCount)
	for _, name := range build.PreparedSpells {
		blocked[name] = true
	}
	build.Skills = firstValues(options.skills, options.skillCount)
	proficient := map[string]bool{}
	for _, skill := range characterBackgroundSkills(selection.Background) {
		proficient[skill] = true
	}
	for _, skill := range build.Skills {
		proficient[skill] = true
	}
	proficient[build.Skillful] = true
	build.Expertise = firstProficient(options.expertise, proficient, options.expertiseCount)
	if build.Skillful == "" {
		build.Skillful = firstUnused(characterSkills, proficient)
	}
	build.Scholar = firstValue(firstProficient(options.scholarSkills, proficient, 1))
	build.DeftExplorerSkill = firstValue(firstProficient(options.deftExplorerSkills, proficient, 1))
	if characterHasFeature(class, selection.Level, "Primal Knowledge") {
		build.PrimalKnowledge = firstValue(firstProficient(options.primalSkills, proficient, 1))
	}
	build.ThievesCantLanguage = firstUnused(options.languages, map[string]bool{"Common": true, build.Languages[0]: true, build.Languages[1]: true})
	extraLanguages := map[string]bool{"Common": true}
	for _, language := range build.Languages {
		extraLanguages[language] = true
	}
	for len(build.DeftExplorerLanguages) < 2 {
		language := firstUnused(options.languages, extraLanguages)
		if language == "" {
			break
		}
		build.DeftExplorerLanguages = append(build.DeftExplorerLanguages, language)
		extraLanguages[language] = true
	}
	build.WeaponMastery = firstValues(options.weaponMastery, options.masteryCount)
	build.Metamagic = firstValues(options.metamagic, options.metamagicCount)
	build.Invocations = firstValues(options.invocations, options.invocationCount)
	for index := 0; index < options.asiCount; index++ {
		build.AbilityScoreImprovements = append(build.AbilityScoreImprovements, CharacterAbilityChoice{Feat: characterFeatureAbilityScoreImprovement, Ability: "strength"})
	}
	return build, blocked
}

func characterBackgroundSkills(background string) []string {
	for _, candidate := range catalog.MustLoadBackgrounds().Backgrounds {
		if strings.EqualFold(candidate.Name, background) {
			return candidate.Skills
		}
	}
	return nil
}

func firstValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func firstValues(values []string, count int) []string {
	if count > len(values) {
		count = len(values)
	}
	return append([]string{}, values[:count]...)
}

func firstUnused(values []string, used map[string]bool) string {
	for _, value := range values {
		if !used[value] {
			return value
		}
	}
	return ""
}

func firstUnusedValues(values []string, used map[string]bool, count int) []string {
	out := make([]string, 0, count)
	for _, value := range values {
		if len(out) >= count {
			break
		}
		if used[value] {
			continue
		}
		out = append(out, value)
	}
	return out
}

func firstProficient(values []string, proficient map[string]bool, count int) []string {
	out := make([]string, 0, count)
	for _, value := range values {
		if len(out) >= count {
			break
		}
		if proficient[value] {
			out = append(out, value)
		}
	}
	return out
}

func assertUniqueList(t *testing.T, value string) {
	t.Helper()
	parts := strings.Split(value, ", ")
	seen := map[string]bool{}
	for _, part := range parts {
		require.False(t, seen[part], "duplicate entry %s", part)
		seen[part] = true
	}
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	out := ""
	for value > 0 {
		out = string(rune('0'+value%10)) + out
		value /= 10
	}
	return out
}

func TestCharacterBuildFillDefaultsCompletesCleric(t *testing.T) {
	selection := Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 3, Subclass: "Life Domain"}
	order := CharacterOrder{Name: "Dara", Species: "Dwarf", Order: []string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"}, Build: &CharacterBuild{Class: "Cleric"}}
	_, normalViolations, err := BuildCharacterWithChoices(selection, order)
	require.NoError(t, err)
	assert.Positive(t, normalViolations)

	values, violations, err := buildCharacterWithChoices(selection, order, true)
	require.NoError(t, err)
	assert.Positive(t, violations)
	seen := map[string]bool{}
	for _, raw := range values["spells"].(map[string]any)["list"].([]any) {
		name := raw.(map[string]any)["name"].(string)
		require.False(t, seen[name], "duplicate spell %s", name)
		seen[name] = true
	}
	assert.Len(t, seen, 16)
	assert.Equal(t, "Medium", values["identity"].(map[string]any)["size"])
}

func TestCharacterBuildFillDefaultsCompletesClassArrays(t *testing.T) {
	tests := []struct {
		name      string
		selection Selection
		check     func(t *testing.T, build CharacterBuild, features map[string]bool)
	}{
		{
			name: "Fighter", selection: Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"},
			check: func(t *testing.T, build CharacterBuild, features map[string]bool) {
				assert.Len(t, build.WeaponMastery, 4)
			},
		},
		{
			name: "Warlock", selection: Selection{Class: "Warlock", Species: "Human", Background: "Acolyte", Level: 5},
			check: func(t *testing.T, build CharacterBuild, features map[string]bool) {
				assert.Len(t, build.Invocations, 5)
				for _, name := range build.Invocations {
					assert.True(t, features[name], name)
				}
			},
		},
		{
			name: "Sorcerer", selection: Selection{Class: "Sorcerer", Species: "Human", Background: "Sage", Level: 5, Subclass: "Draconic Sorcery"},
			check: func(t *testing.T, build CharacterBuild, features map[string]bool) {
				assert.Len(t, build.Metamagic, 2)
				for _, name := range build.Metamagic {
					assert.True(t, features[name], name)
				}
			},
		},
	}
	for _, tc := range tests {
		t.Run("Happy path: "+tc.name, func(t *testing.T) {
			build := CharacterBuild{Class: tc.selection.Class}
			switch tc.name {
			case "Fighter":
				build.WeaponMastery = []string{"Fireball"}
			case "Warlock":
				build.Invocations = []string{"not-an-invocation"}
			case "Sorcerer":
				build.Metamagic = []string{"Fireball"}
			}
			order := CharacterOrder{Name: "Probe", Species: tc.selection.Species, Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
			values, violations, err := buildCharacterWithChoices(tc.selection, order, true)
			require.NoError(t, err)
			assert.Positive(t, violations)
			features := map[string]bool{}
			for _, raw := range values["features"].(map[string]any)["list"].([]any) {
				features[raw.(map[string]any)["name"].(string)] = true
			}
			tc.check(t, build, features)
		})
	}
}

func TestCharacterBuildFillDefaultsSanitizesInvalidScalars(t *testing.T) {
	fighter := Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	build := CharacterBuild{Class: "Fighter", FightingStyle: "Fireball", Skillful: "not-a-skill", VersatileFeat: "not-a-feat"}
	order := CharacterOrder{Name: "Bran", Species: "Human", Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
	values, violations, err := buildCharacterWithChoices(fighter, order, true)
	require.NoError(t, err)
	assert.Positive(t, violations)
	assert.Equal(t, "Archery", build.FightingStyle)
	assert.Contains(t, characterSkills, build.Skillful)
	assert.Equal(t, "Alert", build.VersatileFeat)
	features := map[string]bool{}
	for _, raw := range values["features"].(map[string]any)["list"].([]any) {
		features[raw.(map[string]any)["name"].(string)] = true
	}
	assert.True(t, features["Archery"])
	assert.False(t, features["Fireball"])
	assert.False(t, features["not-a-feat"])

	elf := Selection{Class: "Wizard", Species: "Elf", Background: "Sage", Level: 3, Subclass: "Evoker"}
	build = CharacterBuild{Class: "Wizard", KeenSenses: "not-a-skill", ElvenLineage: "not-a-lineage"}
	order = CharacterOrder{Name: "Iria", Species: "Elf", Order: []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"}, Build: &build}
	values, violations, err = buildCharacterWithChoices(elf, order, true)
	require.NoError(t, err)
	assert.Positive(t, violations)
	assert.Contains(t, []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival}, build.KeenSenses)
	assert.Contains(t, characterLineageNames(catalog.MustLoadSpecies().Lineages, "elf"), build.ElvenLineage)
	features = map[string]bool{}
	for _, raw := range values["features"].(map[string]any)["list"].([]any) {
		features[raw.(map[string]any)["name"].(string)] = true
	}
	assert.False(t, features["not-a-lineage"])
}

func TestCharacterBuildFillDefaultsRepairsScholarAndBlessedStrike(t *testing.T) {
	wizard := Selection{Class: "Wizard", Species: "Human", Background: "Acolyte", Level: 3, Subclass: "Evoker"}
	build := CharacterBuild{Class: "Wizard", Skills: []string{"investigation", "medicine"}, Scholar: "arcana"}
	order := CharacterOrder{Name: "Iria", Species: "Human", Order: []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"}, Build: &build}
	values, violations, err := buildCharacterWithChoices(wizard, order, true)
	require.NoError(t, err)
	assert.Positive(t, violations)
	assert.Contains(t, []string{"insight", "religion"}, build.Scholar)
	skills := values["skills"].(map[string]any)
	assert.Equal(t, 2, skills[build.Scholar].(map[string]any)["rank"])

	cleric := Selection{Class: "Cleric", Species: "Human", Background: "Acolyte", Level: 3, Subclass: "Life Domain"}
	build = CharacterBuild{Class: "Cleric", BlessedStrike: "Divine Strike"}
	order = CharacterOrder{Name: "Dara", Species: "Human", Order: []string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"}, Build: &build}
	values, violations, err = buildCharacterWithChoices(cleric, order, true)
	require.NoError(t, err)
	assert.Positive(t, violations)
	assert.Empty(t, build.BlessedStrike)
	for _, raw := range values["features"].(map[string]any)["list"].([]any) {
		assert.NotEqual(t, "Divine Strike", raw.(map[string]any)["name"])
	}
}

func TestCharacterBuildSanitizesOutOfScopeSelections(t *testing.T) {
	tests := []struct {
		name      string
		selection Selection
		build     CharacterBuild
		absent    []string
	}{
		{
			name:      "Fighter with Sorcerer and Cleric fields",
			selection: Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"},
			build:     CharacterBuild{Class: "Fighter", Metamagic: []string{"Careful Spell"}, DivineOrder: "Protector"},
			absent:    []string{"Careful Spell", "Protector"},
		},
		{
			name:      "Dwarf Fighter with Human Versatile",
			selection: Selection{Class: "Fighter", Species: "Dwarf", Background: "Soldier", Level: 5, Subclass: "Champion"},
			build:     CharacterBuild{Class: "Fighter", VersatileFeat: "Alert"},
			absent:    []string{"Alert"},
		},
		{
			name:      "Cleric below Blessed Strikes",
			selection: Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 3, Subclass: "Life Domain"},
			build:     CharacterBuild{Class: "Cleric", BlessedStrike: "Divine Strike"},
			absent:    []string{"Divine Strike"},
		},
	}
	for _, tc := range tests {
		t.Run("Happy path: "+tc.name, func(t *testing.T) {
			order := CharacterOrder{Name: "Probe", Species: tc.selection.Species, Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &tc.build}
			values, violations, err := BuildCharacterWithChoices(tc.selection, order)
			require.NoError(t, err)
			assert.Positive(t, violations)
			features := map[string]bool{}
			for _, raw := range values["features"].(map[string]any)["list"].([]any) {
				features[raw.(map[string]any)["name"].(string)] = true
			}
			for _, name := range tc.absent {
				assert.False(t, features[name], name)
			}
		})
	}
}
