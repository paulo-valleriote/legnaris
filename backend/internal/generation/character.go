package generation

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"
	sharedjson "legnaris/backend/shared/json"
	"legnaris/backend/shared/maputils"
)

type CharacterOrder struct {
	Name    string          `json:"name"`
	Class   string          `json:"class,omitempty"`
	Species string          `json:"species,omitempty"`
	Order   []string        `json:"order"`
	Build   *CharacterBuild `json:"build,omitempty"`
}

const (
	characterAbilityDexterity   = "dexterity"
	characterKeyName            = "name"
	characterKeyClass           = "class"
	characterKeySpecies         = "species"
	characterKeyLevel           = "level"
	characterKeyBase            = "base"
	characterKeyList            = "list"
	characterKeyNotes           = "notes"
	characterKeyMisc            = "misc"
	characterKeyShield          = "shield"
	characterValueNone          = "none"
	characterClassNameBarbarian = "Barbarian"
	characterClassNameFighter   = "Fighter"
	characterClassNameMonk      = "Monk"
	characterClassNamePaladin   = "Paladin"
	characterClassNameRanger    = "Ranger"
	characterClassNameRogue     = "Rogue"
	characterClassNameWizard    = "Wizard"
	characterFeatMagicInitiate  = "Magic Initiate"
	characterKeyProficient      = "proficient"
	characterKeySize            = "size"
	characterKeyCreatureType    = "creatureType"
	characterKeyLanguages       = "languages"
	characterKeyTools           = "tools"
	characterKeyTraining        = "training"
	characterPropertyFinesse    = "finesse"
	characterPropertyLight      = "light"
	schemaString                = "string"
	selectionValueNone          = "none"
	schemaItems                 = "items"
	schemaEnum                  = "enum"
)

var characterAbilities = []string{
	characterAbilityStrength, characterAbilityDexterity, "constitution", characterAbilityIntelligence, characterAbilityWisdom, characterAbilityCharisma,
}

var characterStandardArray = []int{15, 14, 13, 12, 10, 8}

var characterSkills = []string{
	"acrobatics", "animalHandling", "arcana", "athletics", "deception", "history",
	characterSkillInsight, "intimidation", "investigation", "medicine", "nature", characterSkillPerception,
	"performance", "persuasion", "religion", "sleightOfHand", "stealth", characterSkillSurvival,
}

func CharacterOrderSchema() (json.RawMessage, error) {
	names, ok := template.DefaultGameSystems().AllowedNames(template.GameSystemFifth)
	if !ok {
		return nil, ErrNoTemplate
	}
	schema := map[string]any{
		schemaType:                       characterKeyObject,
		characterKeyAdditionalProperties: false,
		characterKeyProperties: map[string]any{
			characterKeyName:    map[string]any{schemaType: schemaString, schemaMaxLength: 60},
			characterKeyClass:   map[string]any{schemaType: schemaString, schemaEnum: names.Classes},
			characterKeySpecies: map[string]any{schemaType: schemaString, schemaEnum: names.Species},
			characterKeyOrder: map[string]any{
				schemaType: characterKeyArray, characterKeyMinItems: 6, characterKeyMaxItems: 6, characterKeyUniqueItems: true,
				schemaItems: map[string]any{schemaType: schemaString, schemaEnum: characterAbilities},
			},
		},
		characterKeyRequired: []string{characterKeyName, characterKeyClass, characterKeySpecies, characterKeyOrder},
	}
	raw, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("encode character order schema: %w", err)
	}
	return raw, nil
}

func CharacterOrderPrompt() string {
	return "You name a fifth-edition character and order the six ability scores.\n" +
		"Reply with one JSON object matching the schema and nothing else.\n" +
		"Order the abilities from strongest to weakest for the concept. The code fills the rest of the sheet from the SRD catalog.\n" +
		"If the resolved selection below names a class or species, use it exactly."
}

func characterNameValid(name string) bool {
	count := 0
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			count++
		}
	}
	return count >= 2
}

func ParseCharacterOrder(raw json.RawMessage) (CharacterOrder, error) {
	var order CharacterOrder
	if err := sharedjson.DecodeBytesStrict(raw, &order); err != nil {
		return CharacterOrder{}, &OutputError{Problems: []string{"output is not a valid character order"}}
	}
	if !characterNameValid(order.Name) {
		return CharacterOrder{}, &OutputError{Problems: []string{"name: must have at least two letters or digits"}}
	}
	if !characterSet(order.Order) {
		return CharacterOrder{}, &OutputError{Problems: []string{"order: must list all six abilities exactly once"}}
	}
	return order, nil
}

func AssembleCharacter(tmpl *template.Template, dag *template.DAG, kind plan.SheetKind, values map[string]any) (map[string]any, error) {
	assembled, err := Assemble(tmpl, dag, kind, values)
	if err != nil {
		return nil, err
	}
	updates := characterAssembleUpdates(values)
	if len(updates) > 0 {
		assembled, err = characterRecalculate(assembled, updates, dag)
		if err != nil {
			return nil, err
		}
	}
	characterClearNonCasterSpellcasting(assembled, values)
	return assembled, nil
}

