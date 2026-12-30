package levelup_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const marker = "zzprivate"

func retriever(t *testing.T) rules.Retriever {
	t.Helper()
	corpus, err := rules.Load()
	require.NoError(t, err)
	return rules.Retriever{Text: rules.NewIndex(corpus.Passages)}
}

func (r rig) toolset(t *testing.T, target *sheet.Sheet) *levelup.Toolset {
	t.Helper()
	service, _ := r.service(t, target, nil)
	return levelup.NewToolset(service, retriever(t), sheetID, ownerID)
}

func poison(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			typed[key] = poison(child)
		}
		return typed
	case string:
		return marker + " " + typed
	}
	return value
}

func arguments(t *testing.T, picks levelup.Picks) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"picks": picks})
	require.NoError(t, err)
	return raw
}

func TestToolSpecs(t *testing.T) {
	t.Run("Happy path: four tools with closed object parameters and no sheet id", func(t *testing.T) {
		specs, err := levelup.ToolSpecs()
		require.NoError(t, err)
		var names []string
		for _, spec := range specs {
			names = append(names, spec.Name)
			var parameters map[string]any
			require.NoError(t, json.Unmarshal(spec.Parameters, &parameters))
			assert.Equal(t, false, parameters["additionalProperties"], spec.Name)
			assert.NotContains(t, string(spec.Parameters), "sheet")
		}
		assert.Equal(t, []string{
			levelup.ToolPlan, levelup.ToolSimulate, levelup.ToolValidate, levelup.ToolSearchRules,
		}, names)
	})
}

func TestToolset_ResultsCarryNoSheetText(t *testing.T) {
	r := newRig(t)
	cases := []struct {
		name, class, subclass, species string
		level                          int
		poisonIdentity                 bool
	}{
		{name: "Happy path: a Cleric taking a feat", class: "Cleric", subclass: "Life Domain", species: "Dwarf", level: 3},
		{name: "Happy path: a Paladin with a resource to raise", class: "Paladin", subclass: "Oath of Devotion", species: "Human", level: 10},
		{name: "Happy path: a Wizard preparing from a spellbook", class: "Wizard", subclass: "Evoker", species: "Elf", level: 4},
		{name: "Edge: a subclass and species outside the catalog", class: "Fighter", level: 4, poisonIdentity: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			updates := merge(
				map[string]any{"identity.class": tc.class, "identity.subclass": tc.subclass, "identity.species": tc.species, "identity.level": tc.level},
				record("features", "1", map[string]any{"name": "Secret Pact", "source": "Home", "text": "Secret"}),
				record("spells", "2", map[string]any{"name": "Secret Spell", "level": 1, "notes": "Secret"}),
				record("resources", "3", map[string]any{"name": "Lay On Hands", "max": tc.level * 5}),
				record("resources", "4", map[string]any{"name": "Secret Luck", "max": 3}),
				map[string]any{"inventory.items.r00000000000000000000000000000005.name": "Secret Locket"},
			)
			if tc.class == "Wizard" {
				updates = merge(updates, record("spells", "6", map[string]any{"name": "Magic Missile", "level": 1}))
			}
			data := r.sheet(t, updates)
			poison(data)
			identity, ok := data["identity"].(map[string]any)
			require.True(t, ok)
			identity["class"] = tc.class
			if !tc.poisonIdentity {
				identity["subclass"], identity["species"] = tc.subclass, tc.species
			} else {
				identity["subclass"], identity["species"] = marker+" order", marker+" folk"
			}
			require.NoError(t, maputils.Set(data, []string{"resources", "list", "r" + fmt.Sprintf("%032s", "3"), "name"}, "Lay On Hands"))
			if tc.class == "Wizard" {
				require.NoError(t, maputils.Set(data, []string{"spells", "list", "r" + fmt.Sprintf("%032s", "6"), "name"}, "Magic Missile"))
			}
			target := stored(data)
			target.Name = marker + " hero"
			_, picks := fill(t, data)
			tools := r.toolset(t, target)

			for _, name := range []string{levelup.ToolPlan, levelup.ToolSimulate, levelup.ToolValidate} {
				result, code := tools.Run(context.Background(), name, arguments(t, picks))
				require.Empty(t, code, "%s: %s", name, result)
				lowered := strings.ToLower(string(result))
				assert.NotContains(t, lowered, marker, name)
				assert.NotContains(t, lowered, "secret", name)
				assert.NotContains(t, lowered, `"changes"`, name)
			}
		})
	}

	t.Run("Error: a class outside the catalog is not echoed", func(t *testing.T) {
		tools := r.toolset(t, stored(r.sheet(t, map[string]any{"identity.class": marker, "identity.level": 3})))
		result, code := tools.Run(context.Background(), levelup.ToolPlan, []byte(`{}`))
		assert.Equal(t, levelup.ToolErrUnknownClass, code)
		assert.JSONEq(t, `{"error":"unknown_class"}`, string(result))
	})
}

type toolPlan struct {
	levelup.Plan
	Values map[string]float64
}

