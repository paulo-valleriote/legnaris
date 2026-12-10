package generation_test

import (
	"encoding/json"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterBuildSchemaMakesRequestUnconstrainedFieldsOptional(t *testing.T) {
	cases := []struct {
		name      string
		selection generation.Selection
		optional  []string
	}{
		{
			name: "Human Acolyte Fighter", selection: generation.Selection{Class: "Fighter", Species: "Human", Background: "Acolyte", Level: 5, Subclass: "Champion"},
			optional: []string{"size", "skillful", "versatileFeat", "magicInitiateCantrips", "magicInitiateSpell", "magicInitiateAbility"},
		},
		{
			name: "Elf Wizard", selection: generation.Selection{Class: "Wizard", Species: "Elf", Background: "Sage", Level: 3, Subclass: "Evoker"},
			optional: []string{"size", "keenSenses", "elvenLineage"},
		},
		{
			name: "Ranger", selection: generation.Selection{Class: "Ranger", Species: "Human", Background: "Soldier", Level: 5},
			optional: []string{"size", "skillful", "versatileFeat", "deftExplorerSkill"},
		},
	}
	for _, tc := range cases {
		t.Run("Happy path: "+tc.name, func(t *testing.T) {
			raw, err := generation.CharacterBuildSchema(tc.selection)
			require.NoError(t, err)
			var object map[string]any
			require.NoError(t, json.Unmarshal(raw, &object))
			build := object["properties"].(map[string]any)["build"].(map[string]any)["anyOf"].([]any)[0].(map[string]any)
			required := map[string]bool{}
			for _, name := range build["required"].([]any) {
				required[name.(string)] = true
			}
			for _, name := range tc.optional {
				assert.False(t, required[name], name)
			}
			assert.True(t, required["class"])
		})
	}
}

func TestCharacterBuildFillsRequestUnconstrainedChoices(t *testing.T) {
	human := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	elf := generation.Selection{Class: "Wizard", Species: "Elf", Background: "Sage", Level: 3, Subclass: "Evoker"}
	gnome := generation.Selection{Class: "Wizard", Species: "Gnome", Background: "Sage", Level: 3, Subclass: "Evoker"}
	tiefling := generation.Selection{Class: "Rogue", Species: "Tiefling", Background: "Criminal", Level: 5, Subclass: "Thief"}
	acolyte := generation.Selection{Class: "Fighter", Species: "Human", Background: "Acolyte", Level: 5, Subclass: "Champion"}
	sageWizard := generation.Selection{Class: "Wizard", Species: "Human", Background: "Sage", Level: 3, Subclass: "Evoker"}
	acolyteCleric := generation.Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 3, Subclass: "Life Domain"}
	dragonborn := generation.Selection{Class: "Fighter", Species: "Dragonborn", Background: "Soldier", Level: 5, Subclass: "Champion"}
	goliath := generation.Selection{Class: "Fighter", Species: "Goliath", Background: "Soldier", Level: 5, Subclass: "Champion"}
	ranger := generation.Selection{Class: "Ranger", Species: "Human", Background: "Soldier", Level: 5}
	cases := []struct {
		name      string
		selection generation.Selection
		mutate    func(*generation.CharacterBuild)
		check     func(*testing.T, generation.CharacterBuild, map[string]any)
	}{
		{
			name: "Skillful is missing", selection: human,
			mutate: func(build *generation.CharacterBuild) { build.Skillful = "" },
			check:  checkSkillFilled("Skillful"),
		},
		{
			name: "Skillful is invalid", selection: human,
			mutate: func(build *generation.CharacterBuild) { build.Skillful = "not-a-skill" },
			check:  checkSkillFilled("Skillful"),
		},
		{
			name: "Versatile feat is missing", selection: human,
			mutate: func(build *generation.CharacterBuild) { build.VersatileFeat = "" },
			check: func(t *testing.T, build generation.CharacterBuild, _ map[string]any) {
				assert.NotEmpty(t, build.VersatileFeat)
			},
		},
		{
			name: "Versatile Magic Initiate choices are missing", selection: human,
			mutate: func(build *generation.CharacterBuild) {
				build.VersatileFeat = "Magic Initiate"
				build.VersatileMagicInitiateList = ""
				build.VersatileMagicInitiateCantrips = nil
				build.VersatileMagicInitiateSpell = ""
				build.VersatileMagicInitiateAbility = ""
			},
			check: func(t *testing.T, build generation.CharacterBuild, values map[string]any) {
				assert.NotEmpty(t, build.VersatileMagicInitiateList)
				assert.Len(t, build.VersatileMagicInitiateCantrips, 2)
				assert.NotEmpty(t, build.VersatileMagicInitiateSpell)
				assert.NotEmpty(t, build.VersatileMagicInitiateAbility)
				assert.Contains(t, spellNames(values), build.VersatileMagicInitiateSpell)
			},
		},
		{
			name: "Background Magic Initiate choices are missing", selection: acolyte,
			mutate: func(build *generation.CharacterBuild) {
				build.MagicInitiateCantrips = nil
				build.MagicInitiateSpell = ""
				build.MagicInitiateAbility = ""
			},
			check: checkMagicInitiateFilled("MagicInitiate"),
		},
		{
			name: "Cleric Acolyte background Magic Initiate avoids fixed domain spells", selection: acolyteCleric,
			mutate: func(build *generation.CharacterBuild) {
				build.MagicInitiateCantrips = nil
				build.MagicInitiateSpell = ""
				build.MagicInitiateAbility = ""
				build.PreparedSpells = []string{"Augury", "Bane", "Calm Emotions", "Create or Destroy Water", "Detect Evil and Good", "Detect Magic"}
			},
			check: func(t *testing.T, build generation.CharacterBuild, values map[string]any) {
				checkMagicInitiateFilled("MagicInitiate")(t, build, values)
				fixed := []string{"Aid", "Bless", "Cure Wounds", "Lesser Restoration"}
				for _, name := range build.MagicInitiateCantrips {
					assert.NotContains(t, fixed, name)
				}
				assert.NotContains(t, fixed, build.MagicInitiateSpell)
			},
		},
		{
			name: "Sage Wizard background Magic Initiate avoids class spells", selection: sageWizard,
			mutate: func(build *generation.CharacterBuild) {
				build.MagicInitiateCantrips = nil
				build.MagicInitiateSpell = ""
				build.MagicInitiateAbility = ""
			},
			check: checkMagicInitiateFilled("MagicInitiate"),
		},
		{
			name: "Acolyte Cleric background Magic Initiate avoids class spells", selection: acolyteCleric,
			mutate: func(build *generation.CharacterBuild) {
				build.MagicInitiateCantrips = nil
				build.MagicInitiateSpell = ""
				build.MagicInitiateAbility = ""
			},
			check: checkMagicInitiateFilled("MagicInitiate"),
		},
		{
			name: "Background Magic Initiate choices are invalid", selection: acolyte,
			mutate: func(build *generation.CharacterBuild) {
				build.MagicInitiateCantrips = []string{"Fireball", "Fireball"}
				build.MagicInitiateSpell = "Fireball"
				build.MagicInitiateAbility = "strength"
			},
			check: checkMagicInitiateFilled("MagicInitiate"),
		},
		{
			name: "Size is missing", selection: human,
			mutate: func(build *generation.CharacterBuild) { build.Size = "" },
			check: func(t *testing.T, build generation.CharacterBuild, values map[string]any) {
				assert.NotEmpty(t, build.Size)
				assert.Contains(t, []string{"Small", "Medium"}, values["identity"].(map[string]any)["size"])
			},
		},
		{
			name: "Keen Senses is missing", selection: elf,
			mutate: func(build *generation.CharacterBuild) { build.KeenSenses = "" },
			check:  checkSkillFilled("KeenSenses"),
		},
		{
			name: "Elven lineage is missing", selection: elf,
			mutate: func(build *generation.CharacterBuild) { build.ElvenLineage = "" },
			check: func(t *testing.T, build generation.CharacterBuild, _ map[string]any) {
				assert.NotEmpty(t, build.ElvenLineage)
			},
		},
		{
			name: "Gnomish lineage is missing", selection: gnome,
			mutate: func(build *generation.CharacterBuild) { build.GnomishLineage = "" },
			check: func(t *testing.T, build generation.CharacterBuild, _ map[string]any) {
				assert.NotEmpty(t, build.GnomishLineage)
			},
		},
		{
			name: "Fiendish legacy is missing", selection: tiefling,
			mutate: func(build *generation.CharacterBuild) { build.FiendishLegacy = "" },
			check: func(t *testing.T, build generation.CharacterBuild, _ map[string]any) {
				assert.NotEmpty(t, build.FiendishLegacy)
			},
		},
		{
			name: "Draconic ancestry is missing", selection: dragonborn,
			mutate: func(build *generation.CharacterBuild) { build.DraconicAncestry = "" },
			check: func(t *testing.T, build generation.CharacterBuild, _ map[string]any) {
				assert.NotEmpty(t, build.DraconicAncestry)
			},
		},
		{
			name: "Giant ancestry is missing", selection: goliath,
			mutate: func(build *generation.CharacterBuild) { build.GiantAncestry = "" },
			check: func(t *testing.T, build generation.CharacterBuild, _ map[string]any) {
				assert.NotEmpty(t, build.GiantAncestry)
			},
		},
		{
			name: "Deft Explorer skill is missing", selection: ranger,
			mutate: func(build *generation.CharacterBuild) { build.DeftExplorerSkill = "" },
			check: func(t *testing.T, build generation.CharacterBuild, values map[string]any) {
				assert.NotEmpty(t, build.DeftExplorerSkill)
				skill := values["skills"].(map[string]any)[build.DeftExplorerSkill].(map[string]any)
				assert.InDelta(t, 2.0, skill["rank"], 1e-9)
			},
		},
	}
	for _, tc := range cases {
		t.Run("Happy path: "+tc.name, func(t *testing.T) {
			for _, fill := range []bool{false, true} {
				build := characterBuildFromSchema(t, tc.selection)
				tc.mutate(&build)
				order := generation.CharacterOrder{
					Name:    "Probe",
					Species: tc.selection.Species,
					Order:   []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"},
					Build:   &build,
				}
				var values map[string]any
				var violations int
				var err error
				if fill {
					values, violations, err = generation.BuildCharacterWithChoicesFill(tc.selection, order)
				} else {
					values, violations, err = generation.BuildCharacterWithChoices(tc.selection, order)
				}
				require.NoError(t, err)
				assert.Zero(t, violations)
				tc.check(t, build, values)
				tmpl := fifthTemplateFixture(t, "fifth_character_v1")
				assembled, err := generation.AssembleCharacter(tmpl, fixtureDAG(t, tmpl), plan.KindCharacter, values)
				require.NoError(t, err)
				assert.Empty(t, generation.CharacterSheetViolations(assembled))
			}
		})
	}
}

