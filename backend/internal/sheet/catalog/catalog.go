package catalog

import (
	"embed"
	"fmt"
	"regexp"
	"strings"

	sharedjson "legnaris/backend/shared/json"
)

const Version = "srd-5.2.1+1"

//go:embed data/srd-5.2.1+1/*.json
var dataFS embed.FS

var slugPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

var slotPattern = regexp.MustCompile(`^[1-9]$`)

var abilityIDs = map[string]bool{
	"strength": true, "dexterity": true, "constitution": true,
	"intelligence": true, "wisdom": true, "charisma": true,
}

var skillIDs = map[string]bool{
	"acrobatics": true, "animalHandling": true, "arcana": true, "athletics": true,
	"deception": true, "history": true, "insight": true, "intimidation": true,
	"investigation": true, "medicine": true, "nature": true, "perception": true,
	"performance": true, "persuasion": true, "religion": true, "sleightOfHand": true,
	"stealth": true, "survival": true,
}

var armorIDs = map[string]bool{"light": true, "medium": true, "heavy": true, "shields": true}

var weaponIDs = map[string]bool{"simple": true, "martial": true}

var hitDice = map[int]bool{6: true, 8: true, 10: true, 12: true}

var primaryAbilityModes = map[string]bool{"and": true, "or": true}

const (
	rechargeNone    = "none"
	rechargeOneUse  = "one_use"
	rechargeAllUses = "all_uses"
)

var rechargeAmounts = map[string]bool{
	rechargeNone: true, rechargeOneUse: true, rechargeAllUses: true,
}

var recoveryTriggers = map[string]bool{
	"short_rest": true, "long_rest": true, "initiative": true,
}

var resourceLimits = map[string]bool{"": true, "once_per_turn": true}

var spellOptionIDs = map[string]bool{"arid": true, "polar": true, "temperate": true, "tropical": true}

var recoveryAmounts = map[string]bool{
	"all": true, "one": true, "half_level_round_down": true,
	"half_level_round_up": true, "to_two": true,
}

var recoveryFrequencies = map[string]bool{"": true, "once_per_long_rest": true}

const (
	targetPactSlots  = "pact_slots"
	targetSpellSlots = "spell_slots"
)

var weaponPropertyIDs = map[string]bool{
	"ammunition": true, "finesse": true, "heavy": true, "light": true,
	"loading": true, "range": true, "reach": true, "special": true,
	"thrown": true, "two-handed": true, "versatile": true,
}

type Data struct {
	Version string  `json:"version"`
	Source  string  `json:"source"`
	License string  `json:"license"`
	Classes []Class `json:"classes"`
}

type Class struct {
	ID                  string                       `json:"id"`
	Name                string                       `json:"name"`
	PrimaryAbility      []string                     `json:"primary_ability"`
	PrimaryAbilityMode  string                       `json:"primary_ability_mode"`
	HitDie              int                          `json:"hit_die"`
	Saves               []string                     `json:"saves"`
	SkillChoices        SkillChoices                 `json:"skill_choices"`
	ToolProficiencies   string                       `json:"tool_proficiencies,omitempty"`
	WeaponTraining      []string                     `json:"weapon_training"`
	WeaponTrainingNote  string                       `json:"weapon_training_note,omitempty"`
	WeaponRestrictions  map[string]WeaponRestriction `json:"weapon_training_restriction,omitempty"`
	ArmorTraining       []string                     `json:"armor_training"`
	SpellcastingAbility string                       `json:"spellcasting_ability,omitempty"`
	StartingEquipment   []EquipmentOption            `json:"starting_equipment"`
	Resources           []Resource                   `json:"resources,omitempty"`
	Recoveries          []Recovery                   `json:"recoveries,omitempty"`
	Levels              []ClassLevel                 `json:"levels"`
}

type SkillChoices struct {
	Count int      `json:"count"`
	From  []string `json:"from"`
}

type EquipmentOption struct {
	Label string `json:"label"`
	Text  string `json:"text"`
	Gold  int    `json:"gold"`
}

type Resource struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	MaxByLevel []int    `json:"max_by_level,omitempty"`
	MaxAbility string   `json:"max_ability,omitempty"`
	MaxMinimum int      `json:"max_minimum,omitempty"`
	Limit      string   `json:"limit,omitempty"`
	Recharge   Recharge `json:"recharge"`
}

type Recharge struct {
	ShortRest string `json:"short_rest"`
	LongRest  string `json:"long_rest"`
}

