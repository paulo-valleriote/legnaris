package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadFeats(t *testing.T) {
	data := MustLoadFeats()
	require.Equal(t, Version, data.Version)
	require.Equal(t, "System Reference Document 5.2.1", data.Source)
	require.Equal(t, "CC-BY-4.0", data.License)
	require.Len(t, data.Feats, 17)
	assert.Equal(t, []string{
		"Alert", "Magic Initiate", "Savage Attacker", "Skilled",
		"Ability Score Improvement", "Grappler",
		"Archery", "Defense", "Great Weapon Fighting", "Two-Weapon Fighting",
		"Boon of Combat Prowess", "Boon of Dimensional Travel", "Boon of Fate",
		"Boon of Irresistible Offense", "Boon of Spell Recall",
		"Boon of the Night Spirit", "Boon of Truesight",
	}, data.FeatNames())

	counts := map[string]int{}
	for _, feat := range data.Feats {
		counts[feat.Category]++
	}
	assert.Equal(t, map[string]int{
		"origin": 4, "general": 2, "fighting_style": 4, "epic_boon": 7,
	}, counts)
}

func TestFeatTable(t *testing.T) {
	data := MustLoadFeats()
	tests := []struct {
		id         string
		category   string
		levelMin   int
		repeatable bool
	}{
		{id: "alert", category: "origin", levelMin: 1},
		{id: "magic_initiate", category: "origin", levelMin: 1, repeatable: true},
		{id: "savage_attacker", category: "origin", levelMin: 1},
		{id: "skilled", category: "origin", levelMin: 1, repeatable: true},
		{id: "ability_score_improvement", category: "general", levelMin: 4, repeatable: true},
		{id: "grappler", category: "general", levelMin: 4},
		{id: "archery", category: "fighting_style", levelMin: 1},
		{id: "defense", category: "fighting_style", levelMin: 1},
		{id: "great_weapon_fighting", category: "fighting_style", levelMin: 1},
		{id: "two_weapon_fighting", category: "fighting_style", levelMin: 1},
		{id: "boon_of_combat_prowess", category: "epic_boon", levelMin: 19},
		{id: "boon_of_dimensional_travel", category: "epic_boon", levelMin: 19},
		{id: "boon_of_fate", category: "epic_boon", levelMin: 19},
		{id: "boon_of_irresistible_offense", category: "epic_boon", levelMin: 19},
		{id: "boon_of_spell_recall", category: "epic_boon", levelMin: 19},
		{id: "boon_of_the_night_spirit", category: "epic_boon", levelMin: 19},
		{id: "boon_of_truesight", category: "epic_boon", levelMin: 19},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			feat := featByID(t, data, test.id)
			assert.Equal(t, test.category, feat.Category)
			assert.Equal(t, test.levelMin, feat.MinimumLevel)
			assert.Equal(t, test.repeatable, feat.Repeatable)
		})
	}
}

func TestFeatPrerequisites(t *testing.T) {
	data := MustLoadFeats()
	t.Run("Happy path: Grappler requires level 4 and Strength or Dexterity 13", func(t *testing.T) {
		grappler := featByID(t, data, "grappler")
		assert.Equal(t, []Prerequisite{
			{Type: "ability", Match: "any", Abilities: []string{"strength", "dexterity"}, Minimum: 13},
		}, grappler.Prerequisites)
	})
	t.Run("Happy path: Fighting Style feats require the Fighting Style feature", func(t *testing.T) {
		for _, id := range []string{"archery", "defense", "great_weapon_fighting", "two_weapon_fighting"} {
			feat := featByID(t, data, id)
			assert.Equal(t, []Prerequisite{{Type: "feature", Feature: "Fighting Style Feature"}}, feat.Prerequisites, id)
		}
	})
	t.Run("Happy path: Spell Recall requires the Spellcasting feature", func(t *testing.T) {
		feat := featByID(t, data, "boon_of_spell_recall")
		assert.Equal(t, []Prerequisite{{Type: "feature", Feature: "Spellcasting Feature"}}, feat.Prerequisites)
	})
}

