package levelup

import (
	"fmt"
	"slices"
	"strings"

	"legnaris/backend/internal/sheet/catalog"
)

const (
	subclassLevel  = 3
	featureAbility = "Ability Score Improvement"
	featureBoon    = "Epic Boon"
	categoryStyle  = "fighting_style"
)

func (b *builder) chooseSubclass() {
	name := b.sheet.text("identity", "subclass")
	var own []catalog.Subclass
	var options []Option
	for _, subclass := range catalog.MustLoadSubclasses().Subclasses {
		if subclass.ClassID != b.class.ID {
			continue
		}
		if strings.EqualFold(subclass.Name, name) {
			b.subclass = subclass
			return
		}
		own = append(own, subclass)
		options = append(options, Option{ID: subclass.ID, Name: subclass.Name})
	}
	if name != "" || b.plan.To > subclassLevel {
		b.plan.Unsupported = append(b.plan.Unsupported, "subclass")
		return
	}
	if b.plan.To != subclassLevel {
		return
	}
	for _, id := range b.choose("subclass", 1, false, options, nil) {
		b.subclass = own[slices.IndexFunc(own, func(s catalog.Subclass) bool { return s.ID == id })]
		b.set(b.subclass.Name, "identity", "subclass")
	}
}

func (b *builder) featAllowed(feat catalog.Feat) bool {
	if feat.MinimumLevel > b.plan.To {
		return false
	}
	switch feat.Category {
	case "epic_boon":
		if !slices.Contains(b.row.Features, featureBoon) {
			return false
		}
	case categoryStyle:
		if !b.hasFeature("Fighting Style") {
			return false
		}
	}
	for _, prerequisite := range feat.Prerequisites {
		if prerequisite.Feature == "Spellcasting Feature" && b.class.SpellcastingAbility == "" {
			return false
		}
		if prerequisite.Type != "ability" {
			continue
		}
		met := 0
		for _, ability := range prerequisite.Abilities {
			if b.sheet.scores[ability] >= prerequisite.Minimum {
				met++
			}
		}
		if met == 0 || (prerequisite.Match == "all" && met < len(prerequisite.Abilities)) {
			return false
		}
	}
	return true
}

func (b *builder) chooseFeat() {
	if !slices.Contains(b.row.Features, featureAbility) && !slices.Contains(b.row.Features, featureBoon) {
		return
	}
	var options []Option
	repeatable := map[string]bool{}
	feats := map[string]catalog.Feat{}
	for _, feat := range catalog.MustLoadFeats().Feats {
		if !b.featAllowed(feat) {
			continue
		}
		options = append(options, Option{ID: feat.ID, Name: feat.Name})
		repeatable[feat.ID] = feat.Repeatable
		feats[feat.ID] = feat
	}
	held := func(option Option) bool { return !repeatable[option.ID] && b.sheet.has(listFeatures, option.Name) }
	for _, id := range b.choose("feat", 1, false, options, held) {
		feat := feats[id]
		switch {
		case feat.Name == featureAbility:
		case feat.Repeatable:
			b.featureAgain(feat.Name, "Feat")
		default:
			b.feature(feat.Name, "Feat")
		}
		if id == "alert" {
			b.set(1, "combat", "initiative", "alert")
		}
		if feat.Category == categoryStyle {
			b.styleEffect(id, feat.Name)
		}
		if id == "skilled" || id == "magic_initiate" {
			b.plan.Manual = append(b.plan.Manual, feat.Name)
		}
		b.abilityIncrease(feat)
	}
}

func (b *builder) abilityIncrease(feat catalog.Feat) {
	increase := feat.AbilityIncrease
	if increase == nil {
		return
	}
	count := 0
	for _, mode := range increase.Modes {
		count = max(count, len(mode.Values))
	}
	allowed := feat.AbilityChoices
	if len(allowed) == 0 {
		allowed = abilityIDs
	}
	open := slices.DeleteFunc(slices.Clone(allowed), func(ability string) bool {
		return b.sheet.scores[ability] >= increase.Maximum
	})
	for _, ability := range b.choose("ability_increase", count, count > 1, named(open), nil) {
		if b.sheet.scores[ability] >= increase.Maximum {
			b.fail(fmt.Errorf("%w: ability_increase", ErrIllegalOption))
			return
		}
		b.sheet.scores[ability]++
		b.set(b.sheet.scores[ability], "abilities", ability, "score")
	}
}

func (b *builder) classFeatures() {
	for _, name := range b.row.Features {
		switch name {
		case featureAbility, featureBoon, "Subclass feature", b.class.Name + " Subclass":
			continue
		}
		b.feature(name, b.class.Name)
		b.grantedByClass(name)
		switch name {
		case "Fighting Style":
			b.fightingStyle()
		case "Expertise":
			b.expertise("expertise", 2, skillIDs)
		case "Scholar":
			b.expertise("expertise", 1, scholarSkills)
		case "Deft Explorer":
			b.expertise("expertise", 1, skillIDs)
			b.plan.Manual = append(b.plan.Manual, "languages")
		case "Primal Knowledge":
			b.proficiency("skills", 1, b.class.SkillChoices.From)
		case "Metamagic":
			b.metamagic()
		case "Spell Mastery":
			b.mastered("mastery_level1", name, "action", 1, 1)
			b.mastered("mastery_level2", name, "action", 2, 1)
		case "Signature Spells":
			b.mastered("signature", name, "", 3, 2)
		default:
			b.featureOption(name)
		}
	}
}

