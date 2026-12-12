package generation

import (
	"fmt"
	"regexp"
	"strings"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"
)

var characterSheetSkillAbilities = map[string]string{
	"acrobatics": characterAbilityDexterity, "animalHandling": characterAbilityWisdom, "arcana": characterAbilityIntelligence,
	"athletics": characterAbilityStrength, "deception": characterAbilityCharisma, "history": characterAbilityIntelligence,
	"insight": characterAbilityWisdom, "intimidation": characterAbilityCharisma, "investigation": characterAbilityIntelligence,
	"medicine": characterAbilityWisdom, "nature": characterAbilityIntelligence, "perception": characterAbilityWisdom,
	"performance": characterAbilityCharisma, "persuasion": characterAbilityCharisma, "religion": characterAbilityIntelligence,
	"sleightOfHand": characterAbilityDexterity, "stealth": characterAbilityDexterity, "survival": characterAbilityWisdom,
}

func characterSheetMathIssues(sheet map[string]any, level int) []string {
	abilities := sheetObject(sheet["abilities"])
	mods := map[string]int{}
	var issues []string
	for _, ability := range characterAbilities {
		row := sheetObject(abilities[ability])
		score := sheetNumber(row["score"])
		mod := sheetNumber(row["mod"])
		if score < 1 || score > 30 {
			issues = append(issues, fmt.Sprintf("abilities.%s.score %d is outside 1-30", ability, score))
		}
		if expected := abilityModifier(score); mod != expected {
			issues = append(issues, fmt.Sprintf("abilities.%s.mod %d should be %d", ability, mod, expected))
		}
		mods[ability] = mod
	}
	pb := sheetNumber(sheetObject(sheet["identity"])["proficiencyBonus"])
	if pb < 2 || pb > 6 {
		issues = append(issues, fmt.Sprintf("identity.proficiencyBonus %d is outside 2-6", pb))
	}
	saves := sheetObject(sheet["saves"])
	for _, ability := range characterAbilities {
		row := sheetObject(saves[ability])
		expected := mods[ability] + sheetNumber(row["prof"])*pb + sheetNumber(row["misc"])
		if sheetNumber(row["total"]) != expected {
			issues = append(issues, fmt.Sprintf("saves.%s.total %d should be %d", ability, sheetNumber(row["total"]), expected))
		}
	}
	skills := sheetObject(sheet["skills"])
	for _, skill := range characterSkills {
		row := sheetObject(skills[skill])
		ability := characterSheetSkillAbilities[skill]
		expected := mods[ability] + sheetNumber(row["rank"])*pb + sheetNumber(row["misc"])
		if sheetNumber(row["total"]) != expected {
			issues = append(issues, fmt.Sprintf("skills.%s.total %d should be %d", skill, sheetNumber(row["total"]), expected))
		}
	}
	passive := sheetObject(sheet["passive"])
	perception := sheetObject(skills[characterSkillPerception])
	expectedPassive := 10 + sheetNumber(perception["total"]) + 5*sheetNumber(passive["choiceAdvantage"]) - 5*sheetNumber(passive["choiceDisadvantage"])
	if sheetNumber(passive["perception"]) != expectedPassive {
		issues = append(issues, fmt.Sprintf("passive.perception %d should be %d", sheetNumber(passive["perception"]), expectedPassive))
	}
	issues = append(issues, characterSheetHitPointIssues(sheet, mods["constitution"], level)...)
	issues = append(issues, characterSheetArmorIssues(sheet, mods)...)
	issues = append(issues, characterSheetInitiativeIssues(sheet, mods["dexterity"], pb)...)
	issues = append(issues, characterSheetAttackIssues(sheet, mods, pb)...)
	issues = append(issues, characterSheetSpellcastingIssues(sheet, mods, pb)...)
	return issues
}

func abilityModifier(score int) int {
	if score >= 10 {
		return (score - 10) / 2
	}
	return -((10 - score + 1) / 2)
}

func characterSheetHitPointIssues(sheet map[string]any, constitution, level int) []string {
	combat := sheetObject(sheet["combat"])
	hp := sheetObject(combat["hp"])
	base := sheetNumber(hp["base"])
	perLevel := sheetNumber(hp["perLevel"])
	misc := sheetNumber(hp["misc"])
	maximum := base + constitution*level + perLevel*(level-1) + misc
	if maximum < 1 {
		maximum = 1
	}
	var issues []string
	if sheetNumber(hp["max"]) != maximum {
		issues = append(issues, fmt.Sprintf("combat.hp.max %d should be %d", sheetNumber(hp["max"]), maximum))
	}
	current := sheetNumber(hp["current"])
	if current <= 0 || current > maximum {
		issues = append(issues, fmt.Sprintf("combat.hp.current %d is outside 1-%d", current, maximum))
	}
	return issues
}