func TestFeatMechanics(t *testing.T) {
	data := MustLoadFeats()
	t.Run("Happy path: Magic Initiate lists the three spell lists and its spell counts", func(t *testing.T) {
		feat := featByID(t, data, "magic_initiate")
		require.NotNil(t, feat.Mechanics)
		assert.Equal(t, []string{"cleric", "druid", "wizard"}, feat.Mechanics.SpellListChoices)
		assert.Equal(t, 2, feat.Mechanics.Cantrips)
		assert.Equal(t, 1, feat.Mechanics.Level1Spells)
		assert.Equal(t, []string{"intelligence", "wisdom", "charisma"}, feat.Mechanics.SpellcastingAbilityChoices)
		assert.True(t, feat.Mechanics.AlwaysPreparedLevel1)
		assert.Equal(t, "once_per_long_rest", feat.Mechanics.FreeCast)
		assert.Equal(t, "on_level_gain", feat.Mechanics.SpellChange)
		assert.True(t, feat.Mechanics.AlsoCastWithSlots)
		assert.Equal(t, "spell_list", feat.RepeatableDistinct)
	})
	t.Run("Happy path: Skilled chooses three skills or tools", func(t *testing.T) {
		feat := featByID(t, data, "skilled")
		require.NotNil(t, feat.Mechanics)
		assert.Equal(t, 3, feat.Mechanics.ProficiencyChoices)
		assert.Equal(t, []string{"skills", "tools"}, feat.Mechanics.ProficiencyFrom)
	})
	t.Run("Happy path: Alert and Savage Attacker keep their use mechanics", func(t *testing.T) {
		alert := featByID(t, data, "alert")
		require.NotNil(t, alert.Mechanics)
		assert.True(t, alert.Mechanics.InitiativeProficiency)
		assert.True(t, alert.Mechanics.InitiativeSwap)
		savage := featByID(t, data, "savage_attacker")
		require.NotNil(t, savage.Mechanics)
		assert.Equal(t, "once_per_turn", savage.Mechanics.WeaponDamageRollTwiceChooseOne)
		assert.True(t, alert.Mechanics.InitiativeSwapExcludesIncapacitated)
	})
	t.Run("Happy path: Fighting Style feats keep their conditions", func(t *testing.T) {
		archery := featByID(t, data, "archery")
		require.NotNil(t, archery.Mechanics)
		assert.Equal(t, "ranged", archery.Mechanics.AttackType)
		assert.Equal(t, 2, archery.Mechanics.RangedAttackBonus)
		defense := featByID(t, data, "defense")
		require.NotNil(t, defense.Mechanics)
		assert.True(t, defense.Mechanics.RequiresArmor)
		assert.Equal(t, []string{"light", "medium", "heavy"}, defense.Mechanics.ArmorTypes)
		assert.Equal(t, 1, defense.Mechanics.ArmorClassBonus)
		great := featByID(t, data, "great_weapon_fighting")
		require.NotNil(t, great.Mechanics)
		assert.Equal(t, "melee", great.Mechanics.AttackType)
		assert.Equal(t, "two_hands", great.Mechanics.Grip)
		assert.Equal(t, []string{"two-handed", "versatile"}, great.Mechanics.WeaponProperties)
		assert.Equal(t, 3, great.Mechanics.DamageDieMinimum)
		two := featByID(t, data, "two_weapon_fighting")
		require.NotNil(t, two.Mechanics)
		assert.Equal(t, "light", two.Mechanics.WeaponProperty)
		assert.True(t, two.Mechanics.OffhandDamageModifier)
		assert.True(t, two.Mechanics.AvoidDoubleAdd)
	})
	t.Run("Happy path: Grappler keeps its three benefits", func(t *testing.T) {
		grappler := featByID(t, data, "grappler")
		require.NotNil(t, grappler.Mechanics)
		assert.True(t, grappler.Mechanics.PunchAndGrabOncePerTurn)
		assert.True(t, grappler.Mechanics.AttackAdvantageVsGrappled)
		assert.True(t, grappler.Mechanics.FastWrestler)
	})
	t.Run("Happy path: Epic Boons keep their own mechanics", func(t *testing.T) {
		prowess := featByID(t, data, "boon_of_combat_prowess")
		require.NotNil(t, prowess.Mechanics)
		assert.True(t, prowess.Mechanics.PeerlessAim)
		assert.Equal(t, "start_of_next_turn", prowess.Mechanics.PeerlessAimRecharge)
		travel := featByID(t, data, "boon_of_dimensional_travel")
		require.NotNil(t, travel.Mechanics)
		assert.Equal(t, &TeleportMechanic{DistanceFt: 30, AfterActions: []string{"attack", "magic"}}, travel.Mechanics.Teleport)
		fate := featByID(t, data, "boon_of_fate")
		require.NotNil(t, fate.Mechanics)
		assert.Equal(t, &FateMechanic{Dice: "2d4", RangeFt: 60, Recharge: []string{"initiative", "short_rest", "long_rest"}}, fate.Mechanics.Fate)
		offense := featByID(t, data, "boon_of_irresistible_offense")
		require.NotNil(t, offense.Mechanics)
		assert.Equal(t, []string{"bludgeoning", "piercing", "slashing"}, offense.Mechanics.IgnoreResistance)
		assert.Equal(t, "ability_modifier", offense.Mechanics.CriticalExtraDamage)
		recall := featByID(t, data, "boon_of_spell_recall")
		require.NotNil(t, recall.Mechanics)
		assert.Equal(t, &SpellSlotRecallMechanic{Die: "1d4", SlotLevels: []int{1, 2, 3, 4}, Match: "slot_level"}, recall.Mechanics.SpellSlotRecall)
		night := featByID(t, data, "boon_of_the_night_spirit")
		require.NotNil(t, night.Mechanics)
		assert.Equal(t, &InvisibilityMechanic{
			LightLevels: []string{"dim", "darkness"}, Action: "bonus_action",
			EndsAfter: []string{"action", "bonus_action", "reaction"}, ResistanceExcept: []string{"psychic", "radiant"},
		}, night.Mechanics.Invisibility)
		truesight := featByID(t, data, "boon_of_truesight")
		require.NotNil(t, truesight.Mechanics)
		assert.Equal(t, 60, truesight.Mechanics.TruesightFt)
	})
}