type Recovery struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Level        int      `json:"level"`
	Target       string   `json:"target"`
	Triggers     []string `json:"triggers"`
	Amount       string   `json:"amount"`
	Frequency    string   `json:"frequency,omitempty"`
	MaxSlotLevel int      `json:"max_slot_level,omitempty"`
}

type WeaponRestriction struct {
	Properties []string `json:"properties"`
	Match      string   `json:"match"`
}

type ClassLevel struct {
	Level          int               `json:"level"`
	Features       []string          `json:"features"`
	Cantrips       int               `json:"cantrips,omitempty"`
	PreparedSpells int               `json:"prepared_spells,omitempty"`
	SpellSlots     map[string]int    `json:"spell_slots,omitempty"`
	PactSlots      int               `json:"pact_slots,omitempty"`
	SlotLevel      int               `json:"slot_level,omitempty"`
	Resources      map[string]int    `json:"resources,omitempty"`
	Limits         map[string]int    `json:"limits,omitempty"`
	Scaling        map[string]string `json:"scaling,omitempty"`
}

type SubclassData struct {
	Version    string     `json:"version"`
	Source     string     `json:"source"`
	License    string     `json:"license"`
	Subclasses []Subclass `json:"subclasses"`
}

type Subclass struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	ClassID        string            `json:"class_id"`
	Features       []SubclassFeature `json:"features"`
	SpellOptions   []string          `json:"spell_options,omitempty"`
	PreparedSpells []PreparedSpell   `json:"prepared_spells,omitempty"`
}

type SubclassFeature struct {
	Level int    `json:"level"`
	Name  string `json:"name"`
}

type PreparedSpell struct {
	ClassLevel int    `json:"class_level"`
	Name       string `json:"name"`
	Option     string `json:"option,omitempty"`
}

func Load() (*Data, error) {
	raw, err := dataFS.ReadFile("data/" + Version + "/classes.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog classes: %w", err)
	}
	var data Data
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog classes: %w", err)
	}
	if err := data.validate(); err != nil {
		return nil, err
	}
	return &data, nil
}

func MustLoad() *Data {
	data, err := Load()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *Data) ClassNames() []string {
	names := make([]string, 0, len(data.Classes))
	for _, class := range data.Classes {
		names = append(names, class.Name)
	}
	return names
}

func (data *Data) ClassByID(id string) (Class, bool) {
	for _, class := range data.Classes {
		if class.ID == id {
			return class, true
		}
	}
	return Class{}, false
}

func LoadSubclasses() (*SubclassData, error) {
	raw, err := dataFS.ReadFile("data/" + Version + "/subclasses.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog subclasses: %w", err)
	}
	var data SubclassData
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog subclasses: %w", err)
	}
	classes, err := Load()
	if err != nil {
		return nil, err
	}
	if err := data.validate(classes); err != nil {
		return nil, err
	}
	return &data, nil
}

func MustLoadSubclasses() *SubclassData {
	data, err := LoadSubclasses()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *SubclassData) SubclassNames() []string {
	names := make([]string, 0, len(data.Subclasses))
	for _, subclass := range data.Subclasses {
		names = append(names, subclass.Name)
	}
	return names
}

func (data *SubclassData) SubclassByID(id string) (Subclass, bool) {
	for _, subclass := range data.Subclasses {
		if subclass.ID == id {
			return subclass, true
		}
	}
	return Subclass{}, false
}

func (data *Data) validate() error {
	if data.Version != Version {
		return fmt.Errorf("catalog version %q does not match %q", data.Version, Version)
	}
	if strings.TrimSpace(data.Source) == "" {
		return fmt.Errorf("catalog source is empty")
	}
	if strings.TrimSpace(data.License) == "" {
		return fmt.Errorf("catalog license is empty")
	}
	if len(data.Classes) != 12 {
		return fmt.Errorf("catalog has %d classes, want 12", len(data.Classes))
	}
	ids := make(map[string]bool, len(data.Classes))
	names := make(map[string]bool, len(data.Classes))
	for _, class := range data.Classes {
		if err := validateClassIdentity(class, ids, names); err != nil {
			return err
		}
		if err := validateClass(class); err != nil {
			return err
		}
	}
	return nil
}

