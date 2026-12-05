package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadClasses(t *testing.T) {
	data := MustLoad()
	require.Equal(t, Version, data.Version)
	require.Len(t, data.Classes, 12)
	assert.Equal(t, []string{
		"Barbarian", "Bard", "Cleric", "Druid", "Fighter", "Monk",
		"Paladin", "Ranger", "Rogue", "Sorcerer", "Warlock", "Wizard",
	}, data.ClassNames())

	barbarian := classByID(t, data, "barbarian")
	assert.Equal(t, 12, barbarian.HitDie)
	assert.Equal(t, []string{"strength", "constitution"}, barbarian.Saves)
	assert.Equal(t, "and", barbarian.PrimaryAbilityMode)
	assert.Equal(t, 2, barbarian.SkillChoices.Count)
	assert.Equal(t, []string{"simple", "martial"}, barbarian.WeaponTraining)
	assert.Equal(t, []string{"light", "medium", "shields"}, barbarian.ArmorTraining)
	rages := resourceByID(t, barbarian, "rages")
	assert.Equal(t, 2, rages.MaxByLevel[0])
	assert.Equal(t, 6, rages.MaxByLevel[19])
	assert.Equal(t, Recharge{ShortRest: "one_use", LongRest: "all_uses"}, rages.Recharge)

	fighter := classByID(t, data, "fighter")
	assert.Equal(t, "or", fighter.PrimaryAbilityMode)

	monk := classByID(t, data, "monk")
	assert.Equal(t, WeaponRestriction{Properties: []string{"light"}, Match: "all"}, monk.WeaponRestrictions["martial"])
	focus := resourceByID(t, monk, "focus_points")
	assert.Equal(t, Recharge{ShortRest: "all_uses", LongRest: "all_uses"}, focus.Recharge)

	wizard := classByID(t, data, "wizard")
	assert.Equal(t, "intelligence", wizard.SpellcastingAbility)
	require.Len(t, wizard.Levels, 20)
	assert.Equal(t, 2, wizard.Levels[0].SpellSlots["1"])
	assert.Equal(t, 1, wizard.Levels[19].SpellSlots["9"])
	assert.Equal(t, 4, wizard.Levels[19].SpellSlots["1"])

	warlock := classByID(t, data, "warlock")
	assert.Equal(t, 1, warlock.Levels[0].PactSlots)
	assert.Equal(t, 1, warlock.Levels[0].SlotLevel)
	assert.Equal(t, 2, warlock.Levels[4].PactSlots)
	assert.Equal(t, 3, warlock.Levels[4].SlotLevel)

	sorcerer := classByID(t, data, "sorcerer")
	sorcery := resourceByID(t, sorcerer, "sorcery_points")
	assert.Equal(t, Recharge{ShortRest: "none", LongRest: "all_uses"}, sorcery.Recharge)

	for _, class := range data.Classes {
		require.Len(t, class.Levels, 20, class.ID)
		for index, level := range class.Levels {
			assert.Equal(t, index+1, level.Level, class.ID)
		}
		for _, resource := range class.Resources {
			if resource.MaxAbility != "" {
				assert.Empty(t, resource.MaxByLevel, class.ID)
				assert.GreaterOrEqual(t, resource.MaxMinimum, 0, class.ID)
				continue
			}
			assert.Len(t, resource.MaxByLevel, 20, class.ID)
		}
	}
}

func TestClassResourceTable(t *testing.T) {
	data := MustLoad()
	tests := []struct {
		name       string
		classID    string
		resourceID string
		ability    string
		minimum    int
		levelMax   map[int]int
		shortRest  string
		longRest   string
	}{
		{
			name: "Happy path: Bardic Inspiration uses Charisma with a minimum of one", classID: "bard",
			resourceID: "bardic_inspiration", ability: "charisma", minimum: 1,
			shortRest: "none", longRest: "all_uses",
		},
		{
			name: "Happy path: Lay On Hands has five points per Paladin level", classID: "paladin",
			resourceID: "lay_on_hands", levelMax: map[int]int{1: 5, 20: 100},
			shortRest: "none", longRest: "all_uses",
		},
		{
			name: "Happy path: Action Surge has one use and gains a second at level 17", classID: "fighter",
			resourceID: "action_surge", levelMax: map[int]int{1: 0, 2: 1, 16: 1, 17: 2},
			shortRest: "all_uses", longRest: "all_uses",
		},
		{
			name: "Happy path: Indomitable grows at levels 9, 13 and 17", classID: "fighter",
			resourceID: "indomitable", levelMax: map[int]int{1: 0, 9: 1, 12: 1, 13: 2, 16: 2, 17: 3},
			shortRest: "none", longRest: "all_uses",
		},
		{
			name: "Happy path: Innate Sorcery has two uses from level 1", classID: "sorcerer",
			resourceID: "innate_sorcery", levelMax: map[int]int{1: 2, 20: 2},
			shortRest: "none", longRest: "all_uses",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			class := classByID(t, data, test.classID)
			resource := resourceByID(t, class, test.resourceID)
			assert.Equal(t, test.ability, resource.MaxAbility)
			if test.ability != "" {
				assert.Equal(t, test.minimum, resource.MaxMinimum)
				assert.Empty(t, resource.MaxByLevel)
			}
			for level, want := range test.levelMax {
				assert.Equal(t, want, resource.MaxByLevel[level-1], "level %d", level)
			}
			if test.resourceID == "action_surge" {
				assert.Equal(t, "once_per_turn", resource.Limit)
			}
			assert.Equal(t, Recharge{ShortRest: test.shortRest, LongRest: test.longRest}, resource.Recharge)
		})
	}
}

