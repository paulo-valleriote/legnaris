package template

import (
	"fmt"
	"legnaris/backend/internal/license"
	"slices"

	"legnaris/backend/internal/plan"
)

const (
	fifthClassKey      = "class"
	fifthSubclassKey   = "subclass"
	fifthSpeciesKey    = "species"
	fifthBackgroundKey = "background"

	fifthSubclassMinLevel = 3

	fifthSaveProficiencyCount = 2
)

var fifthCharacterPromptGuidance = map[plan.SheetKind]string{
	plan.KindCharacter: `The subject is a player character with one class and, at level 3 or higher, its SRD subclass.
Choose the class, subclass, species and background from the SRD when the concept fits them.
An out-of-SRD concept uses the closest SRD option instead.
A multiclass concept becomes its dominant class.
Name the character with an original name.
A character with no stated numeric level is always level 1 with 0 experience points; experience, mastery, a title, subclass name or flavor never raises the level.
Below level 3, leave identity.subclass empty; at level 3 or higher, use the subclass that belongs to the chosen class.
Set exactly two save proficiencies to 1, the class's saving throws, and the other four to 0: Barbarian Strength and Constitution; Bard Dexterity and Charisma; Cleric Wisdom and Charisma; Druid Intelligence and Wisdom; Fighter Strength and Constitution; Monk Strength and Dexterity; Paladin Wisdom and Charisma; Ranger Strength and Dexterity; Rogue Dexterity and Intelligence; Sorcerer Constitution and Charisma; Warlock Wisdom and Charisma; Wizard Intelligence and Wisdom.
Set identity.proficiencyBonus from the level: 2 at levels 1-4, 3 at 5-8, 4 at 9-12, 5 at 13-16, 6 at 17-20.
Set the hit point base to the Hit Die size and the hit points per level to half the die size plus one.
Write feature text as a short paraphrase of at most about 300 runes.
Keep the sheet compact: fill only the records the concept needs and keep the text short.`,
}

var fifthCharacterTemplate = Template{
	ID:                   fifthCharacterID,
	Name:                 "5E Character",
	State:                StateActive,
	License:              license.CCBY4,
	Default:              true,
	Kinds:                []plan.SheetKind{plan.KindCharacter},
	GameSystemID:         GameSystemFifth,
	PromptGuidanceByKind: fifthCharacterPromptGuidance,
	NameLeaf:             fifthNameLeaf,
	Fields: FieldGroup{
		fifthIdentitySection:     {Children: fifthCharacterIdentityGroup(), Order: fifthCharacterIdentityOrder},
		fifthAbilitiesSection:    {Children: fifthAbilitiesGroup(), Order: fifthAbilitiesOrder()},
		fifthSavesSection:        {Children: fifthSavesGroup(), Order: fifthAbilitiesOrder()},
		fifthSkillsSection:       {Children: fifthSkillsGroup(true), Order: fifthSkillKeys()},
		fifthExhaustionSection:   {Children: fifthExhaustionGroup(), Order: fifthExhaustionOrder},
		fifthPassiveSection:      {Children: fifthPassiveGroup(), Order: fifthPassiveOrder},
		fifthArmorSection:        {Children: fifthArmorGroup(false), Order: fifthArmorOrder(false)},
		fifthHitDiceSection:      {Children: fifthHitDiceGroup(), Order: fifthHitDiceOrder()},
		fifthSpellcastingSection: {Children: fifthSpellcastingGroup(), Order: fifthSpellcastingOrder()},
		fifthCombatSection:       {Children: fifthCharacterCombatGroup(), Order: fifthCombatOrder},
		fifthStatusSection:       {Children: fifthCharacterStatusGroup(), Order: fifthStatusOrder},
		fifthCoinsSection:        {Children: fifthCharacterCoinsGroup(), Order: fifthCoinsOrder},
		fifthAttacksSection:      {Children: fifthAttacksGroup(), Order: fifthAttacksOrder},
		fifthInventorySection:    {Children: fifthInventoryGroup(), Order: fifthInventoryOrder},
		fifthFeaturesSection:     {Children: fifthFeaturesGroup(), Order: fifthFeaturesOrder},
		fifthSpellsSection:       {Children: fifthSpellsGroup(), Order: fifthSpellsOrder},
		fifthResourcesSection:    {Children: fifthResourcesGroup(), Order: fifthResourcesOrder},
	},
	SectionOrder: []string{
		fifthIdentitySection, fifthAbilitiesSection, fifthSavesSection,
		fifthSkillsSection, fifthExhaustionSection, fifthPassiveSection, fifthArmorSection,
		fifthHitDiceSection, fifthSpellcastingSection,
		fifthCombatSection, fifthStatusSection, fifthCoinsSection,
		fifthAttacksSection, fifthInventorySection, fifthFeaturesSection,
		fifthSpellsSection, fifthResourcesSection,
	},
	SectionDice:    fifthCheckDice(),
	RowDice:        fifthCharacterRowDice(),
	NotD20Sections: []string{fifthHitDiceSection},
	ClassSubclass: &ClassSubclassRule{
		Class:         []string{fifthIdentitySection, fifthClassKey},
		Subclass:      []string{fifthIdentitySection, fifthSubclassKey},
		Level:         []string{fifthIdentitySection, fifthLevelKey},
		SubclassLevel: fifthSubclassMinLevel,
	},
	SaveProficiencies: &SaveProficiencyRule{
		Paths:    fifthSaveProficiencyPaths(),
		Required: fifthSaveProficiencyCount,
	},
	Actions: fifthCharacterRestActions(),
}

