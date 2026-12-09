package generation

import (
	"fmt"
	"sort"
	"strings"

	"legnaris/backend/internal/sheet/catalog"
)

func CharacterSheetViolations(sheet map[string]any) []string {
	identity := sheetObject(sheet["identity"])
	className := sheetText(identity["class"])
	speciesName := sheetText(identity["species"])
	backgroundName := sheetText(identity["background"])
	subclass := sheetText(identity["subclass"])
	level := sheetNumber(identity["level"])
	var issues []string
	add := func(format string, args ...any) {
		issues = append(issues, fmt.Sprintf(format, args...))
	}
	class, ok := findClass(catalog.MustLoad().Classes, className)
	if !ok {
		return []string{fmt.Sprintf("identity.class %q is not in the catalog", className)}
	}
	species, ok := findSpecies(catalog.MustLoadSpecies().Species, speciesName)
	if !ok {
		return []string{fmt.Sprintf("identity.species %q is not in the catalog", speciesName)}
	}
	background, ok := findBackground(catalog.MustLoadBackgrounds().Backgrounds, backgroundName)
	if !ok {
		return []string{fmt.Sprintf("identity.background %q is not in the catalog", backgroundName)}
	}
	if level < 1 || level > 20 {
		add("identity.level %d is outside 1-20", level)
		level = max(1, min(20, level))
	}
	subclasses := catalog.MustLoadSubclasses().Subclasses
	subclassFound := false
	for _, candidate := range subclasses {
		if candidate.ClassID != class.ID {
			continue
		}
		if strings.EqualFold(candidate.Name, subclass) {
			subclassFound = true
			break
		}
	}
	if level < 3 {
		if subclass != "" {
			add("identity.subclass %q is not legal before level 3", subclass)
		}
		subclass = ""
	} else if !subclassFound {
		add("identity.subclass %q is not legal for %s at level %d", subclass, class.Name, level)
	}
	options := characterBuildOptionsForMode(Selection{Class: class.Name, Species: species.Name, Background: background.Name, Level: level, Subclass: subclass}, class, false)
	issues = append(issues, characterSheetIdentityIssues(sheet, class, species, background, subclass, level)...)
	issues = append(issues, characterSheetSaveIssues(sheet, class)...)
	issues = append(issues, characterSheetSkillIssues(sheet, class, species, background, options)...)
	issues = append(issues, characterSheetSpellIssues(sheet, class, species, background, subclass, level, options)...)
	issues = append(issues, characterSheetFeatureIssues(sheet, class, species, background, subclass, level, options)...)
	issues = append(issues, characterSheetDetailIssues(sheet, class, species, background, options)...)
	issues = append(issues, characterSheetMathIssues(sheet, level)...)
	sort.Strings(issues)
	return issues
}

func characterSheetIdentityIssues(sheet map[string]any, class catalog.Class, species catalog.Species, background catalog.Background, subclass string, level int) []string {
	identity := sheetObject(sheet["identity"])
	var issues []string
	add := func(format string, args ...any) {
		issues = append(issues, fmt.Sprintf(format, args...))
	}
	if rawBonus, ok := identity["proficiencyBonus"]; ok {
		if bonus := 2 + (level-1)/4; sheetNumber(rawBonus) != bonus {
			add("identity.proficiencyBonus %d should be %d", sheetNumber(rawBonus), bonus)
		}
	}
	if !strings.EqualFold(sheetText(identity["creatureType"]), species.CreatureType) {
		add("identity.creatureType %q should be %q", sheetText(identity["creatureType"]), species.CreatureType)
	}
	size := sheetText(identity["size"])
	legalSize := false
	for _, candidate := range species.Sizes {
		if strings.EqualFold(candidate, size) {
			legalSize = true
			break
		}
	}
	if !legalSize {
		add("identity.size %q is not legal for %s", size, species.Name)
	}
	if sheetText(identity["pendingChoices"]) != "" {
		add("identity.pendingChoices is not empty")
	}
	_ = background
	_ = subclass
	return issues
}

func characterSheetSaveIssues(sheet map[string]any, class catalog.Class) []string {
	saves := sheetObject(sheet["saves"])
	var issues []string
	for _, ability := range characterAbilities {
		save := sheetObject(saves[ability])
		expected := 0
		for _, candidate := range class.Saves {
			if strings.EqualFold(candidate, ability) {
				expected = 1
				break
			}
		}
		if sheetNumber(save["prof"]) != expected {
			issues = append(issues, fmt.Sprintf("saves.%s.prof %d should be %d", ability, sheetNumber(save["prof"]), expected))
		}
	}
	return issues
}

