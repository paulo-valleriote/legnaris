//go:build !race

package generation

import (
	"fmt"
	"os"
	"testing"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterSheetViolationsDetectMathContradictions(t *testing.T) {
	cases := []struct {
		name   string
		want   string
		mutate func(sheet map[string]any)
	}{
		{
			name: "Error: ability modifier does not match the score",
			want: "abilities.strength.mod",
			mutate: func(sheet map[string]any) {
				sheetObject(sheetObject(sheet["abilities"])["strength"])["mod"] = 9.0
			},
		},
		{
			name: "Error: ability score outside the legal range",
			want: "abilities.intelligence.score",
			mutate: func(sheet map[string]any) {
				sheetObject(sheetObject(sheet["abilities"])["intelligence"])["score"] = 31.0
			},
		},
		{
			name: "Error: saving throw total does not match mod plus proficiency",
			want: "saves.dexterity.total",
			mutate: func(sheet map[string]any) {
				row := sheetObject(sheetObject(sheet["saves"])["dexterity"])
				row["total"] = sheetNumber(row["total"]) + 1
			},
		},
		{
			name: "Error: skill total does not match its ability",
			want: "skills.stealth.total",
			mutate: func(sheet map[string]any) {
				row := sheetObject(sheetObject(sheet["skills"])["stealth"])
				row["total"] = sheetNumber(row["total"]) + 1
			},
		},
		{
			name: "Error: passive perception does not match the skill",
			want: "passive.perception",
			mutate: func(sheet map[string]any) {
				row := sheetObject(sheet["passive"])
				row["perception"] = sheetNumber(row["perception"]) + 2
			},
		},
		{
			name: "Error: hit point maximum does not match the formula",
			want: "combat.hp.max",
			mutate: func(sheet map[string]any) {
				hp := sheetObject(sheetObject(sheet["combat"])["hp"])
				hp["max"] = sheetNumber(hp["max"]) + 3
			},
		},
		{
			name: "Error: current hit points are zero",
			want: "combat.hp.current",
			mutate: func(sheet map[string]any) {
				sheetObject(sheetObject(sheet["combat"])["hp"])["current"] = 0.0
			},
		},
		{
			name: "Error: armor class does not match the armor formula",
			want: "armor.armorClass",
			mutate: func(sheet map[string]any) {
				armor := sheetObject(sheet["armor"])
				armor["armorClass"] = sheetNumber(armor["armorClass"]) + 1
			},
		},
		{
			name: "Error: initiative does not add the alert proficiency bonus",
			want: "combat.initiative.total",
			mutate: func(sheet map[string]any) {
				initiative := sheetObject(sheetObject(sheet["combat"])["initiative"])
				initiative["total"] = sheetNumber(initiative["total"]) + 1
			},
		},
		{
			name: "Error: attack to hit is wrong",
			want: "attacks.",
			mutate: func(sheet map[string]any) {
				row := firstSheetRow(sheet, "attacks")
				row["toHit"] = sheetNumber(row["toHit"]) + 1
			},
		},
		{
			name: "Error: attack damage bonus is wrong",
			want: "damageBonus",
			mutate: func(sheet map[string]any) {
				row := firstSheetRow(sheet, "attacks")
				row["damageBonus"] = sheetNumber(row["damageBonus"]) + 1
			},
		},
		{
			name: "Error: spellcasting ability mod is wrong",
			want: "spellcasting.abilityMod",
			mutate: func(sheet map[string]any) {
				row := sheetObject(sheet["spellcasting"])
				row["abilityMod"] = sheetNumber(row["abilityMod"]) + 1
			},
		},
		{
			name: "Error: spell save DC is wrong",
			want: "spellcasting.saveDC",
			mutate: func(sheet map[string]any) {
				row := sheetObject(sheet["spellcasting"])
				row["saveDC"] = sheetNumber(row["saveDC"]) + 1
			},
		},
		{
			name: "Error: spell attack bonus is wrong",
			want: "spellcasting.attack",
			mutate: func(sheet map[string]any) {
				row := sheetObject(sheet["spellcasting"])
				row["attack"] = sheetNumber(row["attack"]) + 1
			},
		},
		{
			name: "Error: spells without a spellcasting ability",
			want: "no spellcasting ability",
			mutate: func(sheet map[string]any) {
				row := sheetObject(sheet["spellcasting"])
				for _, ability := range characterAbilities {
					row["ability"+characterUpperFirst(ability)] = 0.0
				}
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			sheet := legalSheetForVerify(t)
			testCase.mutate(sheet)
			issues := CharacterSheetViolations(sheet)
			require.NotEmpty(t, issues)
			assert.Contains(t, joinIssues(issues), testCase.want)
		})
	}
}

func TestStatBlockSheetViolationsDetectMathContradictions(t *testing.T) {
	cases := []struct {
		name   string
		want   string
		mutate func(sheet map[string]any)
	}{
		{
			name: "Error: proficiency bonus does not match the challenge rating",
			want: "identity.proficiencyBonus",
			mutate: func(sheet map[string]any) {
				sheetObject(sheet["identity"])["proficiencyBonus"] = 5.0
			},
		},
		{
			name: "Error: ability modifier does not match the score",
			want: "abilities.strength.mod",
			mutate: func(sheet map[string]any) {
				sheetObject(sheetObject(sheet["abilities"])["strength"])["mod"] = 0.0
			},
		},
		{
			name: "Error: hit point maximum does not match the dice",
			want: "hitPoints.maximum",
			mutate: func(sheet map[string]any) {
				sheetObject(sheet["hitPoints"])["maximum"] = 40.0
			},
		},
		{
			name: "Error: current hit points are zero",
			want: "hitPoints.current",
			mutate: func(sheet map[string]any) {
				sheetObject(sheet["hitPoints"])["current"] = 0.0
			},
		},
		{
			name: "Error: armor class does not match the armor formula",
			want: "armor.armorClass",
			mutate: func(sheet map[string]any) {
				sheetObject(sheet["armor"])["armorClass"] = 18.0
			},
		},
		{
			name: "Error: initiative score does not match the modifier",
			want: "initiative.score",
			mutate: func(sheet map[string]any) {
				sheetObject(sheet["initiative"])["score"] = 20.0
			},
		},
		{
			name: "Error: initiative modifier is neither dexterity nor dexterity plus proficiency",
			want: "initiative.modifier",
			mutate: func(sheet map[string]any) {
				row := sheetObject(sheet["initiative"])
				row["modifier"] = 7.0
				row["score"] = 17.0
			},
		},
		{
			name: "Error: attack to hit is wrong",
			want: "actions.Dagger.toHit",
			mutate: func(sheet map[string]any) {
				firstSheetRow(sheet, "actions")["toHit"] = 9.0
			},
		},
		{
			name: "Error: weapon damage die contradicts the catalog",
			want: "actions.Dagger.damage die 1d6 should be 1d4",
			mutate: func(sheet map[string]any) {
				firstSheetRow(sheet, "actions")["damage"] = "1d6+3"
			},
		},
		{
			name: "Error: weapon damage bonus contradicts the ability",
			want: "actions.Dagger.damage bonus",
			mutate: func(sheet map[string]any) {
				firstSheetRow(sheet, "actions")["damage"] = "1d4+1"
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			sheet := legalStatBlockSheetForVerify()
			testCase.mutate(sheet)
			issues := StatBlockSheetViolations(sheet)
			require.NotEmpty(t, issues)
			assert.Contains(t, joinIssues(issues), testCase.want)
		})
	}
}

func TestStatBlockSheetViolationsAcceptsInitiativeExceptions(t *testing.T) {
	t.Run("Happy path: initiative equals the dexterity modifier plus proficiency bonus", func(t *testing.T) {
		sheet := legalStatBlockSheetForVerify()
		row := sheetObject(sheet["initiative"])
		row["modifier"] = 4.0
		row["score"] = 14.0
		assert.Empty(t, StatBlockSheetViolations(sheet))
	})

	t.Run("Happy path: a record that mentions initiative allows a special modifier", func(t *testing.T) {
		sheet := legalStatBlockSheetForVerify()
		row := sheetObject(sheet["initiative"])
		row["modifier"] = 7.0
		row["score"] = 17.0
		sheet["traits"] = map[string]any{
			"r00000000000000000000000000000000": map[string]any{
				"name": "Alert", "text": "The scout has a +5 bonus to Initiative.",
			},
		}
		assert.Empty(t, StatBlockSheetViolations(sheet))
	})
}

func TestDeliveredSheetViolationsDispatchesByKind(t *testing.T) {
	statBlock := legalStatBlockSheetForVerify()
	sheetObject(statBlock["hitPoints"])["current"] = 0.0
	issues := DeliveredSheetViolations(plan.KindEnemy, statBlock)
	require.NotEmpty(t, issues)
	assert.Contains(t, joinIssues(issues), "hitPoints.current")

	character := legalSheetForVerify(t)
	assert.Empty(t, DeliveredSheetViolations(plan.KindCharacter, character))
}

func TestCharacterSheetFeatureTextGaps(t *testing.T) {
	sheet := legalSheetForVerify(t)
	for _, raw := range sheetRows(sheetObject(sheet["features"])["list"]) {
		sheetObject(raw)["text"] = "Rules text."
	}
	assert.Empty(t, CharacterSheetFeatureTextGaps(sheet))

	row := sheetObject(sheetRows(sheetObject(sheet["features"])["list"])[0])
	row["text"] = ""
	gaps := CharacterSheetFeatureTextGaps(sheet)
	require.Len(t, gaps, 1)
	assert.Contains(t, gaps[0], "text is empty")
}

func TestCharacterSheetViolationsExhaustiveBuilds(t *testing.T) {
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	require.NoError(t, err)
	tmpl, ok := registry.FetchByID("fifth_character_v1")
	require.True(t, ok)
	dag, ok := registry.DAG("fifth_character_v1")
	require.True(t, ok)

	classes := catalog.MustLoad().Classes
	species := catalog.MustLoadSpecies().Species
	backgrounds := catalog.MustLoadBackgrounds().Backgrounds
	require.NotEmpty(t, classes)
	require.NotEmpty(t, species)
	require.NotEmpty(t, backgrounds)

	for classIndex, class := range classes {
		for _, level := range []int{1, 5, 11, 20} {
			name := fmt.Sprintf("%s level %d", class.Name, level)
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				selection := Selection{
					Class:      class.Name,
					Species:    species[(classIndex+level)%len(species)].Name,
					Background: backgrounds[(classIndex+level)%len(backgrounds)].Name,
					Level:      level,
					Seed:       7,
				}
				assertLegalCharacterBuild(t, tmpl, dag, selection)
			})
		}
	}

	for _, speciesEntry := range species {
		for _, background := range backgrounds {
			name := fmt.Sprintf("%s %s level 5", speciesEntry.Name, background.Name)
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				selection := Selection{
					Class:      classes[(len(speciesEntry.Name)+len(background.Name))%len(classes)].Name,
					Species:    speciesEntry.Name,
					Background: background.Name,
					Level:      5,
					Seed:       7,
				}
				assertLegalCharacterBuild(t, tmpl, dag, selection)
			})
		}
	}
}

