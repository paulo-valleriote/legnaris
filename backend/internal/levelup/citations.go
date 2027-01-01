package levelup

import (
	"slices"
	"strings"

	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet/catalog"
)

const (
	landPassageEntry = "subclass_feature/druid_circle_of_the_land/circle_of_the_land_spells"

	choiceSubclass      = "subclass"
	choiceFeat          = "feat"
	choiceFeatureOption = "feature_option"
	choiceLand          = "land"
	choiceMetamagic     = "metamagic"
	choiceInvocations   = "eldritch_invocations"
)

var spellChoices = []string{
	"cantrips", "spellbook", "evocation_savant", "prepared_spells", "magical_discoveries",
	"mystic_arcanum", "mastery_level1", "mastery_level2", "signature",
}

func CatalogNames(data map[string]any) (species, subclass string) {
	sheet := readState(data)
	if found, ok := findSpecies(sheet.text("identity", "species")); ok {
		species = found.Name
	}
	class, ok := findClass(sheet.text("identity", "class"))
	if !ok {
		return species, ""
	}
	name := sheet.text("identity", "subclass")
	for _, candidate := range catalog.MustLoadSubclasses().Subclasses {
		if candidate.ClassID == class.ID && strings.EqualFold(candidate.Name, name) {
			return species, candidate.Name
		}
	}
	return species, ""
}

func Cites(plan Plan, choiceID, optionID, entryID string) bool {
	switch {
	case choiceID == choiceSubclass:
		return strings.HasPrefix(entryID, "subclass_feature/"+optionID+"/")
	case choiceID == choiceFeat || choiceID == categoryStyle:
		return entryID == "feat/"+optionID
	case choiceID == choiceMetamagic:
		return entryID == "metamagic/"+optionID
	case choiceID == choiceInvocations:
		return entryID == "invocation/"+optionID
	case choiceID == choiceLand:
		return entryID == landPassageEntry
	case choiceID == choiceFeatureOption:
		return citesFeatureOption(plan.Class, optionID, entryID)
	case slices.Contains(spellChoices, choiceID):
		return entryID == "spell/"+optionID
	}
	return false
}

func citesFeatureOption(className, optionID, entryID string) bool {
	class, ok := findClass(className)
	if !ok {
		return false
	}
	for feature, options := range featureOptions {
		if !slices.ContainsFunc(options, func(name string) bool { return normalize(name) == optionID }) {
			continue
		}
		slug := rules.Slug(feature)
		if entryID == "class_feature/"+class.ID+"/"+slug ||
			(strings.HasPrefix(entryID, "subclass_feature/"+class.ID+"_") && strings.HasSuffix(entryID, "/"+slug)) {
			return true
		}
	}
	return false
}