func characterClearNonCasterSpellcasting(assembled map[string]any, values map[string]any) {
	spellcasting, ok := values["spellcasting"].(map[string]any)
	if !ok || numberAsInt(spellcasting[characterValueNone]) == 0 {
		return
	}
	group, ok := assembled["spellcasting"].(map[string]any)
	if !ok {
		return
	}
	group["abilityMod"] = 0
	group["attack"] = 0
	group["saveDC"] = 0
	group["preparedLimit"] = 0
}

func characterAssembleUpdates(values map[string]any) map[string]any {
	updates := map[string]any{}
	if group := characterSpellcastingUpdates(values); len(group) > 0 {
		updates["spellcasting"] = group
	}
	if coins, ok := values["coins"].(map[string]any); ok {
		updates["coins"] = coins
	}
	if group := characterCombatUpdates(values); len(group) > 0 {
		updates["combat"] = group
	}
	if group := characterArmorUpdates(values); len(group) > 0 {
		updates["armor"] = group
	}
	return updates
}

func characterSpellcastingUpdates(values map[string]any) map[string]any {
	spellcasting, ok := values["spellcasting"].(map[string]any)
	if !ok {
		return nil
	}
	group := map[string]any{}
	for _, ability := range characterAbilities {
		key := "ability" + characterUpperFirst(ability)
		if value, ok := spellcasting[key]; ok {
			group[key] = value
		}
	}
	if limit, ok := spellcasting["preparedLimit"]; ok {
		group["preparedLimit"] = limit
	}
	if pact, ok := spellcasting["pact"].(map[string]any); ok {
		if level, ok := pact[characterKeyLevel]; ok {
			group["pact"] = map[string]any{characterKeyLevel: level}
		}
	}
	return group
}

func characterCombatUpdates(values map[string]any) map[string]any {
	combat, ok := values["combat"].(map[string]any)
	if !ok {
		return nil
	}
	group := map[string]any{}
	if value, ok := combat["armorStrengthRequirement"]; ok {
		group["armorStrengthRequirement"] = value
	}
	if hp, ok := combat["hp"].(map[string]any); ok {
		if value, ok := hp[characterKeyMisc]; ok {
			group["hp"] = map[string]any{characterKeyMisc: value}
		}
	}
	if initiative, ok := combat["initiative"].(map[string]any); ok {
		group["initiative"] = initiative
	}
	return group
}

func characterArmorUpdates(values map[string]any) map[string]any {
	armor, ok := values["armor"].(map[string]any)
	if !ok {
		return nil
	}
	group := map[string]any{}
	for _, key := range []string{
		"choiceNone", "choiceLight", "choiceMedium", "choiceHeavy",
		"choiceBarbarian", "choiceMonk", characterKeyBase, characterKeyShield, characterKeyMisc,
	} {
		if value, ok := armor[key]; ok {
			group[key] = value
		}
	}
	return group
}

func characterRecalculate(assembled map[string]any, updates map[string]any, dag *template.DAG) (map[string]any, error) {
	flat, err := maputils.FlattenPathKeys(updates)
	if err != nil {
		return nil, err
	}
	calculation, err := dag.CalculateSave(assembled, flat)
	if err != nil {
		return nil, err
	}
	if combat, ok := calculation.Merged["combat"].(map[string]any); ok {
		if hp, ok := combat["hp"].(map[string]any); ok {
			if maximum, ok := hp["max"]; ok {
				hp["current"] = maximum
			}
		}
	}
	return calculation.Merged, nil
}

