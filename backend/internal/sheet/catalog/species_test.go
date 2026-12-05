package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadSpecies(t *testing.T) {
	data := MustLoadSpecies()
	require.Equal(t, Version, data.Version)
	require.Equal(t, "System Reference Document 5.2.1", data.Source)
	require.Equal(t, "CC-BY-4.0", data.License)
	require.Len(t, data.Species, 9)
	require.Len(t, data.Lineages, 8)
	assert.Equal(t, []string{
		"Dragonborn", "Dwarf", "Elf", "Gnome", "Goliath", "Halfling", "Human", "Orc", "Tiefling",
	}, data.SpeciesNames())
	assert.Equal(t, []string{
		"Drow", "High Elf", "Wood Elf", "Forest Gnome", "Rock Gnome", "Abyssal", "Chthonic", "Infernal",
	}, data.LineageNames())

	for _, lineage := range data.Lineages {
		_, ok := data.SpeciesByID(lineage.SpeciesID)
		assert.True(t, ok, lineage.ID)
	}
}

func TestSpeciesTable(t *testing.T) {
	data := MustLoadSpecies()
	tests := []struct {
		id     string
		sizes  []string
		speed  int
		traits []LevelTrait
	}{
		{
			id: "dragonborn", sizes: []string{"medium"}, speed: 30,
			traits: []LevelTrait{
				{Level: 1, Name: "Draconic Ancestry"}, {Level: 1, Name: "Breath Weapon"},
				{Level: 1, Name: "Damage Resistance"}, {Level: 1, Name: "Darkvision"},
				{Level: 5, Name: "Draconic Flight"},
			},
		},
		{
			id: "dwarf", sizes: []string{"medium"}, speed: 30,
			traits: []LevelTrait{
				{Level: 1, Name: "Darkvision"}, {Level: 1, Name: "Dwarven Resilience"},
				{Level: 1, Name: "Dwarven Toughness"}, {Level: 1, Name: "Stonecunning"},
			},
		},
		{
			id: "elf", sizes: []string{"medium"}, speed: 30,
			traits: []LevelTrait{
				{Level: 1, Name: "Darkvision"}, {Level: 1, Name: "Elven Lineage"},
				{Level: 1, Name: "Fey Ancestry"}, {Level: 1, Name: "Keen Senses"},
				{Level: 1, Name: "Trance"},
			},
		},
		{
			id: "gnome", sizes: []string{"small"}, speed: 30,
			traits: []LevelTrait{
				{Level: 1, Name: "Darkvision"}, {Level: 1, Name: "Gnomish Cunning"},
				{Level: 1, Name: "Gnomish Lineage"},
			},
		},
		{
			id: "goliath", sizes: []string{"medium"}, speed: 35,
			traits: []LevelTrait{
				{Level: 1, Name: "Giant Ancestry"}, {Level: 1, Name: "Powerful Build"},
				{Level: 5, Name: "Large Form"},
			},
		},
		{
			id: "halfling", sizes: []string{"small"}, speed: 30,
			traits: []LevelTrait{
				{Level: 1, Name: "Brave"}, {Level: 1, Name: "Halfling Nimbleness"},
				{Level: 1, Name: "Luck"}, {Level: 1, Name: "Naturally Stealthy"},
			},
		},
		{
			id: "human", sizes: []string{"medium", "small"}, speed: 30,
			traits: []LevelTrait{
				{Level: 1, Name: "Resourceful"}, {Level: 1, Name: "Skillful"}, {Level: 1, Name: "Versatile"},
			},
		},
		{
			id: "orc", sizes: []string{"medium"}, speed: 30,
			traits: []LevelTrait{
				{Level: 1, Name: "Adrenaline Rush"}, {Level: 1, Name: "Darkvision"},
				{Level: 1, Name: "Relentless Endurance"},
			},
		},
		{
			id: "tiefling", sizes: []string{"medium", "small"}, speed: 30,
			traits: []LevelTrait{
				{Level: 1, Name: "Darkvision"}, {Level: 1, Name: "Fiendish Legacy"},
				{Level: 1, Name: "Otherworldly Presence"},
			},
		},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			species := speciesByID(t, data, test.id)
			assert.Equal(t, "humanoid", species.CreatureType)
			assert.Equal(t, test.sizes, species.Sizes)
			assert.Equal(t, test.speed, species.Speed)
			assert.Equal(t, test.traits, species.Traits)
		})
	}
}

func TestSpeciesOptions(t *testing.T) {
	data := MustLoadSpecies()
	t.Run("Happy path: Dragonborn has the ten Draconic Ancestors", func(t *testing.T) {
		dragonborn := speciesByID(t, data, "dragonborn")
		require.Len(t, dragonborn.Options, 10)
		assert.Equal(t, SpeciesOption{ID: "black", Name: "Black", DamageType: "acid"}, dragonborn.Options[0])
		assert.Equal(t, SpeciesOption{ID: "white", Name: "White", DamageType: "cold"}, dragonborn.Options[9])
	})
	t.Run("Happy path: Goliath has the six Giant Ancestries", func(t *testing.T) {
		goliath := speciesByID(t, data, "goliath")
		require.Len(t, goliath.Options, 6)
		assert.Equal(t, "Cloud's Jaunt", goliath.Options[0].Name)
		assert.Equal(t, "Cloud Giant", goliath.Options[0].Giant)
		assert.Equal(t, "Storm's Thunder", goliath.Options[5].Name)
		assert.Equal(t, "Storm Giant", goliath.Options[5].Giant)
	})
}

