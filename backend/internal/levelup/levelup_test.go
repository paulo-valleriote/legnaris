package levelup_test

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/events"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/sheettest"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	ownerID = "01900000-0000-7000-8000-0000000000aa"
	sheetID = "01900000-0000-7000-8000-000000000001"
)

type rig struct {
	registry *template.Registry
	dag      *template.DAG
}

func newRig(t *testing.T) rig {
	t.Helper()
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	require.NoError(t, err)
	dag, ok := registry.DAG(levelup.TemplateID)
	require.True(t, ok)
	return rig{registry: registry, dag: dag}
}

func (r rig) sheet(t *testing.T, updates map[string]any) map[string]any {
	t.Helper()
	tmpl, ok := r.registry.FetchByID(levelup.TemplateID)
	require.True(t, ok)
	seeded := sheettest.SeedTemplateData(tmpl.Fields)
	base := map[string]any{"combat.hp.base": 8, "combat.hp.perLevel": 5, "identity.species": "Human"}
	for _, ability := range []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"} {
		base["abilities."+ability+".score"] = 14
	}
	maps.Copy(base, updates)
	calculation, err := r.dag.CalculateSave(seeded, base)
	require.NoError(t, err)
	return calculation.Merged
}

func record(list, id string, fields map[string]any) map[string]any {
	updates := map[string]any{}
	for key, value := range fields {
		updates[list+".list.r"+fmt.Sprintf("%032s", id)+"."+key] = value
	}
	return updates
}

func merge(groups ...map[string]any) map[string]any {
	out := map[string]any{}
	for _, group := range groups {
		maps.Copy(out, group)
	}
	return out
}

func (r rig) service(t *testing.T, stored *sheet.Sheet, saved *map[string]any) (*levelup.Service, sheet.Service) {
	t.Helper()
	repo := mocks.NewMockRepository(t)
	repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Maybe()
	if saved != nil {
		repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, int64(1), mock.Anything).
			RunAndReturn(func(_ context.Context, _, _ string, _ int64, updates map[string]any) (int64, error) {
				*saved, _ = updates["data"].(map[string]any)
				return 2, nil
			}).Once()
	}
	sheets := sheet.NewService(repo, nil, r.registry, logger.NewLogger(slog.LevelError), events.NoOp{})
	return levelup.NewService(sheets), sheets
}

func stored(data map[string]any) *sheet.Sheet {
	return &sheet.Sheet{ID: sheetID, OwnerID: ownerID, TemplateID: levelup.TemplateID, Data: data, Version: 1}
}

func command(picks levelup.Picks) levelup.Command {
	return levelup.Command{SheetID: sheetID, OwnerID: ownerID, Picks: picks}
}

func fill(t *testing.T, data map[string]any) (levelup.Plan, levelup.Picks) {
	t.Helper()
	picks := levelup.Picks{}
	for range 20 {
		plan, err := levelup.For(levelup.TemplateID, data, picks)
		require.NoError(t, err)
		open := slices.IndexFunc(plan.Choices, func(c levelup.Choice) bool { return len(picks[c.ID]) < c.Count })
		if open < 0 {
			return plan, picks
		}
		choice := plan.Choices[open]
		for i := range choice.Count {
			picks[choice.ID] = append(picks[choice.ID], choice.Options[i%len(choice.Options)].ID)
		}
	}
	require.FailNow(t, "choices never completed")
	return levelup.Plan{}, nil
}

func choiceCounts(plan levelup.Plan) map[string]int {
	counts := map[string]int{}
	for _, choice := range plan.Choices {
		counts[choice.ID] = choice.Count
	}
	return counts
}

func optionIDs(plan levelup.Plan, id string) []string {
	var ids []string
	for _, choice := range plan.Choices {
		if choice.ID == id {
			for _, option := range choice.Options {
				ids = append(ids, option.ID)
			}
		}
	}
	return ids
}

