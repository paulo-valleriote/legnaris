package generation

import (
	"sort"
	"strings"

	"legnaris/backend/internal/sheet/catalog"
)

func BuildCharacterWithChoices(selection Selection, order CharacterOrder) (map[string]any, int, error) {
	return buildCharacterWithChoices(selection, order, false)
}

func BuildCharacterWithChoicesFill(selection Selection, order CharacterOrder) (map[string]any, int, error) {
	return buildCharacterWithChoices(selection, order, true)
}

//nolint:gocyclo
func buildCharacterWithChoices(selection Selection, order CharacterOrder, fillDefaults bool) (map[string]any, int, error) {
	if order.Build != nil {
		if order.Class == "" {
			order.Class = order.Build.Class
		}
		if selection.Class == "" {
			selection.Class = order.Build.Class
		}
	}
	values, err := BuildCharacter(selection, order)
	if err != nil {
		return nil, 0, err
	}
	if order.Build == nil {
		return values, 0, nil
	}
	build := order.Build
	if selection.Class == "" {
		selection.Class = firstNonEmpty(build.Class, order.Class)
	}
	if selection.Species == "" {
		selection.Species = order.Species
	}
	class, ok := findClass(catalog.MustLoad().Classes, firstNonEmpty(selection.Class, build.Class, order.Class))
	if !ok {
		return nil, 0, errUnknownClass(firstNonEmpty(selection.Class, build.Class, order.Class))
	}
	species, ok := findSpecies(catalog.MustLoadSpecies().Species, firstNonEmpty(selection.Species, order.Species))
	if !ok {
		return nil, 0, errUnknownSpecies(firstNonEmpty(selection.Species, order.Species))
	}
	background, ok := findBackground(catalog.MustLoadBackgrounds().Backgrounds, selection.Background)
	if !ok {
		return nil, 0, errUnknownBackground(selection.Background)
	}
	level := selection.Level
	if level < 1 {
		level = 1
	}
	if level > 20 {
		level = 20
	}
	subclass := characterSubclass(selection, class, level)
	options := characterBuildOptionsFor(selection, class)
	violations := 0
	characterBuildCorrectChoices(class, species, background, subclass, level, options, build, fillDefaults, &violations)
	characterBuildVersatileFeatChoices(background, build, &violations)
	if build.Class != "" && !strings.EqualFold(build.Class, class.Name) {
		violations++
	}
	if order.Species != "" && selection.Species != "" && !strings.EqualFold(order.Species, selection.Species) {
		violations++
	}
	effectiveClass := characterBuildClass(class, build, &violations)
	scores := characterScores(order.Order)
	applyBackgroundScores(scores, background)
	characterBuildScores(scores, class, level, build, background, &violations)
	values["abilities"] = characterAbilityValues(scores)
	values["skills"] = characterBuildSkills(class, species, background, build, scores, level, &violations)
	inventory, gold := characterBuildInventory(effectiveClass, background, build, selection.Gear, scores[characterAbilityStrength], &violations)
	values["inventory"] = map[string]any{schemaItems: inventory}
	values["coins"] = map[string]any{"gp": gold}
	effect := characterBuildEffect(background, build, &violations)
	armor := characterArmorValues(effectiveClass, species, subclass, scores, inventory)
	if effect.AC > 0 && numberIsZero(armor["choiceNone"]) {
		armor[characterKeyMisc] = numberAsInt(armor[characterKeyMisc]) + effect.AC
	}
	values["armor"] = armor
	values["combat"].(map[string]any)["speed"].(map[string]any)[characterKeyBase] = species.Speed + characterSpeedBonus(effectiveClass, armor, level)
	values["combat"].(map[string]any)["armorStrengthRequirement"] = characterArmorStrength(effectiveClass, inventory)
	if effect.Initiative {
		values["combat"].(map[string]any)["initiative"] = map[string]any{characterKeyAlert: 1}
	}
	values["attacks"] = map[string]any{characterKeyList: characterAttacksWithMastery(inventory, effect.RangedAttack, effectiveClass, level, characterMasterySet(build))}
	values["spells"] = map[string]any{characterKeyList: characterBuildSpells(selection, class, species, background, subclass, level, build, fillDefaults, &violations)}
	characterBuildGrantSpellcasting(values, class, species, build)
	features := values["features"].(map[string]any)[characterKeyList].([]any)
	characterRecordKeenSenses(features, build)
	features = append(features, characterBuildFeatures(class, species, background, subclass, level, build)...)
	if len(features) > 50 {
		features = features[:50]
	}
	values["features"] = map[string]any{characterKeyList: features}
	values["identity"].(map[string]any)[characterKeySize] = characterBuildSize(species, build, &violations)
	values["identity"].(map[string]any)[characterKeyLanguages] = characterBuildLanguages(class, build, &violations)
	values["identity"].(map[string]any)[characterKeyTools] = characterBuildTools(effectiveClass, background, build, &violations)
	values["identity"].(map[string]any)["conceptNotes"] = characterConceptNotes(build.ConceptNotes)
	values["identity"].(map[string]any)[characterKeyTraining] = characterTrainingText(effectiveClass)
	values["identity"].(map[string]any)["pendingChoices"] = ""
	if build.VersatileFeat == characterFeatMagicInitiate {
		appendCharacterResource(values, characterFeatMagicInitiate, 1, false, true)
	}
	_ = options
	return values, violations, nil
}

func characterBuildGrantSpellcasting(values map[string]any, class catalog.Class, species catalog.Species, build *CharacterBuild) {
	if class.SpellcastingAbility != "" {
		return
	}
	spells, _ := values["spells"].(map[string]any)
	rows, _ := spells[characterKeyList].([]any)
	if len(rows) == 0 {
		return
	}
	ability := build.MagicInitiateAbility
	if ability == "" {
		ability = build.VersatileMagicInitiateAbility
	}
	if ability == "" {
		lineage := firstNonEmpty(build.ElvenLineage, build.GnomishLineage, build.FiendishLegacy)
		for _, candidate := range catalog.MustLoadSpecies().Lineages {
			if candidate.SpeciesID != species.ID || !strings.EqualFold(candidate.Name, lineage) {
				continue
			}
			if len(candidate.SpellcastingAbilityChoices) > 0 {
				ability = candidate.SpellcastingAbilityChoices[0]
			}
			break
		}
	}
	if ability == "" {
		return
	}
	spellcasting, _ := values["spellcasting"].(map[string]any)
	if spellcasting == nil {
		return
	}
	spellcasting[characterValueNone] = 0
	for _, candidate := range characterAbilities {
		spellcasting["ability"+characterUpperFirst(candidate)] = 0
	}
	spellcasting["ability"+characterUpperFirst(ability)] = 1
}

func errUnknownClass(name string) error {
	return &OutputError{Problems: []string{"unknown class " + name}}
}
func errUnknownSpecies(name string) error {
	return &OutputError{Problems: []string{"unknown species " + name}}
}
func errUnknownBackground(name string) error {
	return &OutputError{Problems: []string{"unknown background " + name}}
}

//nolint:gocyclo
func characterBuildClass(class catalog.Class, build *CharacterBuild, violations *int) catalog.Class {
	effective := class
	addArmor := func(armor string) {
		for _, current := range effective.ArmorTraining {
			if current == armor {
				return
			}
		}
		effective.ArmorTraining = append(effective.ArmorTraining, armor)
	}
	addWeapon := func(weapon string) {
		for _, current := range effective.WeaponTraining {
			if current == weapon {
				return
			}
		}
		effective.WeaponTraining = append(effective.WeaponTraining, weapon)
	}
	if class.Name == characterClassNameCleric && build.DivineOrder == "" {
		(*violations)++
	}
	if class.Name == characterClassNameDruid && build.PrimalOrder == "" {
		(*violations)++
	}
	if class.Name == characterClassNameCleric && build.DivineOrder != "" {
		switch build.DivineOrder {
		case "Protector":
			addArmor("heavy")
			addWeapon("martial")
		case "Thaumaturge":
		default:
			*violations++
		}
	}
	if class.Name == characterClassNameDruid && build.PrimalOrder != "" {
		switch build.PrimalOrder {
		case "Warden":
			addArmor("medium")
			addWeapon("martial")
		case "Magician":
		default:
			*violations++
		}
	}
	return effective
}

