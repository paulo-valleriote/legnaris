package eval_test

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/levelup/eval"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const casesPath = "../../../../evals/levelup/cases.json"

var testAbilities = []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}

func findCaseClass(t *testing.T, name string) catalog.Class {
	t.Helper()
	for _, class := range catalog.MustLoad().Classes {
		if strings.EqualFold(class.Name, name) {
			return class
		}
	}
	require.FailNow(t, "unknown class "+name)
	return catalog.Class{}
}

func TestBuildSheet_DerivedValues(t *testing.T) {
	cases, err := eval.LoadCases(casesPath)
	require.NoError(t, err)
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	require.NoError(t, err)

	t.Run("Happy path: every case carries the derived values and class inputs its class and level imply", func(t *testing.T) {
		for _, c := range cases {
			class := findCaseClass(t, c.Class)
			stored, err := eval.BuildSheet(registry, c)
			require.NoError(t, err, c.ID)
			profBonus := 2 + (c.Level-1)/4
			for _, ability := range testAbilities {
				modifier, ok := maputils.Get(stored.Data, []string{"abilities", ability, "mod"})
				require.True(t, ok, "%s %s", c.ID, ability)
				assert.EqualValues(t, 2, modifier, "%s %s", c.ID, ability)
				total, ok := maputils.Get(stored.Data, []string{"saves", ability, "total"})
				require.True(t, ok, "%s %s", c.ID, ability)
				wanted := 2
				if slices.Contains(class.Saves, ability) {
					wanted += profBonus
				}
				assert.EqualValues(t, wanted, total, "%s %s", c.ID, ability)
			}
			hitDie := class.HitDie
			maximumWant := hitDie + 2*c.Level + (hitDie/2+1)*(c.Level-1)
			if class.ID == "sorcerer" && c.Level >= 3 {
				maximumWant += c.Level
			}
			maximum, ok := maputils.Get(stored.Data, []string{"combat", "hp", "max"})
			require.True(t, ok, c.ID)
			assert.EqualValues(t, maximumWant, maximum, c.ID)
			current, ok := maputils.Get(stored.Data, []string{"combat", "hp", "current"})
			require.True(t, ok, c.ID)
			assert.EqualValues(t, maximum, current, c.ID)
			proficiency, ok := maputils.Get(stored.Data, []string{"identity", "proficiencyBonus"})
			require.True(t, ok, c.ID)
			assert.EqualValues(t, profBonus, proficiency, c.ID)
			armorClassWant := 12
			if class.ID == "barbarian" || class.ID == "monk" || (class.ID == "sorcerer" && c.Level >= 3) {
				armorClassWant = 14
			}
			armorClass, ok := maputils.Get(stored.Data, []string{"armor", "armorClass"})
			require.True(t, ok, c.ID)
			assert.EqualValues(t, armorClassWant, armorClass, c.ID)
			speed, ok := maputils.Get(stored.Data, []string{"combat", "speed", "total"})
			require.True(t, ok, c.ID)
			speedBonus := catalog.SpeedBonus(class.ID, catalog.WornArmor{Unarmored: class.ID != "barbarian"}, c.Level)
			assert.EqualValues(t, 30+speedBonus, speed, c.ID)
			saveDC, ok := maputils.Get(stored.Data, []string{"spellcasting", "saveDC"})
			require.True(t, ok, c.ID)
			if class.SpellcastingAbility == "" {
				assert.EqualValues(t, 0, saveDC, c.ID)
			} else {
				assert.EqualValues(t, 10+profBonus, saveDC, c.ID)
			}
		}
	})
	t.Run("Happy path: the level 7 Monk simulation reports 59 hit points, not 43", func(t *testing.T) {
		index := slices.IndexFunc(cases, func(c eval.Case) bool { return c.ID == "monk-7-pt-BR" })
		require.GreaterOrEqual(t, index, 0)
		stored, err := eval.BuildSheet(registry, cases[index])
		require.NoError(t, err)
		sheets := eval.NewSheets(registry, stored, logger.NewLogger(100))
		simulation, err := levelup.NewService(sheets).Simulate(context.Background(), levelup.Command{
			SheetID: eval.SheetID, OwnerID: eval.OwnerID,
		})
		require.NoError(t, err)
		maximum, ok := maputils.Get(simulation.Derived, []string{"combat", "hp", "max"})
		require.True(t, ok)
		assert.EqualValues(t, 59, maximum)
		current, ok := maputils.Get(simulation.Derived, []string{"combat", "hp", "current"})
		require.True(t, ok)
		assert.EqualValues(t, 59, current)
	})
	t.Run("Happy path: the level 16 Wizard simulation reports save DC 16, not 14", func(t *testing.T) {
		index := slices.IndexFunc(cases, func(c eval.Case) bool { return c.ID == "wizard-16-en" })
		require.GreaterOrEqual(t, index, 0)
		stored, err := eval.BuildSheet(registry, cases[index])
		require.NoError(t, err)
		sheets := eval.NewSheets(registry, stored, logger.NewLogger(100))
		simulation, err := levelup.NewService(sheets).Simulate(context.Background(), levelup.Command{
			SheetID: eval.SheetID, OwnerID: eval.OwnerID,
		})
		require.NoError(t, err)
		saveDC, ok := maputils.Get(simulation.Derived, []string{"spellcasting", "saveDC"})
		require.True(t, ok)
		assert.EqualValues(t, 16, saveDC)
	})
}

