package catalog

import (
	"fmt"
	"strings"
)

type Tag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Axis string `json:"axis"`
}

const (
	tagAxisFunction = "function"
	tagAxisTheme    = "theme"
)

var catalogTags = []Tag{
	{ID: "damage", Name: "Damage", Axis: tagAxisFunction},
	{ID: "healing", Name: "Healing", Axis: tagAxisFunction},
	{ID: "control", Name: "Control", Axis: tagAxisFunction},
	{ID: "defense", Name: "Defense", Axis: tagAxisFunction},
	{ID: "utility", Name: "Utility", Axis: tagAxisFunction},
	{ID: "social", Name: "Social", Axis: tagAxisFunction},
	{ID: "exploration", Name: "Exploration", Axis: tagAxisFunction},
	{ID: "stealth", Name: "Stealth", Axis: tagAxisFunction},
	{ID: "mobility", Name: "Mobility", Axis: tagAxisFunction},
	{ID: "support", Name: "Support", Axis: tagAxisFunction},
	{ID: "fire", Name: "Fire", Axis: tagAxisTheme},
	{ID: "cold", Name: "Cold", Axis: tagAxisTheme},
	{ID: "lightning", Name: "Lightning", Axis: tagAxisTheme},
	{ID: "poison", Name: "Poison", Axis: tagAxisTheme},
	{ID: "acid", Name: "Acid", Axis: tagAxisTheme},
	{ID: "nature", Name: "Nature", Axis: tagAxisTheme},
	{ID: "holy", Name: "Holy", Axis: tagAxisTheme},
	{ID: "shadow", Name: "Shadow", Axis: tagAxisTheme},
	{ID: "mind", Name: "Mind", Axis: tagAxisTheme},
	{ID: "arcane", Name: "Arcane", Axis: tagAxisTheme},
	{ID: valueMartial, Name: "Martial", Axis: tagAxisTheme},
	{ID: "common", Name: "Common", Axis: tagAxisTheme},
}

var catalogTagByID = buildTagIndex()

func init() {
	if err := validateTagVocabulary(); err != nil {
		panic(err)
	}
}

func TagVocabulary() []Tag {
	return append([]Tag(nil), catalogTags...)
}

func buildTagIndex() map[string]Tag {
	index := make(map[string]Tag, len(catalogTags))
	for _, tag := range catalogTags {
		index[tag.ID] = tag
	}
	return index
}

func validateTagVocabulary() error {
	if len(catalogTags) != 22 {
		return fmt.Errorf("catalog has %d tags, want 22", len(catalogTags))
	}
	ids := make(map[string]bool, len(catalogTags))
	names := make(map[string]bool, len(catalogTags))
	function, theme := 0, 0
	for _, tag := range catalogTags {
		if !slugPattern.MatchString(tag.ID) || ids[tag.ID] {
			return fmt.Errorf("invalid tag id %q", tag.ID)
		}
		if strings.TrimSpace(tag.Name) == "" || names[tag.Name] {
			return fmt.Errorf("invalid tag name %q", tag.Name)
		}
		ids[tag.ID] = true
		names[tag.Name] = true
		switch tag.Axis {
		case tagAxisFunction:
			function++
		case tagAxisTheme:
			theme++
		default:
			return fmt.Errorf("tag %q has invalid axis %q", tag.ID, tag.Axis)
		}
	}
	if function != 10 || theme != 12 {
		return fmt.Errorf("catalog has %d function and %d theme tags, want 10 and 12", function, theme)
	}
	return nil
}

func validateEntityTags(entity string, tags []string) error {
	if len(tags) == 0 {
		return fmt.Errorf("%s has no tags", entity)
	}
	seen := make(map[string]bool, len(tags))
	function, theme := 0, 0
	for _, id := range tags {
		tag, ok := catalogTagByID[id]
		if !ok {
			return fmt.Errorf("%s has unknown tag %q", entity, id)
		}
		if seen[id] {
			return fmt.Errorf("%s repeats tag %q", entity, id)
		}
		seen[id] = true
		switch tag.Axis {
		case tagAxisFunction:
			function++
		case tagAxisTheme:
			theme++
		}
	}
	if function < 1 || function > 3 {
		return fmt.Errorf("%s has %d function tags, want 1 to 3", entity, function)
	}
	if theme < 1 || theme > 2 {
		return fmt.Errorf("%s has %d theme tags, want 1 or 2", entity, theme)
	}
	if seen["common"] && theme > 1 {
		return fmt.Errorf("%s combines the common tag with another theme", entity)
	}
	return nil
}
