package template

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
	"legnaris/backend/internal/plan"
	"legnaris/backend/shared/maputils"
)

type armorGenerationRule struct {
	phrases []string
	choice  string
	base    float64
}

var armorGenerationRules = []armorGenerationRule{
	{phrases: []string{"chain mail", "cota de malha", "cota de malhas"}, choice: fifthArmorChoiceHeavyKey, base: 16},
	{phrases: []string{"splint", "armadura segmentada"}, choice: fifthArmorChoiceHeavyKey, base: 17},
	{phrases: []string{"plate armor", "full plate", "armadura de placas", "armadura completa"}, choice: fifthArmorChoiceHeavyKey, base: 18},
	{phrases: []string{"ring mail", "cota de aneis"}, choice: fifthArmorChoiceHeavyKey, base: 14},
	{phrases: []string{"half plate", "meia-armadura", "meia armadura"}, choice: fifthArmorChoiceMediumKey, base: 15},
	{phrases: []string{"breastplate", "peitoral", "couraca"}, choice: fifthArmorChoiceMediumKey, base: 14},
	{phrases: []string{"scale mail", "armadura de escamas"}, choice: fifthArmorChoiceMediumKey, base: 14},
	{phrases: []string{"chain shirt", "camisa de malha"}, choice: fifthArmorChoiceMediumKey, base: 13},
	{phrases: []string{"hide armor", "armadura de couro grosso"}, choice: fifthArmorChoiceMediumKey, base: 12},
	{phrases: []string{"studded leather", "couro batido"}, choice: fifthArmorChoiceLightKey, base: 12},
	{phrases: []string{"leather armor", "armadura de couro"}, choice: fifthArmorChoiceLightKey, base: 11},
	{phrases: []string{"padded", "gibao"}, choice: fifthArmorChoiceLightKey, base: 11},
	{phrases: []string{"heavy armor", "armadura pesada"}, choice: fifthArmorChoiceHeavyKey, base: 16},
	{phrases: []string{"medium armor", "armadura media"}, choice: fifthArmorChoiceMediumKey, base: 13},
	{phrases: []string{"light armor", "armadura leve"}, choice: fifthArmorChoiceLightKey, base: 11},
	{phrases: []string{"natural armor", "armadura natural", "natural armour", "carapace", "carapaca", "shell", "concha"}, choice: fifthArmorChoiceNaturalKey, base: 13},
	{phrases: []string{"armor", "armadura"}, choice: fifthArmorChoiceHeavyKey, base: 16},
}

func NormalizeGenerated(tmpl *Template, dag *DAG, kind plan.SheetKind, concept string, values map[string]any) (map[string]any, error) {
	updates := normalizeArmorUpdates(tmpl, kind, concept, values)
	if len(updates) == 0 {
		return values, nil
	}
	flat, err := maputils.FlattenPathKeys(updates)
	if err != nil {
		return nil, err
	}
	calculation, err := dag.CalculateSave(values, flat)
	if err != nil {
		return nil, err
	}
	return calculation.Merged, nil
}

func normalizeArmorUpdates(tmpl *Template, kind plan.SheetKind, concept string, values map[string]any) map[string]any {
	if tmpl == nil || tmpl.GameSystemID != GameSystemFifth {
		return nil
	}
	if kind != plan.KindCharacter && kind != plan.KindNPC && kind != plan.KindEnemy {
		return nil
	}
	armor, ok := values[fifthArmorSection].(map[string]any)
	if !ok {
		return nil
	}
	choice, base, matched := armorFromConcept(concept)
	_, hasNatural := armor[fifthArmorChoiceNaturalKey]
	if choice == fifthArmorChoiceNaturalKey && !hasNatural {
		choice = ""
		matched = false
	}
	updates := map[string]any{}
	shield := conceptMentionsShield(concept)
	if shield {
		if _, ok := armor[fifthArmorShieldKey]; ok {
			updates[fifthArmorShieldKey] = 1.0
		}
	}
	if !matched {
		return normalizeNoArmor(armor, updates)
	}
	if choice == fifthArmorChoiceNaturalKey {
		if current, ok := numberValue(armor[fifthArmorBaseKey]); ok && current > 0 {
			base = current
		}
	}
	setArmorChoice(armor, updates, choice)
	updates[fifthArmorBaseKey] = base
	return map[string]any{fifthArmorSection: updates}
}

func normalizeNoArmor(armor, updates map[string]any) map[string]any {
	if numberIsOne(armor[fifthArmorChoiceBarbarianKey]) {
		setArmorChoice(armor, updates, fifthArmorChoiceBarbarianKey)
		updates[fifthArmorBaseKey] = 0.0
		return map[string]any{fifthArmorSection: updates}
	}
	if numberIsOne(armor[fifthArmorChoiceMonkKey]) {
		setArmorChoice(armor, updates, fifthArmorChoiceMonkKey)
		updates[fifthArmorBaseKey] = 0.0
		return map[string]any{fifthArmorSection: updates}
	}
	setArmorChoice(armor, updates, fifthArmorChoiceNoneKey)
	updates[fifthArmorBaseKey] = 0.0
	return map[string]any{fifthArmorSection: updates}
}

func normalizeConcept(value string) string {
	lower := strings.ToLower(value)
	var builder strings.Builder
	for _, char := range norm.NFD.String(lower) {
		if unicode.Is(unicode.Mn, char) {
			continue
		}
		builder.WriteRune(char)
	}
	return builder.String()
}

func armorFromConcept(concept string) (string, float64, bool) {
	lower := normalizeConcept(concept)
	if conceptHasNoArmor(lower) {
		return "", 0, false
	}
	for _, rule := range armorGenerationRules {
		for _, phrase := range rule.phrases {
			if strings.Contains(lower, phrase) {
				return rule.choice, rule.base, true
			}
		}
	}
	return "", 0, false
}

func conceptMentionsShield(concept string) bool {
	lower := normalizeConcept(concept)
	return strings.Contains(lower, "shield") || strings.Contains(lower, "escudo")
}

func conceptHasNoArmor(concept string) bool {
	for _, phrase := range []string{"no armor", "no armour", "without armor", "without armour", "unarmored", "unarmoured", "sem armadura", "sem armaduras", "sem usar armadura", "nao usa armadura"} {
		if strings.Contains(concept, phrase) {
			return true
		}
	}
	return false
}

func setArmorChoice(source, updates map[string]any, selected string) {
	for _, key := range []string{
		fifthArmorChoiceNoneKey, fifthArmorChoiceLightKey, fifthArmorChoiceMediumKey,
		fifthArmorChoiceHeavyKey, fifthArmorChoiceBarbarianKey, fifthArmorChoiceMonkKey,
		fifthArmorChoiceNaturalKey,
	} {
		if _, ok := source[key]; !ok {
			continue
		}
		if key == selected {
			updates[key] = 1.0
		} else {
			updates[key] = 0.0
		}
	}
}

func numberIsOne(value any) bool {
	number, ok := numberValue(value)
	return ok && number == 1
}

func numberValue(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	default:
		return 0, false
	}
}