func BuildCharacter(selection Selection, order CharacterOrder) (map[string]any, error) {
	if !characterSet(order.Order) {
		return nil, fmt.Errorf("ability order must list all six abilities exactly once")
	}
	classes := catalog.MustLoad().Classes
	class, ok := findClass(classes, firstNonEmpty(selection.Class, order.Class))
	if !ok {
		return nil, fmt.Errorf("unknown class %q", firstNonEmpty(selection.Class, order.Class))
	}
	species, ok := findSpecies(catalog.MustLoadSpecies().Species, firstNonEmpty(selection.Species, order.Species))
	if !ok {
		return nil, fmt.Errorf("unknown species %q", firstNonEmpty(selection.Species, order.Species))
	}
	background, ok := findBackground(catalog.MustLoadBackgrounds().Backgrounds, selection.Background)
	if !ok {
		return nil, fmt.Errorf("unknown background %q", selection.Background)
	}
	level := selection.Level
	if level < 1 {
		level = 1
	}
	if level > 20 {
		level = 20
	}
	scores := characterScores(order.Order)
	applyBackgroundScores(scores, background)
	applyAbilityImprovements(scores, class, level)
	subclass := characterSubclass(selection, class, level)
	values := map[string]any{
		"identity": map[string]any{
			characterKeyName: order.Name, characterKeyClass: class.Name, "subclass": subclass,
			characterKeySpecies: species.Name, "background": background.Name, characterKeyLevel: level,
			characterKeySize: characterSize(species), characterKeyCreatureType: characterUpperFirst(species.CreatureType),
			characterKeyLanguages: characterLanguageText(class, level), characterKeyTools: characterToolsText(class, background),
			characterKeyTraining: characterTrainingText(class),
		},
		"abilities": characterAbilityValues(scores),
		"saves":     characterSaveValues(class),
		"skills":    characterSkillValues(class, background),
		"hitDice": map[string]any{"primary": map[string]any{
			"size": hitDieSize(class.HitDie),
		}},
		"spellcasting": characterSpellcastingValues(class, level),
		"combat": map[string]any{
			"speed": map[string]any{characterKeyBase: species.Speed},
			"hp": map[string]any{
				characterKeyBase: class.HitDie, "perLevel": class.HitDie/2 + 1,
				characterKeyMisc: characterHitPointMisc(species, subclass, level),
			},
		},
		"status":    map[string]any{"xp": 0},
		"coins":     map[string]any{"gp": 0},
		"attacks":   map[string]any{},
		"inventory": map[string]any{},
		"features":  map[string]any{},
		"spells":    map[string]any{},
		"resources": map[string]any{},
	}
	inventory, gold := characterInventory(class, background)
	effect := characterFeatEffectFor(background.FeatID)
	values["coins"].(map[string]any)["gp"] = gold
	values["inventory"] = map[string]any{schemaItems: inventory}
	armor := characterArmorValues(class, species, subclass, scores, inventory)
	if effect.AC > 0 && numberIsZero(armor["choiceNone"]) {
		armor[characterKeyMisc] = numberAsInt(armor[characterKeyMisc]) + effect.AC
	}
	values["armor"] = armor
	values["combat"].(map[string]any)["speed"].(map[string]any)[characterKeyBase] = species.Speed + characterSpeedBonus(class, armor, level)
	values["combat"].(map[string]any)["armorStrengthRequirement"] = characterArmorStrength(class, inventory)
	if effect.Initiative {
		values["combat"].(map[string]any)["initiative"] = map[string]any{characterKeyAlert: 1}
	}
	values["attacks"] = map[string]any{characterKeyList: characterAttacks(inventory, effect.RangedAttack, class, level)}
	features := characterFeatures(class, species, background, subclass, level)
	characterRecordOathOfDevotionSpells(features)
	values["features"] = map[string]any{characterKeyList: features}
	choices := characterChoiceEntries(features, class, species, background, level)
	values["identity"].(map[string]any)["pendingChoices"] = characterPendingChoicesText(choices)
	values["spells"] = map[string]any{characterKeyList: characterSpells(species, subclass, level)}
	values["resources"] = map[string]any{characterKeyList: characterResources(class, species, background, subclass, scores, level)}
	return values, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func characterSet(order []string) bool {
	if len(order) != len(characterAbilities) {
		return false
	}
	seen := map[string]bool{}
	for _, ability := range order {
		if seen[ability] {
			return false
		}
		seen[ability] = true
	}
	for _, ability := range characterAbilities {
		if !seen[ability] {
			return false
		}
	}
	return true
}

func characterScores(order []string) map[string]int {
	scores := make(map[string]int, len(order))
	for index, ability := range order {
		scores[ability] = characterStandardArray[index]
	}
	return scores
}

func applyBackgroundScores(scores map[string]int, background catalog.Background) {
	allowed := make([]string, 0, len(background.AbilityScores))
	for _, ability := range background.AbilityScores {
		if _, ok := scores[ability]; ok {
			allowed = append(allowed, ability)
		}
	}
	sort.SliceStable(allowed, func(i, j int) bool {
		return scores[allowed[i]] > scores[allowed[j]]
	})
	for _, mode := range background.AbilityIncrease.Modes {
		if mode.ID == "two_one" && len(mode.Values) == 2 && len(allowed) >= 2 {
			scores[allowed[0]] = minInt(20, scores[allowed[0]]+mode.Values[0])
			scores[allowed[1]] = minInt(20, scores[allowed[1]]+mode.Values[1])
			return
		}
		if mode.ID == "all_one" && len(mode.Values) == 3 && len(allowed) >= 3 {
			for index, ability := range allowed[:3] {
				scores[ability] = minInt(20, scores[ability]+mode.Values[index])
			}
			return
		}
	}
}

func applyAbilityImprovements(scores map[string]int, class catalog.Class, level int) {
	for _, classLevel := range class.Levels {
		if classLevel.Level > level {
			break
		}
		for _, feature := range classLevel.Features {
			if feature != characterFeatureAbilityScoreImprovement {
				continue
			}
			best := ""
			for _, ability := range characterAbilities {
				if best == "" || scores[ability] > scores[best] {
					best = ability
				}
			}
			scores[best] = minInt(20, scores[best]+2)
		}
	}
}

func characterSubclass(selection Selection, class catalog.Class, level int) string {
	if level < 3 {
		return ""
	}
	subclasses := catalog.MustLoadSubclasses().Subclasses
	if selection.Subclass != "" {
		for _, subclass := range subclasses {
			if subclass.Name == selection.Subclass && subclass.ClassID == class.ID {
				return subclass.Name
			}
		}
	}
	for _, subclass := range subclasses {
		if subclass.ClassID == class.ID {
			return subclass.Name
		}
	}
	return ""
}

func characterAbilityValues(scores map[string]int) map[string]any {
	values := make(map[string]any, len(scores))
	for _, ability := range characterAbilities {
		values[ability] = map[string]any{"score": scores[ability]}
	}
	return values
}

func characterSaveValues(class catalog.Class) map[string]any {
	saves := make(map[string]any, len(characterAbilities))
	for _, ability := range characterAbilities {
		prof := 0
		for _, save := range class.Saves {
			if save == ability {
				prof = 1
			}
		}
		saves[ability] = map[string]any{"prof": prof}
	}
	return saves
}

func characterSkillValues(class catalog.Class, background catalog.Background) map[string]any {
	chosen := map[string]bool{}
	for _, skill := range background.Skills {
		chosen[skill] = true
	}
	count := class.SkillChoices.Count
	for _, skill := range class.SkillChoices.From {
		if count <= 0 {
			break
		}
		if !chosen[skill] {
			chosen[skill] = true
			count--
		}
	}
	values := make(map[string]any, len(characterSkills))
	for _, skill := range characterSkills {
		rank := 0
		if chosen[skill] {
			rank = 1
		}
		values[skill] = map[string]any{"rank": rank}
	}
	return values
}

func hitDieSize(hitDie int) int {
	switch hitDie {
	case 6, 8, 10, 12:
		return hitDie
	default:
		return 8
	}
}

func characterSpellcastingValues(class catalog.Class, level int) map[string]any {
	values := map[string]any{"preparedLimit": 0, characterValueNone: 0}
	for _, ability := range characterAbilities {
		values["ability"+characterUpperFirst(ability)] = 0
	}
	if class.SpellcastingAbility != "" {
		values["ability"+characterUpperFirst(class.SpellcastingAbility)] = 1
	} else {
		values[characterValueNone] = 1
	}
	for slot := 1; slot <= 9; slot++ {
		values["slot"+strconv.Itoa(slot)] = map[string]any{"total": 0}
	}
	values["pact"] = map[string]any{"count": 0, characterKeyLevel: 0}
	classLevel, ok := classLevelFor(class, level)
	if !ok {
		return values
	}
	if classLevel.PreparedSpells > 0 {
		values["preparedLimit"] = classLevel.PreparedSpells
	}
	for slot, count := range classLevel.SpellSlots {
		values["slot"+slot] = map[string]any{"total": count}
	}
	values["pact"] = map[string]any{"count": classLevel.PactSlots, characterKeyLevel: classLevel.SlotLevel}
	return values
}

func classLevelFor(class catalog.Class, level int) (catalog.ClassLevel, bool) {
	for _, classLevel := range class.Levels {
		if classLevel.Level == level {
			return classLevel, true
		}
	}
	return catalog.ClassLevel{}, false
}

func characterFeatures(class catalog.Class, species catalog.Species, background catalog.Background, subclass string, level int) []any {
	var features []any
	seen := map[string]bool{}
	add := func(name, source string) {
		if name == "" || seen[name+"|"+source] {
			return
		}
		seen[name+"|"+source] = true
		features = append(features, map[string]any{
			characterKeyName: name, characterKeySource: source,
			characterKeyText: characterChoiceText(name, class, species, background, subclass, level),
		})
	}
	for _, classLevel := range class.Levels {
		if classLevel.Level > level {
			break
		}
		for _, feature := range classLevel.Features {
			add(feature, class.Name)
		}
	}
	if subclass != "" {
		for _, sub := range catalog.MustLoadSubclasses().Subclasses {
			if sub.Name != subclass {
				continue
			}
			for _, feature := range sub.Features {
				if feature.Level <= level {
					add(feature.Name, sub.Name)
				}
			}
		}
	}
	for _, trait := range species.Traits {
		if trait.Level <= level {
			add(trait.Name, species.Name)
		}
	}
	if feat, ok := findFeat(catalog.MustLoadFeats().Feats, background.FeatID); ok {
		add(feat.Name, background.Name)
	}
	if len(features) > 50 {
		features = features[:50]
	}
	return features
}

func characterAlwaysPreparedSpells(species catalog.Species, subclass string, level int) []string {
	seen := map[string]bool{}
	var out []string
	add := func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}
	for _, granted := range species.Spells {
		if granted.AlwaysPrepared && granted.Level <= level {
			add(granted.Name)
		}
	}
	for _, candidate := range catalog.MustLoadSubclasses().Subclasses {
		if candidate.Name != subclass {
			continue
		}
		for _, prepared := range candidate.PreparedSpells {
			if prepared.ClassLevel <= level && prepared.Option == "" {
				add(prepared.Name)
			}
		}
	}
	return out
}