func TestToolset_Simulate(t *testing.T) {
	r := newRig(t)
	data := r.sheet(t, merge(
		map[string]any{"identity.class": "Cleric", "identity.subclass": "Life Domain", "identity.level": 4},
		record("attacks", "1", map[string]any{"name": "Mace", "abilityStrength": 1, "proficient": 1}),
	))
	_, picks := fill(t, data)

	t.Run("Happy path: the values hold what the picks write and what derives from it", func(t *testing.T) {
		leveled := r.sheet(t, map[string]any{"identity.class": "Cleric", "identity.subclass": "Life Domain", "identity.level": 3})
		result, code := r.toolset(t, stored(leveled)).Run(context.Background(), levelup.ToolSimulate, arguments(t, levelup.Picks{
			"feat": {"ability_score_improvement"}, "ability_increase": {"wisdom", "strength"},
		}))
		require.Empty(t, code, string(result))
		var decoded struct {
			Plan   levelup.Plan       `json:"plan"`
			Values map[string]float64 `json:"values"`
		}
		require.NoError(t, json.Unmarshal(result, &decoded))
		assert.Equal(t, 4, decoded.Plan.To)
		assert.Equal(t, map[string]int{"feat": 1, "cantrips": 1, "prepared_spells": 1, "ability_increase": 2}, choiceCounts(decoded.Plan))
		for path, value := range map[string]float64{
			"identity.level": 4, "abilities.wisdom.score": 15, "abilities.strength.score": 15,
			"spellcasting.preparedLimit": 7,
		} {
			assert.InDelta(t, value, decoded.Values[path], 0, path)
		}
	})

	t.Run("Happy path: complete picks validate", func(t *testing.T) {
		result, code := r.toolset(t, stored(data)).Run(context.Background(), levelup.ToolValidate, arguments(t, picks))
		require.Empty(t, code, string(result))
		assert.JSONEq(t, `{"valid":true}`, string(result))
	})

	t.Run("Edge: record values stay out", func(t *testing.T) {
		service, _ := r.service(t, stored(data), nil)
		simulation, err := service.Simulate(context.Background(), command(picks))
		require.NoError(t, err)
		require.Contains(t, simulation.Derived, "attacks", "the proficiency rise changes the attack")

		result, code := r.toolset(t, stored(data)).Run(context.Background(), levelup.ToolSimulate, arguments(t, picks))
		require.Empty(t, code, string(result))
		var decoded struct {
			Values map[string]float64 `json:"values"`
		}
		require.NoError(t, json.Unmarshal(result, &decoded))
		assert.InDelta(t, 3, decoded.Values["identity.proficiencyBonus"], 0)
		for path := range decoded.Values {
			assert.NotContains(t, path, ".list.")
		}
	})

	t.Run("Happy path: the plan reports gains and unsupported content", func(t *testing.T) {
		unknown := r.sheet(t, map[string]any{"identity.class": "Fighter", "identity.subclass": "Homebrew", "identity.level": 4})
		result, code := r.toolset(t, stored(unknown)).Run(context.Background(), levelup.ToolPlan, []byte(`{}`))
		require.Empty(t, code, string(result))
		var decoded toolPlan
		require.NoError(t, json.Unmarshal(result, &decoded))
		assert.Equal(t, "Fighter", decoded.Class)
		assert.Contains(t, decoded.Unsupported, "subclass")
		assert.Contains(t, decoded.Gains, levelup.Gain{Kind: "feature", Name: "Extra Attack"})
	})
}

