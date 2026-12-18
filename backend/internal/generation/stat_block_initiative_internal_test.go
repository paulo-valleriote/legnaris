package generation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/template"
)

const enemy11Seed int64 = 4588886447071506206

func statBlockInitiativeSheet(dexterity int, traits ...map[string]any) map[string]any {
	rows := map[string]any{}
	for i, trait := range traits {
		rows[string(rune('a'+i))] = trait
	}
	return map[string]any{
		"abilities": map[string]any{
			characterAbilityDexterity: map[string]any{"score": dexterity},
		},
		"traits": rows,
	}
}

func statBlockInitiativeTemplate(t *testing.T) (*template.Template, *template.DAG) {
	t.Helper()
	templates := template.DefaultTemplates()
	for i := range templates {
		if templates[i].ID == "fifth_stat_block_v1" {
			dag, err := template.BuildDAG(templates[i].ID, templates[i].Fields, engine.NewFormulaEngine())
			require.NoError(t, err)
			return &templates[i], dag
		}
	}
	require.FailNow(t, "missing fifth stat block template")
	return nil, nil
}

func TestStatBlockInitiativeModifierFollowsDexterity(t *testing.T) {
	cr3 := challengeChoice{Value: 3}

	t.Run("Happy path: a positive dexterity modifier is used without proficiency", func(t *testing.T) {
		assert.Equal(t, 1, statBlockInitiativeModifier(statBlockInitiativeSheet(12), cr3))
		assert.Equal(t, 2, statBlockInitiativeModifier(statBlockInitiativeSheet(14), cr3))
	})

	t.Run("Edge: a dexterity score of 10 gives a zero modifier", func(t *testing.T) {
		assert.Equal(t, 0, statBlockInitiativeModifier(statBlockInitiativeSheet(10), cr3))
		assert.Equal(t, 0, statBlockInitiativeModifier(statBlockInitiativeSheet(11), cr3))
	})

	t.Run("Edge: a negative dexterity modifier is kept negative", func(t *testing.T) {
		assert.Equal(t, -1, statBlockInitiativeModifier(statBlockInitiativeSheet(8), cr3))
		assert.Equal(t, -2, statBlockInitiativeModifier(statBlockInitiativeSheet(6), cr3))
	})

	t.Run("Happy path: text that cites initiative adds the proficiency bonus", func(t *testing.T) {
		sheet := statBlockInitiativeSheet(14, map[string]any{
			"name": "Vigilant",
			"text": "The guardian adds its proficiency bonus to initiative rolls.",
		})
		assert.Equal(t, 5, statBlockInitiativeModifier(sheet, challengeChoice{Value: 5}))
	})

	t.Run("Edge: initiative cited in an action row is not a trait mention", func(t *testing.T) {
		sheet := statBlockInitiativeSheet(12)
		sheet["actions"] = map[string]any{
			"a": map[string]any{"name": "Initiative Strike", "notes": "Roll initiative first."},
		}
		assert.Equal(t, 1, statBlockInitiativeModifier(sheet, challengeChoice{Value: 3}))
		assert.Equal(t, InitiativeSourceDexterity, StatBlockInitiativeSource(sheet))
	})
}

func TestStatBlockInitiativeIsOnlySetForStatBlockTemplates(t *testing.T) {
	t.Run("Edge: a template without a challenge rating gets no initiative section, even for an NPC", func(t *testing.T) {
		templates := template.DefaultTemplates()
		var character *template.Template
		for i := range templates {
			if templates[i].ID == "fifth_character_v1" {
				character = &templates[i]
			}
		}
		require.NotNil(t, character)
		resolved := resolvedSelectionValues(character, plan.KindNPC, map[string]any{}, Selection{})
		assert.NotContains(t, resolved, statBlockInitiativeSection)
	})

	t.Run("Happy path: a stat block NPC gets the code's initiative modifier", func(t *testing.T) {
		tmpl, _ := statBlockInitiativeTemplate(t)
		sheet := statBlockInitiativeSheet(12)
		resolved := resolvedSelectionValues(tmpl, plan.KindNPC, sheet, Selection{Challenge: challengeChoice{Value: 3}})
		initiative := resolved[statBlockInitiativeSection].(map[string]any)
		assert.Equal(t, 1, initiative[statBlockInitiativeModifierKey])
	})
}