func characterSpells(species catalog.Species, subclass string, level int) []any {
	spells := catalog.MustLoadSpells().Spells
	seen := map[string]bool{}
	var entries []any
	add := func(name string, fallbackLevel int) {
		if seen[name] || len(entries) >= 100 {
			return
		}
		seen[name] = true
		spellLevel := fallbackLevel
		concentration, ritual := 0, 0
		for _, spell := range spells {
			if spell.Name == name {
				spellLevel = spell.Level
				if spell.Concentration {
					concentration = 1
				}
				if spell.Ritual {
					ritual = 1
				}
				break
			}
		}
		entries = append(entries, map[string]any{
			characterKeyName: name, characterKeyLevel: spellLevel, "prepared": 1,
			"concentration": concentration, "ritual": ritual, characterKeyNotes: "",
		})
	}
	for _, granted := range species.Spells {
		if granted.AlwaysPrepared && granted.Level <= level {
			add(granted.Name, granted.Level)
		}
	}
	for _, sub := range catalog.MustLoadSubclasses().Subclasses {
		if sub.Name != subclass {
			continue
		}
		for _, prepared := range sub.PreparedSpells {
			if prepared.ClassLevel <= level && prepared.Option == "" {
				add(prepared.Name, prepared.ClassLevel)
			}
		}
	}
	return entries
}

