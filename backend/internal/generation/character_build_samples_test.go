package generation_test

import (
	"testing"

	"legnaris/backend/internal/generation"
)

// TestCharacterBuildReviewSamplesAreLegal rebuilds the five review sheets in
// character_build_sheets.txt and requires zero corrected violations.
func TestCharacterBuildReviewSamplesAreLegal(t *testing.T) {
	samples := []struct {
		name      string
		selection generation.Selection
		order     []string
		build     generation.CharacterBuild
	}{
		{
			"Bran", generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion"},
			[]string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"},
			generation.CharacterBuild{Class: "Fighter", Skills: []string{"acrobatics", "insight"}, FightingStyle: "Archery", WeaponMastery: []string{"Flail", "Greatsword", "Javelin", "Spear"}, AbilityScoreImprovements: []generation.CharacterAbilityChoice{{Feat: "Ability Score Improvement", Ability: "strength"}}, ClassEquipment: "A", BackgroundEquipment: "A", Size: "medium", Languages: []string{"Dwarvish", "Elvish"}, Tools: []string{"Dice"}, Skillful: "perception", VersatileFeat: "Alert"},
		},
		{
			"Iria", generation.Selection{Class: "Wizard", Species: "Human", Background: "Sage", Level: 3, Subclass: "Evoker"},
			[]string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"},
			generation.CharacterBuild{Class: "Wizard", Skills: []string{"insight", "investigation"}, Cantrips: []string{"Fire Bolt", "Light", "Mage Hand"}, PreparedSpells: []string{"Magic Missile", "Shield", "Sleep", "Thunderwave", "Detect Magic", "Feather Fall"}, Scholar: "history", Size: "medium", Languages: []string{"Dwarvish", "Elvish"}, ClassEquipment: "A", BackgroundEquipment: "A", Skillful: "perception", VersatileFeat: "Alert", MagicInitiateCantrips: []string{"Acid Splash", "Chill Touch"}, MagicInitiateSpell: "Find Familiar", MagicInitiateAbility: "intelligence"},
		},
		{
			"Dara", generation.Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 3, Subclass: "Life Domain"},
			[]string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"},
			generation.CharacterBuild{Class: "Cleric", Skills: []string{"history", "medicine"}, Cantrips: []string{"Guidance", "Light", "Sacred Flame"}, PreparedSpells: []string{"Bless", "Cure Wounds", "Healing Word", "Guiding Bolt", "Shield of Faith", "Detect Magic"}, Languages: []string{"Giant", "Orc"}, ClassEquipment: "A", BackgroundEquipment: "A", DivineOrder: "Protector", MagicInitiateCantrips: []string{"Mending", "Resistance"}, MagicInitiateSpell: "Detect Evil and Good", MagicInitiateAbility: "wisdom"},
		},
		{
			"Sora", generation.Selection{Class: "Sorcerer", Species: "Human", Background: "Sage", Level: 3, Subclass: "Draconic Sorcery"},
			[]string{"charisma", "dexterity", "constitution", "wisdom", "intelligence", "strength"},
			generation.CharacterBuild{Class: "Sorcerer", Skills: []string{"insight", "persuasion"}, Cantrips: []string{"Fire Bolt", "Light", "Mage Hand", "Prestidigitation"}, PreparedSpells: []string{"Burning Hands", "Detect Magic", "Magic Missile", "Shield", "Chromatic Orb", "Grease"}, Metamagic: []string{"Careful Spell", "Quickened Spell"}, Size: "medium", Languages: []string{"Dwarvish", "Elvish"}, ClassEquipment: "A", BackgroundEquipment: "A", Skillful: "perception", VersatileFeat: "Alert", MagicInitiateCantrips: []string{"Acid Splash", "Chill Touch"}, MagicInitiateSpell: "Find Familiar", MagicInitiateAbility: "intelligence"},
		},
		{
			"Nix", generation.Selection{Class: "Rogue", Species: "Halfling", Background: "Criminal", Level: 5, Subclass: "Thief"},
			[]string{"dexterity", "constitution", "wisdom", "charisma", "intelligence", "strength"},
			generation.CharacterBuild{Class: "Rogue", Skills: []string{"acrobatics", "athletics", "deception", "insight"}, WeaponMastery: []string{"Dagger", "Shortbow"}, Expertise: []string{"sleightOfHand", "stealth"}, AbilityScoreImprovements: []generation.CharacterAbilityChoice{{Feat: "Ability Score Improvement", Ability: "dexterity"}}, Size: "small", Languages: []string{"Dwarvish", "Elvish"}, ClassEquipment: "A", BackgroundEquipment: "A", ThievesCantLanguage: "Gnomish"},
		},
	}
	for _, sample := range samples {
		order := generation.CharacterOrder{Name: sample.name, Species: sample.selection.Species, Order: sample.order, Build: &sample.build}
		_, violations, err := generation.BuildCharacterWithChoices(sample.selection, order)
		if err != nil || violations != 0 {
			t.Fatalf("%s: violations=%d err=%v", sample.name, violations, err)
		}
	}
}
