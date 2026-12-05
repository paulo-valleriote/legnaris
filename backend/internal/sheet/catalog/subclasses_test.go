package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadSubclasses(t *testing.T) {
	data := MustLoadSubclasses()
	classes := MustLoad()
	require.Equal(t, Version, data.Version)
	require.Equal(t, "System Reference Document 5.2.1", data.Source)
	require.Equal(t, "CC-BY-4.0", data.License)
	require.Len(t, data.Subclasses, 12)
	assert.Equal(t, []string{
		"Path of the Berserker", "College of Lore", "Life Domain", "Circle of the Land",
		"Champion", "Warrior of the Open Hand", "Oath of Devotion", "Hunter", "Thief",
		"Draconic Sorcery", "Fiend Patron", "Evoker",
	}, data.SubclassNames())

	seenClasses := make(map[string]bool, len(data.Subclasses))
	for _, subclass := range data.Subclasses {
		_, ok := classes.ClassByID(subclass.ClassID)
		assert.True(t, ok, subclass.ID)
		assert.False(t, seenClasses[subclass.ClassID], subclass.ClassID)
		seenClasses[subclass.ClassID] = true
	}
	assert.Len(t, seenClasses, len(classes.Classes))
}

func TestSubclassFeatureTable(t *testing.T) {
	data := MustLoadSubclasses()
	tests := []struct {
		id       string
		features []SubclassFeature
	}{
		{
			id: "barbarian_path_of_the_berserker",
			features: []SubclassFeature{
				{Level: 3, Name: "Frenzy"}, {Level: 6, Name: "Mindless Rage"},
				{Level: 10, Name: "Retaliation"}, {Level: 14, Name: "Intimidating Presence"},
			},
		},
		{
			id: "bard_college_of_lore",
			features: []SubclassFeature{
				{Level: 3, Name: "Bonus Proficiencies"}, {Level: 3, Name: "Cutting Words"},
				{Level: 6, Name: "Magical Discoveries"}, {Level: 14, Name: "Peerless Skill"},
			},
		},
		{
			id: "cleric_life_domain",
			features: []SubclassFeature{
				{Level: 3, Name: "Disciple of Life"}, {Level: 3, Name: "Life Domain Spells"},
				{Level: 3, Name: "Preserve Life"}, {Level: 6, Name: "Blessed Healer"},
				{Level: 17, Name: "Supreme Healing"},
			},
		},
		{
			id: "druid_circle_of_the_land",
			features: []SubclassFeature{
				{Level: 3, Name: "Circle of the Land Spells"}, {Level: 3, Name: "Land's Aid"},
				{Level: 6, Name: "Natural Recovery"}, {Level: 10, Name: "Nature's Ward"},
				{Level: 14, Name: "Nature's Sanctuary"},
			},
		},
		{
			id: "fighter_champion",
			features: []SubclassFeature{
				{Level: 3, Name: "Improved Critical"}, {Level: 3, Name: "Remarkable Athlete"},
				{Level: 7, Name: "Additional Fighting Style"}, {Level: 10, Name: "Heroic Warrior"},
				{Level: 15, Name: "Superior Critical"}, {Level: 18, Name: "Survivor"},
			},
		},
		{
			id: "monk_warrior_of_the_open_hand",
			features: []SubclassFeature{
				{Level: 3, Name: "Open Hand Technique"}, {Level: 6, Name: "Wholeness of Body"},
				{Level: 11, Name: "Fleet Step"}, {Level: 17, Name: "Quivering Palm"},
			},
		},
		{
			id: "paladin_oath_of_devotion",
			features: []SubclassFeature{
				{Level: 3, Name: "Oath of Devotion Spells"}, {Level: 3, Name: "Sacred Weapon"},
				{Level: 7, Name: "Aura of Devotion"}, {Level: 15, Name: "Smite of Protection"},
				{Level: 20, Name: "Holy Nimbus"},
			},
		},
		{
			id: "ranger_hunter",
			features: []SubclassFeature{
				{Level: 3, Name: "Hunter's Lore"}, {Level: 3, Name: "Hunter's Prey"},
				{Level: 7, Name: "Defensive Tactics"}, {Level: 11, Name: "Superior Hunter's Prey"},
				{Level: 15, Name: "Superior Hunter's Defense"},
			},
		},
		{
			id: "rogue_thief",
			features: []SubclassFeature{
				{Level: 3, Name: "Fast Hands"}, {Level: 3, Name: "Second-Story Work"},
				{Level: 9, Name: "Supreme Sneak"}, {Level: 13, Name: "Use Magic Device"},
				{Level: 17, Name: "Thief's Reflexes"},
			},
		},
		{
			id: "sorcerer_draconic_sorcery",
			features: []SubclassFeature{
				{Level: 3, Name: "Draconic Resilience"}, {Level: 3, Name: "Draconic Spells"},
				{Level: 6, Name: "Elemental Affinity"}, {Level: 14, Name: "Dragon Wings"},
				{Level: 18, Name: "Dragon Companion"},
			},
		},
		{
			id: "warlock_fiend_patron",
			features: []SubclassFeature{
				{Level: 3, Name: "Dark One's Blessing"}, {Level: 3, Name: "Fiend Spells"},
				{Level: 6, Name: "Dark One's Own Luck"}, {Level: 10, Name: "Fiendish Resilience"},
				{Level: 14, Name: "Hurl Through Hell"},
			},
		},
		{
			id: "wizard_evoker",
			features: []SubclassFeature{
				{Level: 3, Name: "Evocation Savant"}, {Level: 3, Name: "Potent Cantrip"},
				{Level: 6, Name: "Sculpt Spells"}, {Level: 10, Name: "Empowered Evocation"},
				{Level: 14, Name: "Overchannel"},
			},
		},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			subclass := subclassByID(t, data, test.id)
			assert.Equal(t, test.features, subclass.Features)
		})
	}
}