type characterFeatEffect struct {
	Initiative   bool
	AC           int
	RangedAttack int
	Resource     string
}

func characterFeatEffectFor(id string) characterFeatEffect {
	switch id {
	case characterKeyAlert:
		return characterFeatEffect{Initiative: true}
	case "defense":
		return characterFeatEffect{AC: 1}
	case "archery":
		return characterFeatEffect{RangedAttack: 2}
	case characterFeatMagicInitiateID:
		return characterFeatEffect{Resource: characterFeatMagicInitiate}
	default:
		return characterFeatEffect{}
	}
}

type characterResourceSpec struct {
	Name  string
	Max   int
	Short bool
	Long  bool
}

func characterResources(class catalog.Class, species catalog.Species, background catalog.Background, subclass string, scores map[string]int, level int) []any {
	specs := characterResourceSpecs(class, species, background, subclass, scores, level)
	entries := make([]any, 0, len(specs))
	for _, spec := range specs {
		short, long, none := 0, 0, 0
		if spec.Short {
			short = 1
		} else if spec.Long {
			long = 1
		} else {
			none = 1
		}
		entries = append(entries, map[string]any{
			characterKeyName: spec.Name, "max": spec.Max, "used": 0,
			"rechargeShort": short, "rechargeLong": long, "rechargeNone": none,
		})
	}
	if len(entries) > 20 {
		entries = entries[:20]
	}
	return entries
}

type characterAddResource func(name string, max int, short, long bool)

func characterResourceSpecs(class catalog.Class, species catalog.Species, background catalog.Background, subclass string, scores map[string]int, level int) []characterResourceSpec {
	var specs []characterResourceSpec
	seen := map[string]bool{}
	add := func(name string, max int, short, long bool) {
		if name == "" || max <= 0 || seen[name] {
			return
		}
		seen[name] = true
		specs = append(specs, characterResourceSpec{Name: name, Max: max, Short: short, Long: long})
	}
	characterAddClassResources(add, class, scores, level)
	characterAddSpeciesResources(add, species, level)
	characterAddClassFeatureResources(add, class, level)
	if effect := characterFeatEffectFor(background.FeatID); effect.Resource != "" {
		add(effect.Resource, 1, false, true)
	}
	return specs
}

func characterAddClassResources(add characterAddResource, class catalog.Class, scores map[string]int, level int) {
	for _, resource := range class.Resources {
		max := 0
		if level-1 < len(resource.MaxByLevel) {
			max = resource.MaxByLevel[level-1]
		}
		if resource.MaxAbility != "" {
			mod := int(math.Floor(float64(scores[resource.MaxAbility]-10) / 2))
			max = maxInt(resource.MaxMinimum, mod)
		}
		add(resource.Name, max, resource.Recharge.ShortRest != characterValueNone, resource.Recharge.LongRest != characterValueNone)
	}
}

func characterAddSpeciesResources(add characterAddResource, species catalog.Species, level int) {
	pb := characterProficiencyBonus(level)
	switch species.Name {
	case "Dwarf":
		add("Stonecunning", pb, false, true)
	case characterSpeciesDragonborn:
		add("Breath Weapon", pb, false, true)
		if level >= 5 {
			add("Draconic Flight", 1, false, true)
		}
	case characterSpeciesGoliath:
		add("Giant Ancestry", pb, false, true)
		if level >= 5 {
			add("Large Form", 1, false, true)
		}
	case "Orc":
		add("Adrenaline Rush", pb, true, false)
		add("Relentless Endurance", 1, false, true)
	}
}

func characterAddClassFeatureResources(add characterAddResource, class catalog.Class, level int) {
	switch class.Name {
	case characterClassNameCleric:
		if level >= 10 {
			add("Divine Intervention", 1, false, true)
		}
	case "Monk":
		if level >= 2 {
			add("Uncanny Metabolism", 1, false, true)
		}
	case characterClassNameWizard:
		add("Arcane Recovery", 1, false, true)
	case "Warlock":
		if level >= 2 {
			add("Magical Cunning", 1, false, true)
		}
	case characterClassNameRogue:
		if level >= 20 {
			add("Stroke of Luck", 1, true, false)
		}
	}
}

func characterProficiencyBonus(level int) int {
	return 2 + (level-1)/4
}

func characterInventory(class catalog.Class, background catalog.Background) ([]any, int) {
	return characterInventoryAt(class, background, 0, 0)
}

func characterInventoryAt(class catalog.Class, background catalog.Background, classIndex, backgroundIndex int) ([]any, int) {
	items := map[string]map[string]any{}
	gold := 0
	addText := func(text string) {
		parsed, parsedGold := parseEquipmentText(text)
		gold += parsedGold
		for _, item := range parsed {
			key := strings.ToLower(item[characterKeyName].(string))
			if current, ok := items[key]; ok {
				current["quantity"] = current["quantity"].(int) + item["quantity"].(int)
				continue
			}
			items[key] = item
		}
	}
	if classIndex >= 0 && classIndex < len(class.StartingEquipment) {
		addText(class.StartingEquipment[classIndex].Text)
	}
	if backgroundIndex >= 0 && backgroundIndex < len(background.Equipment) {
		addText(background.Equipment[backgroundIndex].Text)
	}
	names := make([]string, 0, len(items))
	for name := range items {
		names = append(names, name)
	}
	sort.Strings(names)
	inventory := make([]any, 0, len(names))
	for _, name := range names {
		inventory = append(inventory, items[name])
	}
	return inventory, gold
}