func TestFeatAbilityIncrease(t *testing.T) {
	data := MustLoadFeats()
	t.Run("Happy path: Ability Score Improvement takes +2 or two +1s", func(t *testing.T) {
		feat := featByID(t, data, "ability_score_improvement")
		require.NotNil(t, feat.AbilityIncrease)
		assert.Equal(t, 20, feat.AbilityIncrease.Maximum)
		assert.Equal(t, []FeatAbilityMode{
			{ID: "one_plus_two", Values: []int{2}},
			{ID: "two_plus_one", Values: []int{1, 1}},
		}, feat.AbilityIncrease.Modes)
	})
	t.Run("Happy path: Grappler takes one Strength or Dexterity", func(t *testing.T) {
		feat := featByID(t, data, "grappler")
		require.NotNil(t, feat.AbilityIncrease)
		assert.Equal(t, 20, feat.AbilityIncrease.Maximum)
		assert.Equal(t, []FeatAbilityMode{{ID: "plus_one", Values: []int{1}}}, feat.AbilityIncrease.Modes)
		assert.Equal(t, []string{"strength", "dexterity"}, feat.AbilityChoices)
	})
	t.Run("Happy path: Epic Boons take one ability to a maximum of 30", func(t *testing.T) {
		feat := featByID(t, data, "boon_of_truesight")
		require.NotNil(t, feat.AbilityIncrease)
		assert.Equal(t, 30, feat.AbilityIncrease.Maximum)
		assert.Equal(t, []FeatAbilityMode{{ID: "plus_one", Values: []int{1}}}, feat.AbilityIncrease.Modes)
	})
}

func TestFeatByIDRejectsUnknown(t *testing.T) {
	data := MustLoadFeats()
	_, ok := data.FeatByID("tough")
	assert.False(t, ok)
}

func featByID(t *testing.T, data *FeatData, id string) Feat {
	t.Helper()
	feat, ok := data.FeatByID(id)
	require.True(t, ok, id)
	return feat
}
