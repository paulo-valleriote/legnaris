package generation

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"legnaris/backend/internal/sheet/catalog"
)

type CharacterBuild struct {
	Class                          string                   `json:"class"`
	Skills                         []string                 `json:"skills,omitempty"`
	Cantrips                       []string                 `json:"cantrips,omitempty"`
	PreparedSpells                 []string                 `json:"preparedSpells,omitempty"`
	FightingStyle                  string                   `json:"fightingStyle,omitempty"`
	WeaponMastery                  []string                 `json:"weaponMastery,omitempty"`
	Expertise                      []string                 `json:"expertise,omitempty"`
	Metamagic                      []string                 `json:"metamagic,omitempty"`
	Invocations                    []string                 `json:"invocations,omitempty"`
	AbilityScoreImprovements       []CharacterAbilityChoice `json:"abilityScoreImprovements,omitempty"`
	EpicBoon                       string                   `json:"epicBoon,omitempty"`
	ClassEquipment                 string                   `json:"classEquipment,omitempty"`
	BackgroundEquipment            string                   `json:"backgroundEquipment,omitempty"`
	Size                           string                   `json:"size,omitempty"`
	DraconicAncestry               string                   `json:"draconicAncestry,omitempty"`
	ElvenLineage                   string                   `json:"elvenLineage,omitempty"`
	GnomishLineage                 string                   `json:"gnomishLineage,omitempty"`
	FiendishLegacy                 string                   `json:"fiendishLegacy,omitempty"`
	GiantAncestry                  string                   `json:"giantAncestry,omitempty"`
	Skillful                       string                   `json:"skillful,omitempty"`
	KeenSenses                     string                   `json:"keenSenses,omitempty"`
	VersatileFeat                  string                   `json:"versatileFeat,omitempty"`
	VersatileMagicInitiateList     string                   `json:"versatileMagicInitiateList,omitempty"`
	VersatileMagicInitiateCantrips []string                 `json:"versatileMagicInitiateCantrips,omitempty"`
	VersatileMagicInitiateSpell    string                   `json:"versatileMagicInitiateSpell,omitempty"`
	VersatileMagicInitiateAbility  string                   `json:"versatileMagicInitiateAbility,omitempty"`
	PrimalKnowledge                string                   `json:"primalKnowledge,omitempty"`
	DivineOrder                    string                   `json:"divineOrder,omitempty"`
	PrimalOrder                    string                   `json:"primalOrder,omitempty"`
	BlessedStrike                  string                   `json:"blessedStrike,omitempty"`
	CircleTerrain                  string                   `json:"circleTerrain,omitempty"`
	Scholar                        string                   `json:"scholar,omitempty"`
	DeftExplorerSkill              string                   `json:"deftExplorerSkill,omitempty"`
	Languages                      []string                 `json:"languages,omitempty"`
	DeftExplorerLanguages          []string                 `json:"deftExplorerLanguages,omitempty"`
	ThievesCantLanguage            string                   `json:"thievesCantLanguage,omitempty"`
	Tools                          []string                 `json:"tools,omitempty"`
	MagicInitiateCantrips          []string                 `json:"magicInitiateCantrips,omitempty"`
	MagicInitiateSpell             string                   `json:"magicInitiateSpell,omitempty"`
	MagicInitiateAbility           string                   `json:"magicInitiateAbility,omitempty"`
}

type CharacterAbilityChoice struct {
	Feat    string `json:"feat"`
	Ability string `json:"ability,omitempty"`
}

type characterBuildOptions struct {
	class                  catalog.Class
	species                catalog.Species
	background             catalog.Background
	level                  int
	subclass               string
	speciesOpen            bool
	skills                 []string
	skillCount             int
	cantrips               []string
	cantripCount           int
	prepared               []string
	preparedCount          int
	fightingStyles         []string
	weaponMastery          []string
	masteryCount           int
	expertise              []string
	expertiseCount         int
	metamagic              []string
	metamagicCount         int
	invocations            []string
	invocationCount        int
	asiCount               int
	asiFeats               []string
	epicBoons              []string
	epicBoonCount          int
	classEquipment         []string
	backgroundEquipment    []string
	sizes                  []string
	speciesOptions         []catalog.SpeciesOption
	lineages               []catalog.Lineage
	originFeats            []string
	primalSkills           []string
	divineOrder            []string
	primalOrder            []string
	blessedStrike          []string
	circleTerrain          []string
	scholarSkills          []string
	deftExplorerSkills     []string
	tools                  []string
	toolCount              int
	languages              []string
	magicInitiateCantrips  []string
	magicInitiateSpells    []string
	magicInitiateAbilities []string
	blockedCantrips        map[string]bool
	blockedPrepared        map[string]bool
}

var characterLanguages = []string{
	"Common Sign Language", "Draconic", "Dwarvish", "Elvish", "Giant",
	"Gnomish", "Goblin", "Halfling", "Orc",
}

func characterBuildOptionsFor(selection Selection, class catalog.Class) characterBuildOptions {
	return characterBuildOptionsForMode(selection, class, true)
}

