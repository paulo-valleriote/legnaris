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
	require.Len(t, data.Spells, 183)
	assert.Equal(t, []string{
		"Acid Arrow", "Acid Splash", "Aid", "Alarm",
		"Alter Self", "Animal Friendship", "Animal Messenger", "Animate Dead",
		"Arcane Lock", "Arcanist's Magic Aura", "Augury", "Bane",
		"Barkskin", "Beacon of Hope", "Bestow Curse", "Bless",
		"Blindness/Deafness", "Blink", "Blur", "Burning Hands",
		"Call Lightning", "Calm Emotions", "Charm Person", "Chill Touch",
		"Chromatic Orb", "Clairvoyance", "Color Spray", "Command",
		"Comprehend Languages", "Conjure Animals", "Continual Flame", "Counterspell",
		"Create Food and Water", "Create or Destroy Water", "Cure Wounds", "Dancing Lights",
		"Darkness", "Darkvision", "Daylight", "Detect Evil and Good",
		"Detect Magic", "Detect Poison and Disease", "Detect Thoughts", "Disguise Self",
		"Dispel Magic", "Dissonant Whispers", "Divine Favor", "Divine Smite",
		"Dragon's Breath", "Druidcraft", "Eldritch Blast", "Elementalism",
		"Enhance Ability", "Enlarge/Reduce", "Ensnaring Strike", "Entangle",
		"Enthrall", "Expeditious Retreat", "Faerie Fire", "False Life",
		"Fear", "Feather Fall", "Find Familiar", "Find Steed",
		"Find Traps", "Fire Bolt", "Fireball", "Flame Blade",
		"Flaming Sphere", "Floating Disk", "Fly", "Fog Cloud",
		"Gaseous Form", "Gentle Repose", "Glyph of Warding", "Goodberry",
		"Grease", "Guidance", "Guiding Bolt", "Gust of Wind",
		"Haste", "Healing Word", "Heat Metal", "Hellish Rebuke",
		"Heroism", "Hex", "Hideous Laughter", "Hold Person",
		"Hunter's Mark", "Hypnotic Pattern", "Ice Knife", "Identify",
		"Illusory Script", "Inflict Wounds", "Invisibility", "Jump",
		"Knock", "Lesser Restoration", "Levitate", "Light",
		"Lightning Bolt", "Locate Animals or Plants", "Locate Object", "Longstrider",
		"Mage Armor", "Mage Hand", "Magic Circle", "Magic Missile",
		"Magic Mouth", "Magic Weapon", "Major Image", "Mass Healing Word",
		"Meld into Stone", "Mending", "Message", "Mind Spike",
		"Minor Illusion", "Mirror Image", "Misty Step", "Moonbeam",
		"Nondetection", "Pass without Trace", "Phantasmal Force", "Phantom Steed",
		"Plant Growth", "Poison Spray", "Prayer of Healing", "Prestidigitation",
		"Produce Flame", "Protection from Energy", "Protection from Evil and Good", "Protection from Poison",
		"Purify Food and Drink", "Ray of Enfeeblement", "Ray of Frost", "Ray of Sickness",
		"Remove Curse", "Resistance", "Revivify", "Rope Trick",
		"Sacred Flame", "Sanctuary", "Scorching Ray", "Searing Smite",
		"See Invisibility", "Sending", "Shatter", "Shield",
		"Shield of Faith", "Shillelagh", "Shining Smite", "Shocking Grasp",
		"Silence", "Silent Image", "Sleep", "Sleet Storm",
		"Slow", "Sorcerous Burst", "Spare the Dying", "Speak with Animals",
		"Speak with Dead", "Speak with Plants", "Spider Climb", "Spike Growth",
		"Spirit Guardians", "Spiritual Weapon", "Starry Wisp", "Stinking Cloud",
		"Suggestion", "Thaumaturgy", "Thunderwave", "Tiny Hut",
		"Tongues", "True Strike", "Unseen Servant", "Vampiric Touch",
		"Vicious Mockery", "Warding Bond", "Water Breathing", "Water Walk",
		"Web", "Wind Wall", "Zone of Truth",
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

func TestSpellTableLevel1(t *testing.T) {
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
		ritual        bool
	}{
		{id: "alarm", school: "abjuration", classes: []string{"ranger", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: true},
		{id: "animal_friendship", school: "enchantment", classes: []string{"bard", "druid", "ranger"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "bane", school: "enchantment", classes: []string{"bard", "cleric", "warlock"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "bless", school: "enchantment", classes: []string{"cleric", "paladin"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "burning_hands", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "charm_person", school: "enchantment", classes: []string{"bard", "druid", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "chromatic_orb", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "color_spray", school: "illusion", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "command", school: "enchantment", classes: []string{"bard", "cleric", "paladin"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "comprehend_languages", school: "divination", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: true},
		{id: "create_or_destroy_water", school: "transmutation", classes: []string{"cleric", "druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "cure_wounds", school: "abjuration", classes: []string{"bard", "cleric", "druid", "paladin", "ranger"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "detect_evil_and_good", school: "divination", classes: []string{"cleric", "paladin"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "detect_magic", school: "divination", classes: []string{"bard", "cleric", "druid", "paladin", "ranger", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: true},
		{id: "detect_poison_and_disease", school: "divination", classes: []string{"cleric", "druid", "paladin", "ranger"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: true},
		{id: "disguise_self", school: "illusion", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "dissonant_whispers", school: "enchantment", classes: []string{"bard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "divine_favor", school: "transmutation", classes: []string{"paladin"}, castingTime: "bonus_action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "divine_smite", school: "evocation", classes: []string{"paladin"}, castingTime: "bonus_action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "ensnaring_strike", school: "conjuration", classes: []string{"ranger"}, castingTime: "bonus_action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "entangle", school: "conjuration", classes: []string{"druid", "ranger"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "expeditious_retreat", school: "transmutation", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "bonus_action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "faerie_fire", school: "evocation", classes: []string{"bard", "druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "false_life", school: "necromancy", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "feather_fall", school: "transmutation", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "reaction", rangeType: "feet", rangeDistance: 60, components: []string{"V", "M"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "find_familiar", school: "conjuration", classes: []string{"wizard"}, castingTime: "hour_1", rangeType: "feet", rangeDistance: 10, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: true},
		{id: "floating_disk", school: "conjuration", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: true},
		{id: "fog_cloud", school: "conjuration", classes: []string{"druid", "ranger", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "goodberry", school: "conjuration", classes: []string{"druid", "ranger"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "grease", school: "conjuration", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "guiding_bolt", school: "evocation", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "round_1", concentration: false, ritual: false},
		{id: "healing_word", school: "abjuration", classes: []string{"bard", "cleric", "druid"}, castingTime: "bonus_action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "hellish_rebuke", school: "evocation", classes: []string{"warlock"}, castingTime: "reaction", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "heroism", school: "enchantment", classes: []string{"bard", "paladin"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "hex", school: "enchantment", classes: []string{"warlock"}, castingTime: "bonus_action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "hideous_laughter", school: "enchantment", classes: []string{"bard", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "hunters_mark", school: "divination", classes: []string{"ranger"}, castingTime: "bonus_action", rangeType: "feet", rangeDistance: 90, components: []string{"V"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "ice_knife", school: "conjuration", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "identify", school: "divination", classes: []string{"bard", "wizard"}, castingTime: "minute_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: true},
		{id: "illusory_script", school: "illusion", classes: []string{"bard", "warlock", "wizard"}, castingTime: "minute_1", rangeType: "touch", rangeDistance: 0, components: []string{"S", "M"}, duration: "days_10", concentration: false, ritual: true},
		{id: "inflict_wounds", school: "necromancy", classes: []string{"cleric"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "jump", school: "transmutation", classes: []string{"druid", "ranger", "sorcerer", "wizard"}, castingTime: "bonus_action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "longstrider", school: "transmutation", classes: []string{"bard", "druid", "ranger", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "mage_armor", school: "abjuration", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "magic_missile", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "protection_from_evil_and_good", school: "abjuration", classes: []string{"cleric", "druid", "paladin", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "purify_food_and_drink", school: "transmutation", classes: []string{"cleric", "druid", "paladin"}, castingTime: "action", rangeType: "feet", rangeDistance: 10, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: true},
		{id: "ray_of_sickness", school: "necromancy", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "sanctuary", school: "abjuration", classes: []string{"cleric"}, castingTime: "bonus_action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "searing_smite", school: "evocation", classes: []string{"paladin"}, castingTime: "bonus_action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "shield", school: "abjuration", classes: []string{"sorcerer", "wizard"}, castingTime: "reaction", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "round_1", concentration: false, ritual: false},
		{id: "shield_of_faith", school: "abjuration", classes: []string{"cleric", "paladin"}, castingTime: "bonus_action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "silent_image", school: "illusion", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "sleep", school: "enchantment", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "speak_with_animals", school: "divination", classes: []string{"bard", "druid", "ranger", "warlock"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_10", concentration: false, ritual: true},
		{id: "thunderwave", school: "evocation", classes: []string{"bard", "druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "unseen_servant", school: "conjuration", classes: []string{"bard", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: true},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			spell := spellByID(t, data, test.id)
			assert.Equal(t, 1, spell.Level)
			assert.Equal(t, test.school, spell.School)
			assert.Equal(t, test.classes, spellClassIDs(spell))
			assert.Equal(t, test.castingTime, spell.CastingTime)
			assert.Equal(t, test.rangeType, spell.Range.Type)
			assert.Equal(t, test.rangeDistance, spell.Range.Distance)
			assert.Equal(t, test.components, spell.Components)
			assert.Equal(t, test.duration, spell.Duration)
			assert.Equal(t, test.concentration, spell.Concentration)
			assert.Equal(t, test.ritual, spell.Ritual)
		})
	}
}

func TestSpellCastingTriggers(t *testing.T) {
	data := MustLoadSpells()
	tests := []struct {
		id          string
		trigger     string
		castingTime string
	}{
		{id: "divine_smite", trigger: "immediately_after_hitting_creature_with_melee_weapon_or_unarmed_strike", castingTime: "bonus_action"},
		{id: "ensnaring_strike", trigger: "hit_with_weapon", castingTime: "bonus_action"},
		{id: "searing_smite", trigger: "immediately_after_hitting_creature_with_melee_weapon_or_unarmed_strike", castingTime: "bonus_action"},
		{id: "feather_fall", trigger: "you_or_visible_creature_falls", castingTime: "reaction"},
		{id: "hellish_rebuke", trigger: "take_damage_from_visible_creature", castingTime: "reaction"},
		{id: "shield", trigger: "hit_by_attack_or_magic_missile", castingTime: "reaction"},
		{id: "shining_smite", trigger: "immediately_after_hitting_creature_with_melee_weapon_or_unarmed_strike", castingTime: "bonus_action"},
		{id: "counterspell", trigger: "see_creature_cast_spell", castingTime: "reaction"},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			spell := spellByID(t, data, test.id)
			assert.Equal(t, test.trigger, spell.CastingTrigger)
			assert.Equal(t, test.castingTime, spell.CastingTime)
		})
	}
}

func TestSpellDurationIsUpTo(t *testing.T) {
	data := MustLoadSpells()
	for _, id := range []string{"prestidigitation", "thaumaturgy"} {
		t.Run("Happy path: "+id, func(t *testing.T) {
			assert.True(t, spellByID(t, data, id).DurationIsUpTo)
		})
	}
	for _, id := range []string{"fire_bolt", "mage_armor"} {
		t.Run("Happy path: "+id+" is fixed", func(t *testing.T) {
			assert.False(t, spellByID(t, data, id).DurationIsUpTo)
		})
	}
}

func TestSpellMaterialDetails(t *testing.T) {
	data := MustLoadSpells()
	tests := []struct {
		id          string
		name        string
		costCP      int
		costMinimum bool
		each        bool
		worn        bool
		consumed    bool
	}{
		{id: "bless", name: "holy symbol", costCP: 500, costMinimum: true},
		{id: "chromatic_orb", name: "diamond", costCP: 5000, costMinimum: true},
		{id: "find_familiar", name: "incense", costCP: 1000, costMinimum: true, consumed: true},
		{id: "identify", name: "pearl", costCP: 10000, costMinimum: true},
		{id: "illusory_script", name: "ink", costCP: 1000, costMinimum: true, consumed: true},
		{id: "protection_from_evil_and_good", name: "holy water", costCP: 2500, costMinimum: true, consumed: true},
		{id: "arcane_lock", name: "gold dust", costCP: 2500, costMinimum: true, consumed: true},
		{id: "augury", name: "specially marked divinatory tokens", costCP: 2500, costMinimum: true},
		{id: "continual_flame", name: "ruby dust", costCP: 5000, costMinimum: true, consumed: true},
		{id: "gentle_repose", name: "copper pieces", costCP: 2, consumed: true},
		{id: "magic_mouth", name: "jade dust", costCP: 1000, costMinimum: true, consumed: true},
		{id: "warding_bond", name: "platinum rings", costCP: 5000, costMinimum: true, each: true, worn: true},
		{id: "clairvoyance", name: "focus", costCP: 10000, costMinimum: true},
		{id: "glyph_of_warding", name: "powdered diamond", costCP: 20000, costMinimum: true, consumed: true},
		{id: "magic_circle", name: "salt and powdered silver", costCP: 10000, costMinimum: true, consumed: true},
		{id: "nondetection", name: "diamond dust", costCP: 2500, costMinimum: true, consumed: true},
		{id: "revivify", name: "diamond", costCP: 30000, costMinimum: true, consumed: true},
		{id: "detect_thoughts", name: "copper piece", costCP: 1},
		{id: "true_strike", name: "weapon", costCP: 1, costMinimum: true},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			spell := spellByID(t, data, test.id)
			require.NotNil(t, spell.Material)
			assert.Equal(t, test.name, spell.Material.Name)
			assert.Equal(t, test.costCP, spell.Material.CostCP)
			assert.Equal(t, test.costMinimum, spell.Material.CostMinimum)
			assert.Equal(t, test.each, spell.Material.Each)
			assert.Equal(t, test.worn, spell.Material.WornByCasterAndTarget)
			assert.Equal(t, test.consumed, spell.Material.Consumed)
			assert.Contains(t, spell.Components, "M")
		})
	}
	t.Run("Happy path: a plain material component has no details", func(t *testing.T) {
		assert.Nil(t, spellByID(t, data, "dancing_lights").Material)
	})
}

func TestSpellTableLevel2(t *testing.T) {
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
		ritual        bool
	}{
		{id: "acid_arrow", school: "evocation", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "aid", school: "abjuration", classes: []string{"bard", "cleric", "druid", "paladin", "ranger"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "alter_self", school: "transmutation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "animal_messenger", school: "enchantment", classes: []string{"bard", "druid", "ranger"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: true},
		{id: "arcane_lock", school: "abjuration", classes: []string{"wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "arcanists_magic_aura", school: "illusion", classes: []string{"wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "augury", school: "divination", classes: []string{"cleric", "druid", "wizard"}, castingTime: "minute_1", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: true},
		{id: "barkskin", school: "transmutation", classes: []string{"druid", "ranger"}, castingTime: "bonus_action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "blindness_deafness", school: "transmutation", classes: []string{"bard", "cleric", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "blur", school: "illusion", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "calm_emotions", school: "enchantment", classes: []string{"bard", "cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "continual_flame", school: "evocation", classes: []string{"cleric", "druid", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "darkness", school: "evocation", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "darkvision", school: "transmutation", classes: []string{"druid", "ranger", "sorcerer", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "detect_thoughts", school: "divination", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "dragons_breath", school: "transmutation", classes: []string{"sorcerer", "wizard"}, castingTime: "bonus_action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "enhance_ability", school: "transmutation", classes: []string{"bard", "cleric", "druid", "ranger", "sorcerer", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "enlarge_reduce", school: "transmutation", classes: []string{"bard", "druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "enthrall", school: "enchantment", classes: []string{"bard", "warlock"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "find_steed", school: "conjuration", classes: []string{"paladin"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "find_traps", school: "divination", classes: []string{"cleric", "druid", "ranger"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "flame_blade", school: "evocation", classes: []string{"druid", "sorcerer"}, castingTime: "bonus_action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "flaming_sphere", school: "conjuration", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "gentle_repose", school: "necromancy", classes: []string{"cleric", "paladin", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "days_10", concentration: false, ritual: true},
		{id: "gust_of_wind", school: "evocation", classes: []string{"druid", "ranger", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "heat_metal", school: "transmutation", classes: []string{"bard", "druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "hold_person", school: "enchantment", classes: []string{"bard", "cleric", "druid", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "invisibility", school: "illusion", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "knock", school: "transmutation", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "lesser_restoration", school: "abjuration", classes: []string{"bard", "cleric", "druid", "paladin", "ranger"}, castingTime: "bonus_action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "levitate", school: "transmutation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "locate_animals_or_plants", school: "divination", classes: []string{"bard", "druid", "ranger"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: true},
		{id: "locate_object", school: "divination", classes: []string{"bard", "cleric", "druid", "paladin", "ranger", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "magic_mouth", school: "illusion", classes: []string{"bard", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: true},
		{id: "magic_weapon", school: "transmutation", classes: []string{"paladin", "ranger", "sorcerer", "wizard"}, castingTime: "bonus_action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "mind_spike", school: "divination", classes: []string{"warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"S"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "mirror_image", school: "illusion", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "misty_step", school: "conjuration", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "bonus_action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "moonbeam", school: "evocation", classes: []string{"druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "pass_without_trace", school: "abjuration", classes: []string{"druid", "ranger"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "phantasmal_force", school: "illusion", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "prayer_of_healing", school: "abjuration", classes: []string{"cleric", "paladin"}, castingTime: "minute_10", rangeType: "feet", rangeDistance: 30, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "protection_from_poison", school: "abjuration", classes: []string{"cleric", "druid", "paladin", "ranger"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "ray_of_enfeeblement", school: "necromancy", classes: []string{"warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "rope_trick", school: "transmutation", classes: []string{"wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "scorching_ray", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "see_invisibility", school: "divination", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "shatter", school: "evocation", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "shining_smite", school: "transmutation", classes: []string{"paladin"}, castingTime: "bonus_action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "silence", school: "illusion", classes: []string{"bard", "cleric", "ranger"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: true},
		{id: "spider_climb", school: "transmutation", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "spike_growth", school: "transmutation", classes: []string{"druid", "ranger"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "spiritual_weapon", school: "evocation", classes: []string{"cleric"}, castingTime: "bonus_action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "suggestion", school: "enchantment", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "M"}, duration: "hour_8", concentration: true, ritual: false},
		{id: "warding_bond", school: "abjuration", classes: []string{"cleric", "paladin"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "web", school: "conjuration", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "zone_of_truth", school: "enchantment", classes: []string{"bard", "cleric", "paladin"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_10", concentration: false, ritual: false},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			spell := spellByID(t, data, test.id)
			assert.Equal(t, 2, spell.Level)
			assert.Equal(t, test.school, spell.School)
			assert.Equal(t, test.classes, spellClassIDs(spell))
			assert.Equal(t, test.castingTime, spell.CastingTime)
			assert.Equal(t, test.rangeType, spell.Range.Type)
			assert.Equal(t, test.rangeDistance, spell.Range.Distance)
			assert.Equal(t, test.components, spell.Components)
			assert.Equal(t, test.duration, spell.Duration)
			assert.Equal(t, test.concentration, spell.Concentration)
			assert.Equal(t, test.ritual, spell.Ritual)
		})
	}
}

func TestSpellTableLevel3(t *testing.T) {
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
		ritual        bool
	}{
		{id: "animate_dead", school: "necromancy", classes: []string{"cleric", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 10, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "beacon_of_hope", school: "abjuration", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "bestow_curse", school: "necromancy", classes: []string{"bard", "cleric", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "blink", school: "transmutation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "call_lightning", school: "conjuration", classes: []string{"druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "clairvoyance", school: "divination", classes: []string{"bard", "cleric", "sorcerer", "wizard"}, castingTime: "minute_10", rangeType: "miles", rangeDistance: 1, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "conjure_animals", school: "conjuration", classes: []string{"druid", "ranger"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "counterspell", school: "abjuration", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "reaction", rangeType: "feet", rangeDistance: 60, components: []string{"S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "create_food_and_water", school: "conjuration", classes: []string{"cleric", "paladin"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "daylight", school: "evocation", classes: []string{"cleric", "druid", "paladin", "ranger", "sorcerer"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "dispel_magic", school: "abjuration", classes: []string{"bard", "cleric", "druid", "paladin", "ranger", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "fear", school: "illusion", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "fireball", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "fly", school: "transmutation", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "gaseous_form", school: "transmutation", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "glyph_of_warding", school: "abjuration", classes: []string{"bard", "cleric", "wizard"}, castingTime: "hour_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled_or_triggered", concentration: false, ritual: false},
		{id: "haste", school: "transmutation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "hypnotic_pattern", school: "illusion", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "lightning_bolt", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "magic_circle", school: "abjuration", classes: []string{"cleric", "paladin", "warlock", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 10, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "major_image", school: "illusion", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "mass_healing_word", school: "abjuration", classes: []string{"bard", "cleric"}, castingTime: "bonus_action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "meld_into_stone", school: "transmutation", classes: []string{"cleric", "druid", "ranger"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_8", concentration: false, ritual: true},
		{id: "nondetection", school: "abjuration", classes: []string{"bard", "ranger", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "phantom_steed", school: "illusion", classes: []string{"wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "hour_1", concentration: false, ritual: true},
		{id: "plant_growth", school: "transmutation", classes: []string{"bard", "druid", "ranger"}, castingTime: "action_or_hour_8", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "protection_from_energy", school: "abjuration", classes: []string{"cleric", "druid", "ranger", "sorcerer", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "remove_curse", school: "abjuration", classes: []string{"cleric", "paladin", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "revivify", school: "necromancy", classes: []string{"cleric", "druid", "paladin", "ranger"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "sending", school: "divination", classes: []string{"bard", "cleric", "wizard"}, castingTime: "action", rangeType: "unlimited", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "sleet_storm", school: "conjuration", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "slow", school: "transmutation", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "speak_with_dead", school: "necromancy", classes: []string{"bard", "cleric", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 10, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: false, ritual: false},
		{id: "speak_with_plants", school: "transmutation", classes: []string{"bard", "druid", "ranger"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_10", concentration: false, ritual: false},
		{id: "spirit_guardians", school: "conjuration", classes: []string{"cleric"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "stinking_cloud", school: "conjuration", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "tiny_hut", school: "evocation", classes: []string{"bard", "wizard"}, castingTime: "minute_1", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: true},
		{id: "tongues", school: "divination", classes: []string{"bard", "cleric", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "vampiric_touch", school: "necromancy", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "water_breathing", school: "transmutation", classes: []string{"druid", "ranger", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: true},
		{id: "water_walk", school: "transmutation", classes: []string{"cleric", "druid", "ranger", "sorcerer"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: true},
		{id: "wind_wall", school: "evocation", classes: []string{"druid", "ranger"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			spell := spellByID(t, data, test.id)
			assert.Equal(t, 3, spell.Level)
			assert.Equal(t, test.school, spell.School)
			assert.Equal(t, test.classes, spellClassIDs(spell))
			assert.Equal(t, test.castingTime, spell.CastingTime)
			assert.Equal(t, test.rangeType, spell.Range.Type)
			assert.Equal(t, test.rangeDistance, spell.Range.Distance)
			assert.Equal(t, test.components, spell.Components)
			assert.Equal(t, test.duration, spell.Duration)
			assert.Equal(t, test.concentration, spell.Concentration)
			assert.Equal(t, test.ritual, spell.Ritual)
		})
	}
}

func TestLevel3MaterialSpellsHaveDetails(t *testing.T) {
	data := MustLoadSpells()
	count := 0
	for _, spell := range data.Spells {
		if spell.Level != 3 {
			continue
		}
		hasMaterial := false
		for _, component := range spell.Components {
			if component == "M" {
				hasMaterial = true
			}
		}
		if !hasMaterial {
			continue
		}
		count++
		require.NotNil(t, spell.Material, spell.ID)
	}
	assert.Equal(t, 25, count)
}

func TestPhantasmalForceRecordsClassListConflict(t *testing.T) {
	data := MustLoadSpells()
	spell := spellByID(t, data, "phantasmal_force")
	assert.Equal(t, []string{"bard", "sorcerer", "wizard"}, spellClassIDs(spell))
	require.NotNil(t, spell.ClassListConflict)
	assert.Equal(t, []string{"bard", "sorcerer", "wizard"}, spell.ClassListConflict.HeaderClasses)
	assert.Empty(t, spell.ClassListConflict.ClassListClasses)
}

func TestLevel2MaterialSpellsHaveDetails(t *testing.T) {
	data := MustLoadSpells()
	count := 0
	for _, spell := range data.Spells {
		if spell.Level != 2 {
			continue
		}
		hasMaterial := false
		for _, component := range spell.Components {
			if component == "M" {
				hasMaterial = true
			}
		}
		if !hasMaterial {
			continue
		}
		count++
		require.NotNil(t, spell.Material, spell.ID)
	}
	assert.Equal(t, 36, count)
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
	t.Run("Error: casting trigger on an action", func(t *testing.T) {
		spell := valid
		spell.CastingTrigger = "hit_with_weapon"
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: unknown casting trigger", func(t *testing.T) {
		spell := valid
		spell.CastingTime = "bonus_action"
		spell.CastingTrigger = "after_lunch"
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: material details without the M component", func(t *testing.T) {
		spell := valid
		spell.Material = &SpellMaterial{Name: "pearl", CostCP: 10000, CostMinimum: true}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: material details without a name", func(t *testing.T) {
		spell := valid
		spell.Components = []string{"M"}
		spell.Material = &SpellMaterial{CostCP: 1}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: per-item material without a cost", func(t *testing.T) {
		spell := valid
		spell.Components = []string{"M"}
		spell.Material = &SpellMaterial{Name: "ring", Each: true}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: minimum material cost without a cost", func(t *testing.T) {
		spell := valid
		spell.Components = []string{"M"}
		spell.Material = &SpellMaterial{Name: "pearl", CostMinimum: true}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: negative material cost", func(t *testing.T) {
		spell := valid
		spell.Components = []string{"M"}
		spell.Material = &SpellMaterial{Name: "pearl", CostCP: -1}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: spell without a class", func(t *testing.T) {
		spell := valid
		spell.Classes = nil
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: class-list conflict with a header mismatch", func(t *testing.T) {
		spell := valid
		spell.ClassListConflict = &ClassListConflict{HeaderClasses: []string{"bard"}}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: unknown class", func(t *testing.T) {
		spell := valid
		spell.Classes = []SpellClass{{ID: "artificer", Level: 0}}
		require.Error(t, validateSpell(spell, classIDs))
	})
}

var pendingCitedSpells = []string{
	"Arcane Eye", "Aura of Life", "Blight", "Charm Monster", "Commune",
	"Cone of Cold", "Death Ward", "Fire Shield", "Flame Strike", "Freedom of Movement",
	"Geas", "Greater Restoration", "Guardian of Faith", "Ice Storm", "Insect Plague",
	"Legend Lore", "Mass Cure Wounds", "Polymorph", "Summon Dragon", "Tree Stride",
	"Wall of Fire", "Wall of Stone",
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
	assert.Len(t, pending, 22)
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