func fifthSaveProficiencyPaths() [][]string {
	paths := make([][]string, 0, len(abilities))
	for _, ability := range abilities {
		paths = append(paths, []string{fifthSavesSection, ability.key, fifthProfKey})
	}
	return paths
}

var fifthCharacterIdentityOrder = []string{
	fieldNameName, fifthClassKey, fifthSubclassKey, fifthSpeciesKey, fifthBackgroundKey,
	fifthLevelKey, fifthJackOfAllTradesKey, fieldNameProficiencyBonus,
}

var fifthExhaustionOrder = []string{fifthExhaustionLevelKey, fifthExhaustionPenaltyKey}

var fifthPassiveOrder = []string{
	fifthPassiveChoiceNoneKey, fifthPassiveChoiceAdvantageKey,
	fifthPassiveChoiceDisadvantageKey, fifthPerceptionKey,
}

func fifthCharacterIdentityGroup() FieldGroup {
	level := preferDefault(generatableNumber(numField("Level", 1), 1, 20))
	jack := numField("Jack of All Trades", 0)
	jack.Schema.Flag = true
	proficiency := calcField(
		"Proficiency bonus",
		fmt.Sprintf("2 + floor((%s - 1) / 4)", Path{fifthIdentitySection, fifthLevelKey}.EngineKey()),
		[]string{fifthIdentitySection, fifthLevelKey},
	)

	class := generatableText(textField("Class"), 60)
	class.Schema.GenerationEnum = slices.Clone(fifthEditionSystemNames.Classes)
	subclass := generatableText(textField("Subclass"), 60)
	subclass.Schema.GenerationEnum = append(slices.Clone(fifthEditionSystemNames.Subclasses), "")
	species := generatableText(textField("Species"), 60)
	species.Schema.GenerationEnum = slices.Clone(fifthEditionSystemNames.Species)
	background := generatableText(textField("Background"), 60)
	background.Schema.GenerationEnum = slices.Clone(fifthEditionSystemNames.Backgrounds)

	return FieldGroup{
		fieldNameName:             generatableText(textField("Name"), 60),
		fifthClassKey:             class,
		fifthSubclassKey:          subclass,
		fifthSpeciesKey:           species,
		fifthBackgroundKey:        background,
		fifthLevelKey:             level,
		fifthJackOfAllTradesKey:   jack,
		fieldNameProficiencyBonus: proficiency,
	}
}