func TestCases(t *testing.T) {
	t.Run("Error: a missing file, an unknown field or no case", func(t *testing.T) {
		for _, content := range []string{"", `[{"id":"a","clas":"Bard"}]`, `[]`} {
			path := filepath.Join(t.TempDir(), "cases.json")
			if content != "" {
				require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			}
			_, err := eval.LoadCases(path)
			assert.Error(t, err, content)
		}
	})
	t.Run("Happy path: the cases ask every kind of choice, across the 12 classes and both locales", func(t *testing.T) {
		cases, err := eval.LoadCases(casesPath)
		require.NoError(t, err)
		registry, err := template.BuildRegistry(engine.NewFormulaEngine())
		require.NoError(t, err)
		classes, locales, ids := map[string]bool{}, map[string]bool{}, map[string]bool{}
		asked, longest := map[string]bool{}, 0
		for _, c := range cases {
			stored, err := eval.BuildSheet(registry, c)
			require.NoError(t, err, c.ID)
			sheets := eval.NewSheets(registry, stored, logger.NewLogger(100))
			plan, err := levelup.NewService(sheets).Simulate(context.Background(), levelup.Command{SheetID: eval.SheetID, OwnerID: eval.OwnerID})
			require.NoError(t, err, c.ID)
			assert.NotEmpty(t, plan.Plan.Choices, c.ID)
			assert.Empty(t, plan.Plan.Unsupported, c.ID)
			for _, choice := range plan.Plan.Choices {
				asked[choice.ID] = true
				if choice.ID == "signature" || strings.HasPrefix(choice.ID, "mastery_") {
					assert.Greater(t, len(choice.Options), choice.Count, c.ID)
				}
			}
			longest = max(longest, utf8.RuneCountInString(c.Request))
			classes[c.Class], locales[c.Locale], ids[c.ID] = true, true, true
		}
		assert.ElementsMatch(t, []string{"cantrips", "eldritch_invocations", "evocation_savant", "expertise", "feat", "feature_option",
			"fighting_style", "magical_discoveries", "mastery_level1", "mastery_level2", "metamagic", "mystic_arcanum", "prepared_spells",
			"signature", "skills", "spellbook", "subclass", "weapon_mastery"}, slices.Collect(maps.Keys(asked)))
		assert.Equal(t, assistant.MaxRequestRunes, longest)
		assert.Len(t, cases, 48)
		assert.Len(t, ids, 48)
		assert.Len(t, classes, 12)
		assert.Equal(t, map[string]bool{"en": true, "pt-BR": true}, locales)
	})
}
