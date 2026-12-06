package catalog

import (
	"fmt"

	sharedjson "legnaris/backend/shared/json"
)

type SpellData struct {
	Version string  `json:"version"`
	Source  string  `json:"source"`
	License string  `json:"license"`
	Spells  []Spell `json:"spells"`
}

type Spell struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Level         int          `json:"level"`
	School        string       `json:"school"`
	Classes       []SpellClass `json:"classes"`
	CastingTime   string       `json:"casting_time"`
	Range         SpellRange   `json:"range"`
	Components    []string     `json:"components"`
	Duration      string       `json:"duration"`
	Concentration bool         `json:"concentration"`
	Ritual        bool         `json:"ritual"`
}

type SpellClass struct {
	ID    string `json:"id"`
	Level int    `json:"level"`
}

type SpellRange struct {
	Type     string `json:"type"`
	Distance int    `json:"distance,omitempty"`
}

var spellSchoolIDs = map[string]bool{
	"abjuration": true, "conjuration": true, "divination": true, "enchantment": true,
	"evocation": true, "illusion": true, "necromancy": true, "transmutation": true,
}

var spellCastingTimeIDs = map[string]bool{
	"action": true, "bonus_action": true, "reaction": true,
	"minute_1": true, "minute_10": true, "hour_1": true,
	"hour_8": true, "hour_12": true, "hour_24": true, valueSpecial: true,
}

var spellRangeTypes = map[string]bool{
	"self": true, "touch": true, "feet": true, "miles": true,
	"sight": true, "unlimited": true, valueSpecial: true,
}

var spellDurationIDs = map[string]bool{
	"instantaneous": true, "round_1": true, "minute_1": true, "minute_10": true,
	"hour_1": true, "hour_8": true, "hour_12": true, "hour_24": true, "days_10": true,
	"until_dispelled": true, valueSpecial: true,
}

var spellComponentIDs = map[string]bool{"V": true, "S": true, "M": true}

func LoadSpells() (*SpellData, error) {
	classes, err := Load()
	if err != nil {
		return nil, err
	}
	classIDs := make(map[string]bool, len(classes.Classes))
	for _, class := range classes.Classes {
		classIDs[class.ID] = true
	}
	raw, err := dataFS.ReadFile("data/" + Version + "/spells.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog spells: %w", err)
	}
	var data SpellData
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog spells: %w", err)
	}
	if err := data.validate(classIDs); err != nil {
		return nil, err
	}
	return &data, nil
}

func MustLoadSpells() *SpellData {
	data, err := LoadSpells()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *SpellData) SpellNames() []string {
	names := make([]string, 0, len(data.Spells))
	for _, spell := range data.Spells {
		names = append(names, spell.Name)
	}
	return names
}

func (data *SpellData) SpellByID(id string) (Spell, bool) {
	for _, spell := range data.Spells {
		if spell.ID == id {
			return spell, true
		}
	}
	return Spell{}, false
}

func (data *SpellData) validate(classIDs map[string]bool) error {
	if err := validateCatalogHeader("spell", data.Version, data.Source, data.License, len(data.Spells), 84); err != nil {
		return err
	}
	entries := make([]catalogEntry, 0, len(data.Spells))
	for _, spell := range data.Spells {
		entries = append(entries, catalogEntry{ID: spell.ID, Name: spell.Name})
	}
	if _, err := validateCatalogIdentities("spell", entries); err != nil {
		return err
	}
	for _, spell := range data.Spells {
		if err := validateSpell(spell, classIDs); err != nil {
			return fmt.Errorf("spell %q: %w", spell.ID, err)
		}
	}
	return nil
}

func validateSpell(spell Spell, classIDs map[string]bool) error {
	if err := validateSpellClasses(spell, classIDs); err != nil {
		return err
	}
	return validateSpellShape(spell)
}

func validateSpellClasses(spell Spell, classIDs map[string]bool) error {
	if spell.Level < 0 || spell.Level > 9 {
		return fmt.Errorf("invalid level %d", spell.Level)
	}
	if !spellSchoolIDs[spell.School] {
		return fmt.Errorf("invalid school %q", spell.School)
	}
	if len(spell.Classes) == 0 {
		return fmt.Errorf("spell has no class")
	}
	classSeen := make(map[string]bool, len(spell.Classes))
	for _, class := range spell.Classes {
		if !classIDs[class.ID] || classSeen[class.ID] {
			return fmt.Errorf("invalid class %q", class.ID)
		}
		if class.Level < 0 || class.Level > 9 {
			return fmt.Errorf("invalid class level %d", class.Level)
		}
		classSeen[class.ID] = true
	}
	return nil
}

func validateSpellShape(spell Spell) error {
	if !spellCastingTimeIDs[spell.CastingTime] {
		return fmt.Errorf("invalid casting time %q", spell.CastingTime)
	}
	if err := validateSpellRange(spell.Range); err != nil {
		return err
	}
	if err := validateSpellComponents(spell.Components); err != nil {
		return err
	}
	if !spellDurationIDs[spell.Duration] {
		return fmt.Errorf("invalid duration %q", spell.Duration)
	}
	if spell.Level == 0 && spell.Ritual {
		return fmt.Errorf("a cantrip cannot be a ritual")
	}
	return nil
}

func validateSpellRange(spellRange SpellRange) error {
	if !spellRangeTypes[spellRange.Type] {
		return fmt.Errorf("invalid range type %q", spellRange.Type)
	}
	if spellRange.Type == "feet" || spellRange.Type == "miles" {
		if spellRange.Distance <= 0 {
			return fmt.Errorf("range %q has no distance", spellRange.Type)
		}
		return nil
	}
	if spellRange.Distance != 0 {
		return fmt.Errorf("range %q has a distance", spellRange.Type)
	}
	return nil
}

func validateSpellComponents(components []string) error {
	if len(components) == 0 {
		return fmt.Errorf("spell has no components")
	}
	seen := make(map[string]bool, len(components))
	for _, component := range components {
		if !spellComponentIDs[component] || seen[component] {
			return fmt.Errorf("invalid component %q", component)
		}
		seen[component] = true
	}
	return nil
}