func characterSheetArmorIssues(sheet map[string]any, mods map[string]int) []string {
	armor := sheetObject(sheet["armor"])
	base := sheetNumber(armor["base"])
	shield := sheetNumber(armor["shield"])
	misc := sheetNumber(armor["misc"])
	dex := mods["dexterity"]
	con := mods["constitution"]
	wis := mods["wisdom"]
	value := 0
	switch {
	case sheetNumber(armor["choiceBarbarian"]) != 0:
		value = 10 + dex + con
	case sheetNumber(armor["choiceMonk"]) != 0:
		value = 10 + dex + wis*(1-shield)
	case sheetNumber(armor["choiceLight"]) != 0:
		value = base + dex
	case sheetNumber(armor["choiceMedium"]) != 0:
		value = base + min(dex, 2)
	case sheetNumber(armor["choiceHeavy"]) != 0:
		value = base
	default:
		value = 10 + dex
	}
	value += shield*2 + misc
	if sheetNumber(armor["armorClass"]) != value {
		return []string{fmt.Sprintf("armor.armorClass %d should be %d", sheetNumber(armor["armorClass"]), value)}
	}
	return nil
}

func characterSheetInitiativeIssues(sheet map[string]any, dexterity, proficiency int) []string {
	initiative := sheetObject(sheetObject(sheet["combat"])["initiative"])
	expected := dexterity + sheetNumber(initiative["alert"])*proficiency + sheetNumber(initiative["misc"])
	if sheetNumber(initiative["total"]) != expected {
		return []string{fmt.Sprintf("combat.initiative.total %d should be %d", sheetNumber(initiative["total"]), expected)}
	}
	return nil
}

func characterSheetAttackIssues(sheet map[string]any, mods map[string]int, proficiency int) []string {
	attacks := sheetObject(sheet["attacks"])
	var issues []string
	for _, raw := range sheetRows(attacks["list"]) {
		row := sheetObject(raw)
		name := sheetText(row["name"])
		abilityMod := 0
		for _, ability := range characterAbilities {
			if sheetNumber(row["ability"+characterUpperFirst(ability)]) != 0 {
				abilityMod += mods[ability]
			}
		}
		expectedToHit := abilityMod + sheetNumber(row["proficient"])*proficiency + sheetNumber(row["misc"])
		if sheetNumber(row["toHit"]) != expectedToHit {
			issues = append(issues, fmt.Sprintf("attacks.%s.toHit %d should be %d", name, sheetNumber(row["toHit"]), expectedToHit))
		}
		if sheetNumber(row["damageBonus"]) != abilityMod {
			issues = append(issues, fmt.Sprintf("attacks.%s.damageBonus %d should be %d", name, sheetNumber(row["damageBonus"]), abilityMod))
		}
	}
	return issues
}

func characterSheetSpellcastingIssues(sheet map[string]any, mods map[string]int, proficiency int) []string {
	spells := sheetObject(sheet["spells"])
	rows := sheetRows(spells["list"])
	if len(rows) == 0 {
		return nil
	}
	spellcasting := sheetObject(sheet["spellcasting"])
	ability := ""
	for _, candidate := range characterAbilities {
		if sheetNumber(spellcasting["ability"+characterUpperFirst(candidate)]) != 0 {
			ability = candidate
			break
		}
	}
	if ability == "" {
		return []string{"spellcasting: spells are present but no spellcasting ability is selected"}
	}
	expectedMod := mods[ability]
	expectedAttack := expectedMod + proficiency
	expectedDC := 8 + expectedMod + proficiency
	var issues []string
	if sheetNumber(spellcasting["abilityMod"]) != expectedMod {
		issues = append(issues, fmt.Sprintf("spellcasting.abilityMod %d should be %d", sheetNumber(spellcasting["abilityMod"]), expectedMod))
	}
	if sheetNumber(spellcasting["attack"]) != expectedAttack {
		issues = append(issues, fmt.Sprintf("spellcasting.attack %d should be %d", sheetNumber(spellcasting["attack"]), expectedAttack))
	}
	if sheetNumber(spellcasting["saveDC"]) != expectedDC {
		issues = append(issues, fmt.Sprintf("spellcasting.saveDC %d should be %d", sheetNumber(spellcasting["saveDC"]), expectedDC))
	}
	return issues
}

