package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadSpells(t *testing.T) {
	data := MustLoadSpells()
	require.Equal(t, Version, data.Version)
	require.Equal(t, "System Reference Document 5.2.1", data.Source)
	require.Equal(t, "CC-BY-4.0", data.License)
	require.Len(t, data.Spells, 27)
	assert.Equal(t, []string{
		"Acid Splash", "Chill Touch", "Dancing Lights", "Druidcraft", "Eldritch Blast",
		"Elementalism", "Fire Bolt", "Guidance", "Light", "Mage Hand", "Mending",
		"Message", "Minor Illusion", "Poison Spray", "Prestidigitation", "Produce Flame",
		"Ray of Frost", "Resistance", "Sacred Flame", "Shillelagh", "Shocking Grasp",
		"Sorcerous Burst", "Spare the Dying", "Starry Wisp", "Thaumaturgy", "True Strike",
		"Vicious Mockery",
	}, data.SpellNames())
}

func TestSpellTable(t *testing.T) {
	data := MustLoadSpells()
	tests := []struct {
		id            string
		school        string
		classes       []string
		castingTime   string
		rangeType     string
		rangeDistance int
		components    []string
		duration      string
		concentration bool
	}{
		{id: "acid_splash", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "chill_touch", school: "necromancy", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "dancing_lights", school: "illusion", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true},
		{id: "druidcraft", school: "transmutation", classes: []string{"druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "eldritch_blast", school: "evocation", classes: []string{"warlock"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "elementalism", school: "transmutation", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "fire_bolt", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "guidance", school: "divination", classes: []string{"cleric", "druid"}, castingTime: "action", rangeType: "touch", components: []string{"V", "S"}, duration: "minute_1", concentration: true},
		{id: "light", school: "evocation", classes: []string{"bard", "cleric", "sorcerer", "wizard"}, castingTime: "action", rangeType: "touch", components: []string{"V", "M"}, duration: "hour_1"},
		{id: "mage_hand", school: "conjuration", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "minute_1"},
		{id: "mending", school: "transmutation", classes: []string{"bard", "cleric", "druid", "sorcerer", "wizard"}, castingTime: "minute_1", rangeType: "touch", components: []string{"V", "S", "M"}, duration: "instantaneous"},
		{id: "message", school: "transmutation", classes: []string{"bard", "druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"S", "M"}, duration: "round_1"},
		{id: "minor_illusion", school: "illusion", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"S", "M"}, duration: "minute_1"},
		{id: "poison_spray", school: "necromancy", classes: []string{"druid", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "prestidigitation", school: "transmutation", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 10, components: []string{"V", "S"}, duration: "hour_1"},
		{id: "produce_flame", school: "conjuration", classes: []string{"druid"}, castingTime: "bonus_action", rangeType: "self", components: []string{"V", "S"}, duration: "minute_10"},
		{id: "ray_of_frost", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "resistance", school: "abjuration", classes: []string{"cleric", "druid"}, castingTime: "action", rangeType: "touch", components: []string{"V", "S"}, duration: "minute_1", concentration: true},
		{id: "sacred_flame", school: "evocation", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "shillelagh", school: "transmutation", classes: []string{"druid"}, castingTime: "bonus_action", rangeType: "self", components: []string{"V", "S", "M"}, duration: "minute_1"},
		{id: "shocking_grasp", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "touch", components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "sorcerous_burst", school: "evocation", classes: []string{"sorcerer"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "spare_the_dying", school: "necromancy", classes: []string{"cleric", "druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 15, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "starry_wisp", school: "evocation", classes: []string{"bard", "druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous"},
		{id: "thaumaturgy", school: "transmutation", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V"}, duration: "minute_1"},
		{id: "true_strike", school: "divination", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "self", components: []string{"S", "M"}, duration: "instantaneous"},
		{id: "vicious_mockery", school: "enchantment", classes: []string{"bard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "instantaneous"},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			spell := spellByID(t, data, test.id)
			assert.Equal(t, 0, spell.Level)
			assert.Equal(t, test.school, spell.School)
			assert.Equal(t, test.classes, spellClassIDs(spell))
			assert.Equal(t, test.castingTime, spell.CastingTime)
			assert.Equal(t, test.rangeType, spell.Range.Type)
			assert.Equal(t, test.rangeDistance, spell.Range.Distance)
			assert.Equal(t, test.components, spell.Components)
			assert.Equal(t, test.duration, spell.Duration)
			assert.Equal(t, test.concentration, spell.Concentration)
			assert.False(t, spell.Ritual)
		})
	}
}

func TestSpellByIDRejectsUnknown(t *testing.T) {
	data := MustLoadSpells()
	_, ok := data.SpellByID("fire_bolt")
	assert.True(t, ok)
	_, ok = data.SpellByID("wish")
	assert.False(t, ok)
}

func TestValidateSpellRejectsIncompleteValues(t *testing.T) {
	classIDs := map[string]bool{"wizard": true}
	valid := Spell{
		ID: "probe", Name: "Probe", Level: 0, School: "evocation",
		Classes: []SpellClass{{ID: "wizard", Level: 0}}, CastingTime: "action",
		Range: SpellRange{Type: "self"}, Components: []string{"V"}, Duration: "instantaneous",
	}
	t.Run("Happy path: a valid cantrip passes", func(t *testing.T) {
		require.NoError(t, validateSpell(valid, classIDs))
	})
	t.Run("Error: feet range without a distance", func(t *testing.T) {
		spell := valid
		spell.Range = SpellRange{Type: "feet"}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: touch range with a distance", func(t *testing.T) {
		spell := valid
		spell.Range = SpellRange{Type: "touch", Distance: 30}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: empty components", func(t *testing.T) {
		spell := valid
		spell.Components = nil
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: cantrip marked as ritual", func(t *testing.T) {
		spell := valid
		spell.Ritual = true
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: unknown class", func(t *testing.T) {
		spell := valid
		spell.Classes = []SpellClass{{ID: "artificer", Level: 0}}
		require.Error(t, validateSpell(spell, classIDs))
	})
}

var pendingCitedSpells = []string{
	"Aid", "Alter Self", "Arcane Eye", "Aura of Life", "Beacon of Hope", "Bless",
	"Blight", "Blur", "Burning Hands", "Charm Monster", "Chromatic Orb", "Command",
	"Commune", "Cone of Cold", "Cure Wounds", "Darkness", "Death Ward", "Detect Magic",
	"Disguise Self", "Dispel Magic", "Dragon's Breath", "Faerie Fire", "False Life",
	"Fear", "Find Familiar", "Fire Shield", "Fireball", "Flame Strike", "Fly", "Fog Cloud",
	"Freedom of Movement", "Geas", "Greater Restoration", "Guardian of Faith",
	"Hellish Rebuke", "Hold Person", "Ice Storm", "Insect Plague", "Invisibility",
	"Jump", "Legend Lore", "Lesser Restoration", "Levitate", "Lightning Bolt",
	"Longstrider", "Mage Armor", "Mass Cure Wounds", "Mass Healing Word", "Misty Step",
	"Pass without Trace", "Polymorph", "Protection from Evil and Good",
	"Ray of Enfeeblement", "Ray of Sickness", "Revivify", "Scorching Ray",
	"Shield of Faith", "Silent Image", "Sleep", "Sleet Storm", "Speak with Animals",
	"Speak with Dead", "Stinking Cloud", "Suggestion", "Summon Dragon", "Tree Stride",
	"Wall of Fire", "Wall of Stone", "Water Breathing", "Web", "Zone of Truth",
}

func TestCitedSpellsArePresentOrPending(t *testing.T) {
	spells := MustLoadSpells()
	present := make(map[string]bool, len(spells.Spells))
	for _, spell := range spells.Spells {
		present[spell.Name] = true
	}
	pending := make(map[string]bool, len(pendingCitedSpells))
	for _, name := range pendingCitedSpells {
		pending[name] = true
	}
	cited := citedSpellNames(t)
	require.Len(t, cited, 83)
	assert.Len(t, pending, 71)
	assert.Len(t, pending, len(pendingCitedSpells), "the pending list has a duplicate")
	for name := range cited {
		if !present[name] && !pending[name] {
			t.Errorf("cited spell %q is neither in spells.json nor pending", name)
		}
	}
	for name := range pending {
		if present[name] {
			t.Errorf("pending spell %q is already in spells.json; remove it from the pending list", name)
		}
	}
}

func citedSpellNames(t *testing.T) map[string]bool {
	t.Helper()
	names := make(map[string]bool)
	for _, subclass := range MustLoadSubclasses().Subclasses {
		for _, spell := range subclass.PreparedSpells {
			names[spell.Name] = true
		}
	}
	species := MustLoadSpecies()
	for _, entry := range species.Species {
		for _, spell := range entry.Spells {
			names[spell.Name] = true
		}
	}
	for _, lineage := range species.Lineages {
		for _, spell := range lineage.Spells {
			names[spell.Name] = true
		}
		if lineage.Device != nil && lineage.Device.Spell != "" {
			names[lineage.Device.Spell] = true
		}
	}
	for _, invocation := range MustLoadInvocations().Invocations {
		if invocation.Mechanics != nil && invocation.Mechanics.Spell != "" {
			names[invocation.Mechanics.Spell] = true
		}
	}
	return names
}

func spellByID(t *testing.T, data *SpellData, id string) Spell {
	t.Helper()
	spell, ok := data.SpellByID(id)
	require.True(t, ok, id)
	return spell
}

func spellClassIDs(spell Spell) []string {
	ids := make([]string, 0, len(spell.Classes))
	for _, class := range spell.Classes {
		ids = append(ids, class.ID)
	}
	return ids
}