//nolint:gocyclo
func characterBuildScores(scores map[string]int, class catalog.Class, level int, build *CharacterBuild, background catalog.Background, violations *int) {
	count := characterAbilityImprovementCount(class, level)
	if count == 0 {
		return
	}
	if len(build.AbilityScoreImprovements) > count {
		*violations += len(build.AbilityScoreImprovements) - count
	}
	seenFeats := map[string]bool{}
	if backgroundFeat, ok := findFeat(catalog.MustLoadFeats().Feats, background.FeatID); ok && !backgroundFeat.Repeatable {
		seenFeats[strings.ToLower(backgroundFeat.Name)] = true
	}
	for index := 0; index < count; index++ {
		if index >= len(build.AbilityScoreImprovements) {
			applyDefaultAbilityImprovement(scores)
			*violations++
			continue
		}
		choice := build.AbilityScoreImprovements[index]
		if choice.Feat == "" || choice.Feat == characterFeatureAbilityScoreImprovement {
			ability, ok := characterCanonicalAbility(choice.Ability)
			if !ok {
				applyDefaultAbilityImprovement(scores)
				*violations++
				continue
			}
			scores[ability] = minInt(20, scores[ability]+2)
			continue
		}
		feat, ok := characterFeatByName(choice.Feat)
		if !ok || feat.MinimumLevel > level || !characterFeatPrerequisitesMet(feat, class, scores) {
			applyDefaultAbilityImprovement(scores)
			*violations++
			continue
		}
		key := strings.ToLower(feat.Name)
		if !feat.Repeatable {
			if seenFeats[key] {
				applyDefaultAbilityImprovement(scores)
				*violations++
				continue
			}
			seenFeats[key] = true
		}
		if feat.AbilityIncrease != nil {
			ability := ""
			if choice.Ability != "" {
				ability, ok = characterCanonicalAbility(choice.Ability)
				if !ok {
					ability = ""
				}
			}
			if ability == "" && len(feat.AbilityChoices) > 0 {
				ability = feat.AbilityChoices[0]
			}
			if ability != "" {
				scores[ability] = minInt(20, scores[ability]+1)
			}
		}
	}
}

func applyDefaultAbilityImprovement(scores map[string]int) {
	best := ""
	for _, ability := range characterAbilities {
		if best == "" || scores[ability] > scores[best] {
			best = ability
		}
	}
	scores[best] = minInt(20, scores[best]+2)
}

func characterCanonicalAbility(value string) (string, bool) {
	for _, ability := range characterAbilities {
		if strings.EqualFold(value, ability) {
			return ability, true
		}
	}
	return "", false
}

func characterFeatByName(name string) (catalog.Feat, bool) {
	for _, feat := range catalog.MustLoadFeats().Feats {
		if strings.EqualFold(feat.Name, name) {
			return feat, true
		}
	}
	return catalog.Feat{}, false
}

func characterFeatPrerequisitesMet(feat catalog.Feat, class catalog.Class, scores map[string]int) bool {
	for _, prerequisite := range feat.Prerequisites {
		switch prerequisite.Type {
		case "ability":
			matched := false
			for _, ability := range prerequisite.Abilities {
				if scores[ability] >= prerequisite.Minimum {
					matched = true
				}
			}
			if prerequisite.Match == "all" && len(prerequisite.Abilities) > 0 {
				matched = true
				for _, ability := range prerequisite.Abilities {
					if scores[ability] < prerequisite.Minimum {
						matched = false
					}
				}
			}
			if !matched {
				return false
			}
		case "feature":
			switch prerequisite.Feature {
			case "Fighting Style Feature":
				if !characterHasFeature(class, 20, characterFeatureFightingStyle) {
					return false
				}
			case "Spellcasting Feature":
				if class.SpellcastingAbility == "" {
					return false
				}
			}
		}
	}
	return true
}

//nolint:gocyclo
func characterBuildSkills(class catalog.Class, species catalog.Species, background catalog.Background, build *CharacterBuild, scores map[string]int, level int, violations *int) map[string]any {
	chosen := map[string]bool{}
	for _, skill := range background.Skills {
		chosen[skill] = true
	}
	options := characterLegalSkills(class, background)
	classSkills, countViolations := characterCorrectList(build.Skills, options, class.SkillChoices.Count)
	*violations += countViolations
	for _, skill := range classSkills {
		chosen[skill] = true
	}
	expertise := map[string]bool{}
	addExtra := func(value string, options []string, rank int) {
		if value == "" {
			return
		}
		canonical, ok := characterCanonicalOption(value, options)
		if !ok {
			*violations++
			return
		}
		if chosen[canonical] {
			(*violations)++
			canonical = ""
			for _, candidate := range options {
				if !chosen[candidate] {
					canonical = candidate
					break
				}
			}
			if canonical == "" {
				return
			}
		}
		chosen[canonical] = true
		if rank > 1 {
			expertise[canonical] = true
		}
	}
	if species.Name == characterSpeciesHuman {
		addExtra(build.Skillful, characterSkills, 1)
	}
	if species.Name == characterSpeciesElf {
		addExtra(build.KeenSenses, []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival}, 1)
	}
	if class.Name == characterClassNameBarbarian && characterHasFeature(class, level, "Primal Knowledge") {
		addExtra(build.PrimalKnowledge, class.SkillChoices.From, 1)
	}
	addProficient := func(value string) {
		canonical, ok := characterCanonicalOption(value, characterSkills)
		if !ok || !chosen[canonical] {
			(*violations)++
			return
		}
		expertise[canonical] = true
	}
	if class.Name == characterClassNameRanger && level >= 2 {
		if build.DeftExplorerSkill == "" {
			(*violations)++
		} else {
			addProficient(build.DeftExplorerSkill)
		}
	}
	if class.Name == characterClassNameWizard && level >= 2 {
		if build.Scholar == "" {
			(*violations)++
		} else {
			addProficient(build.Scholar)
		}
	}
	expertiseOptions := make([]string, 0, len(chosen))
	for skill := range chosen {
		expertiseOptions = append(expertiseOptions, skill)
	}
	sort.Strings(expertiseOptions)
	expertiseCount := characterExpertiseCount(class, level)
	if len(build.Expertise) > 0 || expertiseCount > 0 {
		values, countViolations := characterCorrectList(build.Expertise, expertiseOptions, expertiseCount)
		*violations += countViolations
		for _, skill := range values {
			expertise[skill] = true
		}
	}
	values := make(map[string]any, len(characterSkills))
	for _, skill := range characterSkills {
		rank := 0
		if chosen[skill] {
			rank = 1
		}
		if expertise[skill] {
			rank = 2
		}
		values[skill] = map[string]any{"rank": rank}
	}
	return values
}

func characterFillRequestUnconstrainedSkillsFromBuild(class catalog.Class, species catalog.Species, background catalog.Background, level int, build *CharacterBuild, seed int64) {
	chosen := map[string]bool{}
	for _, skill := range background.Skills {
		chosen[skill] = true
	}
	for _, skill := range build.Skills {
		chosen[skill] = true
	}
	characterFillRequestUnconstrainedSkills(class, species, background, level, build, chosen, seed)
}

func characterFillRequestUnconstrainedSkills(class catalog.Class, species catalog.Species, background catalog.Background, level int, build *CharacterBuild, chosen map[string]bool, seed int64) {
	ignored := 0
	used := make(map[string]bool, len(chosen))
	for skill := range chosen {
		used[skill] = true
	}
	if species.Name == characterSpeciesHuman {
		characterFillUnusedEnumSeeded(&build.Skillful, characterSkills, used, seed, "skillful", &ignored)
	}
	if species.Name == characterSpeciesElf {
		keen := []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival}
		if len(characterUnusedOptions(keen, used)) == 0 {
			characterFreeKeenSenses(class, background, build, used, keen, seed)
		}
		characterFillUnusedEnumSeeded(&build.KeenSenses, keen, used, seed, "keenSenses", &ignored)
	}
	if class.Name == characterClassNameRanger && level >= 2 {
		characterFillProficientSkillSeeded(&build.DeftExplorerSkill, characterProficientSkills(class, background), background, build, seed, "deftExplorer", &ignored)
	}
}

func characterCorrectList(values, options []string, count int) ([]string, int) {
	if count <= 0 {
		if len(values) > 0 {
			return nil, len(values)
		}
		return nil, 0
	}
	violations := 0
	out := make([]string, 0, count)
	seen := map[string]bool{}
	for _, value := range values {
		canonical, ok := characterCanonicalOption(value, options)
		if !ok || seen[canonical] {
			violations++
			continue
		}
		if len(out) >= count {
			violations++
			continue
		}
		out = append(out, canonical)
		seen[canonical] = true
	}
	for len(out) < count {
		candidate := ""
		for _, option := range options {
			if !seen[option] {
				candidate = option
				break
			}
		}
		if candidate == "" {
			break
		}
		out = append(out, candidate)
		seen[candidate] = true
		violations++
	}
	return out, violations
}