func validateClassIdentity(class Class, ids, names map[string]bool) error {
	if !slugPattern.MatchString(class.ID) {
		return fmt.Errorf("class id %q is not a slug", class.ID)
	}
	if ids[class.ID] {
		return fmt.Errorf("duplicate class id %q", class.ID)
	}
	ids[class.ID] = true
	if strings.TrimSpace(class.Name) == "" || names[class.Name] {
		return fmt.Errorf("class %q has an empty or duplicate name", class.ID)
	}
	names[class.Name] = true
	return nil
}

func validateClass(class Class) error {
	if err := validateClassTraining(class); err != nil {
		return err
	}
	if err := validateClassEquipment(class); err != nil {
		return err
	}
	if err := validateResources(class.Resources); err != nil {
		return fmt.Errorf("class %q: %w", class.ID, err)
	}
	if err := validateRecoveries(class); err != nil {
		return fmt.Errorf("class %q: %w", class.ID, err)
	}
	if err := validateLevels(class); err != nil {
		return fmt.Errorf("class %q: %w", class.ID, err)
	}
	return nil
}

func validateClassTraining(class Class) error {
	if !hitDice[class.HitDie] {
		return fmt.Errorf("class %q has invalid hit die %d", class.ID, class.HitDie)
	}
	if err := validateAbilities("primary ability", class.PrimaryAbility, 1, 2); err != nil {
		return fmt.Errorf("class %q: %w", class.ID, err)
	}
	if !primaryAbilityModes[class.PrimaryAbilityMode] {
		return fmt.Errorf("class %q has invalid primary ability mode %q", class.ID, class.PrimaryAbilityMode)
	}
	if err := validateAbilities("save", class.Saves, 2, 2); err != nil {
		return fmt.Errorf("class %q: %w", class.ID, err)
	}
	if err := validateSkillChoices(class.SkillChoices); err != nil {
		return fmt.Errorf("class %q: %w", class.ID, err)
	}
	if err := validateValues("armor training", class.ArmorTraining, armorIDs); err != nil {
		return fmt.Errorf("class %q: %w", class.ID, err)
	}
	if err := validateValues("weapon training", class.WeaponTraining, weaponIDs); err != nil {
		return fmt.Errorf("class %q: %w", class.ID, err)
	}
	if err := validateWeaponRestrictions(class); err != nil {
		return fmt.Errorf("class %q: %w", class.ID, err)
	}
	if class.SpellcastingAbility != "" && !abilityIDs[class.SpellcastingAbility] {
		return fmt.Errorf("class %q has invalid spellcasting ability %q", class.ID, class.SpellcastingAbility)
	}
	return nil
}

func validateClassEquipment(class Class) error {
	if len(class.StartingEquipment) == 0 {
		return fmt.Errorf("class %q has no starting equipment", class.ID)
	}
	labels := make(map[string]bool, len(class.StartingEquipment))
	for _, option := range class.StartingEquipment {
		if option.Label == "" || option.Text == "" || option.Gold < 0 || labels[option.Label] {
			return fmt.Errorf("class %q has invalid starting equipment option %q", class.ID, option.Label)
		}
		labels[option.Label] = true
	}
	return nil
}

func validateAbilities(label string, values []string, min, max int) error {
	if len(values) < min || len(values) > max {
		return fmt.Errorf("%s has %d values, want %d..%d", label, len(values), min, max)
	}
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if !abilityIDs[value] || seen[value] {
			return fmt.Errorf("%s has invalid or duplicate value %q", label, value)
		}
		seen[value] = true
	}
	return nil
}

func validateValues(label string, values []string, allowed map[string]bool) error {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if !allowed[value] || seen[value] {
			return fmt.Errorf("%s has invalid or duplicate value %q", label, value)
		}
		seen[value] = true
	}
	return nil
}

func validateWeaponRestrictions(class Class) error {
	training := make(map[string]bool, len(class.WeaponTraining))
	for _, value := range class.WeaponTraining {
		training[value] = true
	}
	for category, restriction := range class.WeaponRestrictions {
		if !training[category] {
			return fmt.Errorf("weapon restriction names untrained category %q", category)
		}
		if restriction.Match != "all" && restriction.Match != "any" {
			return fmt.Errorf("weapon restriction %q has invalid match %q", category, restriction.Match)
		}
		if len(restriction.Properties) == 0 {
			return fmt.Errorf("weapon restriction %q has no properties", category)
		}
		if err := validateValues("weapon property", restriction.Properties, weaponPropertyIDs); err != nil {
			return fmt.Errorf("weapon restriction %q: %w", category, err)
		}
	}
	return nil
}