func TestFor_EveryClassEveryLevel(t *testing.T) {
	r := newRig(t)
	for _, class := range catalog.MustLoad().Classes {
		t.Run("Happy path: "+class.Name+" from level 1 to 20", func(t *testing.T) {
			starting := map[string]any{"identity.class": class.Name, "identity.level": 1}
			scores := map[string]int{"strength": 14, "dexterity": 14, "constitution": 14, "intelligence": 14, "wisdom": 14, "charisma": 14}
			for i, resource := range catalog.CharacterResources(class, catalog.Species{}, scores, 1) {
				maps.Copy(starting, record("resources", fmt.Sprint(i+1), map[string]any{"name": resource.Name, "max": resource.Max}))
			}
			data := r.sheet(t, starting)
			quiet := 0
			for level := 1; level < levelup.MaxLevel; level++ {
				plan, picks := fill(t, data)
				require.NoError(t, plan.Complete(), "level %d", level)
				require.Equal(t, level+1, plan.To)
				row, ok := class.AtLevel(plan.To)
				require.True(t, ok)
				for _, feature := range row.Features {
					if feature != "Ability Score Improvement" && feature != "Epic Boon" &&
						feature != "Subclass feature" && feature != class.Name+" Subclass" {
						require.Contains(t, plan.Gains, levelup.Gain{Kind: "feature", Name: feature}, "level %d", level)
					}
				}
				require.NotContains(t, plan.Unsupported, "hit_points", "level %d", level)
				if len(plan.Choices) == 0 {
					quiet++
				}
				service, _ := r.service(t, stored(data), nil)
				_, err := service.Simulate(context.Background(), command(picks))
				require.NoError(t, err, "level %d", level)
				flat, err := maputils.FlattenPathKeys(plan.Changes)
				require.NoError(t, err)
				calculation, err := r.dag.CalculateSave(data, flat)
				require.NoError(t, err, "level %d", level)
				data = calculation.Merged
			}
			if class.SpellcastingAbility == "" {
				assert.Positive(t, quiet, "a martial class has levels with no choice")
			}
		})
	}
}

func TestFor_ClericLevelFour(t *testing.T) {
	r := newRig(t)
	data := r.sheet(t, map[string]any{
		"identity.class": "Cleric", "identity.subclass": "Life Domain", "identity.level": 3,
	})

	t.Run("Happy path: the feat choice, one cantrip and one prepared spell", func(t *testing.T) {
		plan, err := levelup.For(levelup.TemplateID, data, nil)
		require.NoError(t, err)
		assert.Equal(t, map[string]int{"feat": 1, "cantrips": 1, "prepared_spells": 1}, choiceCounts(plan))
		assert.Contains(t, optionIDs(plan, "feat"), "ability_score_improvement")
		assert.NotContains(t, optionIDs(plan, "feat"), "archery")
		assert.NotContains(t, optionIDs(plan, "feat"), "boon_of_fate")
	})

	t.Run("Happy path: an ability score pick opens its increases", func(t *testing.T) {
		plan, err := levelup.For(levelup.TemplateID, data, levelup.Picks{
			"feat": {"ability_score_improvement"}, "ability_increase": {"wisdom", "wisdom"},
		})
		require.NoError(t, err)
		flat, err := maputils.FlattenPathKeys(plan.Changes)
		require.NoError(t, err)
		assert.Equal(t, 16, flat["abilities.wisdom.score"])
		assert.Equal(t, 7, flat["spellcasting.preparedLimit"])
	})
}