//nolint:gocyclo
func characterBuildSanitizeAbilityChoices(background catalog.Background, level int, options characterBuildOptions, build *CharacterBuild, violations *int) {
	if options.asiCount == 0 {
		characterClearAbilityChoices(&build.AbilityScoreImprovements, violations)
		return
	}
	usedFeats := map[string]bool{}
	if backgroundFeat, ok := findFeat(catalog.MustLoadFeats().Feats, background.FeatID); ok && !backgroundFeat.Repeatable {
		usedFeats[strings.ToLower(backgroundFeat.Name)] = true
	}
	for _, style := range options.fightingStyles {
		usedFeats[strings.ToLower(style)] = true
	}
	choices := make([]CharacterAbilityChoice, 0, options.asiCount)
	for _, choice := range build.AbilityScoreImprovements {
		if len(choices) >= options.asiCount {
			(*violations)++
			continue
		}
		name := choice.Feat
		if name == "" || name == characterFeatureAbilityScoreImprovement {
			choices = append(choices, choice)
			continue
		}
		feat, ok := characterFeatByName(name)
		key := strings.ToLower(name)
		if !ok || feat.MinimumLevel > level || (!feat.Repeatable && usedFeats[key]) {
			(*violations)++
			choices = append(choices, CharacterAbilityChoice{Feat: characterFeatureAbilityScoreImprovement, Ability: characterAbilityStrength})
			continue
		}
		usedFeats[key] = true
		choice.Feat = feat.Name
		choices = append(choices, choice)
	}
	build.AbilityScoreImprovements = choices
}

func characterClearAbilityChoices(values *[]CharacterAbilityChoice, violations *int) {
	if len(*values) == 0 {
		return
	}
	(*violations)++
	*values = nil
}

func characterCountMissingSelections(class catalog.Class, species catalog.Species, level int, options characterBuildOptions, build *CharacterBuild, violations *int) {
	if class.Name == characterClassNameRogue && build.ThievesCantLanguage == "" {
		(*violations)++
	}
	if class.Name == characterClassNameCleric && characterHasFeature(class, level, characterFeatureBlessedStrikes) && build.BlessedStrike == "" {
		(*violations)++
	}
	if len(options.circleTerrain) > 0 && build.CircleTerrain == "" {
		(*violations)++
	}
	if options.epicBoonCount > 0 && build.EpicBoon == "" {
		(*violations)++
	}
	if class.Name == characterClassNameBarbarian && characterHasFeature(class, level, "Primal Knowledge") && build.PrimalKnowledge == "" {
		(*violations)++
	}
}

//nolint:gocyclo
func characterBuildFillRequestUnconstrained(class catalog.Class, species catalog.Species, background catalog.Background, level int, options characterBuildOptions, build *CharacterBuild) {
	ignored := 0
	requestedVersatile := build.VersatileFeat
	requestedSkillful := build.Skillful
	requestedKeen := build.KeenSenses
	requestedDeft := build.DeftExplorerSkill
	requestedElven := build.ElvenLineage
	requestedGnomish := build.GnomishLineage
	requestedFiendish := build.FiendishLegacy
	requestedDraconic := build.DraconicAncestry
	requestedGiant := build.GiantAncestry
	if species.Name == characterSpeciesHuman {
		build.Skillful = characterCanonicalOrEmpty(requestedSkillful, characterSkills)
	} else {
		build.Skillful = ""
	}
	if species.Name == characterSpeciesElf {
		build.KeenSenses = characterCanonicalOrEmpty(requestedKeen, []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival})
	} else {
		build.KeenSenses = ""
	}
	if class.Name == characterClassNameRanger && level >= 2 {
		build.DeftExplorerSkill = characterCanonicalOrEmpty(requestedDeft, options.deftExplorerSkills)
	} else {
		build.DeftExplorerSkill = ""
	}
	if len(species.Sizes) > 1 {
		characterFillEnumSeeded(&build.Size, species.Sizes, options.seed, "size", &ignored)
	} else {
		build.Size = ""
	}
	build.ElvenLineage = ""
	build.GnomishLineage = ""
	build.FiendishLegacy = ""
	build.DraconicAncestry = ""
	build.GiantAncestry = ""
	switch species.Name {
	case characterSpeciesHuman:
		build.VersatileFeat = characterRequestFeat(requestedVersatile, options.originFeats, build, options.seed)
		characterBuildFillVersatileMagicInitiate(background, level, species, options.subclass, build, options.seed, &ignored)
	case characterSpeciesElf:
		characterBuildClearVersatile(build)
		build.ElvenLineage = requestedElven
		characterFillEnumSeeded(&build.ElvenLineage, characterLineageNames(options.lineages, "elf"), options.seed, "elvenLineage", &ignored)
	case characterSpeciesGnome:
		characterBuildClearVersatile(build)
		build.GnomishLineage = requestedGnomish
		characterFillEnumSeeded(&build.GnomishLineage, characterLineageNames(options.lineages, "gnome"), options.seed, "gnomishLineage", &ignored)
	case characterSpeciesTiefling:
		characterBuildClearVersatile(build)
		build.FiendishLegacy = requestedFiendish
		characterFillEnumSeeded(&build.FiendishLegacy, characterLineageNames(options.lineages, "tiefling"), options.seed, "fiendishLegacy", &ignored)
	case characterSpeciesDragonborn:
		characterBuildClearVersatile(build)
		build.DraconicAncestry = requestedDraconic
		characterFillEnumSeeded(&build.DraconicAncestry, characterSpeciesOptionNames(options.speciesOptions), options.seed, "draconicAncestry", &ignored)
	case characterSpeciesGoliath:
		characterBuildClearVersatile(build)
		build.GiantAncestry = requestedGiant
		characterFillEnumSeeded(&build.GiantAncestry, characterSpeciesOptionNames(options.speciesOptions), options.seed, "giantAncestry", &ignored)
	default:
		characterBuildClearVersatile(build)
	}
	if len(options.magicInitiateCantrips) > 0 {
		blocked := characterBuildChosenSpells(build, species, options.subclass, level)
		cantripOptions := characterSpellsWithout(options.magicInitiateCantrips, blocked)
		spellOptions := characterSpellsWithout(options.magicInitiateSpells, blocked)
		if !characterExactOptionsValid(build.MagicInitiateCantrips, cantripOptions, 2) {
			build.MagicInitiateCantrips = characterFirstUnusedOptionsSeeded(cantripOptions, blocked, 2, options.seed, "magicInitiateCantrips")
		}
		characterFillEnumSeeded(&build.MagicInitiateSpell, spellOptions, options.seed, "magicInitiateSpell", &ignored)
		characterFillEnumSeeded(&build.MagicInitiateAbility, options.magicInitiateAbilities, options.seed, "magicInitiateAbility", &ignored)
	} else {
		build.MagicInitiateCantrips = nil
		build.MagicInitiateSpell = ""
		build.MagicInitiateAbility = ""
	}
}

func characterSplitSpellBlocked(seen map[string]bool, build *CharacterBuild, species catalog.Species, subclass string, level int) map[string]bool {
	blocked := characterBuildChosenSpells(build, species, subclass, level)
	for name := range seen {
		blocked[name] = true
	}
	return blocked
}

func characterBuildChosenSpells(build *CharacterBuild, species catalog.Species, subclass string, level int) map[string]bool {
	blocked := characterFixedSpellChoices(species, subclass, level)
	for _, name := range build.Cantrips {
		blocked[name] = true
	}
	for _, name := range build.PreparedSpells {
		blocked[name] = true
	}
	return blocked
}

func characterCanonicalOrEmpty(value string, options []string) string {
	if canonical, ok := characterCanonicalOption(value, options); ok {
		return canonical
	}
	return ""
}

func characterRequestFeat(requested string, options []string, build *CharacterBuild, seed int64) string {
	blocked := map[string]bool{}
	for _, choice := range build.AbilityScoreImprovements {
		if choice.Feat != "" && choice.Feat != characterFeatureAbilityScoreImprovement {
			blocked[strings.ToLower(choice.Feat)] = true
		}
	}
	if canonical, ok := characterCanonicalOption(requested, options); ok && !blocked[strings.ToLower(canonical)] {
		return canonical
	}
	candidates := make([]string, 0, len(options))
	for _, option := range options {
		if !blocked[strings.ToLower(option)] {
			candidates = append(candidates, option)
		}
	}
	return characterSeededOption(candidates, seed, "versatileFeat")
}

func characterBuildClearVersatile(build *CharacterBuild) {
	build.VersatileFeat = ""
	build.VersatileMagicInitiateList = ""
	build.VersatileMagicInitiateCantrips = nil
	build.VersatileMagicInitiateSpell = ""
	build.VersatileMagicInitiateAbility = ""
}

func characterBuildFillVersatileMagicInitiate(background catalog.Background, level int, species catalog.Species, subclass string, build *CharacterBuild, seed int64, violations *int) {
	if !strings.EqualFold(build.VersatileFeat, characterFeatMagicInitiate) {
		build.VersatileMagicInitiateList = ""
		build.VersatileMagicInitiateCantrips = nil
		build.VersatileMagicInitiateSpell = ""
		build.VersatileMagicInitiateAbility = ""
		return
	}
	lists := characterMagicInitiateListChoices(background)
	characterFillEnumSeeded(&build.VersatileMagicInitiateList, lists, seed, "versatileMagicInitiateList", violations)
	list, _ := characterCanonicalOption(build.VersatileMagicInitiateList, lists)
	blocked := characterBuildChosenSpells(build, species, subclass, level)
	cantripOptions := characterSpellsWithout(characterSpellsForList(list, level, true), blocked)
	if !characterExactOptionsValid(build.VersatileMagicInitiateCantrips, cantripOptions, 2) {
		(*violations)++
		build.VersatileMagicInitiateCantrips = characterFirstUnusedOptions(cantripOptions, blocked, 2)
	}
	spellOptions := characterSpellsWithout(characterSpellsForList(list, level, false), blocked)
	characterFillEnumSeeded(&build.VersatileMagicInitiateSpell, spellOptions, seed, "versatileMagicInitiateSpell", violations)
	characterFillEnumSeeded(&build.VersatileMagicInitiateAbility, []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma}, seed, "versatileMagicInitiateAbility", violations)
}