func validateSkillChoices(choices SkillChoices) error {
	if choices.Count < 1 || choices.Count > len(choices.From) {
		return fmt.Errorf("skill choices count %d is outside 1..%d", choices.Count, len(choices.From))
	}
	return validateValues("skill choices", choices.From, skillIDs)
}

func validateResources(resources []Resource) error {
	ids := make(map[string]bool, len(resources))
	for _, resource := range resources {
		if !slugPattern.MatchString(resource.ID) || ids[resource.ID] || resource.Name == "" {
			return fmt.Errorf("invalid resource %q", resource.ID)
		}
		if !rechargeAmounts[resource.Recharge.ShortRest] || !rechargeAmounts[resource.Recharge.LongRest] {
			return fmt.Errorf("resource %q has an invalid recharge", resource.ID)
		}
		if resource.Recharge.ShortRest == rechargeNone && resource.Recharge.LongRest == rechargeNone {
			return fmt.Errorf("resource %q never recharges", resource.ID)
		}
		if !resourceLimits[resource.Limit] {
			return fmt.Errorf("resource %q has invalid limit %q", resource.ID, resource.Limit)
		}
		if err := validateResourceMax(resource); err != nil {
			return err
		}
		ids[resource.ID] = true
	}
	return nil
}

func validateResourceMax(resource Resource) error {
	hasLevels := len(resource.MaxByLevel) > 0
	hasAbility := resource.MaxAbility != ""
	if hasLevels == hasAbility {
		return fmt.Errorf("resource %q must have max_by_level or max_ability", resource.ID)
	}
	if hasLevels {
		if resource.MaxMinimum != 0 {
			return fmt.Errorf("resource %q has a minimum without an ability", resource.ID)
		}
		if len(resource.MaxByLevel) != 20 {
			return fmt.Errorf("resource %q has %d levels, want 20", resource.ID, len(resource.MaxByLevel))
		}
		for _, value := range resource.MaxByLevel {
			if value < 0 {
				return fmt.Errorf("resource %q has a negative maximum", resource.ID)
			}
		}
		return nil
	}
	if !abilityIDs[resource.MaxAbility] {
		return fmt.Errorf("resource %q has invalid max ability %q", resource.ID, resource.MaxAbility)
	}
	if resource.MaxMinimum < 0 {
		return fmt.Errorf("resource %q has a negative minimum", resource.ID)
	}
	return nil
}

func validateRecoveries(class Class) error {
	ids := make(map[string]bool, len(class.Recoveries))
	resources := make(map[string]bool, len(class.Resources))
	for _, resource := range class.Resources {
		resources[resource.ID] = true
	}
	hasPactSlots, hasSpellSlots := classSlotAvailability(class)
	for _, recovery := range class.Recoveries {
		if !slugPattern.MatchString(recovery.ID) || ids[recovery.ID] || recovery.Name == "" {
			return fmt.Errorf("invalid recovery %q", recovery.ID)
		}
		if err := validateRecovery(recovery, resources, hasPactSlots, hasSpellSlots); err != nil {
			return err
		}
		ids[recovery.ID] = true
	}
	return nil
}

func classSlotAvailability(class Class) (bool, bool) {
	hasPactSlots := false
	hasSpellSlots := false
	for _, level := range class.Levels {
		if level.PactSlots > 0 {
			hasPactSlots = true
		}
		if len(level.SpellSlots) > 0 {
			hasSpellSlots = true
		}
	}
	return hasPactSlots, hasSpellSlots
}

func validateRecovery(recovery Recovery, resources map[string]bool, hasPactSlots, hasSpellSlots bool) error {
	if recovery.Level < 1 || recovery.Level > 20 {
		return fmt.Errorf("recovery %q has level %d", recovery.ID, recovery.Level)
	}
	if err := validateRecoveryTarget(recovery, resources, hasPactSlots, hasSpellSlots); err != nil {
		return err
	}
	if err := validateRecoveryTriggers(recovery); err != nil {
		return err
	}
	if !recoveryAmounts[recovery.Amount] {
		return fmt.Errorf("recovery %q has invalid amount %q", recovery.ID, recovery.Amount)
	}
	if !recoveryFrequencies[recovery.Frequency] {
		return fmt.Errorf("recovery %q has invalid frequency %q", recovery.ID, recovery.Frequency)
	}
	if recovery.MaxSlotLevel < 0 || recovery.MaxSlotLevel > 9 {
		return fmt.Errorf("recovery %q has invalid max slot level %d", recovery.ID, recovery.MaxSlotLevel)
	}
	if recovery.MaxSlotLevel > 0 && recovery.Target != targetSpellSlots {
		return fmt.Errorf("recovery %q sets a slot limit outside spell slots", recovery.ID)
	}
	return nil
}

