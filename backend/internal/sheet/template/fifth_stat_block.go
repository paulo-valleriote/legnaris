package template

import (
	"fmt"
	"legnaris/backend/internal/license"

	"legnaris/backend/internal/plan"
)

const fifthStatBlockSaveGuidance = `Set saveAbility for an action to the one ability whose saving throw the action forces; set it to saveNone when the action forces no save.
Do not write a save DC in the notes; the sheet derives it.`

var fifthStatBlockPromptGuidance = map[plan.SheetKind]string{
	plan.KindNPC: `The subject is a non-player character that the game master controls.
Take the stat block from an SRD non-player character when the concept fits one.
An out-of-SRD concept uses the closest SRD option instead.
A monster outside the SRD becomes an original creature.
Name a creature with an SRD name or an original name.
The code sets the challenge rating and the proficiency bonus; the resolved values state the challenge rating and the ranges to fit.
Write trait and action text as a short paraphrase of at most about 300 runes.` + "\n" + fifthStatBlockSaveGuidance,
	plan.KindEnemy: `The subject is an enemy that the game master controls.
Take the stat block from an SRD monster when the concept fits one.
An out-of-SRD concept uses the closest SRD option instead.
A monster outside the SRD becomes an original creature.
Name a creature with an SRD name or an original name.
The code sets the challenge rating and the proficiency bonus; the resolved values state the challenge rating and the ranges to fit.
Write trait and action text as a short paraphrase of at most about 300 runes.` + "\n" + fifthStatBlockSaveGuidance,
}

var fifthStatBlockTemplate = Template{
	ID:                   fifthStatBlockID,
	Name:                 "5E Stat Block",
	State:                StateActive,
	License:              license.CCBY4,
	Kinds:                []plan.SheetKind{plan.KindNPC, plan.KindEnemy},
	GameSystemID:         GameSystemFifth,
	PromptGuidanceByKind: fifthStatBlockPromptGuidance,
	NameLeaf:             fifthNameLeaf,
	Fields: FieldGroup{
		fifthIdentitySection:                  {Children: fifthStatBlockIdentityGroup(), Order: fifthStatBlockIdentityOrder},
		fifthAbilitiesSection:                 {Children: fifthAbilitiesGroup(), Order: fifthAbilitiesOrder()},
		fifthSavesSection:                     {Children: fifthSavesGroup(), Order: fifthAbilitiesOrder()},
		fifthSkillsSection:                    {Children: fifthSkillsGroup(false), Order: fifthSkillKeys()},
		fifthExhaustionSection:                {Children: fifthExhaustionGroup(), Order: fifthExhaustionOrder},
		fifthStatBlockConditionsSection:       {Children: fifthConditionFlags(), Order: fifthConditionOrder()},
		fifthPassiveSection:                   {Children: fifthPassiveGroup(), Order: fifthPassiveOrder},
		fifthArmorSection:                     {Children: fifthArmorGroup(true), Order: fifthArmorOrder(true)},
		fifthStatBlockExperienceSection:       {Children: fifthStatBlockExperienceGroup(), Order: fifthStatBlockExperienceOrder},
		fifthStatBlockHitPointsSection:        {Children: fifthStatBlockHitPointsGroup(), Order: fifthStatBlockHitPointsOrder},
		fifthStatBlockInitiativeSection:       {Children: fifthStatBlockInitiativeGroup(), Order: fifthStatBlockInitiativeOrder},
		fifthStatBlockSpeedSection:            {Children: fifthStatBlockSpeedGroup(), Order: fifthStatBlockSpeedOrder},
		fifthStatBlockDetailsSection:          {Children: fifthStatBlockDetailsGroup(), Order: fifthStatBlockDetailsOrder},
		fifthStatBlockTraitsSection:           {List: fifthStatBlockTraitsList()},
		fifthStatBlockActionsSection:          {List: fifthStatBlockActionsList()},
		fifthStatBlockBonusActionsSection:     {List: fifthStatBlockBonusActionsList()},
		fifthStatBlockReactionsSection:        {List: fifthStatBlockReactionsList()},
		fifthStatBlockLegendaryActionsSection: {List: fifthStatBlockLegendaryActionsList()},
		fifthStatBlockResourcesSection:        {List: fifthStatBlockResourcesList()},
	},
	SectionOrder: []string{
		fifthIdentitySection, fifthAbilitiesSection, fifthSavesSection,
		fifthSkillsSection, fifthExhaustionSection, fifthStatBlockConditionsSection, fifthPassiveSection, fifthArmorSection,
		fifthStatBlockExperienceSection, fifthStatBlockHitPointsSection, fifthStatBlockInitiativeSection, fifthStatBlockSpeedSection,
		fifthStatBlockDetailsSection, fifthStatBlockTraitsSection, fifthStatBlockActionsSection, fifthStatBlockBonusActionsSection,
		fifthStatBlockReactionsSection, fifthStatBlockLegendaryActionsSection, fifthStatBlockResourcesSection,
	},
	SectionDice: fifthCheckDice(),
	RowDice:     fifthStatBlockRowDice(),
	NotD20Rows:  fifthStatBlockNotD20Rows(),
}

var fifthStatBlockIdentityOrder = []string{
	fieldNameName, fifthChallengeRatingKey, fieldNameProficiencyBonus,
}

func HasChallengeRating(tmpl *Template) bool {
	if tmpl == nil {
		return false
	}
	identity, ok := tmpl.Fields[fifthIdentitySection]
	if !ok {
		return false
	}
	_, ok = identity.Children[fifthChallengeRatingKey]
	return ok
}

func fifthStatBlockIdentityGroup() FieldGroup {
	challengeRating := stateField(rangeNumber(numField("Challenge rating", 0), 0, 30))
	proficiency := calcField(
		"Proficiency bonus",
		fmt.Sprintf("2 + floor((max(%s, 1) - 1) / 4)", Path{fifthIdentitySection, fifthChallengeRatingKey}.EngineKey()),
		[]string{fifthIdentitySection, fifthChallengeRatingKey},
	)

	return FieldGroup{
		fieldNameName:             generatableText(textField("Name"), 60),
		fifthChallengeRatingKey:   challengeRating,
		fieldNameProficiencyBonus: proficiency,
	}
}