func TestLineageTable(t *testing.T) {
	data := MustLoadSpecies()
	abilities := []string{"intelligence", "wisdom", "charisma"}
	tests := []struct {
		id         string
		speciesID  string
		darkvision int
		speed      int
		resistance string
		abilities  []string
		traits     []LevelTrait
		device     *LineageDevice
		spells     []GrantedSpell
	}{
		{
			id: "drow", speciesID: "elf", darkvision: 120, abilities: abilities,
			spells: []GrantedSpell{
				{Level: 1, Name: "Dancing Lights", Kind: "cantrip"},
				{Level: 3, Name: "Faerie Fire", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
				{Level: 5, Name: "Darkness", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
			},
		},
		{
			id: "high_elf", speciesID: "elf", abilities: abilities,
			spells: []GrantedSpell{
				{Level: 1, Name: "Prestidigitation", Kind: "cantrip", Swap: "wizard_cantrip_on_long_rest"},
				{Level: 3, Name: "Detect Magic", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
				{Level: 5, Name: "Misty Step", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
			},
		},
		{
			id: "wood_elf", speciesID: "elf", speed: 35, abilities: abilities,
			spells: []GrantedSpell{
				{Level: 1, Name: "Druidcraft", Kind: "cantrip"},
				{Level: 3, Name: "Longstrider", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
				{Level: 5, Name: "Pass without Trace", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
			},
		},
		{
			id: "forest_gnome", speciesID: "gnome", abilities: abilities,
			spells: []GrantedSpell{
				{Level: 1, Name: "Minor Illusion", Kind: "cantrip"},
				{Level: 1, Name: "Speak with Animals", Kind: "spell", AlwaysPrepared: true, FreeCast: "proficiency_bonus_per_long_rest"},
			},
		},
		{
			id: "rock_gnome", speciesID: "gnome", abilities: abilities,
			traits: []LevelTrait{{Level: 1, Name: "Clockwork Device"}},
			device: &LineageDevice{
				Name: "Clockwork Device", Size: "tiny", ArmorClass: 5, HitPoints: 1,
				DurationHours: 8, MaxActive: 3, CreationMinutes: 10, Spell: "Prestidigitation",
			},
			spells: []GrantedSpell{
				{Level: 1, Name: "Mending", Kind: "cantrip"},
				{Level: 1, Name: "Prestidigitation", Kind: "cantrip"},
			},
		},
		{
			id: "abyssal", speciesID: "tiefling", resistance: "poison", abilities: abilities,
			spells: []GrantedSpell{
				{Level: 1, Name: "Poison Spray", Kind: "cantrip"},
				{Level: 1, Name: "Thaumaturgy", Kind: "cantrip", Source: "otherworldly_presence", AbilitySource: "fiendish_legacy"},
				{Level: 3, Name: "Ray of Sickness", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
				{Level: 5, Name: "Hold Person", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
			},
		},
		{
			id: "chthonic", speciesID: "tiefling", resistance: "necrotic", abilities: abilities,
			spells: []GrantedSpell{
				{Level: 1, Name: "Chill Touch", Kind: "cantrip"},
				{Level: 1, Name: "Thaumaturgy", Kind: "cantrip", Source: "otherworldly_presence", AbilitySource: "fiendish_legacy"},
				{Level: 3, Name: "False Life", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
				{Level: 5, Name: "Ray of Enfeeblement", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
			},
		},
		{
			id: "infernal", speciesID: "tiefling", resistance: "fire", abilities: abilities,
			spells: []GrantedSpell{
				{Level: 1, Name: "Fire Bolt", Kind: "cantrip"},
				{Level: 1, Name: "Thaumaturgy", Kind: "cantrip", Source: "otherworldly_presence", AbilitySource: "fiendish_legacy"},
				{Level: 3, Name: "Hellish Rebuke", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
				{Level: 5, Name: "Darkness", Kind: "spell", AlwaysPrepared: true, FreeCast: "once_per_long_rest"},
			},
		},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			lineage := lineageByID(t, data, test.id)
			assert.Equal(t, test.speciesID, lineage.SpeciesID)
			assert.Equal(t, test.darkvision, lineage.Darkvision)
			assert.Equal(t, test.speed, lineage.Speed)
			assert.Equal(t, test.resistance, lineage.DamageResistance)
			assert.Equal(t, test.abilities, lineage.SpellcastingAbilityChoices)
			assert.Equal(t, test.traits, lineage.Traits)
			assert.Equal(t, test.device, lineage.Device)
			assert.Equal(t, test.spells, lineage.Spells)
		})
	}
}

func TestSpeciesByIDRejectsUnknown(t *testing.T) {
	data := MustLoadSpecies()
	_, speciesOK := data.SpeciesByID("aasimar")
	_, lineageOK := data.LineageByID("aasimar")
	assert.False(t, speciesOK)
	assert.False(t, lineageOK)
}

func speciesByID(t *testing.T, data *SpeciesData, id string) Species {
	t.Helper()
	species, ok := data.SpeciesByID(id)
	require.True(t, ok, id)
	return species
}

func lineageByID(t *testing.T, data *SpeciesData, id string) Lineage {
	t.Helper()
	lineage, ok := data.LineageByID(id)
	require.True(t, ok, id)
	return lineage
}