func validateRecoveryTarget(recovery Recovery, resources map[string]bool, hasPactSlots, hasSpellSlots bool) error {
	if recovery.Target != targetPactSlots && recovery.Target != targetSpellSlots && !resources[recovery.Target] {
		return fmt.Errorf("recovery %q targets unknown %q", recovery.ID, recovery.Target)
	}
	if recovery.Target == targetPactSlots && !hasPactSlots {
		return fmt.Errorf("recovery %q targets absent pact slots", recovery.ID)
	}
	if recovery.Target == targetSpellSlots && !hasSpellSlots {
		return fmt.Errorf("recovery %q targets absent spell slots", recovery.ID)
	}
	return nil
}

func validateRecoveryTriggers(recovery Recovery) error {
	if len(recovery.Triggers) == 0 {
		return fmt.Errorf("recovery %q has no trigger", recovery.ID)
	}
	triggers := make(map[string]bool, len(recovery.Triggers))
	for _, trigger := range recovery.Triggers {
		if !recoveryTriggers[trigger] || triggers[trigger] {
			return fmt.Errorf("recovery %q has invalid or duplicate trigger %q", recovery.ID, trigger)
		}
		triggers[trigger] = true
	}
	return nil
}

func validateLevels(class Class) error {
	if len(class.Levels) != 20 {
		return fmt.Errorf("has %d levels, want 20", len(class.Levels))
	}
	resources := make(map[string]Resource, len(class.Resources))
	for _, resource := range class.Resources {
		resources[resource.ID] = resource
	}
	for index, level := range class.Levels {
		if level.Level != index+1 {
			return fmt.Errorf("level %d is out of order", level.Level)
		}
		if err := validateLevelFeatures(level); err != nil {
			return err
		}
		if err := validateLevelSpells(level); err != nil {
			return err
		}
		if err := validateLevelResources(level, resources); err != nil {
			return err
		}
	}
	return nil
}

func validateLevelResources(level ClassLevel, resources map[string]Resource) error {
	for id, value := range level.Resources {
		resource, ok := resources[id]
		if !ok {
			return fmt.Errorf("level %d has unknown resource %q", level.Level, id)
		}
		if value < 0 {
			return fmt.Errorf("level %d has a negative %q value", level.Level, id)
		}
		if len(resource.MaxByLevel) == 20 && value > resource.MaxByLevel[level.Level-1] {
			return fmt.Errorf("level %d %q value %d exceeds its maximum", level.Level, id, value)
		}
	}
	return nil
}

func (data *SubclassData) validate(classes *Data) error {
	if data.Version != Version {
		return fmt.Errorf("subclass catalog version %q does not match %q", data.Version, Version)
	}
	if strings.TrimSpace(data.Source) == "" {
		return fmt.Errorf("subclass catalog source is empty")
	}
	if strings.TrimSpace(data.License) == "" {
		return fmt.Errorf("subclass catalog license is empty")
	}
	if len(data.Subclasses) != len(classes.Classes) {
		return fmt.Errorf("subclass catalog has %d subclasses, want %d", len(data.Subclasses), len(classes.Classes))
	}
	classIDs := make(map[string]bool, len(classes.Classes))
	for _, class := range classes.Classes {
		classIDs[class.ID] = true
	}
	ids := make(map[string]bool, len(data.Subclasses))
	names := make(map[string]bool, len(data.Subclasses))
	covered := make(map[string]bool, len(data.Subclasses))
	for _, subclass := range data.Subclasses {
		if err := validateSubclassIdentity(subclass, classIDs, ids, names, covered); err != nil {
			return err
		}
		if err := validateSubclass(subclass); err != nil {
			return fmt.Errorf("subclass %q: %w", subclass.ID, err)
		}
		ids[subclass.ID] = true
		names[subclass.Name] = true
		covered[subclass.ClassID] = true
	}
	return validateSubclassCoverage(classes, covered)
}