//nolint:gocyclo
func characterBuildOptionsForMode(selection Selection, class catalog.Class, filterSpells bool) characterBuildOptions {
	species, _ := findSpecies(catalog.MustLoadSpecies().Species, selection.Species)
	background, _ := findBackground(catalog.MustLoadBackgrounds().Backgrounds, selection.Background)
	level := selection.Level
	if level < 1 {
		level = 1
	}
	if level > 20 {
		level = 20
	}
	subclass := ""
	if selection.Class == class.Name {
		subclass = characterSubclass(selection, class, level)
	}
	options := characterBuildOptions{class: class, species: species, background: background, level: level, subclass: subclass, speciesOpen: species.Name == ""}
	options.skills = characterLegalSkills(class, background)
	options.skillCount = class.SkillChoices.Count
	options.cantrips, options.cantripCount = characterLegalCantrips(class, level)
	options.prepared, options.preparedCount = characterLegalPrepared(class, level)
	fixedBlocked := characterFixedSpellChoices(species, subclass, level)
	cantripOptional, preparedOptional, cantripLow, preparedLow := characterOptionalSpellChoices(species, background, subclass, level)
	cantripBlocked := map[string]bool{}
	preparedBlocked := map[string]bool{}
	for name := range fixedBlocked {
		cantripBlocked[name] = true
		preparedBlocked[name] = true
	}
	for name := range cantripOptional {
		cantripBlocked[name] = true
	}
	for name := range preparedOptional {
		preparedBlocked[name] = true
	}
	for name := range cantripLow {
		cantripBlocked[name] = true
	}
	for name := range preparedLow {
		preparedBlocked[name] = true
	}
	characterRelaxBlocked(options.cantrips, cantripBlocked, fixedBlocked, cantripLow, options.cantripCount)
	characterRelaxBlocked(options.prepared, preparedBlocked, fixedBlocked, preparedLow, options.preparedCount)
	options.blockedCantrips = cantripBlocked
	options.blockedPrepared = preparedBlocked
	if filterSpells {
		options.cantrips = characterFilterSpellChoices(options.cantrips, selection.Themes, characterSpellChoiceSeed(selection, true), options.cantripCount, cantripBlocked)
		options.prepared = characterFilterSpellChoices(options.prepared, selection.Themes, characterSpellChoiceSeed(selection, false), options.preparedCount, preparedBlocked)
	} else {
		options.cantrips = characterSpellsWithout(options.cantrips, cantripBlocked)
		options.prepared = characterSpellsWithout(options.prepared, preparedBlocked)
	}
	options.fightingStyles = characterLegalFightingStyles(class, level)
	options.weaponMastery, options.masteryCount = characterLegalWeaponMastery(class, level)
	options.expertise, options.expertiseCount = characterLegalExpertise(class, species, background, level)
	options.metamagic, options.metamagicCount = characterLegalMetamagic(class, level)
	options.invocations, options.invocationCount = characterLegalInvocations(class, level)
	options.asiCount = characterAbilityImprovementCount(class, level)
	options.asiFeats = characterLegalFeats(level)
	options.epicBoons, options.epicBoonCount = characterLegalEpicBoons(class, level)
	for _, equipment := range class.StartingEquipment {
		options.classEquipment = append(options.classEquipment, equipment.Label)
	}
	for _, equipment := range background.Equipment {
		options.backgroundEquipment = append(options.backgroundEquipment, equipment.Label)
	}
	options.sizes = species.Sizes
	if options.speciesOpen {
		options.sizes = []string{"small", "medium"}
	}
	options.speciesOptions = species.Options
	options.lineages = catalog.MustLoadSpecies().Lineages
	options.originFeats = characterOriginFeats(level)
	options.primalSkills = append([]string{}, class.SkillChoices.From...)
	options.divineOrder = []string{"Protector", "Thaumaturge"}
	options.primalOrder = []string{"Magician", "Warden"}
	options.blessedStrike = []string{"Divine Strike", "Potent Spellcasting"}
	if subclass != "" {
		for _, candidate := range catalog.MustLoadSubclasses().Subclasses {
			if candidate.Name == subclass {
				options.circleTerrain = append([]string{}, candidate.SpellOptions...)
				break
			}
		}
	}
	options.scholarSkills = characterProficientSkills(class, background)
	options.deftExplorerSkills = characterProficientSkills(class, background)
	options.tools, options.toolCount = characterLegalTools(class, background)
	options.languages = characterLanguages
	if options.skillCount == 0 {
		options.skills = nil
	}
	if options.cantripCount == 0 {
		options.cantrips = nil
	}
	if options.preparedCount == 0 {
		options.prepared = nil
	}
	if options.masteryCount == 0 {
		options.weaponMastery = nil
	}
	if options.expertiseCount == 0 {
		options.expertise = nil
	}
	if options.metamagicCount == 0 {
		options.metamagic = nil
	}
	if options.invocationCount == 0 {
		options.invocations = nil
	}
	if options.epicBoonCount == 0 {
		options.epicBoons = nil
	}
	if len(options.classEquipment) < 2 {
		options.classEquipment = nil
	}
	if len(options.backgroundEquipment) < 2 {
		options.backgroundEquipment = nil
	}
	if len(options.sizes) < 2 {
		options.sizes = nil
	}
	if len(options.tools) == 0 {
		options.tools = nil
	}
	feat, ok := findFeat(catalog.MustLoadFeats().Feats, background.FeatID)
	if ok {
		if !feat.Repeatable {
			options.originFeats = characterOptionsExcept(options.originFeats, feat.Name)
			options.asiFeats = characterOptionsExcept(options.asiFeats, feat.Name)
		}
		if feat.ID == characterFeatMagicInitiateID {
			options.magicInitiateCantrips = characterSpellsWithout(characterSpellsForList(background.FeatOption, level, true), fixedBlocked)
			options.magicInitiateSpells = characterSpellsWithout(characterSpellsForList(background.FeatOption, level, false), fixedBlocked)
			options.magicInitiateAbilities = []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma}
		}
	}
	return options
}