//nolint:gocyclo
func characterSheetSkillIssues(sheet map[string]any, class catalog.Class, species catalog.Species, background catalog.Background, options characterBuildOptions) []string {
	skills := sheetObject(sheet["skills"])
	var issues []string
	proficient := map[string]bool{}
	expertise := map[string]bool{}
	for name, raw := range skills {
		rank := sheetNumber(sheetObject(raw)["rank"])
		if rank < 0 || rank > 2 {
			issues = append(issues, fmt.Sprintf("skills.%s.rank %d is outside 0-2", name, rank))
		}
		if rank >= 1 {
			proficient[name] = true
		}
		if rank == 2 {
			expertise[name] = true
		}
	}
	expectedProficient := len(background.Skills) + class.SkillChoices.Count
	if species.Name == characterSpeciesHuman {
		expectedProficient++
	}
	if species.Name == characterSpeciesElf {
		expectedProficient++
	}
	if class.Name == characterClassNameBarbarian && characterHasFeature(class, options.level, "Primal Knowledge") {
		expectedProficient++
	}
	if len(proficient) != expectedProficient {
		issues = append(issues, fmt.Sprintf("skills: %d proficient choices, expected %d", len(proficient), expectedProficient))
	}
	legalProficient := map[string]bool{}
	for _, name := range background.Skills {
		legalProficient[name] = true
	}
	for _, name := range options.skills {
		legalProficient[name] = true
	}
	for _, name := range class.SkillChoices.From {
		legalProficient[name] = true
	}
	if species.Name == characterSpeciesHuman {
		for _, name := range characterSkills {
			legalProficient[name] = true
		}
	}
	if species.Name == characterSpeciesElf {
		for _, name := range []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival} {
			legalProficient[name] = true
		}
	}
	for name := range proficient {
		if !legalProficient[name] {
			issues = append(issues, fmt.Sprintf("skills.%s is not a legal proficiency", name))
		}
	}
	expectedExpertise := options.expertiseCount
	extraExpertise := 0
	if class.Name == characterClassNameWizard && options.level >= 2 {
		extraExpertise++
	}
	if class.Name == characterClassNameRanger && options.level >= 2 {
		extraExpertise++
	}
	if len(expertise) < expectedExpertise || len(expertise) > expectedExpertise+extraExpertise {
		issues = append(issues, fmt.Sprintf("skills: %d expertise choices, expected %d-%d", len(expertise), expectedExpertise, expectedExpertise+extraExpertise))
	}
	legalExpertise := map[string]bool{}
	for _, name := range options.expertise {
		legalExpertise[name] = true
	}
	for _, name := range options.scholarSkills {
		legalExpertise[name] = true
	}
	for _, name := range options.deftExplorerSkills {
		legalExpertise[name] = true
	}
	for name := range expertise {
		if !legalExpertise[name] {
			issues = append(issues, fmt.Sprintf("skills.%s is not a legal expertise choice", name))
		}
		if !proficient[name] {
			issues = append(issues, fmt.Sprintf("skills.%s has expertise without proficiency", name))
		}
	}
	return issues
}

