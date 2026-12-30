package catalog

import (
	"math"
	"strconv"
)

func (class Class) AtLevel(level int) (ClassLevel, bool) {
	for _, row := range class.Levels {
		if row.Level == level {
			return row, true
		}
	}
	return ClassLevel{}, false
}

func (class Class) MaxSpellLevel(level int) int {
	row, ok := class.AtLevel(level)
	if !ok {
		return 0
	}
	highest := row.SlotLevel
	for slot, count := range row.SpellSlots {
		if value, err := strconv.Atoi(slot); err == nil && count > 0 && value > highest {
			highest = value
		}
	}
	return highest
}

type CharacterResource struct {
	Name        string
	Max         int
	Short, Long bool
}

var classFeatureResources = map[string][]struct {
	level int
	CharacterResource
}{
	"cleric":  {{10, CharacterResource{Name: "Divine Intervention", Max: 1, Long: true}}},
	"monk":    {{2, CharacterResource{Name: "Uncanny Metabolism", Max: 1, Long: true}}},
	"wizard":  {{1, CharacterResource{Name: "Arcane Recovery", Max: 1, Long: true}}},
	"warlock": {{2, CharacterResource{Name: "Magical Cunning", Max: 1, Long: true}}},
	"rogue":   {{20, CharacterResource{Name: "Stroke of Luck", Max: 1, Short: true}}},
}

func CharacterResources(class Class, species Species, scores map[string]int, level int) []CharacterResource {
	var resources []CharacterResource
	seen := map[string]bool{}
	add := func(resource CharacterResource) {
		if resource.Name != "" && resource.Max > 0 && !seen[resource.Name] {
			seen[resource.Name] = true
			resources = append(resources, resource)
		}
	}
	for _, resource := range class.Resources {
		maximum := 0
		if level >= 1 && level <= len(resource.MaxByLevel) {
			maximum = resource.MaxByLevel[level-1]
		}
		if resource.MaxAbility != "" {
			modifier := int(math.Floor(float64(scores[resource.MaxAbility]-10) / 2))
			maximum = max(resource.MaxMinimum, modifier)
		}
		add(CharacterResource{
			Name: resource.Name, Max: maximum,
			Short: resource.Recharge.ShortRest != rechargeNone, Long: resource.Recharge.LongRest != rechargeNone,
		})
	}
	for _, resource := range speciesResources(species.ID, level) {
		add(resource)
	}
	for _, grant := range classFeatureResources[class.ID] {
		if level >= grant.level {
			add(grant.CharacterResource)
		}
	}
	return resources
}

func speciesResources(speciesID string, level int) []CharacterResource {
	bonus := 2 + (level-1)/4
	perRest := func(name string, maximum int) CharacterResource {
		return CharacterResource{Name: name, Max: maximum, Long: true}
	}
	var resources []CharacterResource
	switch speciesID {
	case "dwarf":
		resources = []CharacterResource{perRest("Stonecunning", bonus)}
	case "dragonborn":
		resources = []CharacterResource{perRest("Breath Weapon", bonus)}
		if level >= 5 {
			resources = append(resources, perRest("Draconic Flight", 1))
		}
	case "goliath":
		resources = []CharacterResource{perRest("Giant Ancestry", bonus)}
		if level >= 5 {
			resources = append(resources, perRest("Large Form", 1))
		}
	case "orc":
		resources = []CharacterResource{
			{Name: "Adrenaline Rush", Max: bonus, Short: true},
			perRest("Relentless Endurance", 1),
		}
	}
	return resources
}

type WornArmor struct {
	Unarmored, Heavy, Shield bool
}

func SpeedBonus(classID string, armor WornArmor, level int) int {
	switch {
	case classID == "barbarian" && level >= 5 && !armor.Heavy:
		return 10
	case classID != "monk" || level < 2 || !armor.Unarmored || armor.Shield:
		return 0
	case level >= 18:
		return 30
	case level >= 14:
		return 25
	case level >= 10:
		return 20
	case level >= 6:
		return 15
	default:
		return 10
	}
}
