package rules

import (
	"regexp"
	"slices"
	"strings"

	"legnaris/backend/internal/sheet/catalog"
)

type Entry struct {
	Kind      Kind
	ID        string
	Name      string
	ClassName string
	Subclass  string
}

var variantSuffix = regexp.MustCompile(` \([^)]*\)$`)

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func Slug(name string) string {
	return strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(name), "_"), "_")
}

func featureName(name string) string {
	return variantSuffix.ReplaceAllString(name, "")
}

func CatalogEntries() ([]Entry, error) {
	options, err := optionEntries()
	if err != nil {
		return nil, err
	}
	features, err := featureEntries()
	if err != nil {
		return nil, err
	}
	return append(options, features...), nil
}

func optionEntries() ([]Entry, error) {
	spells, err := catalog.LoadSpells()
	if err != nil {
		return nil, err
	}
	feats, err := catalog.LoadFeats()
	if err != nil {
		return nil, err
	}
	invocations, err := catalog.LoadInvocations()
	if err != nil {
		return nil, err
	}
	metamagic, err := catalog.LoadMetamagic()
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, spell := range spells.Spells {
		entries = append(entries, Entry{Kind: KindSpell, ID: "spell/" + spell.ID, Name: spell.Name})
	}
	for _, feat := range feats.Feats {
		entries = append(entries, Entry{Kind: KindFeat, ID: "feat/" + feat.ID, Name: feat.Name})
	}
	for _, invocation := range invocations.Invocations {
		entries = append(entries, Entry{Kind: KindInvocation, ID: "invocation/" + invocation.ID, Name: invocation.Name})
	}
	for _, option := range metamagic.Metamagic {
		entries = append(entries, Entry{Kind: KindMetamagic, ID: "metamagic/" + option.ID, Name: option.Name})
	}
	return entries, nil
}

func featureEntries() ([]Entry, error) {
	classes, err := catalog.Load()
	if err != nil {
		return nil, err
	}
	subclasses, err := catalog.LoadSubclasses()
	if err != nil {
		return nil, err
	}
	var entries []Entry
	classNames := map[string]string{}
	for _, class := range classes.Classes {
		classNames[class.ID] = class.Name
		var names []string
		for _, level := range class.Levels {
			for _, feature := range level.Features {
				names = append(names, featureName(feature))
			}
		}
		slices.Sort(names)
		for _, name := range slices.Compact(names) {
			entries = append(entries, Entry{Kind: KindClassFeature, ID: "class_feature/" + class.ID + "/" + Slug(name), Name: name, ClassName: class.Name})
		}
	}
	for _, subclass := range subclasses.Subclasses {
		for _, feature := range subclass.Features {
			entries = append(entries, Entry{Kind: KindSubclassFeature, ID: "subclass_feature/" + subclass.ID + "/" + Slug(feature.Name), Name: feature.Name, ClassName: classNames[subclass.ClassID], Subclass: subclass.Name})
		}
	}
	return entries, nil
}