func characterBuildCorrectChoices(class catalog.Class, species catalog.Species, background catalog.Background, subclass string, level int, options characterBuildOptions, build *CharacterBuild, fillDefaults bool, violations *int) {
	characterBuildFillRequestUnconstrained(class, species, background, level, options, build)
	characterBuildSanitizeSelections(class, species, level, options, build, violations)
	characterBuildSanitizeAbilityChoices(background, level, options, build, violations)
	if fillDefaults {
		characterBuildFillDefaults(class, species, background, subclass, level, options, build, violations)
	} else {
		characterCountMissingSelections(class, species, level, options, build, violations)
	}
	if len(options.fightingStyles) > 0 {
		style, ok := characterCanonicalOption(build.FightingStyle, options.fightingStyles)
		if !ok {
			(*violations)++
			style = options.fightingStyles[0]
		}
		build.FightingStyle = style
	}
	if options.masteryCount > 0 {
		values, countViolations := characterCorrectList(build.WeaponMastery, options.weaponMastery, options.masteryCount)
		*violations += countViolations
		build.WeaponMastery = values
	}
	if options.metamagicCount > 0 {
		values, countViolations := characterCorrectList(build.Metamagic, options.metamagic, options.metamagicCount)
		*violations += countViolations
		build.Metamagic = values
	}
	if options.invocationCount > 0 {
		build.Invocations = characterValidInvocations(build, class, level, options, violations)
	}
	if options.skillCount > 0 {
		values, countViolations := characterCorrectList(build.Skills, options.skills, options.skillCount)
		*violations += countViolations
		build.Skills = values
	}
	characterFillRequestUnconstrainedSkillsFromBuild(class, species, background, level, build, options.seed)
	if options.cantripCount > 0 {
		values, countViolations := characterCorrectList(build.Cantrips, options.cantrips, options.cantripCount)
		*violations += countViolations
		build.Cantrips = values
	}
	if options.preparedCount > 0 {
		values, countViolations := characterCorrectList(build.PreparedSpells, options.prepared, options.preparedCount)
		*violations += countViolations
		build.PreparedSpells = values
	}
	if options.expertiseCount > 0 {
		values, countViolations := characterCorrectList(build.Expertise, options.expertise, options.expertiseCount)
		*violations += countViolations
		build.Expertise = values
	}
	values, countViolations := characterCorrectList(build.Languages, characterLanguages, 2)
	*violations += countViolations
	build.Languages = values
	if options.toolCount > 0 {
		values, countViolations := characterCorrectList(build.Tools, options.tools, options.toolCount)
		*violations += countViolations
		build.Tools = values
	}
	if class.Name == characterClassNameRanger && level >= 2 {
		values, countViolations := characterCorrectList(build.DeftExplorerLanguages, characterLanguages, 2)
		*violations += countViolations
		build.DeftExplorerLanguages = values
	}
	if _, ok := characterBackgroundMagicInitiateList(background); ok {
		ignored := 0
		values, _ := characterCorrectList(build.MagicInitiateCantrips, options.magicInitiateCantrips, 2)
		build.MagicInitiateCantrips = values
		values, _ = characterCorrectList([]string{build.MagicInitiateSpell}, options.magicInitiateSpells, 1)
		build.MagicInitiateSpell = characterFirstValue(values)
		characterSanitizeEnum(&build.MagicInitiateAbility, []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma}, &ignored)
	}
}

func characterFirstValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

//nolint:gocyclo
func characterBuildSanitizeSelections(class catalog.Class, species catalog.Species, level int, options characterBuildOptions, build *CharacterBuild, violations *int) {
	if build.Class != "" && !strings.EqualFold(build.Class, class.Name) {
		(*violations)++
		build.Class = class.Name
	}
	if len(species.Sizes) > 1 {
		characterSanitizeEnum(&build.Size, species.Sizes, violations)
	} else {
		characterClearEnum(&build.Size, violations)
	}
	if len(options.classEquipment) > 0 {
		characterSanitizeEnum(&build.ClassEquipment, options.classEquipment, violations)
	} else {
		characterClearEnum(&build.ClassEquipment, violations)
	}
	if len(options.backgroundEquipment) > 0 {
		characterSanitizeEnum(&build.BackgroundEquipment, options.backgroundEquipment, violations)
	} else {
		characterClearEnum(&build.BackgroundEquipment, violations)
	}
	if options.skillCount == 0 {
		characterClearOptions(&build.Skills, violations)
	}
	if options.cantripCount == 0 {
		characterClearOptions(&build.Cantrips, violations)
	}
	if options.preparedCount == 0 {
		characterClearOptions(&build.PreparedSpells, violations)
	}
	if options.expertiseCount == 0 {
		characterClearOptions(&build.Expertise, violations)
	}
	if options.toolCount == 0 {
		characterClearOptions(&build.Tools, violations)
	}
	if options.masteryCount == 0 {
		characterClearOptions(&build.WeaponMastery, violations)
	}
	if options.metamagicCount == 0 {
		characterClearOptions(&build.Metamagic, violations)
	}
	if options.invocationCount == 0 {
		characterClearOptions(&build.Invocations, violations)
	}
	if len(options.fightingStyles) == 0 {
		characterClearEnum(&build.FightingStyle, violations)
	} else {
		characterSanitizeEnum(&build.FightingStyle, options.fightingStyles, violations)
	}
	if species.Name == characterSpeciesHuman {
		characterSanitizeEnum(&build.Skillful, characterSkills, violations)
		characterSanitizeEnum(&build.VersatileFeat, options.originFeats, violations)
		if !strings.EqualFold(build.VersatileFeat, characterFeatMagicInitiate) {
			characterClearEnum(&build.VersatileMagicInitiateList, violations)
			characterClearOptions(&build.VersatileMagicInitiateCantrips, violations)
			characterClearEnum(&build.VersatileMagicInitiateSpell, violations)
			characterClearEnum(&build.VersatileMagicInitiateAbility, violations)
		}
	} else {
		characterClearEnum(&build.Skillful, violations)
		characterClearEnum(&build.VersatileFeat, violations)
		characterClearEnum(&build.VersatileMagicInitiateList, violations)
		characterClearOptions(&build.VersatileMagicInitiateCantrips, violations)
		characterClearEnum(&build.VersatileMagicInitiateSpell, violations)
		characterClearEnum(&build.VersatileMagicInitiateAbility, violations)
	}
	if species.Name == characterSpeciesElf {
		characterSanitizeEnum(&build.KeenSenses, []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival}, violations)
		characterSanitizeEnum(&build.ElvenLineage, characterLineageNames(options.lineages, "elf"), violations)
	} else {
		characterClearEnum(&build.KeenSenses, violations)
		characterClearEnum(&build.ElvenLineage, violations)
	}
	if species.Name == characterSpeciesGnome {
		characterSanitizeEnum(&build.GnomishLineage, characterLineageNames(options.lineages, "gnome"), violations)
	} else {
		characterClearEnum(&build.GnomishLineage, violations)
	}
	if species.Name == characterSpeciesTiefling {
		characterSanitizeEnum(&build.FiendishLegacy, characterLineageNames(options.lineages, "tiefling"), violations)
	} else {
		characterClearEnum(&build.FiendishLegacy, violations)
	}
	if species.Name == characterSpeciesDragonborn {
		characterSanitizeEnum(&build.DraconicAncestry, characterSpeciesOptionNames(options.speciesOptions), violations)
	} else {
		characterClearEnum(&build.DraconicAncestry, violations)
	}
	if species.Name == characterSpeciesGoliath {
		characterSanitizeEnum(&build.GiantAncestry, characterSpeciesOptionNames(options.speciesOptions), violations)
	} else {
		characterClearEnum(&build.GiantAncestry, violations)
	}
	if class.Name == characterClassNameCleric {
		characterSanitizeEnum(&build.DivineOrder, options.divineOrder, violations)
		if characterHasFeature(class, level, characterFeatureBlessedStrikes) {
			characterSanitizeEnum(&build.BlessedStrike, options.blessedStrike, violations)
		} else {
			characterClearEnum(&build.BlessedStrike, violations)
		}
	} else {
		characterClearEnum(&build.DivineOrder, violations)
		characterClearEnum(&build.BlessedStrike, violations)
	}
	if class.Name == characterClassNameDruid {
		characterSanitizeEnum(&build.PrimalOrder, options.primalOrder, violations)
	} else {
		characterClearEnum(&build.PrimalOrder, violations)
	}
	if len(options.circleTerrain) > 0 {
		characterSanitizeEnum(&build.CircleTerrain, options.circleTerrain, violations)
	} else {
		characterClearEnum(&build.CircleTerrain, violations)
	}
	if options.epicBoonCount > 0 {
		characterSanitizeEnum(&build.EpicBoon, options.epicBoons, violations)
	} else {
		characterClearEnum(&build.EpicBoon, violations)
	}
	if class.Name == characterClassNameRogue {
		characterSanitizeEnum(&build.ThievesCantLanguage, characterLanguages, violations)
	} else {
		characterClearEnum(&build.ThievesCantLanguage, violations)
	}
	if class.Name == characterClassNameRanger && level >= 2 {
		characterSanitizeEnum(&build.DeftExplorerSkill, options.deftExplorerSkills, violations)
	} else {
		characterClearEnum(&build.DeftExplorerSkill, violations)
	}
	if class.Name != characterClassNameRanger || level < 2 {
		characterClearOptions(&build.DeftExplorerLanguages, violations)
	}
	if class.Name == characterClassNameBarbarian && characterHasFeature(class, level, "Primal Knowledge") {
		characterSanitizeEnum(&build.PrimalKnowledge, options.skills, violations)
	} else {
		characterClearEnum(&build.PrimalKnowledge, violations)
	}
	if class.Name == characterClassNameWizard && level >= 2 {
		characterSanitizeEnum(&build.Scholar, options.scholarSkills, violations)
	} else {
		characterClearEnum(&build.Scholar, violations)
	}
}

