package generation_test

import (
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"
)

func TestCharacterBuildReviewSamplesAreLegal(t *testing.T) {
	samples := []struct {
		name      string
		selection generation.Selection
		order     []string
		build     generation.CharacterBuild
	}{
		{
			"Bran", generation.Selection{Class: "Fighter", Species: "Human", Background: "Soldier", Level: 5, Subclass: "Champion", Seed: 7},
			[]string{"strength", "constitution", "dexterity", "wisdom", "charisma", "intelligence"},
			generation.CharacterBuild{Class: "Fighter", Skills: []string{"acrobatics", "insight"}, FightingStyle: "Archery", WeaponMastery: []string{"Flail", "Greatsword", "Javelin", "Spear"}, AbilityScoreImprovements: []generation.CharacterAbilityChoice{{Feat: "Ability Score Improvement", Ability: "strength"}}, ClassEquipment: "A", BackgroundEquipment: "A", Size: "medium", Languages: []string{"Dwarvish", "Elvish"}, Tools: []string{"Dice"}, Skillful: "perception", VersatileFeat: "Alert"},
		},
		{
			"Iria", generation.Selection{Class: "Wizard", Species: "Human", Background: "Sage", Level: 3, Subclass: "Evoker", Seed: 7},
			[]string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"},
			generation.CharacterBuild{Class: "Wizard", Skills: []string{"insight", "investigation"}, Cantrips: []string{"Acid Splash", "Chill Touch", "Dancing Lights"}, PreparedSpells: []string{"Alarm", "Blur", "Color Spray", "Detect Magic", "Dragon's Breath", "Thunderwave"}, Scholar: "investigation", Size: "medium", Languages: []string{"Dwarvish", "Elvish"}, ClassEquipment: "A", BackgroundEquipment: "A", Skillful: "perception", VersatileFeat: "Alert", MagicInitiateCantrips: []string{"Light", "Mage Hand"}, MagicInitiateSpell: "Find Familiar", MagicInitiateAbility: "intelligence"},
		},
		{
			"Dara", generation.Selection{Class: "Cleric", Species: "Dwarf", Background: "Acolyte", Level: 3, Subclass: "Life Domain", Seed: 7},
			[]string{"wisdom", "constitution", "strength", "dexterity", "charisma", "intelligence"},
			generation.CharacterBuild{Class: "Cleric", Skills: []string{"history", "medicine"}, Cantrips: []string{"Guidance", "Light", "Mending"}, PreparedSpells: []string{"Bane", "Guiding Bolt", "Healing Word", "Shield of Faith", "Blindness/Deafness", "Spiritual Weapon"}, Languages: []string{"Giant", "Orc"}, ClassEquipment: "A", BackgroundEquipment: "A", DivineOrder: "Protector", MagicInitiateCantrips: []string{"Sacred Flame", "Spare the Dying"}, MagicInitiateSpell: "Detect Evil and Good", MagicInitiateAbility: "wisdom"},
		},
		{
			"Sora", generation.Selection{Class: "Sorcerer", Species: "Human", Background: "Sage", Level: 3, Subclass: "Draconic Sorcery", Seed: 7},
			[]string{"charisma", "dexterity", "constitution", "wisdom", "intelligence", "strength"},
			generation.CharacterBuild{Class: "Sorcerer", Skills: []string{"insight", "persuasion"}, Cantrips: []string{"Dancing Lights", "Elementalism", "Fire Bolt", "Sorcerous Burst"}, PreparedSpells: []string{"Blur", "Darkness", "Detect Thoughts", "Magic Missile", "Misty Step", "Suggestion"}, Metamagic: []string{"Careful Spell", "Quickened Spell"}, Size: "medium", Languages: []string{"Dwarvish", "Elvish"}, ClassEquipment: "A", BackgroundEquipment: "A", Skillful: "perception", VersatileFeat: "Alert", MagicInitiateCantrips: []string{"Light", "Mage Hand"}, MagicInitiateSpell: "Find Familiar", MagicInitiateAbility: "intelligence"},
		},
		{
			"Nix", generation.Selection{Class: "Rogue", Species: "Halfling", Background: "Criminal", Level: 5, Subclass: "Thief", Seed: 7},
			[]string{"dexterity", "constitution", "wisdom", "charisma", "intelligence", "strength"},
			generation.CharacterBuild{Class: "Rogue", Skills: []string{"acrobatics", "athletics", "deception", "insight"}, WeaponMastery: []string{"Dagger", "Shortbow"}, Expertise: []string{"sleightOfHand", "stealth"}, AbilityScoreImprovements: []generation.CharacterAbilityChoice{{Feat: "Ability Score Improvement", Ability: "dexterity"}}, Size: "", Languages: []string{"Dwarvish", "Elvish"}, ClassEquipment: "A", BackgroundEquipment: "A", ThievesCantLanguage: "Gnomish"},
		},
	}
	for _, sample := range samples {
		order := generation.CharacterOrder{Name: sample.name, Species: sample.selection.Species, Order: sample.order, Build: &sample.build}
		values, violations, err := generation.BuildCharacterWithChoices(sample.selection, order)
		if err != nil || violations != 0 {
			t.Fatalf("%s: violations=%d err=%v", sample.name, violations, err)
		}
		tmpl := fifthTemplateFixture(t, "fifth_character_v1")
		dag := fixtureDAG(t, tmpl)
		assembled, err := generation.AssembleCharacter(tmpl, dag, plan.KindCharacter, values)
		if err != nil {
			t.Fatalf("%s: assemble: %v", sample.name, err)
		}
		if issues := generation.CharacterSheetViolations(assembled); len(issues) > 0 {
			t.Fatalf("%s: sheet is illegal: %v", sample.name, issues)
		}
	}
}