//nolint:gocyclo
func characterSheetSpellIssues(sheet map[string]any, class catalog.Class, species catalog.Species, background catalog.Background, subclass string, level int, options characterBuildOptions) []string {
	spells := sheetObject(sheet["spells"])
	rows := sheetRows(spells["list"])
	legal := map[string]bool{}
	classCantrips := map[string]bool{}
	classPrepared := map[string]bool{}
	for _, name := range options.cantrips {
		legal[strings.ToLower(name)] = true
		classCantrips[strings.ToLower(name)] = true
	}
	for _, name := range options.prepared {
		legal[strings.ToLower(name)] = true
		classPrepared[strings.ToLower(name)] = true
	}
	for _, name := range characterAlwaysPreparedSpells(species, subclass, level) {
		legal[strings.ToLower(name)] = true
	}
	chosenLineage := characterSheetLineage(sheet, species)
	if chosenLineage != "" {
		for _, lineage := range catalog.MustLoadSpecies().Lineages {
			if lineage.SpeciesID != species.ID || !strings.EqualFold(lineage.Name, chosenLineage) {
				continue
			}
			for _, granted := range lineage.Spells {
				if granted.Level <= level {
					legal[strings.ToLower(granted.Name)] = true
				}
			}
		}
	}
	chosenTerrain := characterSheetTerrain(sheet, options)
	for _, candidate := range catalog.MustLoadSubclasses().Subclasses {
		if !strings.EqualFold(candidate.Name, subclass) {
			continue
		}
		for _, prepared := range candidate.PreparedSpells {
			if prepared.ClassLevel > level {
				continue
			}
			if prepared.Option == "" || (chosenTerrain != "" && strings.EqualFold(prepared.Option, chosenTerrain)) {
				legal[strings.ToLower(prepared.Name)] = true
			}
		}
	}
	if list, ok := characterBackgroundMagicInitiateList(background); ok {
		for _, name := range characterSpellsForList(list, level, true) {
			legal[strings.ToLower(name)] = true
		}
		for _, name := range characterSpellsForList(list, level, false) {
			legal[strings.ToLower(name)] = true
		}
	}
	if species.Name == characterSpeciesHuman && sheetHasFeatSource(sheet, "Magic Initiate") {
		for _, list := range characterMagicInitiateListChoices(background) {
			for _, name := range characterSpellsForList(list, level, true) {
				legal[strings.ToLower(name)] = true
			}
			for _, name := range characterSpellsForList(list, level, false) {
				legal[strings.ToLower(name)] = true
			}
		}
	}
	seen := map[string]bool{}
	var issues []string
	for _, raw := range rows {
		row := sheetObject(raw)
		name := sheetText(row["name"])
		key := strings.ToLower(name)
		if key == "" {
			issues = append(issues, "spells: a spell has no name")
			continue
		}
		if seen[key] {
			issues = append(issues, fmt.Sprintf("spells: duplicate %q", name))
			continue
		}
		seen[key] = true
		if !legal[key] {
			issues = append(issues, fmt.Sprintf("spells: %q is not legal for %s at level %d", name, class.Name, level))
			continue
		}
		spell, ok := characterSpell(name)
		if !ok {
			issues = append(issues, fmt.Sprintf("spells: %q is not in the spell catalog", name))
			continue
		}
		sheetLevel := sheetNumber(row["level"])
		if sheetLevel != spell.Level {
			issues = append(issues, fmt.Sprintf("spells.%s.level %d should be %d", name, sheetLevel, spell.Level))
		}
	}
	if classCantripsCount := countSheetClassSpells(rows, classCantrips); classCantripsCount < options.cantripCount {
		issues = append(issues, fmt.Sprintf("spells: %d class cantrips, expected at least %d", classCantripsCount, options.cantripCount))
	}
	if classPreparedCount := countSheetClassSpells(rows, classPrepared); classPreparedCount < options.preparedCount {
		issues = append(issues, fmt.Sprintf("spells: %d class prepared spells, expected at least %d", classPreparedCount, options.preparedCount))
	}
	return issues
}

func characterSheetLineage(sheet map[string]any, species catalog.Species) string {
	names := characterLineageNames(catalog.MustLoadSpecies().Lineages, species.ID)
	for _, raw := range sheetRows(sheetObject(sheet["features"])["list"]) {
		name := sheetText(sheetObject(raw)["name"])
		for _, candidate := range names {
			if strings.EqualFold(name, candidate) {
				return candidate
			}
		}
	}
	return ""
}

func characterSheetTerrain(sheet map[string]any, options characterBuildOptions) string {
	for _, raw := range sheetRows(sheetObject(sheet["features"])["list"]) {
		name := sheetText(sheetObject(raw)["name"])
		for _, candidate := range options.circleTerrain {
			if strings.EqualFold(name, candidate) {
				return candidate
			}
		}
	}
	return ""
}

func countSheetClassSpells(rows []any, legal map[string]bool) int {
	seen := map[string]bool{}
	count := 0
	for _, raw := range rows {
		name := strings.ToLower(sheetText(sheetObject(raw)["name"]))
		if name == "" || !legal[name] || seen[name] {
			continue
		}
		seen[name] = true
		count++
	}
	return count
}