func checkMagicInitiateFilled(prefix string) func(*testing.T, generation.CharacterBuild, map[string]any) {
	return func(t *testing.T, build generation.CharacterBuild, values map[string]any) {
		t.Helper()
		cantrips := build.MagicInitiateCantrips
		spell := build.MagicInitiateSpell
		ability := build.MagicInitiateAbility
		if prefix == "Versatile" {
			cantrips = build.VersatileMagicInitiateCantrips
			spell = build.VersatileMagicInitiateSpell
			ability = build.VersatileMagicInitiateAbility
		}
		require.Len(t, cantrips, 2)
		require.NotEmpty(t, spell)
		require.NotEmpty(t, ability)
		names := spellNames(values)
		for _, name := range cantrips {
			assert.Contains(t, names, name)
			assert.NotContains(t, build.Cantrips, name)
			assert.NotContains(t, build.PreparedSpells, name)
		}
		assert.Contains(t, names, spell)
		assert.NotContains(t, build.Cantrips, spell)
		assert.NotContains(t, build.PreparedSpells, spell)
	}
}

func checkSkillFilled(field string) func(*testing.T, generation.CharacterBuild, map[string]any) {
	return func(t *testing.T, build generation.CharacterBuild, values map[string]any) {
		t.Helper()
		skill := ""
		switch field {
		case "Skillful":
			skill = build.Skillful
		case "KeenSenses":
			skill = build.KeenSenses
		}
		require.NotEmpty(t, skill)
		row := values["skills"].(map[string]any)[skill].(map[string]any)
		assert.InDelta(t, 1.0, row["rank"], 1e-9)
	}
}

