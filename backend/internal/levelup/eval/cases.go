package eval

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/sheettest"
	"legnaris/backend/internal/sheet/template"
	sharedjson "legnaris/backend/shared/json"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"
)

const (
	SheetID = "01900000-0000-7000-8000-000000000001"
	OwnerID = "01900000-0000-7000-8000-000000000002"

	landRecordID = "r00000000000000000000000000000001"
)

var caseAbilities = []struct {
	id, spellKey string
}{
	{"strength", "abilityStrength"},
	{"dexterity", "abilityDexterity"},
	{"constitution", "abilityConstitution"},
	{"intelligence", "abilityIntelligence"},
	{"wisdom", "abilityWisdom"},
	{"charisma", "abilityCharisma"},
}

type Case struct {
	ID      string `json:"id"`
	Class   string `json:"class"`
	Level   int    `json:"level"`
	Locale  string `json:"locale"`
	Request string `json:"request"`
}

func LoadCases(path string) ([]Case, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cases []Case
	if err := sharedjson.DecodeBytesStrict(raw, &cases); err != nil {
		return nil, fmt.Errorf("read cases: %w", err)
	}
	if len(cases) == 0 {
		return nil, errors.New("no cases")
	}
	return cases, nil
}

func NewSheets(registry *template.Registry, stored *sheet.Sheet, log logger.StructuredLogger) sheet.Service {
	return sheet.NewService(memorySheet{stored: stored}, nil, registry, log, events.NoOp{})
}

type memorySheet struct {
	sheet.Repository
	stored *sheet.Sheet
}

func (m memorySheet) FetchByID(context.Context, string) (*sheet.Sheet, error) {
	return m.stored, nil
}

func BuildSheet(registry *template.Registry, c Case) (*sheet.Sheet, error) {
	tmpl, ok := registry.FetchByID(levelup.TemplateID)
	if !ok {
		return nil, errors.New("no level-up template")
	}
	dag, ok := registry.DAG(levelup.TemplateID)
	if !ok {
		return nil, errors.New("no level-up template DAG")
	}
	class, hasClass := findCaseClass(c.Class)
	data, err := seedSheet(tmpl, dag)
	if err != nil {
		return nil, err
	}
	data, err = applyValues(dag, data, caseValues(c, class, hasClass))
	if err != nil {
		return nil, err
	}
	if err := finishCaseSheet(data, class, hasClass); err != nil {
		return nil, err
	}
	return &sheet.Sheet{ID: SheetID, OwnerID: OwnerID, TemplateID: levelup.TemplateID, Data: data, Version: 1}, nil
}

func findCaseClass(name string) (catalog.Class, bool) {
	for _, class := range catalog.MustLoad().Classes {
		if strings.EqualFold(class.Name, name) {
			return class, true
		}
	}
	return catalog.Class{}, false
}

func findCaseSubclass(classID string, level int) (catalog.Subclass, bool) {
	if level < 3 {
		return catalog.Subclass{}, false
	}
	for _, subclass := range catalog.MustLoadSubclasses().Subclasses {
		if strings.EqualFold(subclass.ClassID, classID) {
			return subclass, true
		}
	}
	return catalog.Subclass{}, false
}

func caseValues(c Case, class catalog.Class, hasClass bool) map[string]any {
	values := map[string]any{
		"identity.class": c.Class, "identity.level": c.Level, "identity.species": "Human",
	}
	for _, ability := range caseAbilities {
		values["abilities."+ability.id+".score"] = 14
	}
	if hasClass {
		applyClassValues(values, class, c.Level)
	}
	if subclass, ok := findCaseSubclass(c.Class, c.Level); ok {
		values["identity.subclass"] = subclass.Name
		if len(subclass.SpellOptions) > 0 {
			values["features.list."+landRecordID+".name"] = subclass.SpellOptions[0]
		}
		if hasClass {
			applySubclassValues(values, subclass, c.Level)
		}
	}
	for _, skill := range []string{"arcana", "perception", "stealth"} {
		values["skills."+skill+".rank"] = 1
	}
	if strings.EqualFold(c.Class, "Wizard") {
		for i, name := range []string{"Magic Missile", "Burning Hands", "Invisibility", "Web", "Fireball", "Fly", "Lightning Bolt"} {
			values[fmt.Sprintf("spells.list.r%032x.name", i+1)] = name
		}
	}
	return values
}