func characterFixedSpellChoices(species catalog.Species, subclass string, level int) map[string]bool {
	blocked := map[string]bool{}
	for _, name := range characterAlwaysPreparedSpells(species, subclass, level) {
		blocked[name] = true
	}
	return blocked
}

//nolint:gocyclo
func characterOptionalSpellChoices(species catalog.Species, background catalog.Background, subclass string, level int) (map[string]bool, map[string]bool, map[string]bool, map[string]bool) {
	highCantrips := map[string]bool{}
	highPrepared := map[string]bool{}
	lowCantrips := map[string]bool{}
	lowPrepared := map[string]bool{}
	if list, ok := characterBackgroundMagicInitiateList(background); ok {
		for _, name := range characterSpellsForList(list, level, false) {
			highPrepared[name] = true
		}
	}
	for _, lineage := range catalog.MustLoadSpecies().Lineages {
		if lineage.SpeciesID != species.ID {
			continue
		}
		for _, granted := range lineage.Spells {
			if granted.Level <= level {
				highCantrips[granted.Name] = true
				highPrepared[granted.Name] = true
			}
		}
	}
	if subclass != "" {
		for _, candidate := range catalog.MustLoadSubclasses().Subclasses {
			if candidate.Name != subclass {
				continue
			}
			for _, prepared := range candidate.PreparedSpells {
				if prepared.ClassLevel <= level && prepared.Option != "" {
					highCantrips[prepared.Name] = true
					highPrepared[prepared.Name] = true
				}
			}
		}
	}
	if species.Name == characterSpeciesHuman {
		for _, list := range []string{characterListCleric, characterListDruid, characterListWizard} {
			for _, name := range characterSpellsForList(list, level, false) {
				lowPrepared[name] = true
			}
		}
	}
	return highCantrips, highPrepared, lowCantrips, lowPrepared
}

func characterBlockedSpellChoices(species catalog.Species, background catalog.Background, subclass string, level int) map[string]bool {
	blocked := characterFixedSpellChoices(species, subclass, level)
	highCantrips, highPrepared, lowCantrips, lowPrepared := characterOptionalSpellChoices(species, background, subclass, level)
	for name := range highCantrips {
		blocked[name] = true
	}
	for name := range highPrepared {
		blocked[name] = true
	}
	for name := range lowCantrips {
		blocked[name] = true
	}
	for name := range lowPrepared {
		blocked[name] = true
	}
	return blocked
}