func characterSanitizeEnum(field *string, options []string, violations *int) {
	if *field == "" {
		return
	}
	canonical, ok := characterCanonicalOption(*field, options)
	if ok {
		*field = canonical
		return
	}
	(*violations)++
	if len(options) > 0 {
		*field = options[0]
	} else {
		*field = ""
	}
}

func characterClearEnum(field *string, violations *int) {
	if *field == "" {
		return
	}
	(*violations)++
	*field = ""
}

func characterClearOptions(values *[]string, violations *int) {
	if len(*values) == 0 {
		return
	}
	(*violations)++
	*values = nil
}

//nolint:gocyclo
func characterBuildFillDefaults(class catalog.Class, species catalog.Species, background catalog.Background, subclass string, level int, options characterBuildOptions, build *CharacterBuild, violations *int) {
	if build.Class == "" {
		build.Class = class.Name
	}
	if len(options.classEquipment) > 0 {
		characterFillEnumSeeded(&build.ClassEquipment, options.classEquipment, options.seed, "classEquipment", violations)
	}
	if len(options.backgroundEquipment) > 0 {
		characterFillEnumSeeded(&build.BackgroundEquipment, options.backgroundEquipment, options.seed, "backgroundEquipment", violations)
	}
	if len(options.fightingStyles) == 0 {
		build.FightingStyle = ""
	}
	if options.masteryCount == 0 {
		build.WeaponMastery = nil
	}
	if options.metamagicCount == 0 {
		build.Metamagic = nil
	}
	if options.invocationCount == 0 {
		build.Invocations = nil
	}
	if options.epicBoonCount == 0 {
		build.EpicBoon = ""
	}
	if len(options.circleTerrain) == 0 {
		build.CircleTerrain = ""
	}
	if species.Name != characterSpeciesHuman {
		build.Skillful = ""
		build.VersatileFeat = ""
		build.VersatileMagicInitiateList = ""
		build.VersatileMagicInitiateCantrips = nil
		build.VersatileMagicInitiateSpell = ""
		build.VersatileMagicInitiateAbility = ""
	}
	if species.Name != characterSpeciesElf {
		build.KeenSenses = ""
		build.ElvenLineage = ""
	}
	if species.Name != characterSpeciesGnome {
		build.GnomishLineage = ""
	}
	if species.Name != characterSpeciesTiefling {
		build.FiendishLegacy = ""
	}
	if species.Name != characterSpeciesDragonborn {
		build.DraconicAncestry = ""
	}
	if species.Name != characterSpeciesGoliath {
		build.GiantAncestry = ""
	}
	if class.Name != characterClassNameCleric {
		build.DivineOrder = ""
		build.BlessedStrike = ""
	}
	if class.Name != characterClassNameDruid {
		build.PrimalOrder = ""
	}
	if class.Name != characterClassNameRogue {
		build.ThievesCantLanguage = ""
	}
	if class.Name != characterClassNameRanger {
		build.DeftExplorerSkill = ""
		build.DeftExplorerLanguages = nil
	}
	if class.Name != characterClassNameBarbarian {
		build.PrimalKnowledge = ""
	}
	if class.Name != characterClassNameWizard {
		build.Scholar = ""
	}
	if options.asiCount > 0 {
		usedFeats := map[string]bool{}
		if backgroundFeat, ok := findFeat(catalog.MustLoadFeats().Feats, background.FeatID); ok && !backgroundFeat.Repeatable {
			usedFeats[strings.ToLower(backgroundFeat.Name)] = true
		}
		choices := make([]CharacterAbilityChoice, 0, options.asiCount)
		for _, choice := range build.AbilityScoreImprovements {
			if len(choices) >= options.asiCount {
				(*violations)++
				continue
			}
			name := choice.Feat
			if name == "" || name == characterFeatureAbilityScoreImprovement {
				choices = append(choices, choice)
				continue
			}
			feat, ok := characterFeatByName(name)
			key := strings.ToLower(name)
			if !ok || feat.MinimumLevel > level || (!feat.Repeatable && usedFeats[key]) {
				(*violations)++
				choices = append(choices, CharacterAbilityChoice{Feat: characterFeatureAbilityScoreImprovement, Ability: characterAbilityStrength})
				continue
			}
			usedFeats[key] = true
			choice.Feat = feat.Name
			choices = append(choices, choice)
		}
		for len(choices) < options.asiCount {
			(*violations)++
			choices = append(choices, CharacterAbilityChoice{Feat: characterFeatureAbilityScoreImprovement, Ability: characterAbilityStrength})
		}
		build.AbilityScoreImprovements = choices
	}
	characterFillEnum(&build.FightingStyle, options.fightingStyles, violations)
	usedSkills := map[string]bool{}
	for _, skill := range background.Skills {
		usedSkills[skill] = true
	}
	for _, skill := range build.Skills {
		usedSkills[skill] = true
	}
	if class.Name == characterClassNameCleric {
		characterFillEnum(&build.DivineOrder, options.divineOrder, violations)
		if characterHasFeature(class, level, characterFeatureBlessedStrikes) {
			characterFillEnum(&build.BlessedStrike, options.blessedStrike, violations)
		} else {
			build.BlessedStrike = ""
		}
	}
	if class.Name == characterClassNameDruid {
		characterFillEnum(&build.PrimalOrder, options.primalOrder, violations)
	}
	if len(options.circleTerrain) > 0 {
		characterFillEnum(&build.CircleTerrain, options.circleTerrain, violations)
	}
	if options.epicBoonCount > 0 {
		characterFillEnum(&build.EpicBoon, options.epicBoons, violations)
	}
	if class.Name == characterClassNameRogue {
		characterFillEnum(&build.ThievesCantLanguage, characterLanguages, violations)
	}
	if class.Name == characterClassNameRanger && level >= 2 {
		characterFillLanguages(&build.DeftExplorerLanguages, 2, violations)
	}
	if class.Name == characterClassNameBarbarian && characterHasFeature(class, level, "Primal Knowledge") {
		characterFillUnusedEnum(&build.PrimalKnowledge, options.skills, usedSkills, violations)
	}
	if class.Name == characterClassNameWizard && level >= 2 {
		characterFillProficientSkill(&build.Scholar, options.scholarSkills, background, build, violations)
	}
}

func characterFillProficientSkill(field *string, options []string, background catalog.Background, build *CharacterBuild, violations *int) {
	proficient := map[string]bool{}
	for _, skill := range background.Skills {
		proficient[skill] = true
	}
	for _, skill := range build.Skills {
		proficient[skill] = true
	}
	for _, skill := range []string{build.Skillful, build.KeenSenses, build.PrimalKnowledge} {
		if skill != "" {
			proficient[skill] = true
		}
	}
	if canonical, ok := characterCanonicalOption(*field, options); ok && proficient[canonical] {
		*field = canonical
		return
	}
	(*violations)++
	*field = ""
	for _, option := range options {
		if proficient[option] {
			*field = option
			return
		}
	}
}

func characterFillEnum(field *string, options []string, violations *int) {
	if len(options) == 0 {
		return
	}
	canonical, ok := characterCanonicalOption(*field, options)
	if ok {
		*field = canonical
		return
	}
	(*violations)++
	*field = options[0]
}

