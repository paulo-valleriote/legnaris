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

func characterSheetMathIssues(sheet map[string]any, level int) []Violation {
	abilities := sheetObject(sheet["abilities"])
	mods := map[string]int{}
	var issues []Violation
	for _, ability := range characterAbilities {
		row := sheetObject(abilities[ability])
		score := sheetNumber(row["score"])
		mod := sheetNumber(row["mod"])
		if score < 1 || score > 30 {
			issues = append(issues, newViolation(fmt.Sprintf("abilities.%s.score", ability), fmt.Sprintf("%d is outside 1-30", score)))
		}
		if expected := abilityModifier(score); mod != expected {
			issues = append(issues, newViolation(fmt.Sprintf("abilities.%s.mod", ability), fmt.Sprintf("%d should be %d", mod, expected)))
		}
		mods[ability] = mod
	}
	pb := sheetNumber(sheetObject(sheet["identity"])["proficiencyBonus"])
	if pb < 2 || pb > 6 {
		issues = append(issues, newViolation("identity.proficiencyBonus", fmt.Sprintf("%d is outside 2-6", pb)))
	}
	saves := sheetObject(sheet["saves"])
	for _, ability := range characterAbilities {
		row := sheetObject(saves[ability])
		expected := mods[ability] + sheetNumber(row["prof"])*pb + sheetNumber(row["misc"])
		if sheetNumber(row["total"]) != expected {
			issues = append(issues, newViolation(fmt.Sprintf("saves.%s.total", ability), fmt.Sprintf("%d should be %d", sheetNumber(row["total"]), expected)))
		}
	}
	skills := sheetObject(sheet["skills"])
	for _, skill := range characterSkills {
		row := sheetObject(skills[skill])
		ability := characterSheetSkillAbilities[skill]
		expected := mods[ability] + sheetNumber(row["rank"])*pb + sheetNumber(row["misc"])
		if sheetNumber(row["total"]) != expected {
			issues = append(issues, newViolation(fmt.Sprintf("skills.%s.total", skill), fmt.Sprintf("%d should be %d", sheetNumber(row["total"]), expected)))
		}
	}
	passive := sheetObject(sheet["passive"])
	perception := sheetObject(skills[characterSkillPerception])
	expectedPassive := 10 + sheetNumber(perception["total"]) + 5*sheetNumber(passive["choiceAdvantage"]) - 5*sheetNumber(passive["choiceDisadvantage"])
	if sheetNumber(passive["perception"]) != expectedPassive {
		issues = append(issues, newViolation("passive.perception", fmt.Sprintf("%d should be %d", sheetNumber(passive["perception"]), expectedPassive)))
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

func characterSheetHitPointIssues(sheet map[string]any, constitution, level int) []Violation {
	combat := sheetObject(sheet["combat"])
	hp := sheetObject(combat["hp"])
	base := sheetNumber(hp["base"])
	perLevel := sheetNumber(hp["perLevel"])
	misc := sheetNumber(hp["misc"])
	maximum := base + constitution*level + perLevel*(level-1) + misc
	if maximum < 1 {
		maximum = 1
	}
	var issues []Violation
	if sheetNumber(hp["max"]) != maximum {
		issues = append(issues, newViolation("combat.hp.max", fmt.Sprintf("%d should be %d", sheetNumber(hp["max"]), maximum)))
	}
	current := sheetNumber(hp["current"])
	if current <= 0 || current > maximum {
		issues = append(issues, newViolation("combat.hp.current", fmt.Sprintf("%d is outside 1-%d", current, maximum)))
	}
	return issues
}

func characterSheetArmorIssues(sheet map[string]any, mods map[string]int) []Violation {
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
		return []Violation{newViolation("armor.armorClass", fmt.Sprintf("%d should be %d", sheetNumber(armor["armorClass"]), value))}
	}
	return nil
}

func characterSheetInitiativeIssues(sheet map[string]any, dexterity, proficiency int) []Violation {
	initiative := sheetObject(sheetObject(sheet["combat"])["initiative"])
	expected := dexterity + sheetNumber(initiative["alert"])*proficiency + sheetNumber(initiative["misc"])
	if sheetNumber(initiative["total"]) != expected {
		return []Violation{newViolation("combat.initiative.total", fmt.Sprintf("%d should be %d", sheetNumber(initiative["total"]), expected))}
	}
	return nil
}

func characterSheetAttackIssues(sheet map[string]any, mods map[string]int, proficiency int) []Violation {
	attacks := sheetObject(sheet["attacks"])
	var issues []Violation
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
			issues = append(issues, newViolation(fmt.Sprintf("attacks.%s.toHit", name), fmt.Sprintf("%d should be %d", sheetNumber(row["toHit"]), expectedToHit)))
		}
		if sheetNumber(row["damageBonus"]) != abilityMod {
			issues = append(issues, newViolation(fmt.Sprintf("attacks.%s.damageBonus", name), fmt.Sprintf("%d should be %d", sheetNumber(row["damageBonus"]), abilityMod)))
		}
	}
	return issues
}