func TestClassLevelResourceTable(t *testing.T) {
	data := MustLoad()
	tests := []struct {
		name       string
		classID    string
		resourceID string
		levelValue map[int]int
	}{
		{
			name:    "Happy path: Lay On Hands level values follow five times the level",
			classID: "paladin", resourceID: "lay_on_hands", levelValue: map[int]int{1: 5, 10: 50, 20: 100},
		},
		{
			name:    "Happy path: Action Surge level values gain the second use at 17",
			classID: "fighter", resourceID: "action_surge", levelValue: map[int]int{1: 0, 2: 1, 16: 1, 17: 2, 20: 2},
		},
		{
			name:    "Happy path: Indomitable level values follow 9, 13 and 17",
			classID: "fighter", resourceID: "indomitable", levelValue: map[int]int{1: 0, 9: 1, 13: 2, 17: 3},
		},
		{
			name:    "Happy path: Innate Sorcery keeps two uses at every level",
			classID: "sorcerer", resourceID: "innate_sorcery", levelValue: map[int]int{1: 2, 20: 2},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			class := classByID(t, data, test.classID)
			for level, want := range test.levelValue {
				assert.Equal(t, want, class.Levels[level-1].Resources[test.resourceID], "level %d", level)
			}
		})
	}
}

func TestClassRecoveries(t *testing.T) {
	data := MustLoad()
	tests := []struct {
		name       string
		classID    string
		recoveryID string
		want       Recovery
	}{
		{
			name:    "Happy path: Font of Inspiration restores Bardic Inspiration on a short rest",
			classID: "bard", recoveryID: "font_of_inspiration",
			want: Recovery{
				ID: "font_of_inspiration", Name: "Font of Inspiration", Level: 5,
				Target: "bardic_inspiration", Triggers: []string{"short_rest"}, Amount: "all",
			},
		},
		{
			name:    "Happy path: Superior Inspiration restores to two on Initiative",
			classID: "bard", recoveryID: "superior_inspiration",
			want: Recovery{
				ID: "superior_inspiration", Name: "Superior Inspiration", Level: 18,
				Target: "bardic_inspiration", Triggers: []string{"initiative"}, Amount: "to_two",
			},
		},
		{
			name:    "Happy path: Sorcerous Restoration restores half the level rounded down once per long rest",
			classID: "sorcerer", recoveryID: "sorcerous_restoration",
			want: Recovery{
				ID: "sorcerous_restoration", Name: "Sorcerous Restoration", Level: 5,
				Target: "sorcery_points", Triggers: []string{"short_rest"}, Amount: "half_level_round_down",
				Frequency: "once_per_long_rest",
			},
		},
		{
			name:    "Happy path: Pact Magic restores every pact slot on a short or long rest",
			classID: "warlock", recoveryID: "pact_magic",
			want: Recovery{
				ID: "pact_magic", Name: "Pact Magic", Level: 1,
				Target: "pact_slots", Triggers: []string{"short_rest", "long_rest"}, Amount: "all",
			},
		},
		{
			name:    "Happy path: Arcane Recovery restores half the level rounded up once per long rest",
			classID: "wizard", recoveryID: "arcane_recovery",
			want: Recovery{
				ID: "arcane_recovery", Name: "Arcane Recovery", Level: 1,
				Target: "spell_slots", Triggers: []string{"short_rest"}, Amount: "half_level_round_up",
				Frequency: "once_per_long_rest", MaxSlotLevel: 5,
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			class := classByID(t, data, test.classID)
			assert.Equal(t, test.want, recoveryByID(t, class, test.recoveryID))
		})
	}
}

func TestLevelResourcesStayWithinClassMaxima(t *testing.T) {
	data := MustLoad()
	for _, class := range data.Classes {
		for _, level := range class.Levels {
			for id, value := range level.Resources {
				resource := resourceByID(t, class, id)
				assert.GreaterOrEqual(t, value, 0, "%s level %d %s", class.ID, level.Level, id)
				if len(resource.MaxByLevel) == 20 {
					assert.LessOrEqual(t, value, resource.MaxByLevel[level.Level-1], "%s level %d %s", class.ID, level.Level, id)
				}
			}
		}
	}
}

func classByID(t *testing.T, data *Data, id string) Class {
	t.Helper()
	class, ok := data.ClassByID(id)
	require.True(t, ok, id)
	return class
}

func resourceByID(t *testing.T, class Class, id string) Resource {
	t.Helper()
	for _, resource := range class.Resources {
		if resource.ID == id {
			return resource
		}
	}
	require.FailNow(t, "missing resource", "%s in %s", id, class.ID)
	return Resource{}
}

func recoveryByID(t *testing.T, class Class, id string) Recovery {
	t.Helper()
	for _, recovery := range class.Recoveries {
		if recovery.ID == id {
			return recovery
		}
	}
	require.FailNow(t, "missing recovery", "%s in %s", id, class.ID)
	return Recovery{}
}

func TestClassByIDRejectsUnknown(t *testing.T) {
	data := MustLoad()
	_, ok := data.ClassByID("artificer")
	assert.False(t, ok)
}
