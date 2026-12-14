package template

import (
	"fmt"
	"legnaris/backend/internal/license"
	"slices"

	"legnaris/backend/internal/plan"
)

const (
	fifthClassKey          = "class"
	fifthSubclassKey       = "subclass"
	fifthSpeciesKey        = "species"
	fifthBackgroundKey     = "background"
	fifthSizeKey           = "size"
	fifthCreatureTypeKey   = "creatureType"
	fifthLanguagesKey      = "languages"
	fifthToolsKey          = "tools"
	fifthTrainingKey       = "training"
	fifthPendingChoicesKey = "pendingChoices"
	fifthConceptNotesKey   = "conceptNotes"

	fifthSubclassMinLevel = 3

	fifthSaveProficiencyCount = 2
)

var fifthProficiencyBonusRule = &ProficiencyBonusRule{
	Path: []string{fifthIdentitySection, fieldNameProficiencyBonus},
	Base: 2,
	Step: 4,
}

var fifthCharacterTemplate = newFifthCharacterTemplate()

func newFifthCharacterTemplate() Template {
	tmpl := Template{
		ID:           fifthCharacterID,
		Name:         "5E Character",
		State:        StateActive,
		License:      license.CCBY4,
		Default:      true,
		Kinds:        []plan.SheetKind{plan.KindCharacter},
		GameSystemID: GameSystemFifth,
		NameLeaf:     fifthNameLeaf,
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
		ProficiencyBonus: fifthProficiencyBonusRule,
		Actions:          fifthCharacterRestActions(),
	}
	guidance, err := tmpl.CharacterGuidance(defaultGameSystems)
	if err != nil {
		panic(fmt.Sprintf("fifth character guidance: %v", err))
	}
	tmpl.PromptGuidanceByKind = map[plan.SheetKind]string{plan.KindCharacter: guidance}
	return tmpl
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
	fifthSizeKey, fifthCreatureTypeKey, fifthLevelKey, fifthLanguagesKey, fifthToolsKey,
	fifthTrainingKey, fifthPendingChoicesKey, fifthConceptNotesKey, fifthJackOfAllTradesKey, fieldNameProficiencyBonus,
}

var fifthExhaustionOrder = []string{fifthExhaustionLevelKey, fifthExhaustionPenaltyKey}

var fifthPassiveOrder = []string{
	fifthPassiveChoiceNoneKey, fifthPassiveChoiceAdvantageKey,
	fifthPassiveChoiceDisadvantageKey, fifthPerceptionKey,
}

func fifthCharacterIdentityGroup() FieldGroup {
	level := wholeNumber(preferDefault(generatableNumber(numField("Level", 1), 1, 20)))
	jack := numField("Jack of All Trades", 0)
	jack.Schema.Flag = true
	proficiency := calcField(
		"Proficiency bonus",
		fmt.Sprintf("%d + floor((%s - 1) / %d)", fifthProficiencyBonusRule.Base, Path{fifthIdentitySection, fifthLevelKey}.EngineKey(), fifthProficiencyBonusRule.Step),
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
		fifthSizeKey:              generatableText(textField("Size"), 40),
		fifthCreatureTypeKey:      generatableText(textField("Creature type"), 40),
		fifthLevelKey:             level,
		fifthLanguagesKey:         generatableText(textField("Languages"), 200),
		fifthToolsKey:             generatableText(textField("Tools"), 200),
		fifthTrainingKey:          generatableText(textField("Training"), 200),
		fifthPendingChoicesKey:    generatableText(textField("Choices to make"), 4000),
		fifthConceptNotesKey:      generatableText(textField("Concept notes"), 600),
		fifthJackOfAllTradesKey:   jack,
		fieldNameProficiencyBonus: proficiency,
	}
}