func characterFillUnusedEnum(field *string, options []string, used map[string]bool, violations *int) {
	if len(options) == 0 {
		return
	}
	value := *field
	if canonical, ok := characterCanonicalOption(value, options); ok && !used[canonical] {
		*field = canonical
		used[canonical] = true
		return
	}
	(*violations)++
	*field = characterFirstUnusedOption(options, used)
	if *field != "" {
		used[*field] = true
	}
}

func characterFillLanguages(values *[]string, count int, violations *int) {
	used := map[string]bool{characterLanguageCommon: true}
	kept := make([]string, 0, count)
	for _, value := range *values {
		canonical, ok := characterCanonicalOption(value, characterLanguages)
		if !ok || used[canonical] {
			(*violations)++
			continue
		}
		used[canonical] = true
		kept = append(kept, canonical)
	}
	for len(kept) < count {
		candidate := characterFirstUnusedOption(characterLanguages, used)
		if candidate == "" {
			break
		}
		kept = append(kept, candidate)
		used[candidate] = true
		(*violations)++
	}
	*values = kept
}

func characterExactOptionsValid(values, options []string, count int) bool {
	if len(values) != count {
		return false
	}
	seen := map[string]bool{}
	for _, value := range values {
		canonical, ok := characterCanonicalOption(value, options)
		if !ok || seen[canonical] {
			return false
		}
		seen[canonical] = true
	}
	return true
}

func characterFirstUnusedOption(values []string, used map[string]bool) string {
	for _, value := range values {
		if !used[value] {
			return value
		}
	}
	return ""
}

func characterFirstUnusedOptions(values []string, used map[string]bool, count int) []string {
	out := make([]string, 0, count)
	for _, value := range values {
		if len(out) >= count {
			break
		}
		if used[value] {
			continue
		}
		out = append(out, value)
		used[value] = true
	}
	return out
}

func characterCanonicalOption(value string, options []string) (string, bool) {
	for _, option := range options {
		if strings.EqualFold(value, option) {
			return option, true
		}
	}
	return "", false
}

func characterBuildInventory(class catalog.Class, background catalog.Background, build *CharacterBuild, gear []string, strength int, violations *int) ([]any, int) {
	backgroundIndex := characterBuildBackgroundIndex(background, build, violations)
	legal := characterConceptGearLegal(class, gear)
	if index := characterConceptOptionIndex(class, legal); index >= 0 {
		return characterInventoryAt(class, background, index, backgroundIndex)
	}
	goldIndex := characterConceptGoldIndex(class)
	if len(legal) > 0 && goldIndex >= 0 {
		return characterGoldInventory(class, background, goldIndex, backgroundIndex, legal, strength)
	}
	classIndex := characterBuildClassIndex(class, build, violations)
	if goldIndex >= 0 && classIndex == goldIndex {
		return characterGoldInventory(class, background, goldIndex, backgroundIndex, nil, strength)
	}
	return characterInventoryAt(class, background, classIndex, backgroundIndex)
}

func characterBuildBackgroundIndex(background catalog.Background, build *CharacterBuild, violations *int) int {
	if len(background.Equipment) > 1 && build.BackgroundEquipment == "" {
		(*violations)++
	}
	index := 0
	if build.BackgroundEquipment != "" {
		found := false
		for candidate, equipment := range background.Equipment {
			if strings.EqualFold(equipment.Label, build.BackgroundEquipment) {
				index = candidate
				found = true
			}
		}
		if !found {
			*violations++
		}
	}
	return index
}

func characterBuildClassIndex(class catalog.Class, build *CharacterBuild, violations *int) int {
	if len(class.StartingEquipment) > 1 && build.ClassEquipment == "" {
		(*violations)++
	}
	index := 0
	if build.ClassEquipment != "" {
		found := false
		for candidate, equipment := range class.StartingEquipment {
			if strings.EqualFold(equipment.Label, build.ClassEquipment) {
				index = candidate
				found = true
			}
		}
		if !found {
			*violations++
		}
	}
	return index
}

func characterBuildEffect(background catalog.Background, build *CharacterBuild, violations *int) characterFeatEffect {
	effect := characterFeatEffectFor(background.FeatID)
	add := func(name string) {
		if name == "" {
			return
		}
		feat, ok := characterFeatByName(name)
		if !ok {
			*violations++
			return
		}
		next := characterFeatEffectFor(feat.ID)
		effect.AC += next.AC
		effect.RangedAttack += next.RangedAttack
		effect.Initiative = effect.Initiative || next.Initiative
	}
	add(build.FightingStyle)
	add(build.VersatileFeat)
	add(build.EpicBoon)
	for _, choice := range build.AbilityScoreImprovements {
		add(choice.Feat)
	}
	return effect
}

func characterMasterySet(build *CharacterBuild) map[string]bool {
	out := map[string]bool{}
	for _, weapon := range build.WeaponMastery {
		out[strings.ToLower(weapon)] = true
	}
	return out
}

func characterAttacksWithMastery(inventory []any, rangedAttackBonus int, class catalog.Class, level int, mastery map[string]bool) []any {
	var attacks []any
	seen := map[string]bool{}
	for _, raw := range inventory {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name, _ := item[characterKeyName].(string)
		if seen[name] {
			continue
		}
		weapon, ok := characterWeapon(name)
		if !ok {
			continue
		}
		seen[name] = true
		attacks = append(attacks, characterWeaponAttackWithMastery(weapon, rangedAttackBonus, class, level, mastery))
		if len(attacks) >= 10 {
			break
		}
	}
	if len(attacks) == 0 || (class.Name == characterClassNameMonk && len(attacks) < 10) {
		attacks = append(attacks, characterUnarmedAttack(class, level))
	}
	return attacks
}

func characterWeaponAttackWithMastery(weapon catalog.Weapon, rangedAttackBonus int, class catalog.Class, level int, mastery map[string]bool) map[string]any {
	attack := characterWeaponAttack(weapon, rangedAttackBonus, class, level)
	attack[characterKeyNotes] = characterWeaponNotesWithMastery(weapon, class, level, mastery)
	return attack
}

func characterWeaponNotesWithMastery(weapon catalog.Weapon, class catalog.Class, level int, mastery map[string]bool) string {
	notes := characterWeaponNotes(weapon, class, level)
	if mastery[strings.ToLower(weapon.Name)] {
		notes = "Mastery: " + weapon.Mastery
		for _, property := range weapon.Properties {
			switch property.ID {
			case "ammunition":
				notes += "; Ammunition"
			case "thrown":
				notes += "; Thrown"
			case "versatile":
				notes += "; Versatile (" + property.VersatileDamage + ")"
			case "two_handed":
				notes += "; Two-handed"
			}
		}
	}
	return notes
}