//nolint:gocyclo
func characterSheetFeatureIssues(sheet map[string]any, class catalog.Class, species catalog.Species, background catalog.Background, subclass string, level int, options characterBuildOptions) []string {
	features := sheetObject(sheet["features"])
	rows := sheetRows(features["list"])
	legal := map[string]bool{}
	add := func(name string) {
		if name != "" {
			legal[strings.ToLower(name)] = true
		}
	}
	for _, classLevel := range class.Levels {
		if classLevel.Level > level {
			break
		}
		for _, name := range classLevel.Features {
			add(name)
		}
	}
	for _, trait := range species.Traits {
		if trait.Level <= level {
			add(trait.Name)
		}
	}
	for _, candidate := range catalog.MustLoadSubclasses().Subclasses {
		if !strings.EqualFold(candidate.Name, subclass) {
			continue
		}
		for _, feature := range candidate.Features {
			if feature.Level <= level {
				add(feature.Name)
			}
		}
	}
	if feat, ok := findFeat(catalog.MustLoadFeats().Feats, background.FeatID); ok {
		add(feat.Name)
	}
	if species.Name == characterSpeciesHuman {
		for _, name := range options.originFeats {
			add(name)
		}
	}
	if options.asiCount > 0 {
		for _, name := range options.asiFeats {
			add(name)
		}
	}
	for _, name := range options.fightingStyles {
		add(name)
	}
	for _, name := range options.metamagic {
		add(name)
	}
	for _, name := range options.invocations {
		add(name)
	}
	for _, name := range options.epicBoons {
		add(name)
	}
	if class.Name == characterClassNameCleric {
		for _, name := range options.divineOrder {
			add(name)
		}
		for _, name := range options.blessedStrike {
			add(name)
		}
	}
	if class.Name == characterClassNameDruid {
		for _, name := range options.primalOrder {
			add(name)
		}
	}
	for _, name := range options.circleTerrain {
		add(name)
	}
	for _, option := range options.speciesOptions {
		add(option.Name)
	}
	for _, lineage := range options.lineages {
		if lineage.SpeciesID == species.ID {
			add(lineage.Name)
		}
	}
	counts := map[string]int{}
	var issues []string
	for _, raw := range rows {
		name := sheetText(sheetObject(raw)["name"])
		if name == "" {
			issues = append(issues, "features: a feature has no name")
			continue
		}
		counts[strings.ToLower(name)]++
		if !legal[strings.ToLower(name)] {
			issues = append(issues, fmt.Sprintf("features: %q is not legal for %s at level %d", name, class.Name, level))
		}
	}
	if len(options.fightingStyles) > 0 {
		if countFeatureOptions(counts, options.fightingStyles) != 1 {
			issues = append(issues, "features: expected exactly one fighting style")
		}
	}
	if options.metamagicCount > 0 && countFeatureOptions(counts, options.metamagic) != options.metamagicCount {
		issues = append(issues, fmt.Sprintf("features: %d metamagic choices, expected %d", countFeatureOptions(counts, options.metamagic), options.metamagicCount))
	}
	if options.invocationCount > 0 && countFeatureOptions(counts, options.invocations) != options.invocationCount {
		issues = append(issues, fmt.Sprintf("features: %d invocation choices, expected %d", countFeatureOptions(counts, options.invocations), options.invocationCount))
	}
	if options.epicBoonCount > 0 && countFeatureOptions(counts, options.epicBoons) != options.epicBoonCount {
		issues = append(issues, fmt.Sprintf("features: %d epic boons, expected %d", countFeatureOptions(counts, options.epicBoons), options.epicBoonCount))
	}
	if class.Name == characterClassNameCleric {
		if countFeatureOptions(counts, options.divineOrder) != 1 {
			issues = append(issues, "features: expected exactly one divine order")
		}
		if characterHasFeature(class, level, characterFeatureBlessedStrikes) && countFeatureOptions(counts, options.blessedStrike) != 1 {
			issues = append(issues, "features: expected exactly one blessed strike")
		}
	}
	if class.Name == characterClassNameDruid && countFeatureOptions(counts, options.primalOrder) != 1 {
		issues = append(issues, "features: expected exactly one primal order")
	}
	if strings.EqualFold(subclass, "Circle of the Land") && countFeatureOptions(counts, options.circleTerrain) != 1 {
		issues = append(issues, "features: expected exactly one circle of the land terrain")
	}
	if species.Name == characterSpeciesElf && countFeatureOptions(counts, characterLineageNames(options.lineages, strings.ToLower(characterSpeciesElf))) != 1 {
		issues = append(issues, "features: expected exactly one elven lineage")
	}
	if species.Name == "Gnome" && countFeatureOptions(counts, characterLineageNames(options.lineages, "gnome")) != 1 {
		issues = append(issues, "features: expected exactly one gnomish lineage")
	}
	if species.Name == "Tiefling" && countFeatureOptions(counts, characterLineageNames(options.lineages, "tiefling")) != 1 {
		issues = append(issues, "features: expected exactly one tiefling legacy")
	}
	if species.Name == characterSpeciesDragonborn && countFeatureOptions(counts, characterSpeciesOptionNames(options.speciesOptions)) != 1 {
		issues = append(issues, "features: expected exactly one draconic ancestry")
	}
	if species.Name == characterSpeciesGoliath && countFeatureOptions(counts, characterSpeciesOptionNames(options.speciesOptions)) != 1 {
		issues = append(issues, "features: expected exactly one goliath ancestry")
	}
	return issues
}