func TestService_Errors(t *testing.T) {
	r := newRig(t)
	cleric := map[string]any{"identity.class": "Cleric", "identity.subclass": "Life Domain", "identity.level": 3}
	onSheet := merge(cleric, record("spells", "1", map[string]any{"name": "Guidance", "level": 0}))
	cases := []struct {
		name     string
		updates  map[string]any
		template string
		picks    levelup.Picks
		complete bool
		want     error
	}{
		{name: "Error: an option outside the list", updates: cleric, picks: levelup.Picks{"cantrips": {"fire_bolt"}}, want: levelup.ErrIllegalOption},
		{name: "Error: a choice this level does not have", updates: cleric, picks: levelup.Picks{"subclass": {"cleric_life_domain"}}, want: levelup.ErrIllegalOption},
		{name: "Error: more picks than the choice allows", updates: cleric, picks: levelup.Picks{"cantrips": {"guidance", "light"}}, want: levelup.ErrIllegalOption},
		{name: "Error: the same option twice", updates: map[string]any{"identity.class": "Sorcerer", "identity.level": 1}, picks: levelup.Picks{"metamagic": {"careful_spell", "careful_spell"}}, want: levelup.ErrIllegalOption},
		{name: "Error: an option already on the sheet", updates: onSheet, picks: levelup.Picks{"cantrips": {"guidance"}}, want: levelup.ErrAlreadyOnSheet},
		{name: "Error: level 20", updates: merge(cleric, map[string]any{"identity.level": 20}), want: levelup.ErrMaxLevel},
		{name: "Error: level 0", updates: merge(cleric, map[string]any{"identity.level": 0}), want: levelup.ErrInvalidLevel},
		{name: "Error: two classes in the class text", updates: merge(cleric, map[string]any{"identity.class": "Cleric 2 / Wizard 1"}), want: levelup.ErrMulticlass},
		{name: "Error: extra Hit Dice", updates: merge(cleric, map[string]any{"hitDice.d10.extra": 1}), want: levelup.ErrMulticlass},
		{name: "Error: a class outside the catalog", updates: merge(cleric, map[string]any{"identity.class": "Artificer"}), want: levelup.ErrUnknownClass},
		{name: "Error: no class", updates: merge(cleric, map[string]any{"identity.class": ""}), want: levelup.ErrUnknownClass},
		{name: "Error: another template", updates: cleric, template: "fifth_stat_block_v1", want: levelup.ErrUnsupportedSheet},
		{name: "Error: a plan with a choice missing", updates: cleric, picks: levelup.Picks{"cantrips": {"guidance"}}, complete: true, want: levelup.ErrIncompletePlan},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := stored(r.sheet(t, tc.updates))
			if tc.template != "" {
				target.TemplateID = tc.template
			}
			service, _ := r.service(t, target, nil)
			call := service.Plan
			if tc.complete {
				call = service.Validate
			}
			_, err := call(context.Background(), command(tc.picks))
			require.ErrorIs(t, err, tc.want)
			var typed *apperr.Error
			require.ErrorAs(t, err, &typed)
			assert.Equal(t, apperr.CodeInvalidRequest, typed.Code)
		})
	}

	t.Run("Error: a sheet of another owner is not found", func(t *testing.T) {
		service, _ := r.service(t, stored(r.sheet(t, cleric)), nil)
		other := command(nil)
		other.OwnerID = "01900000-0000-7000-8000-0000000000bb"
		_, err := service.Simulate(context.Background(), other)
		var typed *apperr.Error
		require.ErrorAs(t, err, &typed)
		assert.Equal(t, apperr.CodeNotFound, typed.Code)
	})
}

