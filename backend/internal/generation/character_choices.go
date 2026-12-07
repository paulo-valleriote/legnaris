package generation

import (
	"fmt"
	"strings"

	"legnaris/backend/internal/sheet/catalog"
)

func characterChoiceText(name string, class catalog.Class, species catalog.Species, background catalog.Background, subclass string, level int) string {
	switch name {
	case "Weapon Mastery":
		return characterWeaponMasteryChoice(class, level)
	case characterFeatMagicInitiate:
		list := characterUpperFirst(strings.TrimSpace(background.FeatOption))
		if list == "" {
			list = "chosen"
		}
		return fmt.Sprintf(
			"Pending C5/C6: choose two cantrips and one level 1 spell from the %s list, and choose Intelligence, Wisdom, or Charisma as the spellcasting ability.",
			list,
		)
	case "Spellcasting":
		return characterSpellcastingChoice(class, subclass, level)
	case "Pact Magic":
		return characterPactMagicChoice(class, level)
	case "Deft Explorer":
		return "Pending C5/C6: choose one skill proficiency for Expertise and two languages."
	}
	entry, ok := characterCoverage[name]
	if !ok || entry.Category != coverageChoice {
		return ""
	}
	return characterChoiceSentence(entry.Evidence)
}

func characterChoiceSentence(evidence string) string {
	text := strings.TrimSpace(evidence)
	text = strings.TrimSuffix(text, ".")
	text = strings.Replace(text, "player picks ", "pick ", 1)
	text = strings.Replace(text, "player chooses ", "choose ", 1)
	text = strings.Replace(text, "player may choose ", "you may choose ", 1)
	text = strings.Replace(text, " in C5/C6", "", 1)
	return "Pending C5/C6: " + text + "."
}

func characterSpellcastingChoice(class catalog.Class, subclass string, level int) string {
	classLevel, ok := classLevelFor(class, level)
	if !ok {
		return ""
	}
	var parts []string
	if classLevel.Cantrips > 0 {
		parts = append(parts, fmt.Sprintf("%d cantrips", classLevel.Cantrips))
	}
	if classLevel.PreparedSpells > 0 {
		parts = append(parts, fmt.Sprintf("%d prepared spells", classLevel.PreparedSpells))
	}
	if len(parts) == 0 {
		return ""
	}
	text := "Pending C5/C6: choose " + strings.Join(parts, " and ")
	if class.Name == characterClassNameWizard {
		text += fmt.Sprintf(
			"; the prepared spells come from the spellbook, which must contain %d spells at Wizard %d",
			characterSpellbookCount(class, subclass, level), level,
		)
	} else {
		text += " from the class list"
	}
	return text + "."
}

func characterPactMagicChoice(class catalog.Class, level int) string {
	classLevel, ok := classLevelFor(class, level)
	if !ok {
		return ""
	}
	var parts []string
	if classLevel.Cantrips > 0 {
		parts = append(parts, fmt.Sprintf("%d cantrips", classLevel.Cantrips))
	}
	if classLevel.PreparedSpells > 0 {
		parts = append(parts, fmt.Sprintf("%d prepared spells", classLevel.PreparedSpells))
	}
	if len(parts) == 0 {
		return ""
	}
	return "Pending C5/C6: choose " + strings.Join(parts, " and ") + " from the class list."
}

func characterSpellbookCount(class catalog.Class, subclass string, level int) int {
	if class.Name != characterClassNameWizard || level < 1 {
		return 0
	}
	count := 6 + 2*(level-1)
	if subclass == "Evoker" && level >= 3 {
		count += 2 + minInt(8, (level-1)/2)
	}
	return count
}

func characterWeaponMasteryCount(class catalog.Class, level int) int {
	switch class.Name {
	case characterClassNameFighter:
		switch {
		case level >= 16:
			return 6
		case level >= 10:
			return 5
		case level >= 4:
			return 4
		default:
			return 3
		}
	case characterClassNameBarbarian:
		switch {
		case level >= 10:
			return 4
		case level >= 4:
			return 3
		default:
			return 2
		}
	case characterClassNamePaladin, characterClassNameRanger, characterClassNameRogue:
		return 2
	default:
		return 0
	}
}

func characterWeaponMasteryRestriction(class catalog.Class) string {
	switch class.Name {
	case characterClassNameBarbarian:
		return "Simple or Martial Melee"
	case characterClassNameFighter:
		return "Simple or Martial"
	case characterClassNamePaladin, characterClassNameRanger, characterClassNameRogue:
		return characterKeyProficient
	default:
		return "eligible"
	}
}

func characterWeaponMasteryChoice(class catalog.Class, level int) string {
	count := characterWeaponMasteryCount(class, level)
	if count == 0 {
		return ""
	}
	return fmt.Sprintf(
		"Pending C5/C6: choose %d %s weapon types; only the chosen types can use their mastery properties.",
		count, characterWeaponMasteryRestriction(class),
	)
}