var classSpellGrants = map[string][]string{
	"Paladin's Smite":   {"Divine Smite"},
	"Faithful Steed":    {"Find Steed"},
	"Contact Patron":    {"Contact Other Plane"},
	"Words of Creation": {"Power Word Heal", "Power Word Kill"},
}

func (b *builder) grantedByClass(feature string) {
	for _, name := range classSpellGrants[feature] {
		if spell, ok := spellNamed(name); ok {
			b.gain("spell", spell.Name, 0, 0)
			b.spell(spell, 1)
		}
	}
}

func (b *builder) subclassFeatures() {
	if b.subclass.ID == "" {
		return
	}
	for _, granted := range b.subclass.Features {
		if granted.Level != b.plan.To {
			continue
		}
		b.feature(granted.Name, b.subclass.Name)
		switch granted.Name {
		case "Additional Fighting Style":
			b.fightingStyle()
		case "Elemental Affinity":
			b.plan.Manual = append(b.plan.Manual, granted.Name)
		case "Bonus Proficiencies":
			b.proficiency("skills", 3, skillIDs)
		case "Magical Discoveries":
			b.discoveries()
		default:
			b.featureOption(granted.Name)
		}
	}
	b.alwaysPrepared(b.terrain())
}

func (b *builder) featureOption(feature string) {
	var options []Option
	for _, name := range featureOptions[feature] {
		options = append(options, Option{ID: normalize(name), Name: name})
	}
	held := func(option Option) bool { return b.sheet.has(listFeatures, feature+": "+option.Name) }
	for _, id := range b.choose("feature_option", 1, false, options, held) {
		b.feature(feature+": "+optionName(options, id), b.class.Name)
	}
}

func (b *builder) terrain() string {
	if len(b.subclass.SpellOptions) == 0 {
		return ""
	}
	for _, option := range b.subclass.SpellOptions {
		if b.sheet.has(listFeatures, option) {
			return option
		}
	}
	if b.plan.To != subclassLevel {
		b.plan.Unsupported = append(b.plan.Unsupported, "land")
		return ""
	}
	for _, id := range b.choose("land", 1, false, named(b.subclass.SpellOptions), nil) {
		b.feature(title(id), b.subclass.Name)
		return id
	}
	return ""
}

func (b *builder) alwaysPrepared(terrain string) {
	for _, prepared := range b.subclass.PreparedSpells {
		if prepared.ClassLevel != b.plan.To || (prepared.Option != "" && prepared.Option != terrain) {
			continue
		}
		if spell, ok := spellNamed(prepared.Name); ok {
			b.gain("spell", spell.Name, 0, 0)
			b.spell(spell, 1)
		}
	}
}

func (b *builder) speciesGains() {
	for _, trait := range b.species.Traits {
		if trait.Level == b.plan.To {
			b.feature(trait.Name, b.species.Name)
		}
	}
	granted := b.species.Spells
	for _, lineage := range catalog.MustLoadSpecies().Lineages {
		if lineage.SpeciesID == b.species.ID && b.sheet.has(listFeatures, lineage.Name) {
			granted = append(slices.Clone(granted), lineage.Spells...)
		}
	}
	for _, grant := range granted {
		if spell, ok := spellNamed(grant.Name); ok && grant.Level == b.plan.To {
			b.gain("spell", spell.Name, 0, 0)
			b.spell(spell, 1)
		}
	}
}

func (b *builder) fightingStyle() {
	var options []Option
	for _, feat := range catalog.MustLoadFeats().Feats {
		if feat.Category == categoryStyle {
			options = append(options, Option{ID: feat.ID, Name: feat.Name})
		}
	}
	for _, id := range b.choose(categoryStyle, 1, false, options, b.heldIn(listFeatures)) {
		b.feature(optionName(options, id), b.class.Name)
		b.styleEffect(id, optionName(options, id))
	}
}

func (b *builder) styleEffect(id, name string) {
	armored := b.sheet.number("armor", "choiceLight")+b.sheet.number("armor", "choiceMedium")+
		b.sheet.number("armor", "choiceHeavy") != 0
	switch {
	case id == "defense" && armored:
		misc := b.sheet.integer("armor", "misc")
		b.tableValue("armor_class", misc, misc+1, "armor", "misc")
	case id == "defense" || id == "archery":
		b.plan.Manual = append(b.plan.Manual, name)
	}
}

func (b *builder) rank(skill string) int {
	return b.sheet.integer("skills", skill, "rank")
}

func (b *builder) expertise(id string, count int, skills []string) {
	open := slices.DeleteFunc(slices.Clone(skills), func(skill string) bool { return b.rank(skill) != 1 })
	for _, skill := range b.choose(id, count, false, named(open), nil) {
		b.set(2, "skills", skill, "rank")
	}
}

func (b *builder) proficiency(id string, count int, skills []string) {
	held := func(option Option) bool { return b.rank(option.ID) > 0 }
	for _, skill := range b.choose(id, count, false, named(skills), held) {
		b.set(1, "skills", skill, "rank")
	}
}

func (b *builder) metamagic() {
	var options []Option
	for _, option := range catalog.MustLoadMetamagic().Metamagic {
		options = append(options, Option{ID: option.ID, Name: option.Name})
	}
	for _, id := range b.choose("metamagic", 2, false, options, b.heldIn(listFeatures)) {
		b.feature(optionName(options, id), b.class.Name)
	}
}