func TestService_SimulateMatchesSave(t *testing.T) {
	r := newRig(t)
	data := r.sheet(t, merge(
		map[string]any{
			"identity.class": "Cleric", "identity.subclass": "Life Domain", "identity.level": 3,
			"identity.species": "Dwarf",
		},
		record("resources", "1", map[string]any{"name": "Channel Divinity", "max": 2, "used": 1}),
	))
	full, ok := maputils.Get(data, []string{"combat", "hp", "max"})
	require.True(t, ok)
	require.NoError(t, maputils.Set(data, []string{"combat", "hp", "current"}, full))
	_, picks := fill(t, data)
	picks["ability_increase"] = []string{"constitution", "wisdom"}
	picks["feat"] = []string{"ability_score_improvement"}
	var saved map[string]any
	service, sheets := r.service(t, stored(data), &saved)

	t.Run("Happy path: simulated values equal the saved sheet", func(t *testing.T) {
		simulation, err := service.Simulate(context.Background(), command(picks))
		require.NoError(t, err)
		require.Nil(t, saved, "a simulation writes nothing")

		_, err = sheets.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: sheetID, OwnerID: ownerID, Data: simulation.Plan.Changes,
		})
		require.NoError(t, err)

		for _, values := range []map[string]any{simulation.Plan.Changes, simulation.Derived} {
			flat, err := maputils.FlattenPathKeys(values)
			require.NoError(t, err)
			require.NotEmpty(t, flat)
			savedFlat, err := maputils.FlattenPathKeys(saved)
			require.NoError(t, err)
			for path, value := range flat {
				assert.EqualValues(t, value, savedFlat[path], path)
			}
		}
		current, _ := maputils.Get(simulation.Derived, []string{"combat", "hp", "current"})
		maximum, _ := maputils.Get(saved, []string{"combat", "hp", "max"})
		assert.EqualValues(t, maximum, current, "a full character stays full")
	})
}

func TestFor_ClassRules(t *testing.T) {
	r := newRig(t)
	sheetOf := func(class, subclass string, level int, extra ...map[string]any) map[string]any {
		return r.sheet(t, merge(append([]map[string]any{{
			"identity.class": class, "identity.subclass": subclass, "identity.level": level,
		}}, extra...)...))
	}
	cases := []struct {
		name        string
		data        map[string]any
		picks       levelup.Picks
		choices     map[string]int
		offered     map[string]string
		withheld    map[string]string
		changes     map[string]any
		unsupported []string
		manual      []string
	}{
		{
			name: "Happy path: level 3 picks the subclass and gets its spells",
			data: sheetOf("Cleric", "", 2), picks: levelup.Picks{"subclass": {"cleric_life_domain"}},
			choices: map[string]int{"subclass": 1, "prepared_spells": 1},
			changes: map[string]any{"identity.subclass": "Life Domain", "spellcasting.slot2.total": 2},
		},
		{
			name: "Happy path: Circle of the Land asks for a terrain",
			data: sheetOf("Druid", "Circle of the Land", 2), choices: map[string]int{"land": 1, "prepared_spells": 1},
		},
		{
			name:    "Happy path: a Wizard adds to the spellbook and prepares from it",
			data:    sheetOf("Wizard", "Evoker", 4),
			picks:   levelup.Picks{"spellbook": {"fireball", "fly"}},
			choices: map[string]int{"spellbook": 2, "evocation_savant": 1, "prepared_spells": 2},
		},
		{
			name: "Happy path: Magical Secrets widens the Bard list",
			data: sheetOf("Bard", "College of Lore", 9), offered: map[string]string{"prepared_spells": "fireball"},
		},
		{
			name: "Happy path: Mystic Arcanum offers one level 6 spell",
			data: sheetOf("Warlock", "Fiend Patron", 10), choices: map[string]int{"mystic_arcanum": 1, "prepared_spells": 1},
		},
		{
			name: "Happy path: an invocation needing a pact appears with the pact pick",
			data: sheetOf("Warlock", "Fiend Patron", 4), picks: levelup.Picks{"eldritch_invocations": {"pact_of_the_blade"}},
			offered: map[string]string{"eldritch_invocations": "thirsting_blade"},
		},
		{
			name: "Happy path: Draconic Sorcery adds hit points",
			data: sheetOf("Sorcerer", "Draconic Sorcery", 3), changes: map[string]any{"combat.hp.misc": 1},
		},
		{
			name: "Happy path: the Barbarian capstone raises two abilities up to 25",
			data: sheetOf("Barbarian", "Path of the Berserker", 19, map[string]any{"abilities.strength.score": 23}),
			changes: map[string]any{
				"abilities.strength.score": 25, "abilities.constitution.score": 18,
			},
		},
		{
			name:    "Happy path: Deft Explorer leaves the languages to the player",
			data:    sheetOf("Ranger", "", 1, map[string]any{"skills.stealth.rank": 1}),
			choices: map[string]int{"expertise": 1, "prepared_spells": 1, "fighting_style": 1}, manual: []string{"languages"},
		},
		{
			name:    "Happy path: expertise is offered only on proficient skills",
			data:    sheetOf("Rogue", "Thief", 5, map[string]any{"skills.stealth.rank": 1, "skills.arcana.rank": 2}),
			offered: map[string]string{"expertise": "stealth"}, withheld: map[string]string{"expertise": "arcana"},
		},
		{
			name:    "Edge: an ability at 20 takes no increase",
			data:    sheetOf("Fighter", "Champion", 3, map[string]any{"abilities.strength.score": 20}),
			picks:   levelup.Picks{"feat": {"ability_score_improvement"}},
			offered: map[string]string{"ability_increase": "dexterity"}, withheld: map[string]string{"ability_increase": "strength"},
		},
		{
			name:     "Edge: a feat already taken is not offered again",
			data:     sheetOf("Fighter", "Champion", 3, record("features", "1", map[string]any{"name": "Alert"})),
			withheld: map[string]string{"feat": "alert"}, offered: map[string]string{"feat": "grappler"},
		},
		{
			name: "Edge: a subclass outside the SRD is not guessed",
			data: sheetOf("Cleric", "Twilight Domain", 5), unsupported: []string{"subclass"},
		},
		{
			name: "Edge: a species outside the SRD is not guessed",
			data: sheetOf("Monk", "", 1, map[string]any{"identity.species": "Aasimar"}), unsupported: []string{"species"},
		},
		{
			name:        "Edge: hit points typed by hand are left alone",
			data:        sheetOf("Monk", "", 1, map[string]any{"identity.level": 2, "combat.hp.perLevel": 0}),
			unsupported: []string{"hit_points"},
		},
		{
			name:    "Edge: a level 1 sheet gets the fixed hit points per level",
			data:    sheetOf("Monk", "", 1, map[string]any{"combat.hp.perLevel": 0}),
			changes: map[string]any{"combat.hp.perLevel": 5},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := levelup.For(levelup.TemplateID, tc.data, tc.picks)
			require.NoError(t, err)
			if tc.choices != nil {
				assert.Equal(t, tc.choices, choiceCounts(plan))
			}
			for choice, option := range tc.offered {
				assert.Contains(t, optionIDs(plan, choice), option)
			}
			for choice, option := range tc.withheld {
				assert.NotContains(t, optionIDs(plan, choice), option)
			}
			flat, err := maputils.FlattenPathKeys(plan.Changes)
			require.NoError(t, err)
			for path, want := range tc.changes {
				assert.EqualValues(t, want, flat[path], path)
			}
			assert.Equal(t, tc.unsupported, plan.Unsupported)
			assert.Subset(t, plan.Manual, tc.manual)
		})
	}
}