func spellNames(values map[string]any) []string {
	names := make([]string, 0)
	for _, raw := range values["spells"].(map[string]any)["list"].([]any) {
		names = append(names, raw.(map[string]any)["name"].(string))
	}
	return names
}

func TestCharacterBuildSeededFillVariesFreeChoices(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	base := characterBuildFromSchema(t, selection)
	base.Skillful = ""
	base.VersatileFeat = ""
	base.Size = ""
	base.VersatileMagicInitiateList = ""
	base.VersatileMagicInitiateCantrips = nil
	base.VersatileMagicInitiateSpell = ""
	base.VersatileMagicInitiateAbility = ""
	run := func(seed int64) generation.CharacterBuild {
		build := base
		selection.Seed = seed
		order := generation.CharacterOrder{Name: "Probe", Species: selection.Species,
			Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
		_, violations, err := generation.BuildCharacterWithChoices(selection, order)
		require.NoError(t, err)
		assert.Zero(t, violations)
		return build
	}
	first := run(1)
	again := run(1)
	assert.Equal(t, first.Skillful, again.Skillful)
	assert.Equal(t, first.VersatileFeat, again.VersatileFeat)
	assert.Equal(t, first.Size, again.Size)
	seen := map[string]bool{}
	for seed := int64(1); seed <= 20; seed++ {
		build := run(seed)
		seen[build.Skillful+"|"+build.VersatileFeat+"|"+build.Size] = true
	}
	assert.Greater(t, len(seen), 1)
}

func TestCharacterBuildSeededEquipmentFill(t *testing.T) {
	selection := generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"}
	base := characterBuildFromSchema(t, selection)
	base.ClassEquipment = ""
	base.BackgroundEquipment = ""
	run := func(seed int64) generation.CharacterBuild {
		build := base
		selection.Seed = seed
		order := generation.CharacterOrder{Name: "Probe", Species: selection.Species,
			Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}, Build: &build}
		_, violations, err := generation.BuildCharacterWithChoicesFill(selection, order)
		require.NoError(t, err)
		assert.LessOrEqual(t, violations, 2)
		assert.NotEmpty(t, build.ClassEquipment)
		assert.NotEmpty(t, build.BackgroundEquipment)
		return build
	}
	first := run(1)
	again := run(1)
	assert.Equal(t, first.ClassEquipment, again.ClassEquipment)
	assert.Equal(t, first.BackgroundEquipment, again.BackgroundEquipment)
	seen := map[string]bool{}
	for seed := int64(1); seed <= 20; seed++ {
		build := run(seed)
		seen[build.ClassEquipment+"|"+build.BackgroundEquipment] = true
	}
	assert.Greater(t, len(seen), 1)
}