func validateSubclassIdentity(subclass Subclass, classIDs, ids, names, covered map[string]bool) error {
	if !slugPattern.MatchString(subclass.ID) || ids[subclass.ID] || subclass.Name == "" || names[subclass.Name] {
		return fmt.Errorf("invalid subclass %q", subclass.ID)
	}
	if !classIDs[subclass.ClassID] {
		return fmt.Errorf("subclass %q names unknown class %q", subclass.ID, subclass.ClassID)
	}
	if covered[subclass.ClassID] {
		return fmt.Errorf("class %q has more than one subclass", subclass.ClassID)
	}
	return nil
}

func validateSubclassCoverage(classes *Data, covered map[string]bool) error {
	for _, class := range classes.Classes {
		if !covered[class.ID] {
			return fmt.Errorf("class %q has no subclass", class.ID)
		}
	}
	return nil
}

func validateSubclass(subclass Subclass) error {
	if len(subclass.Features) == 0 {
		return fmt.Errorf("has no features")
	}
	if err := validateSubclassFeatures(subclass.Features); err != nil {
		return err
	}
	options, err := validateSubclassSpellOptions(subclass.SpellOptions)
	if err != nil {
		return err
	}
	return validateSubclassPreparedSpells(subclass.PreparedSpells, options)
}

func validateSubclassFeatures(features []SubclassFeature) error {
	previousLevel := 0
	seen := make(map[string]bool, len(features))
	for _, feature := range features {
		if feature.Level < 1 || feature.Level > 20 || feature.Level < previousLevel {
			return fmt.Errorf("feature %q has invalid level %d", feature.Name, feature.Level)
		}
		key := fmt.Sprintf("%d:%s", feature.Level, feature.Name)
		if strings.TrimSpace(feature.Name) == "" || seen[key] {
			return fmt.Errorf("feature %q is empty or duplicated", feature.Name)
		}
		seen[key] = true
		previousLevel = feature.Level
	}
	return nil
}

func validateSubclassSpellOptions(spellOptions []string) (map[string]bool, error) {
	options := make(map[string]bool, len(spellOptions))
	for _, option := range spellOptions {
		if !spellOptionIDs[option] || options[option] {
			return nil, fmt.Errorf("invalid or duplicate spell option %q", option)
		}
		options[option] = true
	}
	return options, nil
}

func validateSubclassPreparedSpells(spells []PreparedSpell, options map[string]bool) error {
	seen := make(map[string]bool, len(spells))
	optionSpells := make(map[string]int, len(options))
	for _, spell := range spells {
		if spell.ClassLevel < 1 || spell.ClassLevel > 20 || strings.TrimSpace(spell.Name) == "" {
			return fmt.Errorf("invalid prepared spell %q", spell.Name)
		}
		if spell.Option != "" {
			if !options[spell.Option] {
				return fmt.Errorf("prepared spell %q has unknown option %q", spell.Name, spell.Option)
			}
			optionSpells[spell.Option]++
		} else if len(options) > 0 {
			return fmt.Errorf("prepared spell %q has no option", spell.Name)
		}
		key := fmt.Sprintf("%s:%d:%s", spell.Option, spell.ClassLevel, spell.Name)
		if seen[key] {
			return fmt.Errorf("prepared spell %q is duplicated", spell.Name)
		}
		seen[key] = true
	}
	for option := range options {
		if optionSpells[option] == 0 {
			return fmt.Errorf("spell option %q has no prepared spells", option)
		}
	}
	return nil
}

func validateLevelFeatures(level ClassLevel) error {
	features := make(map[string]bool, len(level.Features))
	for _, feature := range level.Features {
		if strings.TrimSpace(feature) == "" || features[feature] {
			return fmt.Errorf("level %d has an empty or duplicate feature", level.Level)
		}
		features[feature] = true
	}
	return nil
}

func validateLevelSpells(level ClassLevel) error {
	if level.Cantrips < 0 || level.PreparedSpells < 0 || level.PactSlots < 0 || level.SlotLevel < 0 {
		return fmt.Errorf("level %d has a negative spell value", level.Level)
	}
	for slot, value := range level.SpellSlots {
		if !slotPattern.MatchString(slot) || value < 0 {
			return fmt.Errorf("level %d has an invalid spell slot %q", level.Level, slot)
		}
	}
	if level.PactSlots > 0 && level.SlotLevel == 0 {
		return fmt.Errorf("level %d has pact slots without a slot level", level.Level)
	}
	return nil
}
