package generation

import (
	"math"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/template"
)

const (
	statBlockInitiativeSection     = "initiative"
	statBlockInitiativeModifierKey = "modifier"

	InitiativeSourceDexterity            = "dexterity"
	InitiativeSourceDexterityProficiency = "dexterity+proficiency"
)

func resolvedSelectionValues(tmpl *template.Template, kind plan.SheetKind, sheet map[string]any, selection Selection) map[string]any {
	resolved := map[string]any{}
	for key, value := range resolvedChallengeValues(selection.Challenge) {
		resolved[key] = value
	}
	if (kind == plan.KindNPC || kind == plan.KindEnemy) && template.HasChallengeRating(tmpl) {
		resolved[statBlockInitiativeSection] = map[string]any{
			statBlockInitiativeModifierKey: statBlockInitiativeModifier(sheet, selection.Challenge),
		}
	}
	return resolved
}

func statBlockInitiativeModifier(sheet map[string]any, challenge challengeChoice) int {
	abilities := sheetObject(sheet["abilities"])
	modifier := abilityModifier(sheetNumber(sheetObject(abilities[characterAbilityDexterity])["score"]))
	if statBlockMentionsInitiative(sheet) {
		modifier += statBlockProficiency(challenge)
	}
	return modifier
}

func statBlockProficiency(challenge challengeChoice) int {
	return 2 + int(math.Floor((math.Max(challenge.Value, 1)-1)/4))
}

func StatBlockInitiativeSource(sheet map[string]any) string {
	if statBlockMentionsInitiative(sheet) {
		return InitiativeSourceDexterityProficiency
	}
	return InitiativeSourceDexterity
}
