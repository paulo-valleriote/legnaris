package levelup

import (
	"math"
	"slices"
	"strconv"

	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/shared/maputils"
)

const (
	masteryPrefix = "Weapon Mastery: "
	maxResource   = 50
)

func (b *builder) weaponMastery() {
	const limit = "weapon_mastery"
	var options []Option
	for _, weapon := range catalog.MustLoadEquipment().Weapons {
		if b.class.ID == "barbarian" && weapon.Kind != "melee" {
			continue
		}
		options = append(options, Option{ID: weapon.ID, Name: weapon.Name})
	}
	held := func(option Option) bool { return b.sheet.has(listFeatures, masteryPrefix+option.Name) }
	count := b.row.Limits[limit] - b.before.Limits[limit]
	for _, id := range b.choose(limit, count, false, options, held) {
		b.feature(masteryPrefix+optionName(options, id), b.class.Name)
	}
}

func (b *builder) numbers(scoresBefore map[string]int) {
	b.capstone()
	b.spellSlots()
	b.hitPoints()
	b.draconicArmor(scoresBefore)
	b.speed()
	b.saves()
	b.resources(scoresBefore)
	b.scaling()
}

func (b *builder) scaling() {
	for _, key := range sortedKeys(b.row.Scaling) {
		if value := b.row.Scaling[key]; value != b.before.Scaling[key] {
			b.plan.Gains = append(b.plan.Gains, Gain{Kind: "scaling", Name: key, Value: value})
		}
	}
}

func (b *builder) tableValue(kind string, from, to int, path ...string) {
	if from != to {
		b.gain(kind, "", from, to)
		b.set(to, path...)
	}
}

func (b *builder) spellSlots() {
	for level := 1; level <= 9; level++ {
		slot := strconv.Itoa(level)
		b.tableValue("spell_slots_"+slot, b.before.SpellSlots[slot], b.row.SpellSlots[slot],
			"spellcasting", "slot"+slot, "total")
	}
	b.tableValue("pact_slots", b.before.PactSlots, b.row.PactSlots, "spellcasting", "pact", "count")
	b.tableValue("pact_slot_level", b.before.SlotLevel, b.row.SlotLevel, "spellcasting", "pact", "level")
	b.tableValue("prepared_limit", b.before.PreparedSpells, b.row.PreparedSpells, "spellcasting", "preparedLimit")
}

func (b *builder) hitPoints() {
	switch {
	case b.sheet.number("combat", "hp", "perLevel") > 0:
	case b.plan.From == 1:
		b.set(b.class.HitDie/2+1, "combat", "hp", "perLevel")
	default:
		b.plan.Unsupported = append(b.plan.Unsupported, "hit_points")
		return
	}
	bonus := 0
	if b.species.ID == "dwarf" {
		bonus++
	}
	if b.subclass.ID == subclassDraconic {
		if b.plan.To == subclassLevel {
			bonus += subclassLevel
		} else if b.plan.To > subclassLevel {
			bonus++
		}
	}
	if bonus > 0 {
		b.set(b.sheet.integer("combat", "hp", "misc")+bonus, "combat", "hp", "misc")
	}
}

func (b *builder) draconicArmor(scoresBefore map[string]int) {
	if b.subclass.ID != subclassDraconic || b.plan.To < subclassLevel || b.sheet.number("armor", "choiceNone") == 0 {
		return
	}
	bonus := modifier(b.sheet.scores["charisma"])
	if b.plan.To > subclassLevel {
		bonus -= modifier(scoresBefore["charisma"])
	}
	misc := b.sheet.integer("armor", "misc")
	b.tableValue("armor_class", misc, misc+bonus, "armor", "misc")
}

func modifier(score int) int {
	return int(math.Floor(float64(score-10) / 2))
}

func (b *builder) speed() {
	armor := catalog.WornArmor{
		Unarmored: b.sheet.number("armor", "choiceNone") != 0 || b.sheet.number("armor", "choiceMonk") != 0,
		Heavy:     b.sheet.number("armor", "choiceHeavy") != 0,
		Shield:    b.sheet.number("armor", "shield") != 0,
	}
	bonus := catalog.SpeedBonus(b.class.ID, armor, b.plan.To) - catalog.SpeedBonus(b.class.ID, armor, b.plan.From)
	if b.class.ID == "ranger" && b.plan.To == 6 && !armor.Heavy {
		bonus = 10
	}
	if bonus != 0 {
		base := b.sheet.integer("combat", "speed", "base")
		b.tableValue("speed", base, base+bonus, "combat", "speed", "base")
	}
}

func (b *builder) saves() {
	var proficient []string
	switch {
	case slices.Contains(b.row.Features, "Disciplined Survivor"):
		proficient = abilityIDs
	case slices.Contains(b.row.Features, "Slippery Mind"):
		proficient = []string{abilityWisdom, "charisma"}
	}
	for _, ability := range proficient {
		b.set(1, "saves", ability, "prof")
	}
	if slices.Contains(b.row.Features, "Jack of All Trades") {
		b.set(1, "identity", "jackOfAllTrades")
	}
}

var capstones = map[string][]string{
	"Primal Champion": {"strength", "constitution"},
	"Body and Mind":   {"dexterity", abilityWisdom},
}

func (b *builder) capstone() {
	const bonus, maximum = 4, 25
	for _, feature := range b.row.Features {
		for _, ability := range capstones[feature] {
			score := b.sheet.scores[ability]
			b.sheet.scores[ability] = max(score, min(maximum, score+bonus))
			b.tableValue("ability_"+ability, score, b.sheet.scores[ability], "abilities", ability, "score")
		}
	}
}

func (b *builder) resources(scoresBefore map[string]int) {
	before := map[string]int{}
	for _, resource := range catalog.CharacterResources(b.class, b.species, scoresBefore, b.plan.From) {
		before[resource.Name] = resource.Max
	}
	for _, resource := range catalog.CharacterResources(b.class, b.species, b.sheet.scores, b.plan.To) {
		old, had := before[resource.Name]
		if had && old == resource.Max {
			continue
		}
		existing, onSheet := b.sheet.records[listResources][normalize(resource.Name)]
		switch {
		case resource.Max > maxResource:
			b.plan.Manual = append(b.plan.Manual, resource.Name)
		case had && !onSheet:
			b.plan.Manual = append(b.plan.Manual, resource.Name)
		case onSheet && raisedByPlayer(existing.fields["max"], old):
			b.plan.Manual = append(b.plan.Manual, resource.Name)
		case onSheet:
			b.gain("resource", resource.Name, old, resource.Max)
			b.update(listResources, existing, "max", resource.Max)
		default:
			b.gain("resource", resource.Name, 0, resource.Max)
			b.addRecord(listResources, resource.Name, map[string]any{
				"max": resource.Max, "used": 0,
				"rechargeShort": flag(resource.Short), "rechargeLong": flag(!resource.Short && resource.Long),
				"rechargeNone": flag(!resource.Short && !resource.Long),
			})
		}
	}
}

func raisedByPlayer(current any, table int) bool {
	value, ok := maputils.ToFloat64(current)
	return ok && value > float64(table)
}