func parseEquipmentText(text string) ([]map[string]any, int) {
	var items []map[string]any
	gold := 0
	parts := strings.Split(text, ",")
	for _, part := range parts {
		part = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(part), "."))
		part = strings.TrimPrefix(part, "and ")
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if match := goldPattern.FindStringSubmatch(part); match != nil {
			value, _ := strconv.Atoi(match[1])
			gold += value
			continue
		}
		quantity := 1
		if match := quantityPattern.FindStringSubmatch(part); match != nil {
			quantity, _ = strconv.Atoi(match[1])
			part = strings.TrimSpace(part[len(match[0]):])
		}
		notes := ""
		if open := strings.Index(part, "("); open >= 0 {
			if close := strings.LastIndex(part, ")"); close > open {
				notes = strings.TrimSpace(part[open+1 : close])
				part = strings.TrimSpace(part[:open])
			}
		}
		part = strings.TrimSpace(part)
		if strings.Contains(strings.ToLower(part), "chosen for the tool proficiency") {
			continue
		}
		if strings.Contains(part, "of your choice") {
			part = strings.TrimSpace(strings.ReplaceAll(part, "of your choice", ""))
			if strings.EqualFold(part, "Musical Instrument") {
				part = "Lute"
			}
		}
		if strings.EqualFold(part, "Gaming Set") && strings.Contains(notes, "same as above") {
			part = "Dice"
		}
		name := normalizeItemName(part)
		weight := itemWeight(name, notes)
		if quantity <= 0 {
			quantity = 1
		}
		if strings.Contains(notes, "sheets") {
			if match := quantityPattern.FindStringSubmatch(notes); match != nil {
				quantity, _ = strconv.Atoi(match[1])
			}
		}
		items = append(items, map[string]any{
			characterKeyName: name, "quantity": quantity, "weight": weight, "attuned": 0, characterKeyNotes: notes,
		})
	}
	return items, gold
}

var goldPattern = regexp.MustCompile(`^(\d+)\s*GP$`)
var quantityPattern = regexp.MustCompile(`^(\d+)\s+`)

func normalizeItemName(name string) string {
	name = strings.TrimSpace(name)
	replacements := map[string]string{
		"Handaxes": "Handaxe", "Daggers": "Dagger", "Javelins": "Javelin", "Spears": "Spear",
		"Shortbows": "Shortbow", "Longbows": "Longbow", "Arrows": "Arrows", "Bolts": "Bolts",
		"Traveler's Clothes": "Clothes, Traveler's", "Fine Clothes": "Clothes, Fine", "Pouches": "Pouch",
		"Musical Instrument": "Lute", "Gaming Set": "Dice", "Book": "Book",
	}
	if replacement, ok := replacements[name]; ok {
		return replacement
	}
	return name
}

func itemWeight(name, notes string) float64 {
	if strings.EqualFold(name, "Spellbook") {
		return 3
	}
	equipment := catalog.MustLoadEquipment()
	if weight, ok := gearItemWeight(equipment.Gear, name, notes); ok {
		return weight
	}
	if weight, ok := toolItemWeight(equipment.Tools, name, notes); ok {
		return weight
	}
	for _, item := range equipment.Weapons {
		if strings.EqualFold(item.Name, name) {
			return float64(item.WeightOZ) / 16
		}
	}
	for _, item := range equipment.Armors {
		if strings.EqualFold(item.Name, name) {
			return float64(item.WeightOZ) / 16
		}
	}
	return 0
}

func gearItemWeight(items []catalog.GearItem, name, notes string) (float64, bool) {
	for _, item := range items {
		if strings.EqualFold(item.Name, "Ammunition") {
			for _, variant := range item.Variants {
				if strings.EqualFold(variant.Name, name) {
					if variant.Quantity > 0 {
						return float64(variant.WeightOZ) / 16 / float64(variant.Quantity), true
					}
					return float64(variant.WeightOZ) / 16, true
				}
			}
		}
		if !strings.EqualFold(item.Name, name) {
			continue
		}
		if weight, ok := variantWeight(item.Variants, item.Name, notes); ok {
			return weight, true
		}
		return float64(item.WeightOZ) / 16, true
	}
	return 0, false
}

func toolItemWeight(items []catalog.Tool, name, notes string) (float64, bool) {
	for _, item := range items {
		if strings.EqualFold(item.Name, name) {
			if weight, ok := variantWeight(item.Variants, item.Name, notes); ok {
				return weight, true
			}
			return float64(item.WeightOZ) / 16, true
		}
		for _, variant := range item.Variants {
			if strings.EqualFold(variant.Name, name) {
				if variant.Quantity > 0 {
					return float64(variant.WeightOZ) / 16 / float64(variant.Quantity), true
				}
				return float64(variant.WeightOZ) / 16, true
			}
		}
	}
	return 0, false
}

