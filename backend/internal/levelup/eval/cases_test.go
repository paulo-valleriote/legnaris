package eval_test

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

func hasFeatureByLevel(class catalog.Class, level int, names ...string) bool {
	for _, row := range class.Levels {
		if row.Level > level {
			break
		}
		for _, feature := range row.Features {
			if slices.Contains(names, feature) {
				return true
			}
		}
	}
	return false
}

func expectedSaveProf(class catalog.Class, level int) map[string]bool {
	prof := map[string]bool{}
	for _, save := range class.Saves {
		prof[save] = true
	}
	if hasFeatureByLevel(class, level, "Disciplined Survivor") {
		for _, ability := range testAbilities {
			prof[ability] = true
		}
	}
	if hasFeatureByLevel(class, level, "Slippery Mind") {
		prof["wisdom"], prof["charisma"] = true, true
	}
	return prof
}

func valueAt(t *testing.T, data map[string]any, path ...string) any {
	t.Helper()
	value, ok := maputils.Get(data, path)
	require.True(t, ok, "%v", path)
	return value
}

func findCase(t *testing.T, cases []eval.Case, id string) eval.Case {
	t.Helper()
	index := slices.IndexFunc(cases, func(c eval.Case) bool { return c.ID == id })
	require.GreaterOrEqual(t, index, 0, id)
	return cases[index]
}

func simulateCase(t *testing.T, registry *template.Registry, c eval.Case) map[string]any {
	t.Helper()
	stored, err := eval.BuildSheet(registry, c)
	require.NoError(t, err, c.ID)
	sheets := eval.NewSheets(registry, stored, logger.NewLogger(100))
	simulation, err := levelup.NewService(sheets).Simulate(context.Background(), levelup.Command{
		SheetID: eval.SheetID, OwnerID: eval.OwnerID,
	})
	require.NoError(t, err, c.ID)
	return simulation.Derived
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
			saveProf := expectedSaveProf(class, c.Level)
			for _, ability := range testAbilities {
				assert.EqualValues(t, 2, valueAt(t, stored.Data, "abilities", ability, "mod"), "%s %s", c.ID, ability)
				total := 2
				if saveProf[ability] {
					total += profBonus
				}
				assert.EqualValues(t, total, valueAt(t, stored.Data, "saves", ability, "total"), "%s %s", c.ID, ability)
			}
			jackWant := 0
			if hasFeatureByLevel(class, c.Level, "Jack of All Trades") {
				jackWant = 1
			}
			assert.EqualValues(t, jackWant, valueAt(t, stored.Data, "identity", "jackOfAllTrades"), c.ID)
			hitDie := class.HitDie
			maximumWant := hitDie + 2*c.Level + (hitDie/2+1)*(c.Level-1)
			if class.ID == "sorcerer" && c.Level >= 3 {
				maximumWant += c.Level
			}
			assert.EqualValues(t, maximumWant, valueAt(t, stored.Data, "combat", "hp", "max"), c.ID)
			assert.EqualValues(t, maximumWant, valueAt(t, stored.Data, "combat", "hp", "current"), c.ID)
			assert.EqualValues(t, profBonus, valueAt(t, stored.Data, "identity", "proficiencyBonus"), c.ID)
			armorClassWant := 12
			if class.ID == "barbarian" || class.ID == "monk" || (class.ID == "sorcerer" && c.Level >= 3) {
				armorClassWant = 14
			}
			assert.EqualValues(t, armorClassWant, valueAt(t, stored.Data, "armor", "armorClass"), c.ID)
			speedWant := 30 + catalog.SpeedBonus(class.ID, catalog.WornArmor{Unarmored: class.ID != "barbarian"}, c.Level)
			if class.ID == "ranger" && c.Level >= 6 {
				speedWant += 10
			}
			assert.EqualValues(t, speedWant, valueAt(t, stored.Data, "combat", "speed", "total"), c.ID)
			saveDCWant := 0
			if class.SpellcastingAbility != "" {
				saveDCWant = 10 + profBonus
			}
			assert.EqualValues(t, saveDCWant, valueAt(t, stored.Data, "spellcasting", "saveDC"), c.ID)
			row, ok := class.AtLevel(c.Level)
			require.True(t, ok, c.ID)
			for slot := 1; slot <= 9; slot++ {
				key := fmt.Sprintf("slot%d", slot)
				want := row.SpellSlots[strconv.Itoa(slot)]
				assert.EqualValues(t, want, valueAt(t, stored.Data, "spellcasting", key, "total"), "%s %s", c.ID, key)
				assert.EqualValues(t, want, valueAt(t, stored.Data, "spellcasting", key, "remaining"), "%s %s", c.ID, key)
			}
			assert.EqualValues(t, row.PreparedSpells, valueAt(t, stored.Data, "spellcasting", "preparedLimit"), c.ID)
			assert.EqualValues(t, row.PactSlots, valueAt(t, stored.Data, "spellcasting", "pact", "count"), c.ID)
			assert.EqualValues(t, row.SlotLevel, valueAt(t, stored.Data, "spellcasting", "pact", "level"), c.ID)
			assert.EqualValues(t, row.PactSlots, valueAt(t, stored.Data, "spellcasting", "pact", "remaining"), c.ID)
		}
	})
	t.Run("Happy path: the level 3 Bard carries Jack of All Trades and its skill totals", func(t *testing.T) {
		stored, err := eval.BuildSheet(registry, findCase(t, cases, "bard-3-en"))
		require.NoError(t, err)
		assert.EqualValues(t, 1, valueAt(t, stored.Data, "identity", "jackOfAllTrades"))
		assert.EqualValues(t, 3, valueAt(t, stored.Data, "skills", "acrobatics", "total"))
	})
	t.Run("Happy path: the level 7 Monk simulation reports 59 hit points, not 43", func(t *testing.T) {
		derived := simulateCase(t, registry, findCase(t, cases, "monk-7-pt-BR"))
		assert.EqualValues(t, 59, valueAt(t, derived, "combat", "hp", "max"))
		assert.EqualValues(t, 59, valueAt(t, derived, "combat", "hp", "current"))
	})
	t.Run("Happy path: the level 16 Wizard simulation reports save DC 16, not 14", func(t *testing.T) {
		derived := simulateCase(t, registry, findCase(t, cases, "wizard-16-en"))
		assert.EqualValues(t, 16, valueAt(t, derived, "spellcasting", "saveDC"))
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