func TestSubclassPreparedSpellTable(t *testing.T) {
	data := MustLoadSubclasses()
	tests := []struct {
		id      string
		count   int
		options []string
		spot    []PreparedSpell
	}{
		{
			id: "cleric_life_domain", count: 10,
			spot: []PreparedSpell{
				{ClassLevel: 3, Name: "Aid"}, {ClassLevel: 5, Name: "Revivify"},
				{ClassLevel: 9, Name: "Mass Cure Wounds"},
			},
		},
		{
			id: "druid_circle_of_the_land", count: 24,
			options: []string{"arid", "polar", "temperate", "tropical"},
			spot: []PreparedSpell{
				{ClassLevel: 3, Name: "Fire Bolt", Option: "arid"},
				{ClassLevel: 9, Name: "Cone of Cold", Option: "polar"},
				{ClassLevel: 5, Name: "Lightning Bolt", Option: "temperate"},
				{ClassLevel: 7, Name: "Polymorph", Option: "tropical"},
			},
		},
		{
			id: "paladin_oath_of_devotion", count: 10,
			spot: []PreparedSpell{
				{ClassLevel: 3, Name: "Shield of Faith"}, {ClassLevel: 9, Name: "Dispel Magic"},
				{ClassLevel: 17, Name: "Flame Strike"},
			},
		},
		{
			id: "sorcerer_draconic_sorcery", count: 10,
			spot: []PreparedSpell{
				{ClassLevel: 3, Name: "Dragon's Breath"}, {ClassLevel: 5, Name: "Fly"},
				{ClassLevel: 9, Name: "Summon Dragon"},
			},
		},
		{
			id: "warlock_fiend_patron", count: 10,
			spot: []PreparedSpell{
				{ClassLevel: 3, Name: "Scorching Ray"}, {ClassLevel: 7, Name: "Wall of Fire"},
				{ClassLevel: 9, Name: "Insect Plague"},
			},
		},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			subclass := subclassByID(t, data, test.id)
			assert.Len(t, subclass.PreparedSpells, test.count)
			assert.Equal(t, test.options, subclass.SpellOptions)
			for _, spell := range test.spot {
				assert.Contains(t, subclass.PreparedSpells, spell)
			}
		})
	}
}

func TestSubclassSpellOptionsUseOnlyTheirList(t *testing.T) {
	data := MustLoadSubclasses()
	for _, subclass := range data.Subclasses {
		options := make(map[string]bool, len(subclass.SpellOptions))
		for _, option := range subclass.SpellOptions {
			options[option] = true
		}
		for _, spell := range subclass.PreparedSpells {
			if len(options) == 0 {
				assert.Empty(t, spell.Option, subclass.ID)
				continue
			}
			assert.True(t, options[spell.Option], "%s %s", subclass.ID, spell.Name)
		}
	}
}

func TestSubclassByIDRejectsUnknown(t *testing.T) {
	data := MustLoadSubclasses()
	_, ok := data.SubclassByID("artificer")
	assert.False(t, ok)
}

func subclassByID(t *testing.T, data *SubclassData, id string) Subclass {
	t.Helper()
	subclass, ok := data.SubclassByID(id)
	require.True(t, ok, id)
	return subclass
}