func TestFor_EmptyData(t *testing.T) {
	t.Run("Edge: nil data has no valid level", func(t *testing.T) {
		_, err := levelup.For(levelup.TemplateID, nil, nil)
		require.ErrorIs(t, err, levelup.ErrInvalidLevel)
	})
}

func TestFor_AutomaticGainsAndRecords(t *testing.T) {
	r := newRig(t)
	sheetOf := func(class, subclass string, level int, extra ...map[string]any) map[string]any {
		return r.sheet(t, merge(append([]map[string]any{{
			"identity.class": class, "identity.subclass": subclass, "identity.level": level,
		}}, extra...)...))
	}
	named := func(list, id, name string, fields ...any) map[string]any {
		values := map[string]any{"name": name}
		for i := 0; i < len(fields); i += 2 {
			values[fields[i].(string)] = fields[i+1]
		}
		return record(list, id, values)
	}
	cases := []struct {
		name    string
		data    map[string]any
		picks   levelup.Picks
		gains   []levelup.Gain
		changes map[string]any
		added   []string
		manual  []string
	}{
		{
			name:  "Edge: Lay On Hands passes 50 at Paladin 11",
			data:  sheetOf("Paladin", "Oath of Devotion", 10, named("resources", "1", "Lay On Hands", "max", 50)),
			gains: []levelup.Gain{{Kind: "resource", Name: "Lay On Hands", From: 50, To: 55}},
		},
		{
			name:  "Happy path: a resource on the sheet gets the new maximum",
			data:  sheetOf("Paladin", "Oath of Devotion", 4, named("resources", "1", "Lay On Hands", "max", 20)),
			gains: []levelup.Gain{{Kind: "resource", Name: "Lay On Hands", From: 20, To: 25}},
		},
		{
			name:  "Happy path: speed rises for an unarmored Monk",
			data:  sheetOf("Monk", "", 1, map[string]any{"armor.choiceNone": 1}),
			gains: []levelup.Gain{{Kind: "speed", From: 30, To: 40}},
		},
		{
			name:    "Happy path: Jack of All Trades switches on",
			data:    sheetOf("Bard", "", 1),
			changes: map[string]any{"identity.jackOfAllTrades": 1},
		},
		{
			name:    "Happy path: Disciplined Survivor gives every save",
			data:    sheetOf("Monk", "", 13),
			changes: map[string]any{"saves.intelligence.prof": 1, "saves.charisma.prof": 1},
		},
		{
			name:    "Happy path: Draconic Resilience adds Charisma to Armor Class",
			data:    sheetOf("Sorcerer", "", 2, map[string]any{"armor.choiceNone": 1, "abilities.charisma.score": 16}),
			picks:   levelup.Picks{"subclass": {"sorcerer_draconic_sorcery"}},
			changes: map[string]any{"armor.misc": 3, "combat.hp.misc": 3},
		},
		{
			name:    "Happy path: Alert raises initiative",
			data:    sheetOf("Fighter", "Champion", 3),
			picks:   levelup.Picks{"feat": {"alert"}},
			changes: map[string]any{"combat.initiative.alert": 1},
		},
		{
			name:    "Happy path: Defense adds to the Armor Class of an armored character",
			data:    sheetOf("Paladin", "Oath of Devotion", 1, map[string]any{"armor.choiceNone": 0, "armor.choiceHeavy": 1}),
			picks:   levelup.Picks{"fighting_style": {"defense"}},
			changes: map[string]any{"armor.misc": 1},
		},
		{
			name:   "Edge: Archery is left to the player",
			data:   sheetOf("Ranger", "", 1),
			picks:  levelup.Picks{"fighting_style": {"archery"}},
			manual: []string{"Archery"},
		},
		{
			name:  "Happy path: a repeatable feat taken again is a second record",
			data:  sheetOf("Fighter", "Champion", 3, named("features", "1", "Skilled")),
			picks: levelup.Picks{"feat": {"skilled"}},
			added: []string{"Skilled (2)"}, manual: []string{"Skilled"},
		},
		{
			name:   "Edge: a class resource missing from the sheet is left to the player",
			data:   sheetOf("Cleric", "Life Domain", 5),
			manual: []string{"Channel Divinity"},
		},
		{
			name:  "Happy path: a class spell is granted with its feature",
			data:  sheetOf("Paladin", "Oath of Devotion", 1),
			gains: []levelup.Gain{{Kind: "spell", Name: "Divine Smite"}},
			added: []string{"Divine Smite"},
		},
		{
			name:  "Happy path: class scaling is reported",
			data:  sheetOf("Rogue", "Thief", 4),
			gains: []levelup.Gain{{Kind: "scaling", Name: "sneak_attack", Value: "3d6"}},
		},
		{
			name: "Edge: Draconic Sorcery typed early changes no Armor Class before level 3",
			data: sheetOf("Sorcerer", "Draconic Sorcery", 1, map[string]any{"armor.choiceNone": 1}),
		},
		{
			name:    "Happy path: a Fighting Style taken as the feat has its effect",
			data:    sheetOf("Fighter", "Champion", 3, map[string]any{"armor.choiceNone": 0, "armor.choiceHeavy": 1}),
			picks:   levelup.Picks{"feat": {"defense"}},
			changes: map[string]any{"armor.misc": 1},
		},
		{
			name:   "Edge: a resource the player raised is left alone",
			data:   sheetOf("Paladin", "Oath of Devotion", 4, named("resources", "1", "Lay On Hands", "max", 40)),
			manual: []string{"Lay On Hands"},
		},
		{
			name:   "Edge: a subclass pick the sheet cannot hold is manual",
			data:   sheetOf("Sorcerer", "Draconic Sorcery", 5),
			manual: []string{"Elemental Affinity"},
		},
		{
			name:   "Edge: an invocation with inner choices is manual",
			data:   sheetOf("Warlock", "Fiend Patron", 4),
			picks:  levelup.Picks{"eldritch_invocations": {"pact_of_the_tome"}},
			manual: []string{"Pact of the Tome"},
		},
		{
			name:  "Happy path: a species trait and spell arrive at level 5",
			data:  sheetOf("Fighter", "Champion", 4, map[string]any{"identity.species": "Elf"}, named("features", "1", "High Elf")),
			added: []string{"Misty Step"},
		},
		{
			name:  "Happy path: a terrain is recorded as a feature",
			data:  sheetOf("Druid", "Circle of the Land", 2),
			picks: levelup.Picks{"land": {"arid"}},
			added: []string{"Arid"},
		},
		{
			name:  "Happy path: a Weapon Mastery weapon is recorded",
			data:  sheetOf("Fighter", "Champion", 3),
			picks: levelup.Picks{"weapon_mastery": {"longsword"}},
			added: []string{"Weapon Mastery: Longsword"},
		},
		{
			name:  "Happy path: a repeatable invocation taken again is a second record",
			data:  sheetOf("Warlock", "Fiend Patron", 4, named("features", "1", "Agonizing Blast"), named("spells", "1", "Eldritch Blast"), named("spells", "2", "Poison Spray")),
			picks: levelup.Picks{"eldritch_invocations": {"agonizing_blast"}},
			added: []string{"Agonizing Blast (2)"},
		},
		{
			name:  "Happy path: a feature repeated at a higher level is still gained",
			data:  sheetOf("Barbarian", "Path of the Berserker", 16, named("features", "1", "Improved Brutal Strike")),
			gains: []levelup.Gain{{Kind: "feature", Name: "Improved Brutal Strike"}},
		},
		{
			name:  "Happy path: Spell Mastery takes a spell already prepared",
			data:  sheetOf("Wizard", "Evoker", 17, named("spells", "1", "Magic Missile", "prepared", 1)),
			picks: levelup.Picks{"mastery_level1": {"magic_missile"}},
			added: []string{"Spell Mastery: Magic Missile"},
		},
		{
			name:  "Happy path: Signature Spells come from the spellbook",
			data:  sheetOf("Wizard", "Evoker", 19, named("spells", "1", "Fireball", "prepared", 1)),
			picks: levelup.Picks{"signature": {"fireball"}},
			added: []string{"Signature Spells: Fireball"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := levelup.For(levelup.TemplateID, tc.data, tc.picks)
			require.NoError(t, err)
			for _, gain := range tc.gains {
				assert.Contains(t, plan.Gains, gain)
			}
			flat, err := maputils.FlattenPathKeys(plan.Changes)
			require.NoError(t, err)
			for path, want := range tc.changes {
				assert.EqualValues(t, want, flat[path], path)
			}
			var names []any
			for _, value := range flat {
				names = append(names, value)
			}
			for _, name := range tc.added {
				assert.Contains(t, names, name)
			}
			assert.Subset(t, plan.Manual, tc.manual)
			if tc.changes["armor.misc"] == nil {
				assert.NotContains(t, flat, "armor.misc")
			}
		})
	}

	t.Run("Happy path: a complete plan validates", func(t *testing.T) {
		data := sheetOf("Cleric", "Life Domain", 3)
		want, picks := fill(t, data)
		service, _ := r.service(t, stored(data), nil)
		got, err := service.Validate(context.Background(), command(picks))
		require.NoError(t, err)
		assert.Equal(t, want.Changes, got.Changes)
	})

	t.Run("Error: a repeatable invocation with no other cantrip is already on the sheet", func(t *testing.T) {
		data := sheetOf("Warlock", "Fiend Patron", 4, named("features", "1", "Agonizing Blast"), named("spells", "1", "Eldritch Blast"))
		_, err := levelup.For(levelup.TemplateID, data, levelup.Picks{"eldritch_invocations": {"agonizing_blast"}})
		require.ErrorIs(t, err, levelup.ErrAlreadyOnSheet)
	})

	t.Run("Error: a plan the save refuses does not validate", func(t *testing.T) {
		full := map[string]any{}
		for i := range 50 {
			full = merge(full, named("features", fmt.Sprint(i+1), fmt.Sprint("Note ", i)))
		}
		data := sheetOf("Monk", "", 1, full)
		_, picks := fill(t, data)
		service, _ := r.service(t, stored(data), nil)
		_, err := service.Validate(context.Background(), command(picks))
		var typed *apperr.Error
		require.ErrorAs(t, err, &typed)
		assert.Equal(t, apperr.CodeInvalidRequest, typed.Code)
	})

	t.Run("Error: Spell Mastery refuses a reaction", func(t *testing.T) {
		data := sheetOf("Wizard", "Evoker", 17, named("spells", "1", "Shield", "prepared", 1))
		_, err := levelup.For(levelup.TemplateID, data, levelup.Picks{"mastery_level1": {"shield"}})
		require.ErrorIs(t, err, levelup.ErrIllegalOption)
	})

	t.Run("Edge: a record holding the derived id is not overwritten", func(t *testing.T) {
		data := sheetOf("Barbarian", "Path of the Berserker", 12)
		first, _ := fill(t, data)
		rows, ok := maputils.Get(first.Changes, []string{"features", "list"})
		require.True(t, ok)
		taken := map[string]any{}
		for id := range rows.(map[string]any) {
			taken["features.list."+id+".name"] = "Renamed"
		}
		second, _ := fill(t, sheetOf("Barbarian", "Path of the Berserker", 12, taken))
		written, ok := maputils.Get(second.Changes, []string{"features", "list"})
		require.True(t, ok)
		require.NotEmpty(t, written)
		for id := range written.(map[string]any) {
			assert.NotContains(t, rows.(map[string]any), id)
		}
	})
}