func applyClassValues(values map[string]any, class catalog.Class, level int) {
	values["hitDice.primary.size"] = class.HitDie
	values["combat.hp.base"] = class.HitDie
	values["combat.hp.perLevel"] = class.HitDie/2 + 1
	for _, ability := range caseAbilities {
		prof := 0
		if slices.Contains(class.Saves, ability.id) {
			prof = 1
		}
		values["saves."+ability.id+".prof"] = prof
		flag := 0
		if ability.id == class.SpellcastingAbility {
			flag = 1
		}
		values["spellcasting."+ability.spellKey] = flag
	}
	row, _ := class.AtLevel(level)
	values["spellcasting.preparedLimit"] = row.PreparedSpells
	values["spellcasting.pact.count"] = row.PactSlots
	values["spellcasting.pact.level"] = row.SlotLevel
	for slot := 1; slot <= 9; slot++ {
		values[fmt.Sprintf("spellcasting.slot%d.total", slot)] = row.SpellSlots[strconv.Itoa(slot)]
	}
	applyArmorValues(values, class, level)
}

func applySubclassValues(values map[string]any, subclass catalog.Subclass, level int) {
	if subclass.Name != "Draconic Sorcery" {
		return
	}
	values["combat.hp.misc"] = level
	values["armor.misc"] = 2
}

func applyArmorValues(values map[string]any, class catalog.Class, level int) {
	choiceNone, choiceBarbarian, choiceMonk := 1, 0, 0
	switch class.ID {
	case "barbarian":
		choiceNone, choiceBarbarian = 0, 1
	case "monk":
		choiceNone, choiceMonk = 0, 1
	}
	values["armor.choiceNone"] = choiceNone
	values["armor.choiceLight"] = 0
	values["armor.choiceMedium"] = 0
	values["armor.choiceHeavy"] = 0
	values["armor.choiceBarbarian"] = choiceBarbarian
	values["armor.choiceMonk"] = choiceMonk
	values["armor.base"] = 0
	values["armor.shield"] = 0
	values["armor.misc"] = 0
	bonus := catalog.SpeedBonus(class.ID, catalog.WornArmor{
		Unarmored: choiceNone != 0 || choiceMonk != 0,
	}, level)
	values["combat.speed.base"] = 30 + bonus
}

func finishCaseSheet(data map[string]any, class catalog.Class, hasClass bool) error {
	if err := setFullHitPoints(data); err != nil {
		return err
	}
	if !hasClass || class.SpellcastingAbility != "" {
		return nil
	}
	for _, key := range []string{"abilityMod", "attack", "saveDC", "preparedLimit"} {
		if err := maputils.Set(data, []string{"spellcasting", key}, 0.0); err != nil {
			return err
		}
	}
	return nil
}

func setFullHitPoints(data map[string]any) error {
	maximum, ok := maputils.Get(data, []string{"combat", "hp", "max"})
	if !ok {
		return nil
	}
	value, ok := maputils.ToFloat64(maximum)
	if !ok || value <= 0 {
		return nil
	}
	return maputils.Set(data, []string{"combat", "hp", "current"}, value)
}

func seedSheet(tmpl *template.Template, dag *template.DAG) (map[string]any, error) {
	data := sheettest.SeedTemplateData(tmpl.Fields)
	flat, err := maputils.FlattenPathKeys(data)
	if err != nil {
		return nil, err
	}
	for key, value := range flat {
		if _, ok := value.(map[string]any); ok {
			delete(flat, key)
		}
	}
	derived, err := dag.Recalculate(map[string]any{}, flat)
	if err != nil {
		return nil, err
	}
	if err := maputils.ApplyUpdates(data, derived); err != nil {
		return nil, err
	}
	return data, nil
}

func applyValues(dag *template.DAG, seed map[string]any, values map[string]any) (map[string]any, error) {
	flat, err := maputils.FlattenPathKeys(values)
	if err != nil {
		return nil, err
	}
	flat = dag.DropDerivedRecordValues(flat)
	static, records, err := dag.SplitRecordUpdates(flat)
	if err != nil {
		return nil, err
	}
	updates := editableStatic(dag, static)
	if err := dag.ValidateNumberRanges(updates); err != nil {
		return nil, err
	}
	if err := dag.ValidateRecordNumberRanges(records); err != nil {
		return nil, err
	}
	calculation, err := dag.NormalizeAndRecalculateWithRecords(seed, updates, records)
	if err != nil {
		return nil, err
	}
	return calculation.Merged, nil
}

func editableStatic(dag *template.DAG, static map[string]any) map[string]any {
	kept := make(map[string]any, len(static))
	for key, value := range static {
		if node, ok := dag.GetNode(key); ok && !node.IsEditable {
			continue
		}
		kept[key] = value
	}
	return kept
}