func variantWeight(variants []catalog.Variant, itemName, notes string) (float64, bool) {
	note := strings.ToLower(strings.TrimSpace(notes))
	for _, variant := range variants {
		name := strings.ToLower(variant.Name)
		matched := note != "" && (strings.Contains(name, note) || strings.Contains(note, strings.Split(name, " ")[0]))
		if !matched && note == "" {
			matched = strings.EqualFold(variant.Name, itemName)
		}
		if !matched {
			continue
		}
		if variant.Quantity > 0 {
			return float64(variant.WeightOZ) / 16 / float64(variant.Quantity), true
		}
		return float64(variant.WeightOZ) / 16, true
	}
	if note == "" {
		for _, variant := range variants {
			if variant.Name == itemName {
				return float64(variant.WeightOZ) / 16, true
			}
		}
	}
	return 0, false
}
func characterHitPointMisc(species catalog.Species, subclass string, level int) int {
	misc := 0
	if species.Name == "Dwarf" {
		misc += level
	}
	if subclass == "Draconic Sorcery" {
		misc += level
	}
	return misc
}

func characterArmorValues(class catalog.Class, species catalog.Species, subclass string, scores map[string]int, inventory []any) map[string]any {
	values := map[string]any{
		"choiceNone": 1, "choiceLight": 0, "choiceMedium": 0, "choiceHeavy": 0,
		"choiceBarbarian": 0, "choiceMonk": 0, characterKeyBase: 0, characterKeyShield: 0, characterKeyMisc: 0,
	}
	best, found, shield := characterBestArmor(class, inventory)
	if found {
		setCharacterArmorChoice(values, best)
	} else if subclass == "Draconic Sorcery" {
		values["choiceNone"] = 1
		values[characterKeyMisc] = int(math.Floor(float64(scores[characterAbilityCharisma]-10) / 2))
	} else if class.ID == "barbarian" {
		values["choiceNone"] = 0
		values["choiceBarbarian"] = 1
	} else if class.ID == "monk" {
		values["choiceNone"] = 0
		values["choiceMonk"] = 1
	}
	if shield && armorAllowed(class, "shields") {
		values[characterKeyShield] = 1
	}
	return values
}

func characterBestArmor(class catalog.Class, inventory []any) (catalog.Armor, bool, bool) {
	best := catalog.Armor{}
	found, shield := false, false
	for _, raw := range inventory {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name, _ := item[characterKeyName].(string)
		for _, armor := range catalog.MustLoadEquipment().Armors {
			if !strings.EqualFold(armor.Name, name) {
				continue
			}
			if armor.Category == characterKeyShield {
				shield = true
				continue
			}
			if armorAllowed(class, armor.Category) && (!found || armor.ACBase > best.ACBase) {
				best = armor
				found = true
			}
		}
	}
	return best, found, shield
}

func setCharacterArmorChoice(values map[string]any, armor catalog.Armor) {
	for key := range values {
		if key != characterKeyBase && key != characterKeyShield && key != characterKeyMisc {
			values[key] = 0
		}
	}
	switch armor.Category {
	case characterPropertyLight:
		values["choiceLight"] = 1
	case "medium":
		values["choiceMedium"] = 1
	case "heavy":
		values["choiceHeavy"] = 1
	}
	values[characterKeyBase] = armor.ACBase
}

func armorAllowed(class catalog.Class, category string) bool {
	for _, allowed := range class.ArmorTraining {
		if allowed == category {
			return true
		}
	}
	return false
}

func characterArmorStrength(class catalog.Class, inventory []any) int {
	best, found, _ := characterBestArmor(class, inventory)
	if found {
		return best.StrengthMin
	}
	return 0
}

func characterAttacks(inventory []any, rangedAttackBonus int, class catalog.Class, level int) []any {
	var attacks []any
	seen := map[string]bool{}
	for _, raw := range inventory {
		if len(attacks) >= 10 {
			break
		}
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
		attacks = append(attacks, characterWeaponAttack(weapon, rangedAttackBonus, class, level))
	}
	if len(attacks) == 0 || (class.Name == characterClassNameMonk && len(attacks) < 10) {
		attacks = append(attacks, characterUnarmedAttack(class, level))
	}
	return attacks
}

func characterWeapon(name string) (catalog.Weapon, bool) {
	for _, weapon := range catalog.MustLoadEquipment().Weapons {
		if strings.EqualFold(weapon.Name, name) {
			return weapon, true
		}
	}
	return catalog.Weapon{}, false
}

func characterWeaponAttack(weapon catalog.Weapon, rangedAttackBonus int, class catalog.Class, level int) map[string]any {
	ability := characterAbilityStrength
	damage := weapon.Damage
	for _, property := range weapon.Properties {
		if property.ID == characterPropertyFinesse {
			ability = characterAbilityDexterity
		}
	}
	if weapon.Kind == "ranged" {
		ability = characterAbilityDexterity
	}
	if class.Name == characterClassNameMonk && characterMonkWeapon(weapon) {
		ability = characterAbilityDexterity
		damage = monkMartialArtsDie(level)
	}
	misc := 0
	if weapon.Kind == "ranged" {
		misc = rangedAttackBonus
	}
	attack := map[string]any{
		characterKeyName: weapon.Name, characterKeyProficient: 1, characterKeyMisc: misc,
		characterKeyDamage: damage + " " + weapon.DamageType, characterKeyNotes: characterWeaponNotes(weapon, class, level),
	}
	for _, candidate := range characterAbilities {
		attack["ability"+characterUpperFirst(candidate)] = 0
	}
	attack["ability"+characterUpperFirst(ability)] = 1
	return attack
}