func TestCharacterSheetViolationsFullClassLevelMatrix(t *testing.T) {
	if os.Getenv("EXHAUSTIVE_SHEET_MATRIX") != "1" {
		t.Skip("set EXHAUSTIVE_SHEET_MATRIX=1 to run every class at every level")
	}
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	require.NoError(t, err)
	tmpl, ok := registry.FetchByID("fifth_character_v1")
	require.True(t, ok)
	dag, ok := registry.DAG("fifth_character_v1")
	require.True(t, ok)
	classes := catalog.MustLoad().Classes
	species := catalog.MustLoadSpecies().Species
	backgrounds := catalog.MustLoadBackgrounds().Backgrounds
	for classIndex, class := range classes {
		for level := 1; level <= 20; level++ {
			name := fmt.Sprintf("%s level %d", class.Name, level)
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				selection := Selection{
					Class:      class.Name,
					Species:    species[(classIndex+level)%len(species)].Name,
					Background: backgrounds[(classIndex+level)%len(backgrounds)].Name,
					Level:      level,
					Seed:       7,
				}
				assertLegalCharacterBuild(t, tmpl, dag, selection)
			})
		}
	}
}

func assertLegalCharacterBuild(t *testing.T, tmpl *template.Template, dag *template.DAG, selection Selection) {
	t.Helper()
	order := CharacterOrder{
		Name:    "Probe",
		Species: selection.Species,
		Order:   abilityOrderForClass(selection.Class),
		Build:   &CharacterBuild{Class: selection.Class},
	}
	values, _, err := BuildCharacterWithChoicesFill(selection, order)
	require.NoError(t, err)
	assembled, err := AssembleCharacter(tmpl, dag, plan.KindCharacter, values)
	require.NoError(t, err)
	assert.Empty(t, CharacterSheetViolations(assembled))
}