func characterSheetSpellcastingIssues(sheet map[string]any, mods map[string]int, proficiency int) []Violation {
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
		return []Violation{newViolation("spellcasting:", "spells are present but no spellcasting ability is selected")}
	}
	expectedMod := mods[ability]
	expectedAttack := expectedMod + proficiency
	expectedDC := 8 + expectedMod + proficiency
	var issues []Violation
	if sheetNumber(spellcasting["abilityMod"]) != expectedMod {
		issues = append(issues, newViolation("spellcasting.abilityMod", fmt.Sprintf("%d should be %d", sheetNumber(spellcasting["abilityMod"]), expectedMod)))
	}
	if sheetNumber(spellcasting["attack"]) != expectedAttack {
		issues = append(issues, newViolation("spellcasting.attack", fmt.Sprintf("%d should be %d", sheetNumber(spellcasting["attack"]), expectedAttack)))
	}
	if sheetNumber(spellcasting["saveDC"]) != expectedDC {
		issues = append(issues, newViolation("spellcasting.saveDC", fmt.Sprintf("%d should be %d", sheetNumber(spellcasting["saveDC"]), expectedDC)))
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
	return violationMessages(DeliveredViolations(kind, sheet))
}

func CharacterSheetViolations(sheet map[string]any) []string {
	return violationMessages(characterViolations(sheet))
}

func StatBlockSheetViolations(sheet map[string]any) []string {
	return violationMessages(statBlockViolations(sheet))
}

func DeliveredViolations(kind plan.SheetKind, sheet map[string]any) []Violation {
	if kind == plan.KindNPC || kind == plan.KindEnemy {
		return statBlockViolations(sheet)
	}
	return characterViolations(sheet)
}

func statBlockViolations(sheet map[string]any) []Violation {
	mods, proficiency, issues := statBlockAbilityIssues(sheet)
	issues = append(issues, statBlockHitPointIssues(sheet)...)
	issues = append(issues, statBlockArmorIssues(sheet, mods)...)
	issues = append(issues, statBlockInitiativeIssues(sheet, mods, proficiency)...)
	issues = append(issues, statBlockActionIssues(sheet, mods, proficiency)...)
	return issues
}

func statBlockAbilityIssues(sheet map[string]any) (map[string]int, int, []Violation) {
	identity := sheetObject(sheet["identity"])
	challenge := sheetNumber(identity["challengeRating"])
	proficiency := sheetNumber(identity["proficiencyBonus"])
	expectedPB := 2 + (max(1, challenge)-1)/4
	var issues []Violation
	if proficiency != expectedPB {
		issues = append(issues, newViolation("identity.proficiencyBonus", fmt.Sprintf("%d should be %d", proficiency, expectedPB)))
	}
	abilities := sheetObject(sheet["abilities"])
	mods := map[string]int{}
	for _, ability := range characterAbilities {
		row := sheetObject(abilities[ability])
		score := sheetNumber(row["score"])
		mod := sheetNumber(row["mod"])
		if expected := abilityModifier(score); mod != expected {
			issues = append(issues, newViolation(fmt.Sprintf("abilities.%s.mod", ability), fmt.Sprintf("%d should be %d", mod, expected)))
		}
		mods[ability] = mod
	}
	saves := sheetObject(sheet["saves"])
	for _, ability := range characterAbilities {
		row := sheetObject(saves[ability])
		expected := mods[ability] + sheetNumber(row["prof"])*proficiency + sheetNumber(row["misc"])
		if sheetNumber(row["total"]) != expected {
			issues = append(issues, newViolation(fmt.Sprintf("saves.%s.total", ability), fmt.Sprintf("%d should be %d", sheetNumber(row["total"]), expected)))
		}
	}
	skills := sheetObject(sheet["skills"])
	for _, skill := range characterSkills {
		row := sheetObject(skills[skill])
		expected := mods[characterSheetSkillAbilities[skill]] + sheetNumber(row["rank"])*proficiency + sheetNumber(row["misc"])
		if sheetNumber(row["total"]) != expected {
			issues = append(issues, newViolation(fmt.Sprintf("skills.%s.total", skill), fmt.Sprintf("%d should be %d", sheetNumber(row["total"]), expected)))
		}
	}
	return mods, proficiency, issues
}

func statBlockHitPointIssues(sheet map[string]any) []Violation {
	hp := sheetObject(sheet["hitPoints"])
	maximum := sheetNumber(hp["conBonus"]) + (sheetNumber(hp["count"])*(sheetNumber(hp["size"])+1))/2
	var issues []Violation
	if sheetNumber(hp["maximum"]) != maximum {
		issues = append(issues, newViolation("hitPoints.maximum", fmt.Sprintf("%d should be %d", sheetNumber(hp["maximum"]), maximum)))
	}
	current := sheetNumber(hp["current"])
	if current <= 0 || current > maximum {
		issues = append(issues, newViolation("hitPoints.current", fmt.Sprintf("%d is outside 1-%d", current, maximum)))
	}
	return issues
}