func characterUnarmedAttack(class catalog.Class, level int) map[string]any {
	damage := "1 bludgeoning"
	notes := ""
	ability := "abilityStrength"
	if class.Name == characterClassNameMonk {
		damage = fmt.Sprintf("%s bludgeoning", monkMartialArtsDie(level))
		notes = "Martial Arts"
		ability = "abilityDexterity"
	}
	unarmed := map[string]any{
		characterKeyName: "Unarmed Strike", characterKeyProficient: 1, characterKeyMisc: 0,
		characterKeyDamage: damage, characterKeyNotes: notes,
		"abilityStrength": 0, "abilityDexterity": 0, "abilityConstitution": 0,
		"abilityIntelligence": 0, "abilityWisdom": 0, "abilityCharisma": 0,
	}
	unarmed[ability] = 1
	return unarmed
}

func monkMartialArtsDie(level int) string {
	switch {
	case level >= 17:
		return "1d12"
	case level >= 11:
		return "1d10"
	case level >= 5:
		return "1d8"
	default:
		return "1d6"
	}
}

func characterMonkWeapon(weapon catalog.Weapon) bool {
	if weapon.Kind != "melee" {
		return false
	}
	if weapon.Category == "simple" {
		return true
	}
	for _, property := range weapon.Properties {
		if property.ID == characterPropertyLight {
			return true
		}
	}
	return false
}

func characterSpeedBonus(class catalog.Class, armor map[string]any, level int) int {
	bonus := 0
	if class.Name == characterClassNameBarbarian && level >= 5 && numberIsZero(armor["choiceHeavy"]) {
		bonus += 10
	}
	unarmored := !numberIsZero(armor["choiceNone"]) || !numberIsZero(armor["choiceMonk"])
	if class.Name == characterClassNameMonk && level >= 2 && unarmored && numberIsZero(armor[characterKeyShield]) {
		switch {
		case level >= 18:
			bonus += 30
		case level >= 14:
			bonus += 25
		case level >= 10:
			bonus += 20
		case level >= 6:
			bonus += 15
		default:
			bonus += 10
		}
	}
	return bonus
}

func characterWeaponMasteryIneligibleReason(class catalog.Class) string {
	switch class.Name {
	case characterClassNameBarbarian:
		return "Barbarian Weapon Mastery requires melee weapons"
	case characterClassNameRogue:
		return "Rogue Weapon Mastery requires Finesse or Light weapons"
	default:
		return class.Name + " Weapon Mastery does not allow this weapon"
	}
}

func characterWeaponNotes(weapon catalog.Weapon, class catalog.Class, level int) string {
	var parts []string
	if weapon.Mastery != "" {
		switch count := characterWeaponMasteryCount(class, level); {
		case count == 0:
			parts = append(parts, fmt.Sprintf(
				"Mastery: %s (requires the Weapon Mastery feature)", weapon.Mastery,
			))
		case !characterWeaponMasteryEligible(class, weapon):
			parts = append(parts, fmt.Sprintf(
				"Mastery: %s (%s)", weapon.Mastery, characterWeaponMasteryIneligibleReason(class),
			))
		default:
			parts = append(parts, fmt.Sprintf(
				"Mastery: %s (choose %d %s weapon types to use it)",
				weapon.Mastery, count, characterWeaponMasteryRestriction(class),
			))
		}
	}
	for _, property := range weapon.Properties {
		switch property.ID {
		case "ammunition":
			parts = append(parts, fmt.Sprintf("Ammunition (%d/%d ft; %s)", property.RangeNormal, property.RangeLong, property.Ammunition))
		case "thrown":
			parts = append(parts, fmt.Sprintf("Thrown (%d/%d ft)", property.RangeNormal, property.RangeLong))
		case "versatile":
			parts = append(parts, "Versatile ("+property.VersatileDamage+")")
		case "two_handed":
			if property.Exception == "unless_mounted" {
				parts = append(parts, "Two-handed (unless mounted)")
			} else {
				parts = append(parts, "Two-handed")
			}
		default:
			parts = append(parts, characterUpperFirst(property.ID))
		}
	}
	return strings.Join(parts, "; ")
}

func findClass(classes []catalog.Class, name string) (catalog.Class, bool) {
	for _, class := range classes {
		if strings.EqualFold(class.Name, name) {
			return class, true
		}
	}
	return catalog.Class{}, false
}

func findSpecies(species []catalog.Species, name string) (catalog.Species, bool) {
	for _, item := range species {
		if strings.EqualFold(item.Name, name) {
			return item, true
		}
	}
	return catalog.Species{}, false
}

func findBackground(backgrounds []catalog.Background, name string) (catalog.Background, bool) {
	for _, item := range backgrounds {
		if strings.EqualFold(item.Name, name) {
			return item, true
		}
	}
	return catalog.Background{}, false
}

func findFeat(feats []catalog.Feat, id string) (catalog.Feat, bool) {
	for _, feat := range feats {
		if feat.ID == id {
			return feat, true
		}
	}
	return catalog.Feat{}, false
}

func characterUpperFirst(value string) string {
	if value == "" {
		return value
	}
	return strings.ToUpper(value[:1]) + value[1:]
}

func numberIsZero(value any) bool {
	return numberAsInt(value) == 0
}

func numberAsInt(value any) int {
	switch number := value.(type) {
	case int:
		return number
	case float64:
		return int(number)
	case int64:
		return int(number)
	default:
		return 0
	}
}

func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}