func countFeatureOptions(counts map[string]int, names []string) int {
	total := 0
	for _, name := range names {
		total += counts[strings.ToLower(name)]
	}
	return total
}

//nolint:gocyclo
func characterSheetDetailIssues(sheet map[string]any, class catalog.Class, species catalog.Species, background catalog.Background, options characterBuildOptions) []string {
	identity := sheetObject(sheet["identity"])
	var issues []string
	languages := splitSheetList(identity["languages"])
	commonLanguage := strings.ToLower(characterLanguageCommon)
	fixedLanguages := map[string]bool{commonLanguage: true}
	if class.Name == characterClassNameDruid {
		fixedLanguages["druidic"] = true
	}
	if class.Name == characterClassNameRogue {
		fixedLanguages["thieves' cant"] = true
	}
	legalLanguages := map[string]bool{commonLanguage: true}
	for _, name := range characterLanguages {
		legalLanguages[strings.ToLower(name)] = true
	}
	legalLanguages["druidic"] = true
	legalLanguages["thieves' cant"] = true
	chosenLanguages := 0
	for _, name := range languages {
		key := strings.ToLower(name)
		if key == "" {
			continue
		}
		if !legalLanguages[key] {
			issues = append(issues, fmt.Sprintf("identity.languages: %q is not a legal language", name))
		}
		if !fixedLanguages[key] {
			chosenLanguages++
		}
	}
	expectedLanguages := 2
	if class.Name == characterClassNameRogue {
		expectedLanguages++
	}
	if class.Name == characterClassNameRanger && options.level >= 2 {
		expectedLanguages += 2
	}
	if chosenLanguages != expectedLanguages {
		issues = append(issues, fmt.Sprintf("identity.languages: %d chosen languages, expected %d", chosenLanguages, expectedLanguages))
	}
	legalTools := map[string]bool{}
	for _, name := range options.tools {
		legalTools[strings.ToLower(name)] = true
	}
	for _, name := range []string{class.ToolProficiencies, background.ToolProficiency.Name} {
		if name == "" || strings.Contains(strings.ToLower(name), "choose") {
			continue
		}
		legalTools[strings.ToLower(name)] = true
	}
	chosenTools := 0
	for _, name := range splitSheetList(identity["tools"]) {
		key := strings.ToLower(name)
		if key == "" || key == characterValueNone {
			continue
		}
		if !legalTools[key] {
			issues = append(issues, fmt.Sprintf("identity.tools: %q is not a legal tool", name))
		}
		if options.toolCount > 0 {
			fixed := false
			for _, candidate := range []string{class.ToolProficiencies, background.ToolProficiency.Name} {
				if strings.EqualFold(candidate, name) {
					fixed = true
					break
				}
			}
			if !fixed {
				chosenTools++
			}
		}
	}
	if options.toolCount > 0 && chosenTools != options.toolCount {
		issues = append(issues, fmt.Sprintf("identity.tools: %d chosen tools, expected %d", chosenTools, options.toolCount))
	}
	_ = species
	return issues
}

func sheetHasFeatSource(sheet map[string]any, name string) bool {
	for _, raw := range sheetRows(sheetObject(sheet["features"])["list"]) {
		row := sheetObject(raw)
		if !strings.EqualFold(sheetText(row["name"]), name) {
			continue
		}
		source := sheetText(row["source"])
		if strings.EqualFold(source, "Feat") || strings.EqualFold(source, "Versatile") {
			return true
		}
	}
	return false
}

func sheetObject(value any) map[string]any {
	object, _ := value.(map[string]any)
	return object
}

func sheetRows(value any) []any {
	if array, ok := value.([]any); ok {
		return array
	}
	if object, ok := value.(map[string]any); ok {
		rows := make([]any, 0, len(object))
		for _, raw := range object {
			rows = append(rows, raw)
		}
		return rows
	}
	return nil
}

func sheetText(value any) string {
	text, _ := value.(string)
	return text
}

func sheetNumber(value any) int {
	switch typed := value.(type) {
	case float64:
		return int(typed)
	case int:
		return typed
	case int64:
		return int(typed)
	default:
		return 0
	}
}

func splitSheetList(value any) []string {
	text := sheetText(value)
	parts := strings.Split(text, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