//nolint:gocyclo
func characterRelaxBlocked(candidates []string, blocked, fixed, lowPriority map[string]bool, required int) {
	if required <= 0 {
		return
	}
	candidateSet := map[string]bool{}
	blockedCount := 0
	for _, name := range candidates {
		candidateSet[name] = true
		if blocked[name] {
			blockedCount++
		}
	}
	if len(candidates)-blockedCount >= required {
		return
	}
	names := make([]string, 0, len(blocked))
	for name := range blocked {
		if !fixed[name] && lowPriority[name] && candidateSet[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		delete(blocked, name)
		blockedCount--
		if len(candidates)-blockedCount >= required {
			return
		}
	}
	names = names[:0]
	for name := range blocked {
		if !fixed[name] && candidateSet[name] {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		delete(blocked, name)
		blockedCount--
		if len(candidates)-blockedCount >= required {
			return
		}
	}
}

func characterSpellsWithout(options []string, blocked map[string]bool) []string {
	if len(blocked) == 0 {
		return options
	}
	out := make([]string, 0, len(options))
	for _, option := range options {
		if blocked[option] {
			continue
		}
		out = append(out, option)
	}
	return out
}

func characterLegalSkills(class catalog.Class, background catalog.Background) []string {
	backgroundSkills := map[string]bool{}
	for _, skill := range background.Skills {
		backgroundSkills[skill] = true
	}
	out := make([]string, 0, len(class.SkillChoices.From))
	for _, skill := range class.SkillChoices.From {
		if !backgroundSkills[skill] {
			out = append(out, skill)
		}
	}
	if len(out) < class.SkillChoices.Count {
		return append([]string{}, class.SkillChoices.From...)
	}
	sort.Strings(out)
	return out
}

func characterLegalCantrips(class catalog.Class, level int) ([]string, int) {
	classLevel, ok := classLevelFor(class, level)
	if !ok {
		return nil, 0
	}
	return characterSpellsForClass(class, level, true), classLevel.Cantrips
}

func characterLegalPrepared(class catalog.Class, level int) ([]string, int) {
	classLevel, ok := classLevelFor(class, level)
	if !ok {
		return nil, 0
	}
	return characterSpellsForClass(class, level, false), classLevel.PreparedSpells
}

func characterSpellsForClass(class catalog.Class, level int, cantrips bool) []string {
	maxLevel := characterMaxSpellLevel(class, level)
	var out []string
	for _, spell := range catalog.MustLoadSpells().Spells {
		if cantrips && spell.Level != 0 {
			continue
		}
		if !cantrips && (spell.Level < 1 || spell.Level > maxLevel) {
			continue
		}
		for _, entry := range spell.Classes {
			if entry.ID == class.ID && entry.Level <= level {
				out = append(out, spell.Name)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

func characterSpellsForList(list string, level int, cantrips bool) []string {
	var out []string
	for _, spell := range catalog.MustLoadSpells().Spells {
		if cantrips && spell.Level != 0 {
			continue
		}
		if !cantrips && spell.Level != 1 {
			continue
		}
		for _, entry := range spell.Classes {
			if entry.ID == list && entry.Level <= level {
				out = append(out, spell.Name)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

func characterMaxSpellLevel(class catalog.Class, level int) int {
	classLevel, ok := classLevelFor(class, level)
	if !ok {
		return 0
	}
	max := classLevel.SlotLevel
	for slot, count := range classLevel.SpellSlots {
		if count <= 0 {
			continue
		}
		value := 0
		if _, err := fmt.Sscanf(slot, "%d", &value); err == nil && value > max {
			max = value
		}
	}
	return max
}

func characterLegalFightingStyles(class catalog.Class, level int) []string {
	if !characterHasFeature(class, level, characterFeatureFightingStyle) {
		return nil
	}
	return characterFeatsByCategory("fighting_style", level)
}

func characterLegalWeaponMastery(class catalog.Class, level int) ([]string, int) {
	classLevel, ok := classLevelFor(class, level)
	if !ok {
		return nil, 0
	}
	count := classLevel.Limits["weapon_mastery"]
	if count <= 0 {
		count = characterWeaponMasteryCount(class, level)
	}
	if count <= 0 {
		return nil, 0
	}
	var out []string
	for _, weapon := range catalog.MustLoadEquipment().Weapons {
		if !characterWeaponMasteryEligible(class, weapon) {
			continue
		}
		out = append(out, weapon.Name)
	}
	sort.Strings(out)
	return out, count
}

func characterLegalExpertise(class catalog.Class, species catalog.Species, background catalog.Background, level int) ([]string, int) {
	count := characterExpertiseCount(class, level)
	if count == 0 {
		return nil, 0
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(characterSkills))
	add := func(values []string) {
		for _, value := range values {
			if seen[value] {
				continue
			}
			seen[value] = true
			out = append(out, value)
		}
	}
	backgroundSkills := append([]string{}, background.Skills...)
	sort.Strings(backgroundSkills)
	add(backgroundSkills)
	classSkills := append([]string{}, class.SkillChoices.From...)
	sort.Strings(classSkills)
	add(classSkills)
	add(characterSkills)
	return out, count
}

func characterExpertiseCount(class catalog.Class, level int) int {
	count := 0
	for _, classLevel := range class.Levels {
		if classLevel.Level > level {
			break
		}
		for _, feature := range classLevel.Features {
			if feature == characterFeatureExpertise {
				count += 2
			}
		}
	}
	return count
}

func characterLegalMetamagic(class catalog.Class, level int) ([]string, int) {
	count := 0
	for _, classLevel := range class.Levels {
		if classLevel.Level > level {
			break
		}
		for _, feature := range classLevel.Features {
			if feature == characterFeatureMetamagic {
				count += 2
			}
		}
	}
	if count == 0 {
		return nil, 0
	}
	return catalog.MustLoadMetamagic().MetamagicNames(), count
}

func characterLegalInvocations(class catalog.Class, level int) ([]string, int) {
	if class.Name != "Warlock" {
		return nil, 0
	}
	classLevel, ok := classLevelFor(class, level)
	if !ok {
		return nil, 0
	}
	count := classLevel.Limits["eldritch_invocations"]
	if count <= 0 {
		return nil, 0
	}
	var free, dependent []string
	for _, invocation := range catalog.MustLoadInvocations().Invocations {
		if invocation.MinimumLevel > level {
			continue
		}
		if len(invocation.Prerequisites) == 0 {
			free = append(free, invocation.Name)
		} else {
			dependent = append(dependent, invocation.Name)
		}
	}
	sort.Strings(free)
	sort.Strings(dependent)
	return append(free, dependent...), count
}

func characterAbilityImprovementCount(class catalog.Class, level int) int {
	count := 0
	for _, classLevel := range class.Levels {
		if classLevel.Level > level {
			break
		}
		for _, feature := range classLevel.Features {
			if feature == characterFeatureAbilityScoreImprovement {
				count++
			}
		}
	}
	return count
}

func characterLegalFeats(level int) []string {
	var out []string
	for _, feat := range catalog.MustLoadFeats().Feats {
		if feat.Category == "origin" || feat.Category == "epic_boon" {
			continue
		}
		if feat.MinimumLevel > level || feat.Name == characterFeatureAbilityScoreImprovement {
			continue
		}
		out = append(out, feat.Name)
	}
	sort.Strings(out)
	return out
}

func characterLegalEpicBoons(class catalog.Class, level int) ([]string, int) {
	count := 0
	for _, classLevel := range class.Levels {
		if classLevel.Level > level {
			break
		}
		for _, feature := range classLevel.Features {
			if feature == characterFeatureEpicBoon {
				count++
			}
		}
	}
	if count == 0 {
		return nil, 0
	}
	return characterFeatsByCategory("epic_boon", level), count
}

func characterOriginFeats(level int) []string {
	var out []string
	for _, feat := range catalog.MustLoadFeats().Feats {
		if feat.Category == "origin" && feat.MinimumLevel <= level && feat.Name != characterFeatSkilled {
			out = append(out, feat.Name)
		}
	}
	sort.Strings(out)
	return out
}

func characterFeatsByCategory(category string, level int) []string {
	var out []string
	for _, feat := range catalog.MustLoadFeats().Feats {
		if feat.Category == category && feat.MinimumLevel <= level {
			out = append(out, feat.Name)
		}
	}
	sort.Strings(out)
	return out
}

func characterProficientSkills(class catalog.Class, background catalog.Background) []string {
	seen := map[string]bool{}
	for _, skill := range background.Skills {
		seen[skill] = true
	}
	for _, skill := range class.SkillChoices.From {
		seen[skill] = true
	}
	out := make([]string, 0, len(seen))
	for skill := range seen {
		out = append(out, skill)
	}
	sort.Strings(out)
	return out
}

func characterLegalTools(class catalog.Class, background catalog.Background) ([]string, int) {
	count := 0
	categories := map[string]bool{}
	if strings.Contains(strings.ToLower(class.ToolProficiencies), "choose") {
		count = 1
		if strings.Contains(strings.ToLower(class.ToolProficiencies), "3 ") {
			count = 3
		}
		if strings.Contains(strings.ToLower(class.ToolProficiencies), "artisan") {
			categories["artisan"] = true
		}
		if strings.Contains(strings.ToLower(class.ToolProficiencies), "musical") {
			categories["musical"] = true
		}
	}
	if background.ToolProficiency.Mode == coverageChoice {
		count += background.ToolProficiency.Count
		if background.ToolProficiency.Count == 0 {
			count++
		}
		categories[characterToolCategory(background.ToolProficiency.Category)] = true
	}
	if count == 0 {
		return nil, 0
	}
	var out []string
	for _, tool := range catalog.MustLoadEquipment().Tools {
		if len(categories) > 0 && !categories[tool.Category] {
			continue
		}
		if len(tool.Variants) > 0 {
			for _, variant := range tool.Variants {
				out = append(out, variant.Name)
			}
			continue
		}
		out = append(out, tool.Name)
	}
	sort.Strings(out)
	return out, count
}

func characterToolCategory(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if index := strings.IndexByte(value, ' '); index >= 0 {
		value = value[:index]
	}
	switch value {
	case "artisan's", "artisans", "artisan":
		return "artisan"
	case "musical":
		return "musical"
	case "gaming":
		return "gaming"
	default:
		return value
	}
}

func characterHasFeature(class catalog.Class, level int, name string) bool {
	for _, classLevel := range class.Levels {
		if classLevel.Level > level {
			break
		}
		for _, feature := range classLevel.Features {
			if feature == name {
				return true
			}
		}
	}
	return false
}

func CharacterBuildSchema(selection Selection) (json.RawMessage, error) {
	return characterBuildSchema(selection, true)
}

func characterBuildSchema(selection Selection, filterSpells bool) (json.RawMessage, error) {
	classes := catalog.MustLoad().Classes
	if selection.Class != "" {
		filtered := make([]catalog.Class, 0, 1)
		for _, class := range classes {
			if strings.EqualFold(class.Name, selection.Class) {
				filtered = append(filtered, class)
			}
		}
		if len(filtered) > 0 {
			classes = filtered
		}
	}
	branches := make([]any, 0, len(classes))
	for _, class := range classes {
		branches = append(branches, characterBuildBranchSchema(selection, class, filterSpells))
	}
	speciesNames := make([]string, 0, len(catalog.MustLoadSpecies().Species))
	for _, species := range catalog.MustLoadSpecies().Species {
		if selection.Species == "" || strings.EqualFold(selection.Species, species.Name) {
			speciesNames = append(speciesNames, species.Name)
		}
	}
	schema := map[string]any{
		schemaType:                       characterKeyObject,
		characterKeyAdditionalProperties: false,
		characterKeyProperties: map[string]any{
			characterKeyName:    map[string]any{schemaType: schemaString, "maxLength": 60},
			characterKeySpecies: map[string]any{schemaType: schemaString, schemaEnum: speciesNames},
			characterKeyOrder: map[string]any{
				schemaType: characterKeyArray, characterKeyMinItems: 6, characterKeyMaxItems: 6, characterKeyUniqueItems: true,
				schemaItems: map[string]any{schemaType: schemaString, schemaEnum: characterAbilities},
			},
			"build": map[string]any{"anyOf": branches},
		},
		characterKeyRequired: []string{characterKeyName, characterKeySpecies, characterKeyOrder, "build"},
	}
	raw, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("encode character build schema: %w", err)
	}
	return raw, nil
}

//nolint:gocyclo
func characterBuildBranchSchema(selection Selection, class catalog.Class, filterSpells bool) map[string]any {
	options := characterBuildOptionsForMode(selection, class, filterSpells)
	properties := map[string]any{
		characterKeyClass: map[string]any{schemaType: schemaString, schemaEnum: []string{class.Name}},
	}
	required := []string{characterKeyClass}
	addArray := func(name string, values []string, count int) {
		if len(values) == 0 || count <= 0 {
			return
		}
		properties[name] = map[string]any{
			schemaType: characterKeyArray, characterKeyMinItems: count, characterKeyMaxItems: count, characterKeyUniqueItems: true,
			schemaItems: map[string]any{schemaType: schemaString, schemaEnum: values},
		}
		required = append(required, name)
	}
	addEnum := func(name string, values []string) {
		if len(values) == 0 {
			return
		}
		properties[name] = map[string]any{schemaType: schemaString, schemaEnum: values}
		required = append(required, name)
	}
	addOptionalEnum := func(name string, values []string) {
		if len(values) == 0 {
			return
		}
		properties[name] = map[string]any{schemaType: schemaString, schemaEnum: values}
	}
	addOptionalArray := func(name string, values []string, count int) {
		if len(values) == 0 || count <= 0 {
			return
		}
		properties[name] = map[string]any{
			schemaType: "array", "minItems": count, "maxItems": count, "uniqueItems": true,
			schemaItems: map[string]any{schemaType: schemaString, schemaEnum: values},
		}
	}
	addArray("skills", options.skills, options.skillCount)
	addArray("cantrips", options.cantrips, options.cantripCount)
	addArray("preparedSpells", options.prepared, options.preparedCount)
	addEnum("fightingStyle", options.fightingStyles)
	addArray("weaponMastery", options.weaponMastery, options.masteryCount)
	addArray("expertise", options.expertise, options.expertiseCount)
	addArray("metamagic", options.metamagic, options.metamagicCount)
	addArray("invocations", options.invocations, options.invocationCount)
	if options.asiCount > 0 {
		properties["abilityScoreImprovements"] = map[string]any{
			schemaType: characterKeyArray, characterKeyMinItems: options.asiCount, characterKeyMaxItems: options.asiCount,
			schemaItems: map[string]any{
				schemaType: characterKeyObject, characterKeyAdditionalProperties: false,
				characterKeyProperties: map[string]any{
					"feat":    map[string]any{schemaType: schemaString, schemaEnum: append([]string{characterFeatureAbilityScoreImprovement}, options.asiFeats...)},
					"ability": map[string]any{schemaType: schemaString, schemaEnum: characterAbilities},
				},
				characterKeyRequired: []string{"feat"},
			},
		}
		required = append(required, "abilityScoreImprovements")
	}
	addEnum("epicBoon", options.epicBoons)
	addEnum("classEquipment", options.classEquipment)
	addEnum("backgroundEquipment", options.backgroundEquipment)
	addEnum("size", options.sizes)
	if options.species.Name == characterSpeciesDragonborn {
		addEnum("draconicAncestry", characterSpeciesOptionNames(options.speciesOptions))
	}
	if options.species.Name == characterSpeciesGoliath {
		addEnum("giantAncestry", characterSpeciesOptionNames(options.speciesOptions))
	}
	if options.speciesOpen {
		addOptionalEnum("size", options.sizes)
		addOptionalEnum("skillful", characterSkills)
		addOptionalEnum("versatileFeat", options.originFeats)
		addOptionalEnum("versatileMagicInitiateList", characterMagicInitiateListChoices(options.background))
		addOptionalArray("versatileMagicInitiateCantrips", characterVersatileMagicInitiateCantrips(options.background, options.level), 2)
		addOptionalEnum("versatileMagicInitiateSpell", characterVersatileMagicInitiateSpells(options.background, options.level))
		addOptionalEnum("versatileMagicInitiateAbility", []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma})
		addOptionalEnum("keenSenses", []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival})
		addOptionalEnum("draconicAncestry", characterSpeciesOptionsByName(characterSpeciesDragonborn))
		addOptionalEnum("giantAncestry", characterSpeciesOptionsByName(characterSpeciesGoliath))
		addOptionalEnum("elvenLineage", characterLineageNames(options.lineages, "elf"))
		addOptionalEnum("gnomishLineage", characterLineageNames(options.lineages, "gnome"))
		addOptionalEnum("fiendishLegacy", characterLineageNames(options.lineages, "tiefling"))
	}
	if options.species.Name == characterSpeciesElf {
		addEnum("elvenLineage", characterLineageNames(options.lineages, "elf"))
	}
	if options.species.Name == characterSpeciesGnome {
		addEnum("gnomishLineage", characterLineageNames(options.lineages, "gnome"))
	}
	if options.species.Name == characterSpeciesTiefling {
		addEnum("fiendishLegacy", characterLineageNames(options.lineages, "tiefling"))
	}
	if options.species.Name == characterSpeciesHuman {
		addEnum("skillful", characterSkills)
		addEnum("versatileFeat", options.originFeats)
		addOptionalEnum("versatileMagicInitiateList", characterMagicInitiateListChoices(options.background))
		addOptionalArray("versatileMagicInitiateCantrips", characterVersatileMagicInitiateCantrips(options.background, options.level), 2)
		addOptionalEnum("versatileMagicInitiateSpell", characterVersatileMagicInitiateSpells(options.background, options.level))
		addOptionalEnum("versatileMagicInitiateAbility", []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma})
	}
	if options.species.Name == characterSpeciesElf {
		addEnum("keenSenses", []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival})
	}
	if class.Name == characterClassNameBarbarian && characterHasFeature(class, options.level, "Primal Knowledge") {
		addEnum("primalKnowledge", options.primalSkills)
	}
	if class.Name == characterClassNameCleric {
		addEnum("divineOrder", options.divineOrder)
	}
	if class.Name == characterClassNameDruid {
		addEnum("primalOrder", options.primalOrder)
	}
	if class.Name == characterClassNameCleric && characterHasFeature(class, options.level, "Blessed Strikes") {
		addEnum("blessedStrike", options.blessedStrike)
	}
	if options.subclass == "Circle of the Land" {
		addEnum("circleTerrain", options.circleTerrain)
	}
	if class.Name == characterClassNameWizard && options.level >= 2 {
		addEnum("scholar", options.scholarSkills)
	}
	if class.Name == characterClassNameRanger && options.level >= 2 {
		addEnum("deftExplorerSkill", options.deftExplorerSkills)
		addArray("deftExplorerLanguages", options.languages, 2)
	}
	if class.Name == characterClassNameRogue {
		addEnum("thievesCantLanguage", options.languages)
	}
	addArray("languages", options.languages, 2)
	addArray("tools", options.tools, options.toolCount)
	if len(options.magicInitiateCantrips) > 0 {
		addArray("magicInitiateCantrips", options.magicInitiateCantrips, 2)
		addEnum("magicInitiateSpell", options.magicInitiateSpells)
		addEnum("magicInitiateAbility", options.magicInitiateAbilities)
	}
	return map[string]any{
		schemaType: characterKeyObject, characterKeyAdditionalProperties: false,
		characterKeyProperties: properties, characterKeyRequired: required,
	}
}

func characterSpeciesOptionsByName(name string) []string {
	for _, species := range catalog.MustLoadSpecies().Species {
		if strings.EqualFold(species.Name, name) {
			return characterSpeciesOptionNames(species.Options)
		}
	}
	return nil
}

func characterSpeciesOptionNames(options []catalog.SpeciesOption) []string {
	out := make([]string, 0, len(options))
	for _, option := range options {
		out = append(out, option.Name)
	}
	return out
}

func characterLineageNames(lineages []catalog.Lineage, species string) []string {
	var out []string
	for _, lineage := range lineages {
		if lineage.SpeciesID == species {
			out = append(out, lineage.Name)
		}
	}
	sort.Strings(out)
	return out
}

func CharacterBuildPrompt(selection Selection) string {
	return characterBuildPrompt(selection, true)
}

func characterBuildPrompt(selection Selection, filterSpells bool) string {
	var b strings.Builder
	b.WriteString("You name a fifth-edition character, order the six ability scores, and choose the legal build options.\n")
	b.WriteString("Reply with one JSON object matching the schema and nothing else.\n")
	b.WriteString("Choose exact counts; the schema lists only legal options for each class branch.\n")
	if selection.Class != "" {
		fmt.Fprintf(&b, "The resolved class is %s; use that branch.\n", selection.Class)
	}
	if selection.Species != "" {
		fmt.Fprintf(&b, "The resolved species is %s.\n", selection.Species)
	}
	if selection.Background != "" {
		fmt.Fprintf(&b, "The resolved background is %s.\n", selection.Background)
	}
	if selection.Class != "" {
		class, ok := findClass(catalog.MustLoad().Classes, selection.Class)
		if ok {
			options := characterBuildOptionsForMode(selection, class, filterSpells)
			writeCharacterBuildOptions(&b, options)
		}
	}
	return b.String()
}

func writeCharacterBuildOptions(b *strings.Builder, options characterBuildOptions) {
	writeOptionList := func(label string, values []string) {
		if len(values) == 0 {
			return
		}
		fmt.Fprintf(b, "- %s: %s\n", label, strings.Join(values, ", "))
	}
	writeOptionList("skills", options.skills)
	writeOptionList("cantrips", options.cantrips)
	writeOptionList("prepared spells", options.prepared)
	writeOptionList("Fighting Style", options.fightingStyles)
	writeOptionList("Weapon Mastery", options.weaponMastery)
	writeOptionList("Expertise", options.expertise)
	writeOptionList("Metamagic", options.metamagic)
	writeOptionList("Eldritch Invocations", options.invocations)
	writeOptionList("Ability Score Improvement or feat", append([]string{characterFeatureAbilityScoreImprovement}, options.asiFeats...))
	writeOptionList("Epic Boon", options.epicBoons)
	writeOptionList("class equipment", options.classEquipment)
	writeOptionList("background equipment", options.backgroundEquipment)
	writeOptionList("size", options.sizes)
	writeOptionList("languages", options.languages)
	writeOptionList("tools", options.tools)
	if options.speciesOpen {
		writeOptionList("Skillful skill", characterSkills)
		writeOptionList("Origin feat", options.originFeats)
		writeOptionList("Versatile Magic Initiate list", characterMagicInitiateListChoices(options.background))
		writeOptionList("Versatile Magic Initiate cantrips", characterVersatileMagicInitiateCantrips(options.background, options.level))
		writeOptionList("Versatile Magic Initiate level 1 spell", characterVersatileMagicInitiateSpells(options.background, options.level))
		writeOptionList("Versatile Magic Initiate ability", []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma})
		writeOptionList("Keen Senses skill", []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival})
		writeOptionList("Dragonborn ancestry", characterSpeciesOptionsByName(characterSpeciesDragonborn))
		writeOptionList("Goliath ancestry", characterSpeciesOptionsByName(characterSpeciesGoliath))
		writeOptionList("Elven lineage", characterLineageNames(options.lineages, "elf"))
		writeOptionList("Gnomish lineage", characterLineageNames(options.lineages, "gnome"))
		writeOptionList("Tiefling legacy", characterLineageNames(options.lineages, "tiefling"))
	}
	if options.species.Name == characterSpeciesHuman {
		writeOptionList("Skillful skill", characterSkills)
		writeOptionList("Origin feat", options.originFeats)
		writeOptionList("Versatile Magic Initiate list", characterMagicInitiateListChoices(options.background))
		writeOptionList("Versatile Magic Initiate cantrips", characterVersatileMagicInitiateCantrips(options.background, options.level))
		writeOptionList("Versatile Magic Initiate level 1 spell", characterVersatileMagicInitiateSpells(options.background, options.level))
		writeOptionList("Versatile Magic Initiate ability", []string{characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma})
	}
	if options.species.Name == "Elf" {
		writeOptionList("Keen Senses skill", []string{characterSkillInsight, characterSkillPerception, characterSkillSurvival})
	}
	if len(options.speciesOptions) > 0 {
		writeOptionList("species ancestry", characterSpeciesOptionNames(options.speciesOptions))
	}
	lineages := characterLineageNames(options.lineages, strings.ToLower(options.species.Name))
	writeOptionList("lineage", lineages)
	if options.class.Name == characterClassNameCleric {
		writeOptionList("Divine Order", options.divineOrder)
		if characterHasFeature(options.class, options.level, characterFeatureBlessedStrikes) {
			writeOptionList("Blessed Strikes", options.blessedStrike)
		}
	}
	if options.class.Name == characterClassNameDruid {
		writeOptionList("Primal Order", options.primalOrder)
	}
	if options.class.Name == characterClassNameWizard && options.level >= 2 {
		writeOptionList("Scholar skill", options.scholarSkills)
	}
	if options.class.Name == characterClassNameRanger && options.level >= 2 {
		writeOptionList("Deft Explorer skill", options.deftExplorerSkills)
	}
	if options.class.Name == characterClassNameRogue {
		writeOptionList("Thieves' Cant language", options.languages)
	}
	if options.subclass == "Circle of the Land" {
		writeOptionList("Circle of the Land terrain", options.circleTerrain)
	}
	writeOptionList("Magic Initiate cantrips", options.magicInitiateCantrips)
	writeOptionList("Magic Initiate level 1 spell", options.magicInitiateSpells)
	writeOptionList("Magic Initiate ability", options.magicInitiateAbilities)
}

func ParseCharacterBuild(raw json.RawMessage) (CharacterOrder, error) {
	order, err := ParseCharacterOrder(raw)
	if err != nil {
		return CharacterOrder{}, err
	}
	if order.Build == nil {
		return CharacterOrder{}, &OutputError{Problems: []string{"build: is required"}}
	}
	if strings.TrimSpace(order.Build.Class) == "" {
		return CharacterOrder{}, &OutputError{Problems: []string{"build.class: is required"}}
	}
	return order, nil
}

func characterVersatileMagicInitiateCantrips(background catalog.Background, level int) []string {
	return characterSpellUnion(characterMagicInitiateListChoices(background), level, true)
}

func characterVersatileMagicInitiateSpells(background catalog.Background, level int) []string {
	return characterSpellUnion(characterMagicInitiateListChoices(background), level, false)
}

func characterSpellUnion(lists []string, level int, cantrips bool) []string {
	seen := map[string]bool{}
	var out []string
	for _, list := range lists {
		for _, name := range characterSpellsForList(list, level, cantrips) {
			if seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}