//nolint:gocyclo
func characterBuildSpells(selection Selection, class catalog.Class, species catalog.Species, background catalog.Background, subclass string, level int, build *CharacterBuild, fillDefaults bool, violations *int) []any {
	entries := characterSpells(species, subclass, level)
	seen := map[string]bool{}
	for _, raw := range entries {
		if record, ok := raw.(map[string]any); ok {
			if name, ok := record[characterKeyName].(string); ok {
				seen[name] = true
			}
		}
	}
	type grantedSpell struct {
		name  string
		level int
	}
	var dynamic []grantedSpell
	add := func(name string, spellLevel int) {
		if name == "" || seen[name] {
			return
		}
		spell, ok := characterSpell(name)
		if !ok {
			*violations++
			return
		}
		seen[name] = true
		entries = append(entries, map[string]any{
			characterKeyName: name, characterKeyLevel: spell.Level, "prepared": 1,
			"concentration": boolInt(spell.Concentration), "ritual": boolInt(spell.Ritual), characterKeyNotes: "",
		})
	}
	grant := func(name string, spellLevel int) {
		if name != "" {
			dynamic = append(dynamic, grantedSpell{name: name, level: spellLevel})
		}
	}
	lineageName := ""
	switch species.Name {
	case characterSpeciesElf:
		lineageName = build.ElvenLineage
	case characterSpeciesGnome:
		lineageName = build.GnomishLineage
	case characterSpeciesTiefling:
		lineageName = build.FiendishLegacy
	}
	if lineageName != "" {
		found := false
		for _, lineage := range catalog.MustLoadSpecies().Lineages {
			if lineage.SpeciesID != species.ID || !strings.EqualFold(lineage.Name, lineageName) {
				continue
			}
			found = true
			for _, granted := range lineage.Spells {
				if granted.Level <= level {
					grant(granted.Name, granted.Level)
				}
			}
		}
		if !found {
			*violations++
		}
	}
	if build.CircleTerrain != "" {
		found := false
		for _, candidate := range catalog.MustLoadSubclasses().Subclasses {
			if candidate.Name != subclass {
				continue
			}
			for _, option := range candidate.SpellOptions {
				if strings.EqualFold(option, build.CircleTerrain) {
					found = true
					break
				}
			}
			if found {
				for _, prepared := range candidate.PreparedSpells {
					if prepared.ClassLevel <= level && strings.EqualFold(prepared.Option, build.CircleTerrain) {
						grant(prepared.Name, prepared.ClassLevel)
					}
				}
			}
			break
		}
		if !found {
			*violations++
		}
	}
	if list, ok := characterBackgroundMagicInitiateList(background); ok {
		blocked := characterSplitSpellBlocked(seen, build, species, subclass, level)
		cantripOptions := characterSpellsWithout(characterSpellsForList(list, level, true), blocked)
		if !characterExactOptionsValid(build.MagicInitiateCantrips, cantripOptions, 2) {
			build.MagicInitiateCantrips = characterFirstUnusedOptionsSeeded(cantripOptions, blocked, 2, selection.Seed, "magicInitiateCantrips")
		}
		cantrips, _ := characterCorrectList(build.MagicInitiateCantrips, cantripOptions, 2)
		build.MagicInitiateCantrips = cantrips
		for _, name := range cantrips {
			grant(name, 0)
		}
		spellOptions := characterSpellsWithout(characterSpellsForList(list, level, false), blocked)
		ignored := 0
		characterFillEnumSeeded(&build.MagicInitiateSpell, spellOptions, selection.Seed, "magicInitiateSpell", &ignored)
		spells, _ := characterCorrectList([]string{build.MagicInitiateSpell}, spellOptions, 1)
		build.MagicInitiateSpell = characterFirstValue(spells)
		for _, name := range spells {
			grant(name, 1)
		}
		if _, ok := characterCanonicalOption(build.MagicInitiateAbility, []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma}); !ok {
			build.MagicInitiateAbility = characterAbilityIntelligence
		}
	} else {
		build.MagicInitiateCantrips = nil
		build.MagicInitiateSpell = ""
		build.MagicInitiateAbility = ""
	}
	versatileBlocked := characterSplitSpellBlocked(seen, build, species, subclass, level)
	_, versatileCantrips, versatileSpell := characterVersatileMagicInitiate(build, background, level, versatileBlocked, violations)
	for _, name := range versatileCantrips {
		grant(name, 0)
	}
	if versatileSpell != "" {
		grant(versatileSpell, 1)
	}
	options := characterBuildOptionsFor(selection, class)
	dynamicCantrips := map[string]bool{}
	dynamicPrepared := map[string]bool{}
	for _, spell := range dynamic {
		if spell.level == 0 {
			if fillDefaults || options.blockedCantrips[spell.name] {
				dynamicCantrips[spell.name] = true
			}
			continue
		}
		if fillDefaults || options.blockedPrepared[spell.name] {
			dynamicPrepared[spell.name] = true
		}
	}
	options.cantrips = characterSpellsWithout(options.cantrips, dynamicCantrips)
	options.prepared = characterSpellsWithout(options.prepared, dynamicPrepared)
	cantrips, countViolations := characterCorrectList(build.Cantrips, options.cantrips, options.cantripCount)
	*violations += countViolations
	for _, name := range cantrips {
		add(name, 0)
	}
	prepared, countViolations := characterCorrectList(build.PreparedSpells, options.prepared, options.preparedCount)
	*violations += countViolations
	for _, name := range prepared {
		add(name, 0)
	}
	for _, spell := range dynamic {
		add(spell.name, spell.level)
	}
	return entries
}

func characterBackgroundMagicInitiateList(background catalog.Background) (string, bool) {
	feat, ok := findFeat(catalog.MustLoadFeats().Feats, background.FeatID)
	if !ok || feat.ID != characterFeatMagicInitiateID || background.FeatOption == "" {
		return "", false
	}
	return background.FeatOption, true
}

func characterSpell(name string) (catalog.Spell, bool) {
	for _, spell := range catalog.MustLoadSpells().Spells {
		if strings.EqualFold(spell.Name, name) {
			return spell, true
		}
	}
	return catalog.Spell{}, false
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func characterBuildFeatures(class catalog.Class, species catalog.Species, background catalog.Background, subclass string, level int, build *CharacterBuild) []any {
	seen := map[string]bool{}
	var out []any
	add := func(name, source string) {
		if name == "" || seen[name+"|"+source] {
			return
		}
		seen[name+"|"+source] = true
		out = append(out, map[string]any{characterKeyName: name, characterKeySource: source, characterKeyText: ""})
	}
	add(build.FightingStyle, class.Name)
	for _, choice := range build.AbilityScoreImprovements {
		if choice.Feat != "" && choice.Feat != characterFeatureAbilityScoreImprovement {
			add(choice.Feat, "Feat")
		}
	}
	add(build.EpicBoon, "Feat")
	for _, name := range build.Metamagic {
		add(name, class.Name)
	}
	for _, name := range build.Invocations {
		add(name, class.Name)
	}
	if species.Name == characterSpeciesDragonborn {
		add(build.DraconicAncestry, species.Name)
	}
	if species.Name == characterSpeciesElf {
		add(build.ElvenLineage, species.Name)
	}
	if species.Name == characterSpeciesGnome {
		add(build.GnomishLineage, species.Name)
	}
	if species.Name == characterSpeciesTiefling {
		add(build.FiendishLegacy, species.Name)
	}
	if species.Name == characterSpeciesGoliath {
		add(build.GiantAncestry, species.Name)
	}
	add(build.VersatileFeat, "Feat")
	add(build.DivineOrder, class.Name)
	add(build.PrimalOrder, class.Name)
	add(build.BlessedStrike, class.Name)
	add(build.CircleTerrain, subclass)
	return out
}

func characterBuildVersatileFeatChoices(background catalog.Background, build *CharacterBuild, violations *int) {
	if build.VersatileFeat == "" {
		return
	}
	feat, ok := characterFeatByName(build.VersatileFeat)
	if !ok {
		(*violations)++
		return
	}
	if feat.Repeatable {
		return
	}
	if backgroundFeat, ok := findFeat(catalog.MustLoadFeats().Feats, background.FeatID); ok && strings.EqualFold(backgroundFeat.Name, feat.Name) {
		(*violations)++
	}
	for _, choice := range build.AbilityScoreImprovements {
		if strings.EqualFold(choice.Feat, feat.Name) {
			(*violations)++
		}
	}
}

func characterConceptNotes(value string) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) > 600 {
		runes = runes[:600]
	}
	return string(runes)
}

func characterBuildSize(species catalog.Species, build *CharacterBuild, _ *int) string {
	if build.Size == "" {
		return characterSize(species)
	}
	canonical, ok := characterCanonicalOption(build.Size, species.Sizes)
	if !ok {
		return characterSize(species)
	}
	return characterUpperFirst(canonical)
}

func characterBuildLanguages(class catalog.Class, build *CharacterBuild, violations *int) string {
	parts := []string{characterLanguageCommon}
	used := map[string]bool{characterLanguageCommon: true}
	if class.Name == characterClassNameDruid {
		parts = append(parts, "Druidic")
		used["Druidic"] = true
	}
	base, countViolations := characterCorrectList(build.Languages, characterLanguages, 2)
	*violations += countViolations
	for _, language := range base {
		parts = append(parts, language)
		used[language] = true
	}
	if class.Name == characterClassNameRogue && build.ThievesCantLanguage != "" {
		options := characterSpellsWithout(characterLanguages, used)
		values, countViolations := characterCorrectList([]string{build.ThievesCantLanguage}, options, 1)
		*violations += countViolations
		if len(values) > 0 {
			parts = append(parts, "Thieves' Cant", values[0])
			used[values[0]] = true
		}
	}
	if class.Name == characterClassNameRanger && len(build.DeftExplorerLanguages) > 0 {
		options := characterSpellsWithout(characterLanguages, used)
		extra, countViolations := characterCorrectList(build.DeftExplorerLanguages, options, 2)
		*violations += countViolations
		parts = append(parts, extra...)
	}
	return strings.Join(parts, ", ")
}

func characterBuildTools(class catalog.Class, background catalog.Background, build *CharacterBuild, violations *int) string {
	options, count := characterLegalTools(class, background)
	blocked := map[string]bool{}
	var fixed []string
	for _, candidate := range []string{class.ToolProficiencies, background.ToolProficiency.Name} {
		if candidate == "" || strings.Contains(strings.ToLower(candidate), "choose") {
			continue
		}
		blocked[candidate] = true
		fixed = append(fixed, candidate)
	}
	options = characterSpellsWithout(options, blocked)
	chosen, countViolations := characterCorrectList(build.Tools, options, count)
	*violations += countViolations
	parts := make([]string, 0, len(chosen)+len(fixed))
	seen := map[string]bool{}
	add := func(value string) {
		if value == "" || seen[value] {
			return
		}
		seen[value] = true
		parts = append(parts, value)
	}
	for _, tool := range chosen {
		add(tool)
	}
	for _, tool := range fixed {
		add(tool)
	}
	if len(parts) == 0 {
		return characterValueNone
	}
	return strings.Join(parts, ", ")
}

