package levelup

import (
	"slices"

	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/shared/maputils"
)

const (
	classWizard      = "wizard"
	subclassEvoker   = "wizard_evoker"
	subclassDraconic = "sorcerer_draconic_sorcery"
	spellbookGrowth  = 2
)

var secretLists = []string{"bard", "cleric", "druid", "wizard"}

func (b *builder) pickSpells(id string, count, prepared int, options []Option) {
	for _, pick := range b.choose(id, count, false, options, b.heldIn(listSpells)) {
		b.spell(spellByID(pick), prepared)
	}
}

func (b *builder) classSpells() {
	own := []string{b.class.ID}
	maximum := b.class.MaxSpellLevel(b.plan.To)
	b.pickSpells("cantrips", b.row.Cantrips-b.before.Cantrips, 1, spellFilter{lists: own}.options())

	gained := b.row.PreparedSpells - b.before.PreparedSpells
	leveled := spellFilter{lists: own, min: 1, max: maximum}
	if b.class.ID == classWizard {
		b.pickSpells("spellbook", spellbookGrowth, 0, leveled.options())
		b.savant(maximum)
		b.prepare("prepared_spells", gained, leveled)
		return
	}
	if b.class.ID == "bard" && b.plan.To >= 10 {
		leveled.lists = secretLists
	}
	b.pickSpells("prepared_spells", gained, 1, leveled.options())
	b.arcanum()
}

func (b *builder) savant(maximum int) {
	filter := spellFilter{lists: []string{classWizard}, min: 1, max: maximum, school: "evocation"}
	switch {
	case b.subclass.ID != subclassEvoker:
	case b.plan.To == subclassLevel:
		b.pickSpells("evocation_savant", 2, 0, filter.options())
	case b.plan.To > subclassLevel && maximum > b.class.MaxSpellLevel(b.plan.From):
		b.pickSpells("evocation_savant", 1, 0, filter.options())
	}
}

func (b *builder) bookOptions(filter spellFilter) []Option {
	return slices.DeleteFunc(filter.options(), func(option Option) bool {
		return !b.sheet.has(listSpells, option.Name)
	})
}

func (b *builder) prepare(id string, count int, filter spellFilter) {
	prepared := func(option Option) bool {
		value, _ := maputils.ToFloat64(b.sheet.records[listSpells][normalize(option.Name)].fields["prepared"])
		return value != 0
	}
	for _, pick := range b.choose(id, count, false, b.bookOptions(filter), prepared) {
		b.spell(spellByID(pick), 1)
	}
}

func (b *builder) mastered(id, feature, castingTime string, level, count int) {
	filter := spellFilter{lists: []string{classWizard}, min: level, max: level, castingTime: castingTime}
	held := func(option Option) bool { return b.sheet.has(listFeatures, feature+": "+option.Name) }
	for _, pick := range b.choose(id, count, false, b.bookOptions(filter), held) {
		spell := spellByID(pick)
		b.feature(feature+": "+spell.Name, b.class.Name)
		b.spell(spell, 1)
	}
}

func (b *builder) discoveries() {
	filter := spellFilter{lists: []string{"cleric", "druid", "wizard"}, max: b.class.MaxSpellLevel(b.plan.To)}
	b.pickSpells("magical_discoveries", 2, 1, filter.options())
}

var arcanumLevels = map[int]int{11: 6, 13: 7, 15: 8, 17: 9}

func (b *builder) arcanum() {
	level, ok := arcanumLevels[b.plan.To]
	if b.class.ID != "warlock" || !ok {
		return
	}
	filter := spellFilter{lists: []string{b.class.ID}, min: level, max: level}
	b.pickSpells("mystic_arcanum", 1, 1, filter.options())
}

func (b *builder) invocationAllowed(invocation catalog.Invocation, picked map[string]bool) bool {
	if invocation.MinimumLevel > b.plan.To {
		return false
	}
	owned := func(id string) bool {
		return picked[id] || slices.ContainsFunc(catalog.MustLoadInvocations().Invocations, func(other catalog.Invocation) bool {
			return other.ID == id && b.sheet.has(listFeatures, other.Name)
		})
	}
	for _, prerequisite := range invocation.Prerequisites {
		switch prerequisite.Type {
		case "pact":
			if !owned("pact_of_the_" + prerequisite.Value) {
				return false
			}
		case "invocation":
			if !owned(prerequisite.Value) {
				return false
			}
		default:
			if !b.hasCantrip(prerequisite.Type) {
				return false
			}
		}
	}
	return true
}

func (b *builder) hasCantrip(prerequisite string) bool {
	for _, spell := range catalog.MustLoadSpells().Spells {
		cantrip := spellFilter{lists: []string{b.class.ID}}.matches(spell)
		if !cantrip || !slices.Contains(spell.Tags, "damage") || !b.sheet.has(listSpells, spell.Name) {
			continue
		}
		switch prerequisite {
		case "cantrip_damage":
			return true
		case "cantrip_damage_range":
			if spell.Range.Type == "feet" && spell.Range.Distance >= 10 {
				return true
			}
		case "cantrip_attack":
			if spell.AttackRoll {
				return true
			}
		}
	}
	return false
}

func (b *builder) invocations() {
	const limit = "eldritch_invocations"
	picked := map[string]bool{}
	for _, id := range b.picks[limit] {
		picked[id] = true
	}
	var options []Option
	repeatable := map[string]bool{}
	for _, invocation := range catalog.MustLoadInvocations().Invocations {
		if b.invocationAllowed(invocation, picked) {
			options = append(options, Option{ID: invocation.ID, Name: invocation.Name})
			repeatable[invocation.ID] = invocation.Repeatable
		}
	}
	held := func(option Option) bool { return !repeatable[option.ID] && b.sheet.has(listFeatures, option.Name) }
	count := b.row.Limits[limit] - b.before.Limits[limit]
	for _, id := range b.choose(limit, count, false, options, held) {
		b.featureAgain(optionName(options, id), b.class.Name)
	}
}