func TestToolset_Errors(t *testing.T) {
	r := newRig(t)
	cleric := map[string]any{"identity.class": "Cleric", "identity.subclass": "Life Domain", "identity.level": 3}
	full := map[string]any{"identity.class": "Monk", "identity.level": 1}
	for i := range 50 {
		full = merge(full, record("features", fmt.Sprint(i+1), map[string]any{"name": fmt.Sprint("Note ", i)}))
	}
	_, fullPicks := fill(t, r.sheet(t, full))
	cases := []struct {
		name      string
		updates   map[string]any
		tool      string
		arguments string
		want      string
	}{
		{name: "Error: an unknown tool", updates: cleric, tool: "delete_sheet", arguments: `{}`, want: levelup.ToolErrUnknownTool},
		{name: "Error: empty arguments", updates: cleric, tool: levelup.ToolPlan, arguments: ``, want: levelup.ToolErrInvalidArguments},
		{name: "Error: broken JSON", updates: cleric, tool: levelup.ToolPlan, arguments: `{`, want: levelup.ToolErrInvalidArguments},
		{name: "Error: a sheet id from the model", updates: cleric, tool: levelup.ToolPlan, arguments: `{"sheet_id":"x"}`, want: levelup.ToolErrInvalidArguments},
		{name: "Error: arguments above the size limit", updates: cleric, tool: levelup.ToolSimulate, arguments: `{"picks":{"feat":["` + strings.Repeat("a", 20000) + `"]}}`, want: levelup.ToolErrInvalidArguments},
		{name: "Error: an illegal option", updates: cleric, tool: levelup.ToolSimulate, arguments: `{"picks":{"cantrips":["fire_bolt"]}}`, want: levelup.ToolErrIllegalOption},
		{name: "Error: an option already on the sheet", updates: merge(cleric, record("spells", "1", map[string]any{"name": "Guidance", "level": 0})), tool: levelup.ToolPlan, arguments: `{"picks":{"cantrips":["guidance"]}}`, want: levelup.ToolErrAlreadyOnSheet},
		{name: "Error: a choice missing", updates: cleric, tool: levelup.ToolValidate, arguments: `{}`, want: levelup.ToolErrIncompletePlan},
		{name: "Error: level 20", updates: merge(cleric, map[string]any{"identity.level": 20}), tool: levelup.ToolPlan, arguments: `{}`, want: levelup.ToolErrMaxLevel},
		{name: "Error: level 0", updates: merge(cleric, map[string]any{"identity.level": 0}), tool: levelup.ToolPlan, arguments: `{}`, want: levelup.ToolErrInvalidLevel},
		{name: "Error: multiclass", updates: merge(cleric, map[string]any{"hitDice.d10.extra": 1}), tool: levelup.ToolPlan, arguments: `{}`, want: levelup.ToolErrMulticlass},
		{name: "Error: a plan the sheet refuses", updates: full, tool: levelup.ToolValidate, arguments: string(arguments(t, fullPicks)), want: levelup.ToolErrRefusedBySheet},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := r.service(t, stored(r.sheet(t, tc.updates)), nil)
			result, code := levelup.NewToolset(service, retriever(t), sheetID, ownerID).Run(context.Background(), tc.tool, []byte(tc.arguments))
			assert.Equal(t, tc.want, code)
			assert.JSONEq(t, `{"error":"`+tc.want+`"}`, string(result))
		})
	}

	t.Run("Error: another template", func(t *testing.T) {
		target := stored(r.sheet(t, cleric))
		target.TemplateID = "fifth_stat_block_v1"
		_, code := r.toolset(t, target).Run(context.Background(), levelup.ToolPlan, []byte(`{}`))
		assert.Equal(t, levelup.ToolErrUnsupportedSheet, code)
	})

	t.Run("Error: a sheet of another owner", func(t *testing.T) {
		service, _ := r.service(t, stored(r.sheet(t, cleric)), nil)
		tools := levelup.NewToolset(service, retriever(t), sheetID, "01900000-0000-7000-8000-0000000000bb")
		_, code := tools.Run(context.Background(), levelup.ToolPlan, []byte(`{}`))
		assert.Equal(t, levelup.ToolErrSheetNotFound, code)
	})

	t.Run("Error: a storage failure says nothing about its cause", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, sheetID).Return(nil, errors.New("mongo host secret")).Once()
		sheets := sheet.NewService(repo, nil, r.registry, logger.NewLogger(slog.LevelError), events.NoOp{})
		tools := levelup.NewToolset(levelup.NewService(sheets), retriever(t), sheetID, ownerID)
		result, code := tools.Run(context.Background(), levelup.ToolPlan, []byte(`{}`))
		assert.Equal(t, levelup.ToolErrUnavailable, code)
		assert.JSONEq(t, `{"error":"unavailable"}`, string(result))
	})
}

func TestToolset_SearchRules(t *testing.T) {
	r := newRig(t)
	tools := levelup.NewToolset(nil, retriever(t), sheetID, ownerID)
	entries, err := rules.CatalogEntries()
	require.NoError(t, err)
	names := map[string]bool{}
	for _, entry := range entries {
		names[entry.Name] = true
	}
	type passage struct {
		ID, Kind, Name, Text string
		Page                 int
	}
	search := func(t *testing.T, question string) []passage {
		t.Helper()
		raw, err := json.Marshal(map[string]string{"question": question})
		require.NoError(t, err)
		result, code := tools.Run(context.Background(), levelup.ToolSearchRules, raw)
		require.Empty(t, code, string(result))
		var decoded struct {
			Passages []passage `json:"passages"`
		}
		require.NoError(t, json.Unmarshal(result, &decoded))
		require.NotNil(t, decoded.Passages)
		return decoded.Passages
	}

	t.Run("Happy path: cited passages with catalog names", func(t *testing.T) {
		found := search(t, "protect my allies from damage")
		require.Len(t, found, 5)
		for _, hit := range found {
			assert.NotEmpty(t, hit.ID)
			assert.NotEmpty(t, hit.Text)
			assert.Positive(t, hit.Page)
			assert.True(t, names[hit.Name] || slices.ContainsFunc(entries, func(entry rules.Entry) bool {
				return strings.HasPrefix(entry.Name, hit.Name)
			}), hit.Name)
		}
	})

	t.Run("Edge: a question that matches nothing", func(t *testing.T) {
		assert.Empty(t, search(t, marker))
	})

	for name, raw := range map[string]string{
		"Error: no question":    `{}`,
		"Error: blank question": `{"question":"  "}`,
		"Error: unknown field":  `{"question":"bless","sheet":"x"}`,
		"Error: wrong type":     `{"question":1}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, code := r.toolset(t, stored(nil)).Run(context.Background(), levelup.ToolSearchRules, []byte(raw))
			assert.Equal(t, levelup.ToolErrInvalidArguments, code)
		})
	}
}
