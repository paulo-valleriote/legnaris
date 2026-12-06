package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadInvocations(t *testing.T) {
	data := MustLoadInvocations()
	require.Equal(t, Version, data.Version)
	require.Equal(t, "System Reference Document 5.2.1", data.Source)
	require.Equal(t, "CC-BY-4.0", data.License)
	require.Len(t, data.Invocations, 28)
	assert.Equal(t, []string{
		"Agonizing Blast", "Armor of Shadows", "Ascendant Step", "Devil's Sight",
		"Devouring Blade", "Eldritch Mind", "Eldritch Smite", "Eldritch Spear",
		"Fiendish Vigor", "Gaze of Two Minds", "Gift of the Depths",
		"Gift of the Protectors", "Investment of the Chain Master",
		"Lessons of the First Ones", "Lifedrinker", "Mask of Many Faces",
		"Master of Myriad Forms", "Misty Visions", "One with Shadows",
		"Otherworldly Leap", "Pact of the Blade", "Pact of the Chain",
		"Pact of the Tome", "Repelling Blast", "Thirsting Blade",
		"Visions of Distant Realms", "Whispers of the Grave", "Witch Sight",
	}, data.InvocationNames())
}

func TestInvocationTable(t *testing.T) {
	data := MustLoadInvocations()
	tests := []struct {
		id         string
		level      int
		repeatable bool
		prereqs    []InvocationPrerequisite
	}{
		{id: "agonizing_blast", level: 2, repeatable: true, prereqs: []InvocationPrerequisite{{Type: "cantrip_damage"}}},
		{id: "armor_of_shadows", level: 1},
		{id: "ascendant_step", level: 5},
		{id: "devils_sight", level: 2},
		{id: "devouring_blade", level: 12, prereqs: []InvocationPrerequisite{{Type: "invocation", Value: "thirsting_blade"}}},
		{id: "eldritch_mind", level: 1},
		{id: "eldritch_smite", level: 5, prereqs: []InvocationPrerequisite{{Type: "pact", Value: "blade"}}},
		{id: "eldritch_spear", level: 2, repeatable: true, prereqs: []InvocationPrerequisite{{Type: "cantrip_damage_range"}}},
		{id: "fiendish_vigor", level: 2},
		{id: "gaze_of_two_minds", level: 5},
		{id: "gift_of_the_depths", level: 5},
		{id: "gift_of_the_protectors", level: 9, prereqs: []InvocationPrerequisite{{Type: "pact", Value: "tome"}}},
		{id: "investment_of_the_chain_master", level: 5, prereqs: []InvocationPrerequisite{{Type: "pact", Value: "chain"}}},
		{id: "lessons_of_the_first_ones", level: 2, repeatable: true},
		{id: "lifedrinker", level: 9, prereqs: []InvocationPrerequisite{{Type: "pact", Value: "blade"}}},
		{id: "mask_of_many_faces", level: 2},
		{id: "master_of_myriad_forms", level: 5},
		{id: "misty_visions", level: 2},
		{id: "one_with_shadows", level: 5},
		{id: "otherworldly_leap", level: 2},
		{id: "pact_of_the_blade", level: 1},
		{id: "pact_of_the_chain", level: 1},
		{id: "pact_of_the_tome", level: 1},
		{id: "repelling_blast", level: 2, repeatable: true, prereqs: []InvocationPrerequisite{{Type: "cantrip_attack"}}},
		{id: "thirsting_blade", level: 5, prereqs: []InvocationPrerequisite{{Type: "pact", Value: "blade"}}},
		{id: "visions_of_distant_realms", level: 9},
		{id: "whispers_of_the_grave", level: 7},
		{id: "witch_sight", level: 15},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			invocation := invocationByID(t, data, test.id)
			assert.Equal(t, test.level, invocation.MinimumLevel)
			assert.Equal(t, test.repeatable, invocation.Repeatable)
			assert.Equal(t, test.prereqs, invocation.Prerequisites)
		})
	}
}

func TestInvocationMechanicsTable(t *testing.T) {
	data := MustLoadInvocations()
	t.Run("Happy path: Agonizing Blast adds Charisma to damage", func(t *testing.T) {
		invocation := invocationByID(t, data, "agonizing_blast")
		require.NotNil(t, invocation.Mechanics)
		assert.Equal(t, "charisma_modifier", invocation.Mechanics.DamageBonus)
	})
	t.Run("Happy path: spell invocations cast without a slot", func(t *testing.T) {
		for _, test := range []struct {
			id    string
			spell string
			mode  string
		}{
			{id: "armor_of_shadows", spell: "Mage Armor", mode: "at_will"},
			{id: "ascendant_step", spell: "Levitate", mode: "at_will"},
			{id: "gift_of_the_depths", spell: "Water Breathing", mode: "once_per_long_rest"},
			{id: "mask_of_many_faces", spell: "Disguise Self", mode: "at_will"},
			{id: "visions_of_distant_realms", spell: "Arcane Eye", mode: "at_will"},
		} {
			invocation := invocationByID(t, data, test.id)
			require.NotNil(t, invocation.Mechanics, test.id)
			assert.Equal(t, test.spell, invocation.Mechanics.Spell, test.id)
			assert.Equal(t, test.mode, invocation.Mechanics.CastWithoutSlot, test.id)
		}
	})
	t.Run("Happy path: numeric and pact invocations keep their values", func(t *testing.T) {
		devilsSight := invocationByID(t, data, "devils_sight")
		require.NotNil(t, devilsSight.Mechanics)
		assert.Equal(t, 120, devilsSight.Mechanics.DarkvisionFt)
		repelling := invocationByID(t, data, "repelling_blast")
		require.NotNil(t, repelling.Mechanics)
		assert.Equal(t, 10, repelling.Mechanics.PushDistanceFt)
		thirsting := invocationByID(t, data, "thirsting_blade")
		require.NotNil(t, thirsting.Mechanics)
		assert.Equal(t, 1, thirsting.Mechanics.ExtraAttacks)
		witchSight := invocationByID(t, data, "witch_sight")
		require.NotNil(t, witchSight.Mechanics)
		assert.Equal(t, 30, witchSight.Mechanics.TruesightFt)
		pact := invocationByID(t, data, "pact_of_the_blade")
		require.NotNil(t, pact.Mechanics)
		assert.True(t, pact.Mechanics.PactWeapon)
	})
}

func TestInvocationByIDRejectsUnknown(t *testing.T) {
	data := MustLoadInvocations()
	_, ok := data.InvocationByID("repelling_blast")
	assert.True(t, ok)
	_, ok = data.InvocationByID("eldritch_blast")
	assert.False(t, ok)
}

func invocationByID(t *testing.T, data *InvocationData, id string) Invocation {
	t.Helper()
	invocation, ok := data.InvocationByID(id)
	require.True(t, ok, id)
	return invocation
}
