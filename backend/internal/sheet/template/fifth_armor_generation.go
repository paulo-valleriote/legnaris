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
	{phrases: []string{"half plate", "half-plate", "meia-armadura", "meia armadura"}, choice: fifthArmorChoiceMediumKey, base: 15},
	{phrases: []string{"plate armor", "plate armour", "plate mail", "full plate", "armadura de placas", "armadura completa"}, choice: fifthArmorChoiceHeavyKey, base: 18},
	{phrases: []string{"chain mail", "chainmail", "cota de malha", "cota de malhas"}, choice: fifthArmorChoiceHeavyKey, base: 16},
	{phrases: []string{"splint", "armadura segmentada"}, choice: fifthArmorChoiceHeavyKey, base: 17},
	{phrases: []string{"ring mail", "cota de aneis"}, choice: fifthArmorChoiceHeavyKey, base: 14},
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
}

func NormalizeGenerated(tmpl *Template, dag *DAG, kind plan.SheetKind, concept string, values map[string]any) (map[string]any, error) {
	if tmpl != nil && tmpl.GameSystemID == GameSystemFifth &&
		(kind == plan.KindNPC || kind == plan.KindEnemy) {
		normalizeStatBlockValues(values)
	}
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
	applyShieldMention(armor, updates, concept)
	if !matched {
		return normalizeNoArmor(armor, updates, concept)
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

func applyShieldMention(armor, updates map[string]any, concept string) {
	if _, ok := armor[fifthArmorShieldKey]; !ok {
		return
	}
	switch conceptShieldMention(concept) {
	case shieldDenied:
		updates[fifthArmorShieldKey] = 0.0
	case shieldMentioned:
		updates[fifthArmorShieldKey] = 1.0
	}
}

func normalizeNoArmor(armor, updates map[string]any, concept string) map[string]any {
	if _, ok := armor[fifthArmorChoiceBarbarianKey]; ok &&
		(numberIsOne(armor[fifthArmorChoiceBarbarianKey]) || conceptMentionsBarbarian(concept)) {
		setArmorChoice(armor, updates, fifthArmorChoiceBarbarianKey)
		updates[fifthArmorBaseKey] = 0.0
		return map[string]any{fifthArmorSection: updates}
	}
	if _, ok := armor[fifthArmorChoiceMonkKey]; ok &&
		(numberIsOne(armor[fifthArmorChoiceMonkKey]) || conceptMentionsMonk(concept)) {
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
			if containsPhrase(lower, phrase) {
				return rule.choice, rule.base, true
			}
		}
	}
	if conceptWearsArmor(lower) {
		return fifthArmorChoiceHeavyKey, 16, true
	}
	return "", 0, false
}

type shieldMention int

const (
	shieldNotMentioned shieldMention = iota
	shieldMentioned
	shieldDenied
)

func conceptShieldMention(concept string) shieldMention {
	lower := normalizeConcept(concept)
	for _, phrase := range []string{
		"without a shield", "without shields", "without shield", "without any shield",
		"no shield", "no shields", "not carrying a shield", "does not carry a shield",
		"unshielded", "sem escudo", "sem escudos", "sem um escudo", "sem nenhum escudo",
		"nao usa escudo", "nao usa escudos", "nao carrega escudo", "nao leva escudo",
	} {
		if containsPhrase(lower, phrase) {
			return shieldDenied
		}
	}
	for _, phrase := range []string{"shield", "shields", "buckler", "bucklers", "escudo", "escudos", "broquel", "broquels"} {
		if containsPhrase(lower, phrase) {
			return shieldMentioned
		}
	}
	return shieldNotMentioned
}

func conceptHasNoArmor(concept string) bool {
	for _, phrase := range []string{
		"no armor", "no armour", "without armor", "without armour",
		"not wearing armor", "not wearing armour", "not in armor", "not in armour",
		"does not wear armor", "does not wear armour", "doesn't wear armor", "doesn't wear armour",
		"unarmored", "unarmoured",
		"sem armadura", "sem armaduras", "sem usar armadura", "nao usa armadura",
		"nao veste armadura", "nao esta usando armadura", "nao usa armaduras",
	} {
		if containsPhrase(concept, phrase) {
			return true
		}
	}
	return false
}

var armorWearStrongWords = map[string]bool{
	"wearing": true, "wears": true, "wear": true, "wore": true, "worn": true,
	"clad": true, "dressed": true, "suit": true, "suits": true,
	"veste": true, "vestindo": true, "vestir": true, "vestia": true,
	"usa": true, "usando": true, "usar": true, "usava": true,
	"trajando": true, "traja": true, "trajava": true,
}

var armorWearWeakWords = map[string]bool{"in": true, "em": true}

func conceptWearsArmor(concept string) bool {
	words := strings.FieldsFunc(concept, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char)
	})
	for index, word := range words {
		switch word {
		case "armor", "armour", "armadura", "armaduras":
		default:
			continue
		}
		start := index - 4
		if start < 0 {
			start = 0
		}
		for previous := start; previous < index; previous++ {
			if armorWearStrongWords[words[previous]] {
				return true
			}
		}
		start = index - 2
		if start < 0 {
			start = 0
		}
		for previous := start; previous < index; previous++ {
			if armorWearWeakWords[words[previous]] {
				return true
			}
		}
	}
	return false
}

func conceptMentionsBarbarian(concept string) bool {
	return containsAnyPhrase(concept, "barbarian", "barbarians", "barbaro", "barbara", "barbaros", "barbaras")
}

func conceptMentionsMonk(concept string) bool {
	return containsAnyPhrase(concept, "monk", "monks", "monge", "monges")
}

func containsAnyPhrase(text string, phrases ...string) bool {
	lower := normalizeConcept(text)
	for _, phrase := range phrases {
		if containsPhrase(lower, phrase) {
			return true
		}
	}
	return false
}

func containsPhrase(text, phrase string) bool {
	if phrase == "" {
		return false
	}
	for offset := 0; offset <= len(text)-len(phrase); {
		index := strings.Index(text[offset:], phrase)
		if index < 0 {
			return false
		}
		index += offset
		end := index + len(phrase)
		beforeOK := index == 0 || !isWordByte(text[index-1])
		afterOK := end == len(text) || !isWordByte(text[end])
		if beforeOK && afterOK {
			return true
		}
		offset = index + 1
	}
	return false
}

func isWordByte(value byte) bool {
	return value >= 'a' && value <= 'z' || value >= '0' && value <= '9'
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
