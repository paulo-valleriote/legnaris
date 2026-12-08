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
	require.Len(t, data.Spells, 339)
	assert.Equal(t, []string{
		"Acid Arrow", "Acid Splash", "Aid", "Alarm",
		"Alter Self", "Animal Friendship", "Animal Messenger", "Animal Shapes",
		"Animate Dead", "Animate Objects", "Antilife Shell", "Antimagic Field",
		"Antipathy/Sympathy", "Arcane Eye", "Arcane Hand", "Arcane Lock",
		"Arcane Sword", "Arcanist's Magic Aura", "Astral Projection", "Augury",
		"Aura of Life", "Awaken", "Bane", "Banishment",
		"Barkskin", "Beacon of Hope", "Befuddlement", "Bestow Curse",
		"Black Tentacles", "Blade Barrier", "Bless", "Blight",
		"Blindness/Deafness", "Blink", "Blur", "Burning Hands",
		"Call Lightning", "Calm Emotions", "Chain Lightning", "Charm Monster",
		"Charm Person", "Chill Touch", "Chromatic Orb", "Circle of Death",
		"Clairvoyance", "Clone", "Cloudkill", "Color Spray",
		"Command", "Commune", "Commune with Nature", "Comprehend Languages",
		"Compulsion", "Cone of Cold", "Confusion", "Conjure Animals",
		"Conjure Celestial", "Conjure Elemental", "Conjure Fey", "Conjure Minor Elementals",
		"Conjure Woodland Beings", "Contact Other Plane", "Contagion", "Contingency",
		"Continual Flame", "Control Water", "Control Weather", "Counterspell",
		"Create Food and Water", "Create Undead", "Create or Destroy Water", "Creation",
		"Cure Wounds", "Dancing Lights", "Darkness", "Darkvision",
		"Daylight", "Death Ward", "Delayed Blast Fireball", "Demiplane",
		"Detect Evil and Good", "Detect Magic", "Detect Poison and Disease", "Detect Thoughts",
		"Dimension Door", "Disguise Self", "Disintegrate", "Dispel Evil and Good",
		"Dispel Magic", "Dissonant Whispers", "Divination", "Divine Favor",
		"Divine Smite", "Divine Word", "Dominate Beast", "Dominate Monster",
		"Dominate Person", "Dragon's Breath", "Dream", "Druidcraft",
		"Earthquake", "Eldritch Blast", "Elementalism", "Enhance Ability",
		"Enlarge/Reduce", "Ensnaring Strike", "Entangle", "Enthrall",
		"Etherealness", "Expeditious Retreat", "Eyebite", "Fabricate",
		"Faerie Fire", "Faithful Hound", "False Life", "Fear",
		"Feather Fall", "Find Familiar", "Find Steed", "Find Traps",
		"Find the Path", "Finger of Death", "Fire Bolt", "Fire Shield",
		"Fire Storm", "Fireball", "Flame Blade", "Flame Strike",
		"Flaming Sphere", "Flesh to Stone", "Floating Disk", "Fly",
		"Fog Cloud", "Forbiddance", "Forcecage", "Foresight",
		"Freedom of Movement", "Freezing Sphere", "Gaseous Form", "Gate",
		"Geas", "Gentle Repose", "Giant Insect", "Glibness",
		"Globe of Invulnerability", "Glyph of Warding", "Goodberry", "Grease",
		"Greater Invisibility", "Greater Restoration", "Guardian of Faith", "Guards and Wards",
		"Guidance", "Guiding Bolt", "Gust of Wind", "Hallow",
		"Hallucinatory Terrain", "Harm", "Haste", "Heal",
		"Healing Word", "Heat Metal", "Hellish Rebuke", "Heroes' Feast",
		"Heroism", "Hex", "Hideous Laughter", "Hold Monster",
		"Hold Person", "Holy Aura", "Hunter's Mark", "Hypnotic Pattern",
		"Ice Knife", "Ice Storm", "Identify", "Illusory Script",
		"Imprisonment", "Incendiary Cloud", "Inflict Wounds", "Insect Plague",
		"Instant Summons", "Invisibility", "Irresistible Dance", "Jump",
		"Knock", "Legend Lore", "Lesser Restoration", "Levitate",
		"Light", "Lightning Bolt", "Locate Animals or Plants", "Locate Creature",
		"Locate Object", "Longstrider", "Mage Armor", "Mage Hand",
		"Magic Circle", "Magic Jar", "Magic Missile", "Magic Mouth",
		"Magic Weapon", "Magnificent Mansion", "Major Image", "Mass Cure Wounds",
		"Mass Heal", "Mass Healing Word", "Mass Suggestion", "Maze",
		"Meld into Stone", "Mending", "Message", "Meteor Swarm",
		"Mind Blank", "Mind Spike", "Minor Illusion", "Mirage Arcane",
		"Mirror Image", "Mislead", "Misty Step", "Modify Memory",
		"Moonbeam", "Move Earth", "Nondetection", "Pass without Trace",
		"Passwall", "Phantasmal Force", "Phantasmal Killer", "Phantom Steed",
		"Planar Ally", "Planar Binding", "Plane Shift", "Plant Growth",
		"Poison Spray", "Polymorph", "Power Word Heal", "Power Word Kill",
		"Power Word Stun", "Prayer of Healing", "Prestidigitation", "Prismatic Spray",
		"Prismatic Wall", "Private Sanctum", "Produce Flame", "Programmed Illusion",
		"Project Image", "Protection from Energy", "Protection from Evil and Good", "Protection from Poison",
		"Purify Food and Drink", "Raise Dead", "Ray of Enfeeblement", "Ray of Frost",
		"Ray of Sickness", "Regenerate", "Reincarnate", "Remove Curse",
		"Resilient Sphere", "Resistance", "Resurrection", "Reverse Gravity",
		"Revivify", "Rope Trick", "Sacred Flame", "Sanctuary",
		"Scorching Ray", "Scrying", "Searing Smite", "Secret Chest",
		"See Invisibility", "Seeming", "Sending", "Sequester",
		"Shapechange", "Shatter", "Shield", "Shield of Faith",
		"Shillelagh", "Shining Smite", "Shocking Grasp", "Silence",
		"Silent Image", "Simulacrum", "Sleep", "Sleet Storm",
		"Slow", "Sorcerous Burst", "Spare the Dying", "Speak with Animals",
		"Speak with Dead", "Speak with Plants", "Spider Climb", "Spike Growth",
		"Spirit Guardians", "Spiritual Weapon", "Starry Wisp", "Stinking Cloud",
		"Stone Shape", "Stoneskin", "Storm of Vengeance", "Suggestion",
		"Summon Dragon", "Sunbeam", "Sunburst", "Symbol",
		"Telekinesis", "Telepathic Bond", "Teleport", "Teleportation Circle",
		"Thaumaturgy", "Thunderwave", "Time Stop", "Tiny Hut",
		"Tongues", "Transport via Plants", "Tree Stride", "True Polymorph",
		"True Resurrection", "True Seeing", "True Strike", "Tsunami",
		"Unseen Servant", "Vampiric Touch", "Vicious Mockery", "Vitriolic Sphere",
		"Wall of Fire", "Wall of Force", "Wall of Ice", "Wall of Stone",
		"Wall of Thorns", "Warding Bond", "Water Breathing", "Water Walk",
		"Web", "Weird", "Wind Walk", "Wind Wall",
		"Wish", "Word of Recall", "Zone of Truth",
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
		{id: "find_familiar", name: "burning incense", costCP: 1000, costMinimum: true, consumed: true},
		{id: "identify", name: "pearl", costCP: 10000, costMinimum: true},
		{id: "illusory_script", name: "ink", costCP: 1000, costMinimum: true, consumed: true},
		{id: "protection_from_evil_and_good", name: "flask of holy water", costCP: 2500, costMinimum: true, consumed: true},
		{id: "arcane_lock", name: "gold dust", costCP: 2500, costMinimum: true, consumed: true},
		{id: "augury", name: "specially marked divinatory tokens", costCP: 2500, costMinimum: true},
		{id: "continual_flame", name: "ruby dust", costCP: 5000, costMinimum: true, consumed: true},
		{id: "gentle_repose", name: "2 copper pieces", costCP: 2, consumed: true},
		{id: "magic_mouth", name: "jade dust", costCP: 1000, costMinimum: true, consumed: true},
		{id: "warding_bond", name: "pair of platinum rings", costCP: 5000, costMinimum: true, each: true, worn: true},
		{id: "clairvoyance", name: "jeweled horn for hearing or glass eye for seeing", costCP: 10000, costMinimum: true},
		{id: "glyph_of_warding", name: "powdered diamond", costCP: 20000, costMinimum: true, consumed: true},
		{id: "magic_circle", name: "salt and powdered silver", costCP: 10000, costMinimum: true, consumed: true},
		{id: "nondetection", name: "pinch of diamond dust", costCP: 2500, costMinimum: true, consumed: true},
		{id: "revivify", name: "diamond", costCP: 30000, costMinimum: true, consumed: true},
		{id: "astral_projection", name: "jacinth and silver bar (for each target)", costCP: 110000, costMinimum: true},
		{id: "legend_lore", name: "incense and four ivory strips", costCP: 45000, costMinimum: true},
		{id: "true_resurrection", name: "diamonds", costCP: 2500000, costMinimum: true, consumed: true},
		{id: "detect_thoughts", name: "copper piece", costCP: 1},
		{id: "true_strike", name: "weapon with which you have proficiency", costCP: 1, costMinimum: true},
		{id: "clone", name: "diamond and sealable vessel", costCP: 300000, costMinimum: true},
		{id: "secret_chest", name: "chest and Tiny replica", costCP: 505000, costMinimum: true},
		{id: "plane_shift", name: "forked metal rod attuned to a plane of existence", costCP: 25000, costMinimum: true},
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
	t.Run("Happy path: a plain material has no cost", func(t *testing.T) {
		spell := spellByID(t, data, "dancing_lights")
		require.NotNil(t, spell.Material)
		assert.Equal(t, "bit of phosphorus", spell.Material.Name)
		assert.Zero(t, spell.Material.CostCP)
		assert.False(t, spell.Material.Consumed)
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

func TestSpellTableLevels4To9(t *testing.T) {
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
		{id: "animal_shapes", school: "transmutation", classes: []string{"druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "animate_objects", school: "transmutation", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "antilife_shell", school: "abjuration", classes: []string{"druid"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "antimagic_field", school: "abjuration", classes: []string{"cleric", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "antipathy_sympathy", school: "enchantment", classes: []string{"bard", "druid", "wizard"}, castingTime: "hour_1", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "days_10", concentration: false, ritual: false},
		{id: "arcane_eye", school: "divination", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "arcane_hand", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "arcane_sword", school: "evocation", classes: []string{"bard", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "astral_projection", school: "necromancy", classes: []string{"cleric", "warlock", "wizard"}, castingTime: "hour_1", rangeType: "feet", rangeDistance: 10, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "aura_of_life", school: "abjuration", classes: []string{"cleric", "paladin"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "awaken", school: "transmutation", classes: []string{"bard", "druid"}, castingTime: "hour_8", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "banishment", school: "abjuration", classes: []string{"cleric", "paladin", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "befuddlement", school: "enchantment", classes: []string{"bard", "druid", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "black_tentacles", school: "conjuration", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "blade_barrier", school: "evocation", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "blight", school: "necromancy", classes: []string{"druid", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "chain_lightning", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "charm_monster", school: "enchantment", classes: []string{"bard", "druid", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "circle_of_death", school: "necromancy", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "clone", school: "necromancy", classes: []string{"wizard"}, castingTime: "hour_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "cloudkill", school: "conjuration", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "commune", school: "divination", classes: []string{"cleric"}, castingTime: "minute_1", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: false, ritual: true},
		{id: "commune_with_nature", school: "divination", classes: []string{"druid", "ranger"}, castingTime: "minute_1", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: true},
		{id: "compulsion", school: "enchantment", classes: []string{"bard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "cone_of_cold", school: "evocation", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "confusion", school: "enchantment", classes: []string{"bard", "druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "conjure_celestial", school: "conjuration", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "conjure_elemental", school: "conjuration", classes: []string{"druid", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "conjure_fey", school: "conjuration", classes: []string{"druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "conjure_minor_elementals", school: "conjuration", classes: []string{"druid", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "conjure_woodland_beings", school: "conjuration", classes: []string{"druid", "ranger"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "contact_other_plane", school: "divination", classes: []string{"warlock", "wizard"}, castingTime: "minute_1", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "minute_1", concentration: false, ritual: true},
		{id: "contagion", school: "necromancy", classes: []string{"cleric", "druid"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "days_7", concentration: false, ritual: false},
		{id: "contingency", school: "abjuration", classes: []string{"wizard"}, castingTime: "minute_10", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "days_10", concentration: false, ritual: false},
		{id: "control_water", school: "transmutation", classes: []string{"cleric", "druid", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 300, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "control_weather", school: "transmutation", classes: []string{"cleric", "druid", "wizard"}, castingTime: "minute_10", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: true, ritual: false},
		{id: "create_undead", school: "necromancy", classes: []string{"cleric", "warlock", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 10, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "creation", school: "illusion", classes: []string{"sorcerer", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "special", concentration: false, ritual: false},
		{id: "death_ward", school: "abjuration", classes: []string{"cleric", "paladin"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "delayed_blast_fireball", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "demiplane", school: "conjuration", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"S"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "dimension_door", school: "conjuration", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 500, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "disintegrate", school: "transmutation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "dispel_evil_and_good", school: "abjuration", classes: []string{"cleric", "paladin"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "divination", school: "divination", classes: []string{"cleric", "druid", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: true},
		{id: "divine_word", school: "evocation", classes: []string{"cleric"}, castingTime: "bonus_action", rangeType: "feet", rangeDistance: 30, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "dominate_beast", school: "enchantment", classes: []string{"druid", "ranger", "sorcerer"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "dominate_monster", school: "enchantment", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "dominate_person", school: "enchantment", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "dream", school: "illusion", classes: []string{"bard", "warlock", "wizard"}, castingTime: "minute_1", rangeType: "special", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "earthquake", school: "transmutation", classes: []string{"cleric", "druid", "sorcerer"}, castingTime: "action", rangeType: "feet", rangeDistance: 500, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "etherealness", school: "conjuration", classes: []string{"bard", "cleric", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "eyebite", school: "necromancy", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "fabricate", school: "transmutation", classes: []string{"wizard"}, castingTime: "minute_10", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "faithful_hound", school: "conjuration", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "find_the_path", school: "divination", classes: []string{"bard", "cleric", "druid"}, castingTime: "minute_1", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "days_1", concentration: true, ritual: false},
		{id: "finger_of_death", school: "necromancy", classes: []string{"sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "fire_shield", school: "evocation", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: false, ritual: false},
		{id: "fire_storm", school: "evocation", classes: []string{"cleric", "druid", "sorcerer"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "flame_strike", school: "evocation", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "flesh_to_stone", school: "transmutation", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "forbiddance", school: "abjuration", classes: []string{"cleric"}, castingTime: "minute_10", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "days_1", concentration: false, ritual: true},
		{id: "forcecage", school: "evocation", classes: []string{"bard", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 100, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "foresight", school: "divination", classes: []string{"bard", "druid", "warlock", "wizard"}, castingTime: "minute_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "freedom_of_movement", school: "abjuration", classes: []string{"bard", "cleric", "druid", "ranger"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "freezing_sphere", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 300, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "gate", school: "conjuration", classes: []string{"cleric", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "geas", school: "enchantment", classes: []string{"bard", "cleric", "druid", "paladin", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "days_30", concentration: false, ritual: false},
		{id: "giant_insect", school: "conjuration", classes: []string{"druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "glibness", school: "enchantment", classes: []string{"bard", "warlock"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "globe_of_invulnerability", school: "abjuration", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "greater_invisibility", school: "illusion", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "greater_restoration", school: "abjuration", classes: []string{"bard", "cleric", "druid", "paladin", "ranger"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "guardian_of_faith", school: "conjuration", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "guards_and_wards", school: "abjuration", classes: []string{"bard", "wizard"}, castingTime: "hour_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "hallow", school: "abjuration", classes: []string{"cleric"}, castingTime: "hour_24", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "hallucinatory_terrain", school: "illusion", classes: []string{"bard", "druid", "warlock", "wizard"}, castingTime: "minute_10", rangeType: "feet", rangeDistance: 300, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "harm", school: "necromancy", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "heal", school: "abjuration", classes: []string{"cleric", "druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "heroes_feast", school: "conjuration", classes: []string{"bard", "cleric", "druid"}, castingTime: "minute_10", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "hold_monster", school: "enchantment", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 90, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "holy_aura", school: "abjuration", classes: []string{"cleric"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "ice_storm", school: "evocation", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 300, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "imprisonment", school: "abjuration", classes: []string{"warlock", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "incendiary_cloud", school: "conjuration", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "insect_plague", school: "conjuration", classes: []string{"cleric", "druid", "sorcerer"}, castingTime: "action", rangeType: "feet", rangeDistance: 300, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "instant_summons", school: "conjuration", classes: []string{"wizard"}, castingTime: "minute_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: true},
		{id: "irresistible_dance", school: "enchantment", classes: []string{"bard", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "legend_lore", school: "divination", classes: []string{"bard", "cleric", "wizard"}, castingTime: "minute_10", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "locate_creature", school: "divination", classes: []string{"bard", "cleric", "druid", "paladin", "ranger", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "magic_jar", school: "necromancy", classes: []string{"wizard"}, castingTime: "minute_1", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "magnificent_mansion", school: "conjuration", classes: []string{"bard", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 300, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "mass_cure_wounds", school: "abjuration", classes: []string{"bard", "cleric", "druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "mass_heal", school: "abjuration", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "mass_suggestion", school: "enchantment", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "M"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "maze", school: "conjuration", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "meteor_swarm", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "miles", rangeDistance: 1, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "mind_blank", school: "abjuration", classes: []string{"bard", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "mirage_arcane", school: "illusion", classes: []string{"bard", "druid", "wizard"}, castingTime: "minute_10", rangeType: "sight", rangeDistance: 0, components: []string{"V", "S"}, duration: "days_10", concentration: false, ritual: false},
		{id: "mislead", school: "illusion", classes: []string{"bard", "warlock", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"S"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "modify_memory", school: "enchantment", classes: []string{"bard", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "move_earth", school: "transmutation", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "hour_2", concentration: true, ritual: false},
		{id: "passwall", school: "transmutation", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "phantasmal_killer", school: "illusion", classes: []string{"bard", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "planar_ally", school: "conjuration", classes: []string{"cleric"}, castingTime: "minute_10", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "planar_binding", school: "abjuration", classes: []string{"bard", "cleric", "druid", "warlock", "wizard"}, castingTime: "hour_1", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "plane_shift", school: "conjuration", classes: []string{"cleric", "druid", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "polymorph", school: "transmutation", classes: []string{"bard", "druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "power_word_heal", school: "enchantment", classes: []string{"bard", "cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "power_word_kill", school: "enchantment", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "power_word_stun", school: "enchantment", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "prismatic_spray", school: "evocation", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "prismatic_wall", school: "abjuration", classes: []string{"bard", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_10", concentration: false, ritual: false},
		{id: "private_sanctum", school: "abjuration", classes: []string{"wizard"}, castingTime: "minute_10", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "hour_24", concentration: false, ritual: false},
		{id: "programmed_illusion", school: "illusion", classes: []string{"bard", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "project_image", school: "illusion", classes: []string{"bard", "wizard"}, castingTime: "action", rangeType: "miles", rangeDistance: 500, components: []string{"V", "S", "M"}, duration: "days_1", concentration: true, ritual: false},
		{id: "raise_dead", school: "necromancy", classes: []string{"bard", "cleric", "paladin"}, castingTime: "hour_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "regenerate", school: "transmutation", classes: []string{"bard", "cleric", "druid"}, castingTime: "minute_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "reincarnate", school: "necromancy", classes: []string{"druid"}, castingTime: "hour_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "resilient_sphere", school: "abjuration", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "resurrection", school: "necromancy", classes: []string{"bard", "cleric"}, castingTime: "hour_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "reverse_gravity", school: "transmutation", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 100, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "scrying", school: "divination", classes: []string{"bard", "cleric", "druid", "warlock", "wizard"}, castingTime: "minute_10", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "secret_chest", school: "conjuration", classes: []string{"wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "seeming", school: "illusion", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "sequester", school: "transmutation", classes: []string{"wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "shapechange", school: "transmutation", classes: []string{"druid", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "simulacrum", school: "illusion", classes: []string{"wizard"}, castingTime: "hour_12", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled", concentration: false, ritual: false},
		{id: "stone_shape", school: "transmutation", classes: []string{"cleric", "druid", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "stoneskin", school: "transmutation", classes: []string{"druid", "ranger", "sorcerer", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "storm_of_vengeance", school: "conjuration", classes: []string{"druid"}, castingTime: "action", rangeType: "miles", rangeDistance: 1, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "summon_dragon", school: "conjuration", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "sunbeam", school: "evocation", classes: []string{"cleric", "druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "sunburst", school: "evocation", classes: []string{"cleric", "druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "symbol", school: "abjuration", classes: []string{"bard", "cleric", "druid", "wizard"}, castingTime: "minute_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "until_dispelled_or_triggered", concentration: false, ritual: false},
		{id: "telekinesis", school: "transmutation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 60, components: []string{"V", "S"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "telepathic_bond", school: "divination", classes: []string{"bard", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: true},
		{id: "teleport", school: "conjuration", classes: []string{"bard", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 10, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "teleportation_circle", school: "conjuration", classes: []string{"bard", "sorcerer", "warlock", "wizard"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 10, components: []string{"V", "M"}, duration: "round_1", concentration: false, ritual: false},
		{id: "time_stop", school: "transmutation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "transport_via_plants", school: "conjuration", classes: []string{"druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 10, components: []string{"V", "S"}, duration: "minute_1", concentration: false, ritual: false},
		{id: "tree_stride", school: "conjuration", classes: []string{"druid", "ranger"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "true_polymorph", school: "transmutation", classes: []string{"bard", "warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: true, ritual: false},
		{id: "true_resurrection", school: "necromancy", classes: []string{"cleric", "druid"}, castingTime: "hour_1", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "true_seeing", school: "divination", classes: []string{"bard", "cleric", "sorcerer", "warlock", "wizard"}, castingTime: "action", rangeType: "touch", rangeDistance: 0, components: []string{"V", "S", "M"}, duration: "hour_1", concentration: false, ritual: false},
		{id: "tsunami", school: "conjuration", classes: []string{"druid"}, castingTime: "minute_1", rangeType: "miles", rangeDistance: 1, components: []string{"V", "S"}, duration: "round_6", concentration: true, ritual: false},
		{id: "vitriolic_sphere", school: "evocation", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 150, components: []string{"V", "S", "M"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "wall_of_fire", school: "evocation", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "wall_of_force", school: "evocation", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "wall_of_ice", school: "evocation", classes: []string{"wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "wall_of_stone", school: "evocation", classes: []string{"druid", "sorcerer", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "wall_of_thorns", school: "conjuration", classes: []string{"druid"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S", "M"}, duration: "minute_10", concentration: true, ritual: false},
		{id: "weird", school: "illusion", classes: []string{"warlock", "wizard"}, castingTime: "action", rangeType: "feet", rangeDistance: 120, components: []string{"V", "S"}, duration: "minute_1", concentration: true, ritual: false},
		{id: "wind_walk", school: "transmutation", classes: []string{"druid"}, castingTime: "minute_1", rangeType: "feet", rangeDistance: 30, components: []string{"V", "S", "M"}, duration: "hour_8", concentration: false, ritual: false},
		{id: "wish", school: "conjuration", classes: []string{"sorcerer", "wizard"}, castingTime: "action", rangeType: "self", rangeDistance: 0, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
		{id: "word_of_recall", school: "conjuration", classes: []string{"cleric"}, castingTime: "action", rangeType: "feet", rangeDistance: 5, components: []string{"V"}, duration: "instantaneous", concentration: false, ritual: false},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			spell := spellByID(t, data, test.id)
			assert.GreaterOrEqual(t, spell.Level, 4)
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

func TestSpellMaterialComponents(t *testing.T) {
	data := MustLoadSpells()
	tests := []struct {
		id         string
		name       string
		totalCP    int
		components []MaterialComponent
	}{
		{
			id: "clone", name: "diamond and sealable vessel", totalCP: 300000,
			components: []MaterialComponent{
				{Name: "diamond", CostCP: 100000, CostMinimum: true, Consumed: true},
				{Name: "sealable vessel large enough to hold the creature", CostCP: 200000, CostMinimum: true},
			},
		},
		{
			id: "legend_lore", name: "incense and four ivory strips", totalCP: 45000,
			components: []MaterialComponent{
				{Name: "incense", CostCP: 25000, CostMinimum: true, Consumed: true},
				{Name: "four ivory strips", CostCP: 5000, CostMinimum: true, Each: true, Quantity: 4},
			},
		},
		{
			id: "astral_projection", name: "jacinth and silver bar (for each target)", totalCP: 110000,
			components: []MaterialComponent{
				{Name: "jacinth", CostCP: 100000, CostMinimum: true, Consumed: true},
				{Name: "silver bar", CostCP: 10000, CostMinimum: true, Consumed: true},
			},
		},
		{
			id: "secret_chest", name: "chest and Tiny replica", totalCP: 505000,
			components: []MaterialComponent{
				{Name: "chest, 3×2×2 feet, rare materials", CostCP: 500000, CostMinimum: true},
				{Name: "Tiny replica of the chest, same rare materials", CostCP: 5000, CostMinimum: true},
			},
		},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			spell := spellByID(t, data, test.id)
			require.NotNil(t, spell.Material)
			assert.Equal(t, test.name, spell.Material.Name)
			assert.Equal(t, test.totalCP, spell.Material.CostCP)
			assert.False(t, spell.Material.Consumed)
			assert.Equal(t, test.components, spell.Material.Components)
		})
	}
}

func TestPlantGrowthCastingModes(t *testing.T) {
	spell := spellByID(t, MustLoadSpells(), "plant_growth")
	assert.Equal(t, "action_or_hour_8", spell.CastingTime)
	assert.Equal(t, []CastingTimeMode{
		{Time: "action", Name: "overgrowth"},
		{Time: "hour_8", Name: "enrichment"},
	}, spell.CastingTimeModes)
}

func TestMindSpikeRecordsClassListConflict(t *testing.T) {
	spell := spellByID(t, MustLoadSpells(), "mind_spike")
	assert.Equal(t, []string{"warlock", "wizard"}, spellClassIDs(spell))
	require.NotNil(t, spell.ClassListConflict)
	assert.Equal(t, []string{"sorcerer", "warlock", "wizard"}, spell.ClassListConflict.HeaderClasses)
	assert.Equal(t, []string{"warlock", "wizard"}, spell.ClassListConflict.ClassListClasses)
}

func TestEveryMaterialSpellHasDetails(t *testing.T) {
	data := MustLoadSpells()
	count := 0
	for _, spell := range data.Spells {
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
		assert.NotEmpty(t, spell.Material.Name, spell.ID)
	}
	assert.Equal(t, 189, count)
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
	_, ok = data.SpellByID("nonexistent_spell")
	assert.False(t, ok)
}

func TestValidateSpellRejectsIncompleteValues(t *testing.T) {
	classIDs := map[string]bool{"wizard": true}
	valid := Spell{
		ID: "probe", Name: "Probe", Tags: []string{"damage", "common"}, Level: 0, School: "evocation",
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
	t.Run("Error: multi-component total mismatch", func(t *testing.T) {
		spell := valid
		spell.Components = []string{"M"}
		spell.Material = &SpellMaterial{Name: "probe", CostCP: 1, Components: []MaterialComponent{
			{Name: "one", CostCP: 1}, {Name: "two", CostCP: 1},
		}}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: multi-component aggregate consumed", func(t *testing.T) {
		spell := valid
		spell.Components = []string{"M"}
		spell.Material = &SpellMaterial{Name: "probe", CostCP: 2, Consumed: true, Components: []MaterialComponent{
			{Name: "one", CostCP: 1}, {Name: "two", CostCP: 1},
		}}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: casting time modes with one entry", func(t *testing.T) {
		spell := valid
		spell.CastingTimeModes = []CastingTimeMode{{Time: "action", Name: "only"}}
		require.Error(t, validateSpell(spell, classIDs))
	})
	t.Run("Error: unknown class", func(t *testing.T) {
		spell := valid
		spell.Classes = []SpellClass{{ID: "artificer", Level: 0}}
		require.Error(t, validateSpell(spell, classIDs))
	})
}

var pendingCitedSpells = []string{}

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
	assert.Empty(t, pending)
	assert.Empty(t, pendingCitedSpells)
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

func TestSpellAttackRollMetadata(t *testing.T) {
	expected := map[string]bool{
		"Acid Splash":     false,
		"Chill Touch":     true,
		"Eldritch Blast":  true,
		"Fire Bolt":       true,
		"Poison Spray":    false,
		"Produce Flame":   true,
		"Ray of Frost":    true,
		"Sacred Flame":    false,
		"Shillelagh":      false,
		"Shocking Grasp":  true,
		"Sorcerous Burst": true,
		"Starry Wisp":     true,
		"True Strike":     true,
		"Vicious Mockery": false,
	}
	seen := 0
	for _, spell := range MustLoadSpells().Spells {
		want, ok := expected[spell.Name]
		if !ok {
			continue
		}
		seen++
		assert.Equal(t, want, spell.AttackRoll, spell.Name)
	}
	assert.Len(t, expected, seen)
}