func appendCharacterResource(values map[string]any, name string, max int, short, long bool) {
	resources, ok := values["resources"].(map[string]any)
	if !ok {
		return
	}
	list, ok := resources[characterKeyList].([]any)
	if !ok {
		return
	}
	for _, raw := range list {
		if record, ok := raw.(map[string]any); ok && record[characterKeyName] == name {
			return
		}
	}
	shortValue, longValue, noneValue := 0, 0, 0
	if short {
		shortValue = 1
	} else if long {
		longValue = 1
	} else {
		noneValue = 1
	}
	list = append(list, map[string]any{
		characterKeyName: name, "max": max, "used": 0,
		"rechargeShort": shortValue, "rechargeLong": longValue, "rechargeNone": noneValue,
	})
	values["resources"] = map[string]any{characterKeyList: list}
}

//nolint:gocyclo
func characterValidInvocations(build *CharacterBuild, class catalog.Class, level int, options characterBuildOptions, violations *int) []string {
	candidates := make([]catalog.Invocation, 0, len(build.Invocations))
	seen := map[string]bool{}
	for _, name := range build.Invocations {
		invocation, ok := characterInvocationByName(name)
		if !ok || invocation.MinimumLevel > level {
			(*violations)++
			continue
		}
		if seen[invocation.ID] {
			(*violations)++
			continue
		}
		seen[invocation.ID] = true
		candidates = append(candidates, invocation)
	}
	accepted := map[string]catalog.Invocation{}
	for {
		changed := false
		for _, invocation := range candidates {
			if _, ok := accepted[invocation.ID]; ok {
				continue
			}
			if characterInvocationPrerequisitesMet(invocation, build, accepted, class, level) {
				accepted[invocation.ID] = invocation
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	for _, invocation := range candidates {
		if _, ok := accepted[invocation.ID]; !ok {
			(*violations)++
		}
	}
	for _, name := range options.invocations {
		if len(accepted) >= options.invocationCount {
			break
		}
		invocation, ok := characterInvocationByName(name)
		if !ok {
			continue
		}
		if _, ok := accepted[invocation.ID]; ok {
			continue
		}
		if characterInvocationPrerequisitesMet(invocation, build, accepted, class, level) {
			accepted[invocation.ID] = invocation
			(*violations)++
		}
	}
	names := make([]string, 0, len(accepted))
	for _, invocation := range accepted {
		names = append(names, invocation.Name)
	}
	sort.Strings(names)
	return names
}

func characterInvocationByName(name string) (catalog.Invocation, bool) {
	for _, invocation := range catalog.MustLoadInvocations().Invocations {
		if strings.EqualFold(invocation.Name, name) {
			return invocation, true
		}
	}
	return catalog.Invocation{}, false
}

func characterInvocationPrerequisitesMet(invocation catalog.Invocation, build *CharacterBuild, accepted map[string]catalog.Invocation, class catalog.Class, level int) bool {
	for _, prerequisite := range invocation.Prerequisites {
		switch prerequisite.Type {
		case "pact":
			wanted := "Pact of the " + characterUpperFirst(prerequisite.Value)
			if !characterAcceptedInvocationNamed(accepted, wanted) {
				return false
			}
		case "invocation":
			if _, ok := accepted[prerequisite.Value]; !ok {
				return false
			}
		case "cantrip_damage", "cantrip_damage_range", "cantrip_attack":
			if !characterBuildMeetsCantripPrerequisite(build, class, level, prerequisite.Type) {
				return false
			}
		}
	}
	return true
}

func characterAcceptedInvocationNamed(accepted map[string]catalog.Invocation, name string) bool {
	for _, invocation := range accepted {
		if strings.EqualFold(invocation.Name, name) {
			return true
		}
	}
	return false
}

func characterBuildMeetsCantripPrerequisite(build *CharacterBuild, class catalog.Class, level int, prerequisiteType string) bool {
	options, _ := characterLegalCantrips(class, level)
	for _, name := range build.Cantrips {
		canonical, ok := characterCanonicalOption(name, options)
		if !ok {
			continue
		}
		for _, spell := range catalog.MustLoadSpells().Spells {
			if !strings.EqualFold(spell.Name, canonical) {
				continue
			}
			if !characterSpellHasTag(spell, characterKeyDamage) {
				continue
			}
			switch prerequisiteType {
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
	}
	return false
}

func characterSpellHasTag(spell catalog.Spell, tag string) bool {
	for _, candidate := range spell.Tags {
		if candidate == tag {
			return true
		}
	}
	return false
}

func characterVersatileMagicInitiate(build *CharacterBuild, background catalog.Background, level int, blocked map[string]bool, _ *int) (string, []string, string) {
	if !strings.EqualFold(build.VersatileFeat, characterFeatMagicInitiate) {
		return "", nil, ""
	}
	ignored := 0
	lists := characterMagicInitiateListChoices(background)
	characterFillEnum(&build.VersatileMagicInitiateList, lists, &ignored)
	list, _ := characterCanonicalOption(build.VersatileMagicInitiateList, lists)
	cantripOptions := characterSpellsWithout(characterSpellsForList(list, level, true), blocked)
	if !characterExactOptionsValid(build.VersatileMagicInitiateCantrips, cantripOptions, 2) {
		build.VersatileMagicInitiateCantrips = characterFirstUnusedOptions(cantripOptions, blocked, 2)
	}
	cantrips, _ := characterCorrectList(build.VersatileMagicInitiateCantrips, cantripOptions, 2)
	build.VersatileMagicInitiateCantrips = cantrips
	spellOptions := characterSpellsWithout(characterSpellsForList(list, level, false), blocked)
	characterFillEnum(&build.VersatileMagicInitiateSpell, spellOptions, &ignored)
	spell, _ := characterCanonicalOption(build.VersatileMagicInitiateSpell, spellOptions)
	build.VersatileMagicInitiateSpell = spell
	abilities := []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma}
	if _, ok := characterCanonicalOption(build.VersatileMagicInitiateAbility, abilities); !ok {
		build.VersatileMagicInitiateAbility = abilities[0]
	}
	return list, cantrips, spell
}

func characterMagicInitiateListChoices(background catalog.Background) []string {
	lists := []string{characterListCleric, characterListDruid, characterListWizard}
	if backgroundList, ok := characterBackgroundMagicInitiateList(background); ok {
		return characterOptionsExcept(lists, backgroundList)
	}
	return lists
}

func characterOptionsExcept(options []string, excluded string) []string {
	out := make([]string, 0, len(options))
	for _, option := range options {
		if !strings.EqualFold(option, excluded) {
			out = append(out, option)
		}
	}
	return out
}

const characterFeatureKeenSenses = "Keen Senses"

func characterFreeKeenSenses(class catalog.Class, background catalog.Background, build *CharacterBuild, used map[string]bool, keen []string, seed int64) {
	backgroundHas := func(skill string) bool {
		for _, name := range background.Skills {
			if name == skill {
				return true
			}
		}
		return false
	}
	var movable []string
	for _, skill := range build.Skills {
		for _, option := range keen {
			if skill == option && !backgroundHas(skill) {
				movable = append(movable, skill)
			}
		}
	}
	if len(movable) == 0 {
		return
	}
	moved := characterSeededOption(movable, seed, "keenSensesSwap")
	legal := characterLegalSkills(class, background)
	reserved := map[string]bool{}
	for skill := range used {
		reserved[skill] = true
	}
	delete(reserved, moved)
	for _, option := range keen {
		if option != moved {
			reserved[option] = true
		}
	}
	replacement := characterFirstUnusedOptionsSeeded(legal, reserved, 1, seed, "keenSensesClassSwap")
	if len(replacement) == 0 {
		return
	}
	next := make([]string, 0, len(build.Skills))
	for _, skill := range build.Skills {
		if skill != moved {
			next = append(next, skill)
		}
	}
	build.Skills = append(next, replacement...)
	delete(used, moved)
	used[replacement[0]] = true
}

const characterFeatureOathOfDevotionSpells = "Oath of Devotion Spells"

const characterOathOfDevotionSpellsText = "Always prepared, not counted against your prepared limit: L3 Protection from Evil and Good, Shield of Faith; L5 Aid, Zone of Truth; L9 Beacon of Hope, Dispel Magic; L13 Freedom of Movement, Guardian of Faith; L17 Commune, Flame Strike."

func characterRecordOathOfDevotionSpells(features []any) {
	for _, raw := range features {
		feature, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if name, _ := feature[characterKeyName].(string); name == characterFeatureOathOfDevotionSpells {
			feature[characterKeyText] = characterOathOfDevotionSpellsText
		}
	}
}

func characterRecordKeenSenses(features []any, build *CharacterBuild) {
	if build.KeenSenses == "" {
		return
	}
	for _, raw := range features {
		feature, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if name, _ := feature[characterKeyName].(string); name == characterFeatureKeenSenses {
			feature[characterKeyText] = "Chosen: " + build.KeenSenses
		}
	}
}