func TestStatBlockProficiencyFollowsChallengeRating(t *testing.T) {
	t.Run("Happy path: a fractional challenge rating keeps the base proficiency of 2", func(t *testing.T) {
		assert.Equal(t, 2, statBlockProficiency(challengeChoice{Value: 0.25}))
		assert.Equal(t, 2, statBlockProficiency(challengeChoice{Value: 0}))
	})

	t.Run("Happy path: challenge rating 5 gives proficiency 3 and challenge rating 17 gives 6", func(t *testing.T) {
		assert.Equal(t, 3, statBlockProficiency(challengeChoice{Value: 5}))
		assert.Equal(t, 6, statBlockProficiency(challengeChoice{Value: 17}))
	})
}

func TestStatBlockInitiativeSourceNamesTheRule(t *testing.T) {
	t.Run("Happy path: a sheet without an initiative mention is sourced to dexterity", func(t *testing.T) {
		sheet := statBlockInitiativeSheet(12, map[string]any{"name": "Armored", "text": "Resistant to fire."})
		assert.Equal(t, "dexterity", StatBlockInitiativeSource(sheet))
	})

	t.Run("Happy path: a sheet whose trait cites initiative is sourced to dexterity plus proficiency", func(t *testing.T) {
		sheet := statBlockInitiativeSheet(12, map[string]any{"name": "Quick Reflexes", "text": "Initiative rolls succeed on a tie."})
		assert.Equal(t, "dexterity+proficiency", StatBlockInitiativeSource(sheet))
	})
}

func enemy11Raw(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "stat_block_checker", "enemy11_clockwork_sentry_raw.json"))
	require.NoError(t, err)
	return raw
}

func enemy11Selection(t *testing.T, tmpl *template.Template, concept string) Selection {
	t.Helper()
	selection, err := StatBlockSelection(tmpl, concept, enemy11Seed, nil, "")
	require.NoError(t, err)
	return selection
}

func TestStatBlockInitiativeReproducesEnemyEleven(t *testing.T) {
	tmpl, dag := statBlockInitiativeTemplate(t)
	concept := "A clockwork sentry, a brass guardian with a spinning blade and a cracked crystal core, built to protect a sealed archive."
	selection := enemy11Selection(t, tmpl, concept)

	schema, err := OutputSchema(tmpl, plan.KindEnemy)
	require.NoError(t, err)
	assert.NotContains(t, string(schema), `"initiative"`)

	t.Run("Error: a model that still writes initiative.modifier 2 is rejected at parse", func(t *testing.T) {
		_, err := parseAndAssemble(tmpl, dag, plan.KindEnemy, concept, enemy11Raw(t), selection)
		require.Error(t, err)
		assert.ErrorContains(t, err, "does not allow")
	})

	t.Run("Happy path: without the model's initiative, code derives modifier 1 and score 11 from dexterity 12", func(t *testing.T) {
		var object map[string]any
		require.NoError(t, json.Unmarshal(enemy11Raw(t), &object))
		delete(object, "initiative")
		raw, err := json.Marshal(object)
		require.NoError(t, err)

		sheet, err := parseAndAssemble(tmpl, dag, plan.KindEnemy, concept, raw, selection)
		require.NoError(t, err)
		initiative := sheet["initiative"].(map[string]any)
		assert.InDelta(t, 1.0, initiative["modifier"], 1e-9)
		assert.InDelta(t, 11.0, initiative["score"], 1e-9)
		assert.Empty(t, DeliveredSheetViolations(plan.KindEnemy, sheet))
		assert.Equal(t, InitiativeSourceDexterity, StatBlockInitiativeSource(sheet))
	})

	t.Run("Edge: the delivery check still flags an illegal initiative modifier as a safety net", func(t *testing.T) {
		sheet := statBlockInitiativeSheet(12)
		sheet["initiative"] = map[string]any{"modifier": 2.0, "score": 12.0}
		issues := statBlockInitiativeIssues(sheet, map[string]int{characterAbilityDexterity: 1}, 2)
		require.Len(t, issues, 1)
		assert.Contains(t, issues[0].String(), "initiative.modifier 2 should be 1 or 3")
	})
}
