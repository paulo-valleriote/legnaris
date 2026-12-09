//go:build !race

package generation

import (
	"testing"

	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type matrixStringField struct {
	name     string
	get      func(*CharacterBuild) string
	set      func(*CharacterBuild, string)
	options  func(catalog.Class, catalog.Species, int, characterBuildOptions) []string
	required func(catalog.Class, catalog.Species, int, characterBuildOptions) bool
}

type matrixSliceField struct {
	name   string
	get    func(*CharacterBuild) []string
	set    func(*CharacterBuild, []string)
	values func(catalog.Class, catalog.Species, int, characterBuildOptions) []string
	count  func(catalog.Class, catalog.Species, int, characterBuildOptions) int
}

func TestCharacterBuildChoiceMatrix(t *testing.T) {
	background, ok := findBackground(catalog.MustLoadBackgrounds().Backgrounds, "Acolyte")
	require.True(t, ok)
	levelValues := []int{1, 5, 20}
	stringsFields := matrixStringFields()
	sliceFields := matrixSliceFields()
	for _, class := range catalog.MustLoad().Classes {
		for _, species := range catalog.MustLoadSpecies().Species {
			for _, level := range levelValues {
				selection := Selection{Class: class.Name, Species: species.Name, Background: background.Name, Level: level}
				subclass := characterSubclass(selection, class, level)
				options := characterBuildOptionsFor(selection, class)
				t.Run(class.Name+"/"+species.Name+"/"+itoa(level), func(t *testing.T) {
					t.Parallel()
					filled := CharacterBuild{}
					violations := 0
					characterBuildCorrectChoices(class, species, background, subclass, level, options, &filled, true, &violations)
					assertMatrixFields(t, class, species, level, options, &filled, stringsFields, sliceFields, true)
					for _, field := range stringsFields {
						values := field.options(class, species, level, options)
						build := filled
						field.set(&build, "invalid-choice")
						violations = 0
						characterBuildCorrectChoices(class, species, background, subclass, level, options, &build, false, &violations)
						if characterBuildRequestUnconstrainedField(field.name) {
							assert.Zero(t, violations, field.name)
						} else if field.required(class, species, level, options) || build.Class != "" {
							assert.Positive(t, violations, field.name)
						}
						violations = 0
						characterBuildCorrectChoices(class, species, background, subclass, level, options, &build, true, &violations)
						assertMatrixString(t, build, field, values)
					}
					for _, field := range sliceFields {
						values := field.values(class, species, level, options)
						count := field.count(class, species, level, options)
						build := filled
						field.set(&build, []string{"invalid-choice"})
						violations = 0
						characterBuildCorrectChoices(class, species, background, subclass, level, options, &build, false, &violations)
						if characterBuildRequestUnconstrainedField(field.name) {
							assert.Zero(t, violations, field.name)
						} else {
							assert.Positive(t, violations, field.name)
						}
						violations = 0
						characterBuildCorrectChoices(class, species, background, subclass, level, options, &build, true, &violations)
						assertMatrixSlice(t, build, field, values, count)
						if count > 1 {
							build = filled
							duplicate := append([]string{}, field.get(&build)...)
							field.set(&build, append(duplicate, duplicate[0]))
							violations = 0
							characterBuildCorrectChoices(class, species, background, subclass, level, options, &build, false, &violations)
							if characterBuildRequestUnconstrainedField(field.name) {
								assert.Zero(t, violations, field.name)
							} else {
								assert.Positive(t, violations, field.name)
							}
							violations = 0
							characterBuildCorrectChoices(class, species, background, subclass, level, options, &build, true, &violations)
							assertMatrixSlice(t, build, field, values, count)
						}
					}
					build := filled
					build.AbilityScoreImprovements = []CharacterAbilityChoice{{Feat: "invalid-choice", Ability: "invalid"}}
					violations = 0
					characterBuildCorrectChoices(class, species, background, subclass, level, options, &build, false, &violations)
					assert.Positive(t, violations, "AbilityScoreImprovements")
					violations = 0
					characterBuildCorrectChoices(class, species, background, subclass, level, options, &build, true, &violations)
					assert.Len(t, build.AbilityScoreImprovements, options.asiCount)
					for _, choice := range build.AbilityScoreImprovements {
						assert.NotEqual(t, "invalid-choice", choice.Feat)
					}
				})
			}
		}
	}
}

func characterBuildRequestUnconstrainedField(name string) bool {
	switch name {
	case "Size", "DraconicAncestry", "ElvenLineage", "GnomishLineage", "FiendishLegacy",
		"GiantAncestry", "Skillful", "KeenSenses", "VersatileFeat",
		"VersatileMagicInitiateList", "VersatileMagicInitiateSpell",
		"VersatileMagicInitiateAbility", "VersatileMagicInitiateCantrips",
		"MagicInitiateCantrips", "MagicInitiateSpell", "MagicInitiateAbility",
		"DeftExplorerSkill":
		return true
	default:
		return false
	}
}

func matrixStringFields() []matrixStringField {
	return []matrixStringField{
		{"Class", func(b *CharacterBuild) string { return b.Class }, func(b *CharacterBuild, v string) { b.Class = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return []string{c.Name}
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool { return true }},
		{"FightingStyle", func(b *CharacterBuild) string { return b.FightingStyle }, func(b *CharacterBuild, v string) { b.FightingStyle = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.fightingStyles
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return len(o.fightingStyles) > 0
		}},
		{"Size", func(b *CharacterBuild) string { return b.Size }, func(b *CharacterBuild, v string) { b.Size = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string { return s.Sizes }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool { return len(s.Sizes) > 1 }},
		{"DraconicAncestry", func(b *CharacterBuild) string { return b.DraconicAncestry }, func(b *CharacterBuild, v string) { b.DraconicAncestry = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterSpeciesOptionNames(o.speciesOptions)
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return s.Name == characterSpeciesDragonborn
		}},
		{"ElvenLineage", func(b *CharacterBuild) string { return b.ElvenLineage }, func(b *CharacterBuild, v string) { b.ElvenLineage = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterLineageNames(o.lineages, "elf")
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return s.Name == characterSpeciesElf
		}},
		{"GnomishLineage", func(b *CharacterBuild) string { return b.GnomishLineage }, func(b *CharacterBuild, v string) { b.GnomishLineage = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterLineageNames(o.lineages, "gnome")
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return s.Name == characterSpeciesGnome
		}},
		{"FiendishLegacy", func(b *CharacterBuild) string { return b.FiendishLegacy }, func(b *CharacterBuild, v string) { b.FiendishLegacy = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterLineageNames(o.lineages, "tiefling")
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return s.Name == characterSpeciesTiefling
		}},
		{"GiantAncestry", func(b *CharacterBuild) string { return b.GiantAncestry }, func(b *CharacterBuild, v string) { b.GiantAncestry = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterSpeciesOptionNames(o.speciesOptions)
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return s.Name == characterSpeciesGoliath
		}},
		{"Skillful", func(b *CharacterBuild) string { return b.Skillful }, func(b *CharacterBuild, v string) { b.Skillful = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterSkills
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return s.Name == characterSpeciesHuman
		}},
		{"KeenSenses", func(b *CharacterBuild) string { return b.KeenSenses }, func(b *CharacterBuild, v string) { b.KeenSenses = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival}
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return s.Name == characterSpeciesElf
		}},
		{"VersatileFeat", func(b *CharacterBuild) string { return b.VersatileFeat }, func(b *CharacterBuild, v string) { b.VersatileFeat = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.originFeats
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return s.Name == characterSpeciesHuman
		}},
		{"VersatileMagicInitiateList", func(b *CharacterBuild) string { return b.VersatileMagicInitiateList }, func(b *CharacterBuild, v string) { b.VersatileMagicInitiateList = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterMagicInitiateListChoices(o.background)
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool { return false }},
		{"VersatileMagicInitiateSpell", func(b *CharacterBuild) string { return b.VersatileMagicInitiateSpell }, func(b *CharacterBuild, v string) { b.VersatileMagicInitiateSpell = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterVersatileMagicInitiateSpells(o.background, l)
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool { return false }},
		{"VersatileMagicInitiateAbility", func(b *CharacterBuild) string { return b.VersatileMagicInitiateAbility }, func(b *CharacterBuild, v string) { b.VersatileMagicInitiateAbility = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma}
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool { return false }},
		{"PrimalKnowledge", func(b *CharacterBuild) string { return b.PrimalKnowledge }, func(b *CharacterBuild, v string) { b.PrimalKnowledge = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string { return o.skills }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return c.Name == characterClassNameBarbarian && characterHasFeature(c, l, "Primal Knowledge")
		}},
		{"DivineOrder", func(b *CharacterBuild) string { return b.DivineOrder }, func(b *CharacterBuild, v string) { b.DivineOrder = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.divineOrder
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return c.Name == characterClassNameCleric
		}},
		{"PrimalOrder", func(b *CharacterBuild) string { return b.PrimalOrder }, func(b *CharacterBuild, v string) { b.PrimalOrder = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.primalOrder
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return c.Name == characterClassNameDruid
		}},
		{"BlessedStrike", func(b *CharacterBuild) string { return b.BlessedStrike }, func(b *CharacterBuild, v string) { b.BlessedStrike = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.blessedStrike
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return c.Name == characterClassNameCleric && characterHasFeature(c, l, characterFeatureBlessedStrikes)
		}},
		{"CircleTerrain", func(b *CharacterBuild) string { return b.CircleTerrain }, func(b *CharacterBuild, v string) { b.CircleTerrain = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.circleTerrain
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return len(o.circleTerrain) > 0
		}},
		{"Scholar", func(b *CharacterBuild) string { return b.Scholar }, func(b *CharacterBuild, v string) { b.Scholar = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.scholarSkills
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return c.Name == characterClassNameWizard && l >= 2
		}},
		{"DeftExplorerSkill", func(b *CharacterBuild) string { return b.DeftExplorerSkill }, func(b *CharacterBuild, v string) { b.DeftExplorerSkill = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.deftExplorerSkills
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return c.Name == characterClassNameRanger && l >= 2
		}},
		{"ThievesCantLanguage", func(b *CharacterBuild) string { return b.ThievesCantLanguage }, func(b *CharacterBuild, v string) { b.ThievesCantLanguage = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterLanguages
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return c.Name == characterClassNameRogue
		}},
		{"EpicBoon", func(b *CharacterBuild) string { return b.EpicBoon }, func(b *CharacterBuild, v string) { b.EpicBoon = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string { return o.epicBoons }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return o.epicBoonCount > 0
		}},
		{"ClassEquipment", func(b *CharacterBuild) string { return b.ClassEquipment }, func(b *CharacterBuild, v string) { b.ClassEquipment = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.classEquipment
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return len(o.classEquipment) > 0
		}},
		{"BackgroundEquipment", func(b *CharacterBuild) string { return b.BackgroundEquipment }, func(b *CharacterBuild, v string) { b.BackgroundEquipment = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.backgroundEquipment
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return len(o.backgroundEquipment) > 0
		}},
		{"MagicInitiateSpell", func(b *CharacterBuild) string { return b.MagicInitiateSpell }, func(b *CharacterBuild, v string) { b.MagicInitiateSpell = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.magicInitiateSpells
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return len(o.magicInitiateSpells) > 0
		}},
		{"MagicInitiateAbility", func(b *CharacterBuild) string { return b.MagicInitiateAbility }, func(b *CharacterBuild, v string) { b.MagicInitiateAbility = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.magicInitiateAbilities
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) bool {
			return len(o.magicInitiateAbilities) > 0
		}},
	}
}

func matrixSliceFields() []matrixSliceField {
	return []matrixSliceField{
		{"Skills", func(b *CharacterBuild) []string { return b.Skills }, func(b *CharacterBuild, v []string) { b.Skills = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string { return o.skills }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return o.skillCount }},
		{"Cantrips", func(b *CharacterBuild) []string { return b.Cantrips }, func(b *CharacterBuild, v []string) { b.Cantrips = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string { return o.cantrips }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return o.cantripCount }},
		{"PreparedSpells", func(b *CharacterBuild) []string { return b.PreparedSpells }, func(b *CharacterBuild, v []string) { b.PreparedSpells = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string { return o.prepared }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return o.preparedCount }},
		{"WeaponMastery", func(b *CharacterBuild) []string { return b.WeaponMastery }, func(b *CharacterBuild, v []string) { b.WeaponMastery = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.weaponMastery
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return o.masteryCount }},
		{"Expertise", func(b *CharacterBuild) []string { return b.Expertise }, func(b *CharacterBuild, v []string) { b.Expertise = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string { return o.expertise }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return o.expertiseCount }},
		{"Metamagic", func(b *CharacterBuild) []string { return b.Metamagic }, func(b *CharacterBuild, v []string) { b.Metamagic = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string { return o.metamagic }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return o.metamagicCount }},
		{"Invocations", func(b *CharacterBuild) []string { return b.Invocations }, func(b *CharacterBuild, v []string) { b.Invocations = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.invocations
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return o.invocationCount }},
		{"Languages", func(b *CharacterBuild) []string { return b.Languages }, func(b *CharacterBuild, v []string) { b.Languages = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterLanguages
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return 2 }},
		{"DeftExplorerLanguages", func(b *CharacterBuild) []string { return b.DeftExplorerLanguages }, func(b *CharacterBuild, v []string) { b.DeftExplorerLanguages = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterLanguages
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int {
			if c.Name == characterClassNameRanger && l >= 2 {
				return 2
			}
			return 0
		}},
		{"Tools", func(b *CharacterBuild) []string { return b.Tools }, func(b *CharacterBuild, v []string) { b.Tools = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string { return o.tools }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return o.toolCount }},
		{"MagicInitiateCantrips", func(b *CharacterBuild) []string { return b.MagicInitiateCantrips }, func(b *CharacterBuild, v []string) { b.MagicInitiateCantrips = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return o.magicInitiateCantrips
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int {
			if len(o.magicInitiateCantrips) > 0 {
				return 2
			}
			return 0
		}},
		{"VersatileMagicInitiateCantrips", func(b *CharacterBuild) []string { return b.VersatileMagicInitiateCantrips }, func(b *CharacterBuild, v []string) { b.VersatileMagicInitiateCantrips = v }, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) []string {
			return characterVersatileMagicInitiateCantrips(o.background, l)
		}, func(c catalog.Class, s catalog.Species, l int, o characterBuildOptions) int { return 0 }},
	}
}

func assertMatrixFields(t *testing.T, class catalog.Class, species catalog.Species, level int, options characterBuildOptions, build *CharacterBuild, stringsFields []matrixStringField, sliceFields []matrixSliceField, required bool) {
	t.Helper()
	for _, field := range stringsFields {
		values := field.options(class, species, level, options)
		value := field.get(build)
		if field.required(class, species, level, options) {
			assert.NotEmpty(t, value, field.name)
		}
		if value != "" && len(values) > 0 {
			assert.Contains(t, values, value, field.name)
		}
	}
	for _, field := range sliceFields {
		values := field.values(class, species, level, options)
		count := field.count(class, species, level, options)
		if count > 0 {
			assert.Len(t, field.get(build), count, field.name)
		}
		for _, value := range field.get(build) {
			if len(values) > 0 {
				assert.Contains(t, values, value, field.name)
			}
		}
		assertUniqueStrings(t, field.get(build), field.name)
	}
}

func assertMatrixString(t *testing.T, build CharacterBuild, field matrixStringField, values []string) {
	t.Helper()
	value := field.get(&build)
	if value != "" && len(values) > 0 {
		assert.Contains(t, values, value, field.name)
	}
}

func assertMatrixSlice(t *testing.T, build CharacterBuild, field matrixSliceField, values []string, count int) {
	t.Helper()
	actual := field.get(&build)
	if count > 0 {
		assert.Len(t, actual, count, field.name)
	}
	for _, value := range actual {
		if len(values) > 0 {
			assert.Contains(t, values, value, field.name)
		}
	}
	assertUniqueStrings(t, actual, field.name)
}

func assertUniqueStrings(t *testing.T, values []string, name string) {
	t.Helper()
	seen := map[string]bool{}
	for _, value := range values {
		require.False(t, seen[value], "%s duplicates %s", name, value)
		seen[value] = true
	}
}