func TestPlanSheet(t *testing.T) {
	barbarian := func(level int) map[string]any {
		return map[string]any{"identity": map[string]any{"class": "Barbarian", "level": level, "species": "Human"}}
	}
	tests := []struct {
		name    string
		stored  *sheet.Sheet
		picks   levelup.Picks
		message string
		cause   error
	}{
		{name: "Error: another template is unsupported", stored: &sheet.Sheet{TemplateID: "other"}, message: levelup.MsgUnsupported, cause: levelup.ErrUnsupportedSheet},
		{name: "Edge: the maximum level is unsupported", stored: stored(barbarian(levelup.MaxLevel)), message: levelup.MsgUnsupported, cause: levelup.ErrMaxLevel},
		{name: "Error: a pick for no choice is invalid", stored: stored(barbarian(4)), picks: levelup.Picks{"nothing": {"x"}}, message: levelup.MsgInvalidPlan, cause: levelup.ErrIllegalOption},
		{name: "Happy path: the sheet already read is planned", stored: stored(barbarian(4))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := levelup.PlanSheet(tc.stored, tc.picks)

			if tc.cause == nil {
				require.NoError(t, err)
				assert.Equal(t, 5, plan.To)
				return
			}
			var appErr *apperr.Error
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
			assert.Equal(t, tc.message, appErr.Message)
			require.ErrorIs(t, err, tc.cause)
		})
	}
}