func abilityOrderForClass(name string) []string {
	order := make([]string, 0, len(characterAbilities))
	seen := map[string]bool{}
	for _, class := range catalog.MustLoad().Classes {
		if class.Name != name {
			continue
		}
		for _, ability := range class.PrimaryAbility {
			if !seen[ability] {
				order = append(order, ability)
				seen[ability] = true
			}
		}
		break
	}
	for _, ability := range characterAbilities {
		if !seen[ability] {
			order = append(order, ability)
			seen[ability] = true
		}
	}
	return order
}

func legalStatBlockSheetForVerify() map[string]any {
	scores := map[string]int{
		"strength": 16, "dexterity": 14, "constitution": 14,
		"intelligence": 10, "wisdom": 12, "charisma": 8,
	}
	abilities := map[string]any{}
	saves := map[string]any{}
	skills := map[string]any{}
	mods := map[string]int{}
	for _, ability := range characterAbilities {
		mods[ability] = abilityModifier(scores[ability])
		abilities[ability] = map[string]any{"score": float64(scores[ability]), "mod": float64(mods[ability])}
		saves[ability] = map[string]any{"prof": 0.0, "misc": 0.0, "total": float64(mods[ability])}
	}
	for _, skill := range characterSkills {
		skills[skill] = map[string]any{"rank": 0.0, "misc": 0.0, "total": float64(mods[characterSheetSkillAbilities[skill]])}
	}
	actions := map[string]any{
		"r00000000000000000000000000000000": map[string]any{
			"name": "Dagger", "position": 0.0, "toHit": 4.0, "proficient": 1.0, "misc": 0.0,
			"damage": "1d4+2 piercing", "notes": "Melee or ranged attack.",
			"abilityStrength": 0.0, "abilityDexterity": 1.0, "abilityConstitution": 0.0,
			"abilityIntelligence": 0.0, "abilityWisdom": 0.0, "abilityCharisma": 0.0,
		},
	}
	return map[string]any{
		"identity":   map[string]any{"challengeRating": 1.0, "proficiencyBonus": 2.0, "name": "Probe"},
		"abilities":  abilities,
		"saves":      saves,
		"skills":     skills,
		"hitPoints":  map[string]any{"count": 2.0, "size": 8.0, "conBonus": 4.0, "maximum": 13.0, "current": 13.0, "temp": 0.0},
		"armor":      map[string]any{"choiceNone": 1.0, "base": 0.0, "shield": 0.0, "misc": 0.0, "armorClass": 12.0},
		"initiative": map[string]any{"modifier": 2.0, "score": 12.0},
		"actions":    actions,
	}
}

func firstSheetRow(sheet map[string]any, section string) map[string]any {
	rows := sheetRows(sheetObject(sheet[section])["list"])
	if len(rows) == 0 {
		rows = sheetRows(sheet[section])
	}
	if len(rows) == 0 {
		return map[string]any{}
	}
	return sheetObject(rows[0])
}

func joinIssues(issues []string) string {
	joined := ""
	for _, issue := range issues {
		joined += issue + "\n"
	}
	return joined
}