func CharacterSheetFeatureTextGaps(sheet map[string]any) []string {
	features := sheetObject(sheet["features"])
	var warnings []string
	for _, raw := range sheetRows(features["list"]) {
		row := sheetObject(raw)
		name := sheetText(row["name"])
		text, ok := row["text"].(string)
		if !ok {
			warnings = append(warnings, fmt.Sprintf("features.%s.text is not a string", name))
			continue
		}
		if strings.TrimSpace(text) == "" {
			warnings = append(warnings, fmt.Sprintf("features.%s.text is empty", name))
		}
	}
	return warnings
}

func DeliveredSheetViolations(kind plan.SheetKind, sheet map[string]any) []string {
	if kind == plan.KindNPC || kind == plan.KindEnemy {
		return StatBlockSheetViolations(sheet)
	}
	return CharacterSheetViolations(sheet)
}

func StatBlockSheetViolations(sheet map[string]any) []string {
	mods, proficiency, issues := statBlockAbilityIssues(sheet)
	issues = append(issues, statBlockHitPointIssues(sheet)...)
	issues = append(issues, statBlockArmorIssues(sheet, mods)...)
	issues = append(issues, statBlockInitiativeIssues(sheet, mods, proficiency)...)
	issues = append(issues, statBlockActionIssues(sheet, mods, proficiency)...)
	return issues
}

func statBlockAbilityIssues(sheet map[string]any) (map[string]int, int, []string) {
	identity := sheetObject(sheet["identity"])
	challenge := sheetNumber(identity["challengeRating"])
	proficiency := sheetNumber(identity["proficiencyBonus"])
	expectedPB := 2 + (max(1, challenge)-1)/4
	var issues []string
	if proficiency != expectedPB {
		issues = append(issues, fmt.Sprintf("identity.proficiencyBonus %d should be %d", proficiency, expectedPB))
	}
	abilities := sheetObject(sheet["abilities"])
	mods := map[string]int{}
	for _, ability := range characterAbilities {
		row := sheetObject(abilities[ability])
		score := sheetNumber(row["score"])
		mod := sheetNumber(row["mod"])
		if expected := abilityModifier(score); mod != expected {
			issues = append(issues, fmt.Sprintf("abilities.%s.mod %d should be %d", ability, mod, expected))
		}
		mods[ability] = mod
	}
	saves := sheetObject(sheet["saves"])
	for _, ability := range characterAbilities {
		row := sheetObject(saves[ability])
		expected := mods[ability] + sheetNumber(row["prof"])*proficiency + sheetNumber(row["misc"])
		if sheetNumber(row["total"]) != expected {
			issues = append(issues, fmt.Sprintf("saves.%s.total %d should be %d", ability, sheetNumber(row["total"]), expected))
		}
	}
	skills := sheetObject(sheet["skills"])
	for _, skill := range characterSkills {
		row := sheetObject(skills[skill])
		expected := mods[characterSheetSkillAbilities[skill]] + sheetNumber(row["rank"])*proficiency + sheetNumber(row["misc"])
		if sheetNumber(row["total"]) != expected {
			issues = append(issues, fmt.Sprintf("skills.%s.total %d should be %d", skill, sheetNumber(row["total"]), expected))
		}
	}
	return mods, proficiency, issues
}

func statBlockHitPointIssues(sheet map[string]any) []string {
	hp := sheetObject(sheet["hitPoints"])
	maximum := sheetNumber(hp["conBonus"]) + (sheetNumber(hp["count"])*(sheetNumber(hp["size"])+1))/2
	var issues []string
	if sheetNumber(hp["maximum"]) != maximum {
		issues = append(issues, fmt.Sprintf("hitPoints.maximum %d should be %d", sheetNumber(hp["maximum"]), maximum))
	}
	current := sheetNumber(hp["current"])
	if current <= 0 || current > maximum {
		issues = append(issues, fmt.Sprintf("hitPoints.current %d is outside 1-%d", current, maximum))
	}
	return issues
}