func characterWeaponMasteryEligible(class catalog.Class, weapon catalog.Weapon) bool {
	switch class.Name {
	case characterClassNameBarbarian:
		return weapon.Kind == "melee"
	case characterClassNameRogue:
		if weapon.Category == "simple" {
			return true
		}
		for _, property := range weapon.Properties {
			if property.ID == characterPropertyFinesse || property.ID == characterPropertyLight {
				return true
			}
		}
		return false
	default:
		return true
	}
}

const characterChoicesLimit = 20

func characterChoiceEntries(features []any, class catalog.Class, species catalog.Species, background catalog.Background, level int) []any {
	entries := make([]any, 0, len(features)+8)
	seen := map[string]bool{}
	add := func(name, source, text string) {
		if name == "" || text == "" || seen[name+"|"+source] {
			return
		}
		seen[name+"|"+source] = true
		entries = append(entries, map[string]any{characterKeyName: name, "source": source, "text": text})
	}
	for _, raw := range features {
		feature, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name, _ := feature[characterKeyName].(string)
		source, _ := feature["source"].(string)
		text, _ := feature["text"].(string)
		add(name, source, text)
	}
	if len(species.Sizes) > 1 {
		add("Size", species.Name, "Pending C5/C6: choose Medium or Small.")
	}
	add("Languages", "Character", "Pending C5/C6: choose two languages; every character knows Common.")
	if class.SkillChoices.Count > 0 {
		add("Class skills", class.Name, fmt.Sprintf(
			"Pending C5/C6: choose %d skills from the class list; the sheet uses the first legal picks.",
			class.SkillChoices.Count,
		))
	}
	if class.ToolProficiencies != "" && strings.Contains(strings.ToLower(class.ToolProficiencies), "choose") {
		add("Tools", class.Name, "Pending C5/C6: "+class.ToolProficiencies+".")
	}
	if background.ToolProficiency.Mode == "choice" {
		text := "choose " + background.ToolProficiency.Category
		if background.ToolProficiency.Count > 1 {
			text = fmt.Sprintf("choose %d %s", background.ToolProficiency.Count, background.ToolProficiency.Category)
		}
		add("Tools", background.Name, "Pending C5/C6: "+text+".")
	}
	if level >= 4 {
		add("Ability Score Improvement allocation", class.Name,
			"Pending C5/C6: the sheet applies +2 to the highest score; the player may allocate the increase differently.")
	}
	if len(entries) > characterChoicesLimit {
		entries = entries[:characterChoicesLimit]
	}
	return entries
}

func characterSize(species catalog.Species) string {
	names := make([]string, 0, len(species.Sizes))
	for _, size := range species.Sizes {
		names = append(names, characterUpperFirst(size))
	}
	if len(names) > 1 {
		return strings.Join(names, " or ") + " (pending)"
	}
	return strings.Join(names, " or ")
}

func characterLanguageText(class catalog.Class, level int) string {
	parts := []string{"Common + 2 chosen (pending)"}
	if class.Name == characterClassNameRogue {
		parts = append(parts, "Thieves' Cant + 1 chosen (pending)")
	}
	if class.Name == "Druid" {
		parts = append(parts, "Druidic")
	}
	if class.Name == characterClassNameRanger && level >= 2 {
		parts = append(parts, "2 chosen from Deft Explorer (pending)")
	}
	return strings.Join(parts, ", ")
}

func characterToolsText(class catalog.Class, background catalog.Background) string {
	parts := make([]string, 0, 2)
	seen := map[string]bool{}
	add := func(value string) {
		if value == "" || seen[value] {
			return
		}
		seen[value] = true
		parts = append(parts, value)
	}
	add(class.ToolProficiencies)
	tool := background.ToolProficiency
	if tool.Mode == "fixed" {
		add(tool.Name)
	}
	if tool.Mode == "choice" {
		add("choose " + tool.Category)
	}
	if len(parts) == 0 {
		return characterValueNone
	}
	return strings.Join(parts, "; ")
}

func characterTrainingText(class catalog.Class) string {
	armor := characterValueNone
	if len(class.ArmorTraining) > 0 {
		armor = strings.Join(class.ArmorTraining, ", ")
	}
	weapons := class.WeaponTrainingNote
	if weapons == "" {
		weapons = strings.Join(class.WeaponTraining, ", ")
	}
	if weapons == "" {
		weapons = characterValueNone
	}
	return "Armor " + armor + "; Weapons " + weapons
}

func characterPendingChoicesText(choices []any) string {
	lines := make([]string, 0, len(choices))
	for _, raw := range choices {
		choice, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name, _ := choice[characterKeyName].(string)
		source, _ := choice["source"].(string)
		text, _ := choice["text"].(string)
		if name == "" || text == "" {
			continue
		}
		if source != "" {
			lines = append(lines, fmt.Sprintf("%s [%s]: %s", name, source, text))
			continue
		}
		lines = append(lines, fmt.Sprintf("%s: %s", name, text))
	}
	return strings.Join(lines, "\n")
}
