package levelup

import (
	"slices"
	"strings"
	"unicode"

	"legnaris/backend/internal/sheet/catalog"
)

const abilityWisdom = "wisdom"

var abilityIDs = []string{"strength", "dexterity", "constitution", "intelligence", abilityWisdom, "charisma"}

var skillIDs = []string{
	"acrobatics", "animalHandling", "arcana", "athletics", "deception", "history", "insight",
	"intimidation", "investigation", "medicine", "nature", "perception", "performance",
	"persuasion", "religion", "sleightOfHand", "stealth", "survival",
}

var scholarSkills = []string{"arcana", "history", "investigation", "medicine", "nature", "religion"}

var featureOptions = map[string][]string{
	"Blessed Strikes":   {"Divine Strike", "Potent Spellcasting"},
	"Elemental Fury":    {"Potent Spellcasting", "Primal Strike"},
	"Hunter's Prey":     {"Colossus Slayer", "Horde Breaker"},
	"Defensive Tactics": {"Escape the Horde", "Multiattack Defense"},
}

func title(id string) string {
	var out strings.Builder
	for i, r := range id {
		switch {
		case i == 0:
			r = unicode.ToUpper(r)
		case unicode.IsUpper(r):
			out.WriteByte(' ')
		}
		out.WriteRune(r)
	}
	return out.String()
}

func named(ids []string) []Option {
	options := make([]Option, 0, len(ids))
	for _, id := range ids {
		options = append(options, Option{ID: id, Name: title(id)})
	}
	return options
}

func findClass(name string) (catalog.Class, bool) {
	for _, class := range catalog.MustLoad().Classes {
		if strings.EqualFold(class.Name, name) {
			return class, true
		}
	}
	return catalog.Class{}, false
}

func findSpecies(name string) (catalog.Species, bool) {
	for _, species := range catalog.MustLoadSpecies().Species {
		if strings.EqualFold(species.Name, name) {
			return species, true
		}
	}
	return catalog.Species{}, false
}

func spellNamed(name string) (catalog.Spell, bool) {
	for _, spell := range catalog.MustLoadSpells().Spells {
		if strings.EqualFold(spell.Name, name) {
			return spell, true
		}
	}
	return catalog.Spell{}, false
}

type spellFilter struct {
	lists       []string
	min, max    int
	school      string
	castingTime string
}

func (f spellFilter) matches(spell catalog.Spell) bool {
	return spell.Level >= f.min && spell.Level <= f.max &&
		(f.school == "" || spell.School == f.school) &&
		(f.castingTime == "" || spell.CastingTime == f.castingTime) &&
		slices.ContainsFunc(spell.Classes, func(entry catalog.SpellClass) bool {
			return slices.Contains(f.lists, entry.ID)
		})
}

func (f spellFilter) options() []Option {
	var options []Option
	for _, spell := range catalog.MustLoadSpells().Spells {
		if f.matches(spell) {
			options = append(options, Option{ID: spell.ID, Name: spell.Name})
		}
	}
	return options
}

func spellByID(id string) catalog.Spell {
	for _, spell := range catalog.MustLoadSpells().Spells {
		if spell.ID == id {
			return spell
		}
	}
	return catalog.Spell{}
}

func optionName(options []Option, id string) string {
	for _, option := range options {
		if option.ID == id {
			return option.Name
		}
	}
	return ""
}

func (b *builder) heldIn(list string) func(Option) bool {
	return func(option Option) bool { return b.sheet.has(list, option.Name) }
}

func (b *builder) hasFeature(name string) bool {
	return slices.ContainsFunc(b.class.Levels, func(row catalog.ClassLevel) bool {
		return row.Level <= b.plan.To && slices.Contains(row.Features, name)
	})
}
