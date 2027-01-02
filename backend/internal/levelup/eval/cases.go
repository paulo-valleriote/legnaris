package eval

import (
	"context"
	"errors"
	"fmt"
	"os"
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
)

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
	values := map[string]any{
		"identity.class": c.Class, "identity.level": c.Level, "identity.species": "Human",
		"combat.hp.base": 8, "combat.hp.perLevel": 5,
	}
	for _, ability := range []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"} {
		values["abilities."+ability+".score"] = 14
	}
	if c.Level >= 3 {
		for _, subclass := range catalog.MustLoadSubclasses().Subclasses {
			if strings.EqualFold(subclass.ClassID, c.Class) {
				values["identity.subclass"] = subclass.Name
				if len(subclass.SpellOptions) > 0 {
					values["features.list.land.name"] = subclass.SpellOptions[0]
				}
				break
			}
		}
	}
	for _, skill := range []string{"arcana", "perception", "stealth"} {
		values["skills."+skill+".rank"] = 1
	}
	if strings.EqualFold(c.Class, "Wizard") {
		for key, name := range map[string]string{"a": "Magic Missile", "b": "Burning Hands", "c": "Invisibility", "d": "Web",
			"e": "Fireball", "f": "Fly", "g": "Lightning Bolt"} {
			values["spells.list."+key+".name"] = name
		}
	}
	data := sheettest.SeedTemplateData(tmpl.Fields)
	for path, value := range values {
		if err := maputils.Set(data, strings.Split(path, "."), value); err != nil {
			return nil, err
		}
	}
	return &sheet.Sheet{ID: SheetID, OwnerID: OwnerID, TemplateID: levelup.TemplateID, Data: data, Version: 1}, nil
}