func statBlockArmorIssues(sheet map[string]any, mods map[string]int) []string {
	armor := sheetObject(sheet["armor"])
	base := sheetNumber(armor["base"])
	shield := sheetNumber(armor["shield"])
	misc := sheetNumber(armor["misc"])
	ac := 0
	switch {
	case sheetNumber(armor["choiceNatural"]) != 0:
		ac = base + mods[characterAbilityDexterity]
	case sheetNumber(armor["choiceLight"]) != 0:
		ac = base + mods[characterAbilityDexterity]
	case sheetNumber(armor["choiceMedium"]) != 0:
		ac = base + min(mods[characterAbilityDexterity], 2)
	case sheetNumber(armor["choiceHeavy"]) != 0:
		ac = base
	default:
		ac = 10 + mods[characterAbilityDexterity]
	}
	ac += shield*2 + misc
	if sheetNumber(armor["armorClass"]) != ac {
		return []string{fmt.Sprintf("armor.armorClass %d should be %d", sheetNumber(armor["armorClass"]), ac)}
	}
	return nil
}

func statBlockInitiativeIssues(sheet map[string]any, mods map[string]int, proficiency int) []string {
	initiative := sheetObject(sheet["initiative"])
	modifier := sheetNumber(initiative["modifier"])
	var issues []string
	if sheetNumber(initiative["score"]) != 10+modifier {
		issues = append(issues, fmt.Sprintf("initiative.score %d should be %d", sheetNumber(initiative["score"]), 10+modifier))
	}
	dexterity := mods[characterAbilityDexterity]
	if statBlockMentionsInitiative(sheet) || modifier == dexterity || modifier == dexterity+proficiency {
		return issues
	}
	issues = append(issues, fmt.Sprintf("initiative.modifier %d should be %d or %d", modifier, dexterity, dexterity+proficiency))
	return issues
}

func statBlockMentionsInitiative(sheet map[string]any) bool {
	for _, section := range []string{"traits", "bonusActions", "reactions", "legendaryActions", "resources"} {
		for _, raw := range sheetRows(sheet[section]) {
			row := sheetObject(raw)
			if strings.Contains(strings.ToLower(sheetText(row["name"])+" "+sheetText(row["text"])), "initiative") {
				return true
			}
		}
	}
	return false
}

func statBlockActionIssues(sheet map[string]any, mods map[string]int, proficiency int) []string {
	var issues []string
	for _, raw := range sheetRows(sheet["actions"]) {
		row := sheetObject(raw)
		name := sheetText(row["name"])
		abilityMod := 0
		selected := false
		for _, ability := range characterAbilities {
			if sheetNumber(row["ability"+characterUpperFirst(ability)]) != 0 {
				selected = true
				abilityMod += mods[ability]
			}
		}
		expectedDie := statBlockWeaponDamage(name, sheetText(row["damage"]), sheetText(row["notes"]))
		if !selected && expectedDie == "" {
			continue
		}
		expectedToHit := abilityMod + sheetNumber(row["proficient"])*proficiency + sheetNumber(row["misc"])
		if sheetNumber(row["toHit"]) != expectedToHit {
			issues = append(issues, fmt.Sprintf("actions.%s.toHit %d should be %d", name, sheetNumber(row["toHit"]), expectedToHit))
		}
		damage := sheetText(row["damage"])
		bonus, die, ok := parseDamageText(damage)
		if !ok {
			continue
		}
		if selected && bonus != abilityMod {
			issues = append(issues, fmt.Sprintf("actions.%s.damage bonus %d should be %d", name, bonus, abilityMod))
		}
		if expectedDie != "" && die != expectedDie {
			issues = append(issues, fmt.Sprintf("actions.%s.damage die %s should be %s", name, die, expectedDie))
		}
	}
	return issues
}

var damagePattern = regexp.MustCompile(`(?i)([0-9]+d[0-9]+)(?:\s*([+-])\s*([0-9]+))?`)

func parseDamageText(text string) (int, string, bool) {
	match := damagePattern.FindStringSubmatch(text)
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

func statBlockWeaponDamage(name, damage, notes string) string {
	lower := strings.ToLower(name)
	if strings.Contains(lower, "unarmed") {
		return "1d4"
	}
	for _, weapon := range catalog.MustLoadEquipment().Weapons {
		if !strings.EqualFold(weapon.Name, name) {
			continue
		}
		versatile := ""
		for _, property := range weapon.Properties {
			if property.VersatileDamage != "" {
				versatile = property.VersatileDamage
			}
		}
		if versatile != "" && (strings.Contains(strings.ToLower(damage), strings.ToLower(versatile)) || strings.Contains(strings.ToLower(notes), strings.ToLower(versatile))) {
			return strings.ToLower(versatile)
		}
		return strings.ToLower(weapon.Damage)
	}
	return ""
}
