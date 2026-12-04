package template

import (
	"fmt"
	"strconv"
	"strings"
)

func (t Template) CharacterGuidance(systems GameSystems) (string, error) {
	if t.ClassSubclass == nil {
		return "", fmt.Errorf("%w: missing class and subclass rule", ErrCharacterGuidanceInvalid)
	}
	if t.SaveProficiencies == nil {
		return "", fmt.Errorf("%w: missing save proficiency rule", ErrCharacterGuidanceInvalid)
	}
	if t.ProficiencyBonus == nil {
		return "", fmt.Errorf("%w: missing proficiency bonus rule", ErrCharacterGuidanceInvalid)
	}
	level := generatedLeafAt(t.Fields, t.ClassSubclass.Level)
	if level == nil || level.Max == nil {
		return "", fmt.Errorf("%w: missing level bound", ErrCharacterGuidanceInvalid)
	}
	system, ok := systems.Fetch(t.GameSystemID)
	if !ok {
		return "", fmt.Errorf("%w: game system %q", ErrCharacterGuidanceInvalid, t.GameSystemID)
	}
	table, err := classSaveTable(system)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrCharacterGuidanceInvalid, err)
	}
	saveCount := t.SaveProficiencies.Required
	if saveCount < 1 || saveCount > len(t.SaveProficiencies.Paths) {
		return "", fmt.Errorf("%w: save proficiency count %d", ErrCharacterGuidanceInvalid, saveCount)
	}
	bands := proficiencyBands(t.ProficiencyBonus.Base, t.ProficiencyBonus.Step, int(*level.Max))
	if len(bands) == 0 {
		return "", fmt.Errorf("%w: no proficiency bands", ErrCharacterGuidanceInvalid)
	}
	subclassLevel := t.ClassSubclass.SubclassLevel
	return fmt.Sprintf(`The subject is a player character with one class.
Choose the class, species and background from the SRD when the concept fits them.
An out-of-SRD concept uses the closest SRD option instead.
A multiclass concept becomes its dominant class.
Name the character with an original name.
A character with no stated numeric level is always level 1 with 0 experience points; experience, mastery, a title, subclass name or flavor never raises the level.
Below level %d, leave %s empty; at level %d or higher, use the subclass that belongs to the chosen class.
Set exactly %s save proficiencies to 1, the class's saving throws, and the other %s to 0: %s.
Set %s from the level: %s.
Set the hit point base to the Hit Die size and the hit points per level to half the die size plus one.
Write feature text as a short paraphrase of at most about 300 runes.
Keep the sheet compact: fill only the records the concept needs and keep the text short.`,
		subclassLevel, strings.Join(t.ClassSubclass.Subclass, "."), subclassLevel,
		countWord(saveCount), countWord(len(t.SaveProficiencies.Paths)-saveCount), table,
		strings.Join(t.ProficiencyBonus.Path, "."), strings.Join(bands, ", "),
	), nil
}

func classSaveTable(system GameSystem) (string, error) {
	if len(system.AllowedNames.Classes) == 0 {
		return "", fmt.Errorf("game system %q has no classes", system.ID)
	}
	parts := make([]string, 0, len(system.AllowedNames.Classes))
	for _, class := range system.AllowedNames.Classes {
		pair, ok := system.ClassSaves[class]
		if !ok || len(pair) != 2 {
			return "", fmt.Errorf("class %q has no pair of saving throws", class)
		}
		parts = append(parts, class+" "+abilityLabel(pair[0])+" and "+abilityLabel(pair[1]))
	}
	return strings.Join(parts, "; "), nil
}

func abilityLabel(key string) string {
	for _, ability := range abilities {
		if ability.key == key {
			return ability.label
		}
	}
	return key
}

func countWord(n int) string {
	words := []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"}
	if n >= 0 && n < len(words) {
		return words[n]
	}
	return strconv.Itoa(n)
}

func proficiencyBands(base, step, maxLevel int) []string {
	if base < 1 || step < 1 || maxLevel < 1 {
		return nil
	}
	bands := make([]string, 0, maxLevel)
	for start := 1; start <= maxLevel; {
		bonus := base + (start-1)/step
		end := start
		for end < maxLevel && base+end/step == bonus {
			end++
		}
		if start == end {
			bands = append(bands, fmt.Sprintf("%d at level %d", bonus, start))
		} else if len(bands) == 0 {
			bands = append(bands, fmt.Sprintf("%d at levels %d-%d", bonus, start, end))
		} else {
			bands = append(bands, fmt.Sprintf("%d at %d-%d", bonus, start, end))
		}
		start = end + 1
	}
	return bands
}
