package template

import (
	"fmt"
	"regexp"
	"strings"

	"legnaris/backend/internal/sheet/catalog"
)

var generatedDamagePattern = regexp.MustCompile(`(?i)([0-9]+d[0-9]+)(?:\s*([+-])\s*([0-9]+))?`)

var generatedDamageTypes = map[string]bool{
	"bludgeoning": true, "piercing": true, "slashing": true, "fire": true,
	"cold": true, "acid": true, "poison": true, "necrotic": true,
	"radiant": true, "force": true, "lightning": true, "thunder": true,
	"psychic": true,
}

func normalizeStatBlockValues(values map[string]any) {
	normalizeStatBlockHitPoints(values)
	normalizeStatBlockActions(values)
}

func normalizeStatBlockHitPoints(values map[string]any) {
	hp, ok := values[fifthStatBlockHitPointsSection].(map[string]any)
	if !ok {
		return
	}
	if current, ok := numberValue(hp[fifthStatBlockHitPointsCurrentKey]); ok && current > 0 {
		return
	}
	if maximum, ok := numberValue(hp[fifthStatBlockHitPointsMaximumKey]); ok && maximum > 0 {
		hp[fifthStatBlockHitPointsCurrentKey] = maximum
	}
}

func normalizeStatBlockActions(values map[string]any) {
	actions, ok := values[fifthStatBlockActionsSection].(map[string]any)
	if !ok {
		return
	}
	abilities, _ := values[fifthAbilitiesSection].(map[string]any)
	for _, raw := range actions {
		record, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name, _ := record[fifthStatBlockRecordNameKey].(string)
		if name == "" {
			continue
		}
		weapon, known := statBlockCatalogWeapon(name)
		unarmed := statBlockIsUnarmedStrike(name)
		selected := statBlockActionAbilitySelected(record)
		if !known && !unarmed && !selected {
			continue
		}
		die, damageType := statBlockActionDamage(name, asText(record[fifthStatBlockRecordDamageKey]), asText(record[fifthStatBlockRecordNotesKey]))
		if die == "" {
			continue
		}
		bonus, _, parsed := parseGeneratedDamage(asText(record[fifthStatBlockRecordDamageKey]))
		if selected {
			bonus = statBlockActionAbilityBonus(record, abilities)
		} else if !parsed {
			bonus = 0
		}
		if known && damageType == "" {
			damageType = weapon.DamageType
		}
		record[fifthStatBlockRecordDamageKey] = statBlockDamageText(die, bonus, damageType)
	}
}

func statBlockCatalogWeapon(name string) (catalog.Weapon, bool) {
	for _, weapon := range catalog.MustLoadEquipment().Weapons {
		if strings.EqualFold(weapon.Name, name) {
			return weapon, true
		}
	}
	return catalog.Weapon{}, false
}

func statBlockActionAbilitySelected(record map[string]any) bool {
	for _, name := range []string{
		"abilityStrength", "abilityDexterity", "abilityConstitution",
		"abilityIntelligence", "abilityWisdom", "abilityCharisma",
	} {
		if selected, _ := numberValue(record[name]); selected != 0 {
			return true
		}
	}
	return false
}

func statBlockActionAbilityBonus(record, abilities map[string]any) int {
	bonus := 0
	for _, name := range []string{
		"abilityStrength", "abilityDexterity", "abilityConstitution",
		"abilityIntelligence", "abilityWisdom", "abilityCharisma",
	} {
		selected, _ := numberValue(record[name])
		if selected == 0 {
			continue
		}
		key := strings.TrimPrefix(strings.ToLower(name), "ability")
		row, _ := abilities[key].(map[string]any)
		modifier, _ := numberValue(row[fifthModKey])
		bonus += int(modifier)
	}
	return bonus
}

// statBlockIsUnarmedStrike matches the checker's rule (generation
// statBlockWeaponDamage): any unarmed strike deals 1d4, whatever the model wrote.
func statBlockIsUnarmedStrike(name string) bool {
	return strings.Contains(strings.ToLower(name), "unarmed")
}

func statBlockActionDamage(name, damage, notes string) (string, string) {
	if statBlockIsUnarmedStrike(name) {
		return "1d4", lastDamageWord(damage)
	}
	if weapon, ok := statBlockCatalogWeapon(name); ok {
		die := weapon.Damage
		for _, property := range weapon.Properties {
			if property.VersatileDamage != "" && (containsFold(damage, property.VersatileDamage) || containsFold(notes, property.VersatileDamage)) {
				die = property.VersatileDamage
			}
		}
		return strings.ToLower(die), ""
	}
	match := generatedDamagePattern.FindStringSubmatch(damage)
	if len(match) == 0 {
		return "", ""
	}
	return strings.ToLower(match[1]), lastDamageWord(damage)
}

func parseGeneratedDamage(damage string) (int, string, bool) {
	match := generatedDamagePattern.FindStringSubmatch(damage)
	if len(match) == 0 {
		return 0, "", false
	}
	bonus := 0
	if match[2] != "" {
		_, _ = fmt.Sscanf(match[3], "%d", &bonus)
		if match[2] == "-" {
			bonus = -bonus
		}
	}
	return bonus, strings.ToLower(match[1]), true
}

func statBlockDamageText(die string, bonus int, damageType string) string {
	text := die
	if bonus > 0 {
		text = fmt.Sprintf("%s+%d", die, bonus)
	} else if bonus < 0 {
		text = fmt.Sprintf("%s%d", die, bonus)
	}
	if damageType != "" {
		text += " " + damageType
	}
	return text
}

func lastDamageWord(damage string) string {
	fields := strings.Fields(strings.ToLower(damage))
	for index := len(fields) - 1; index >= 0; index-- {
		word := strings.Trim(fields[index], ",;.")
		if generatedDamageTypes[word] {
			return word
		}
	}
	return ""
}

func containsFold(text, part string) bool {
	return strings.Contains(strings.ToLower(text), strings.ToLower(part))
}

func asText(value any) string {
	text, _ := value.(string)
	return text
}