func statBlockArmorIssues(sheet map[string]any, mods map[string]int) []Violation {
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
		return []Violation{newViolation("armor.armorClass", fmt.Sprintf("%d should be %d", sheetNumber(armor["armorClass"]), ac))}
	}
	return nil
}

func statBlockInitiativeIssues(sheet map[string]any, mods map[string]int, proficiency int) []Violation {
	initiative := sheetObject(sheet["initiative"])
	modifier := sheetNumber(initiative["modifier"])
	var issues []Violation
	if sheetNumber(initiative["score"]) != 10+modifier {
		issues = append(issues, newViolation("initiative.score", fmt.Sprintf("%d should be %d", sheetNumber(initiative["score"]), 10+modifier)))
	}
	dexterity := mods[characterAbilityDexterity]
	if statBlockMentionsInitiative(sheet) || modifier == dexterity || modifier == dexterity+proficiency {
		return issues
	}
	issues = append(issues, newViolation("initiative.modifier", fmt.Sprintf("%d should be %d or %d", modifier, dexterity, dexterity+proficiency)))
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

func statBlockActionIssues(sheet map[string]any, mods map[string]int, proficiency int) []Violation {
	var issues []Violation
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
		issues = append(issues, statBlockActionSaveIssues(name, row, abilityMod, proficiency)...)
		expectedDie := statBlockWeaponDamage(name, sheetText(row["damage"]), sheetText(row["notes"]))
		if !selected && expectedDie == "" {
			continue
		}
		expectedToHit := abilityMod + sheetNumber(row["proficient"])*proficiency + sheetNumber(row["misc"])
		if sheetNumber(row["toHit"]) != expectedToHit {
			issues = append(issues, newViolation(fmt.Sprintf("actions.%s.toHit", name), fmt.Sprintf("%d should be %d", sheetNumber(row["toHit"]), expectedToHit)))
		}
		damage := sheetText(row["damage"])
		bonus, die, ok := parseDamageText(damage)
		if !ok {
			continue
		}
		if selected && bonus != abilityMod {
			issues = append(issues, newViolation(fmt.Sprintf("actions.%s.damage", name), fmt.Sprintf("bonus %d should be %d", bonus, abilityMod)))
		}
		if expectedDie != "" && die != expectedDie {
			issues = append(issues, newViolation(fmt.Sprintf("actions.%s.damage", name), fmt.Sprintf("die %s should be %s", die, expectedDie)))
		}
	}
	return issues
}

var (
	statBlockNotesDCPattern = regexp.MustCompile(`(?i)\bDC\s*([0-9]+)\b`)
	statBlockEscapePattern  = regexp.MustCompile(`(?i)\bescape\s*\(?\s*$`)
)

func statBlockActionSaveIssues(name string, row map[string]any, abilityMod, proficiency int) []Violation {
	var issues []Violation
	saves := 0
	for _, ability := range characterAbilities {
		if sheetNumber(row["save"+characterUpperFirst(ability)]) != 0 {
			saves++
		}
	}
	if saves > 1 {
		issues = append(issues, newViolation(fmt.Sprintf("actions.%s.saveAbility", name), fmt.Sprintf("%d save abilities should be at most 1", saves)))
	}
	expectedDC := 0
	if saves == 1 {
		expectedDC = statBlockSaveDCBase + proficiency + abilityMod + sheetNumber(row["saveMisc"])
	}
	if sheetNumber(row["saveDC"]) != expectedDC {
		issues = append(issues, newViolation(fmt.Sprintf("actions.%s.saveDC", name), fmt.Sprintf("%d should be %d", sheetNumber(row["saveDC"]), expectedDC)))
	}
	for _, stated := range statBlockNotesSaveDCs(sheetText(row["notes"])) {
		if stated != expectedDC {
			issues = append(issues, newViolation(fmt.Sprintf("actions.%s.notes", name), fmt.Sprintf("DC %d in notes should be %d", stated, expectedDC)))
		}
	}
	return issues
}

func statBlockNotesSaveDCs(notes string) []int {
	var dcs []int
	for _, index := range statBlockNotesDCPattern.FindAllStringSubmatchIndex(notes, -1) {
		if statBlockEscapePattern.MatchString(notes[:index[0]]) {
			continue
		}
		var stated int
		_, _ = fmt.Sscanf(notes[index[2]:index[3]], "%d", &stated)
		dcs = append(dcs, stated)
	}
	return dcs
}

const statBlockSaveDCBase = 8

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
