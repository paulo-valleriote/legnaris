package catalog

import (
	"embed"
	"fmt"
	"regexp"
	"slices"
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

var armorIDs = map[string]bool{valueLight: true, valueMedium: true, valueHeavy: true, "shields": true}

var weaponIDs = map[string]bool{"simple": true, valueMartial: true}

var hitDice = map[int]bool{6: true, 8: true, 10: true, 12: true}

var primaryAbilityModes = map[string]bool{"and": true, "or": true}

const (
	rechargeNone          = "none"
	rechargeOneUse        = "one_use"
	rechargeAllUses       = "all_uses"
	valueAll              = "all"
	valueAny              = "any"
	valueCantrip          = "cantrip"
	valueOncePerLongRest  = "once_per_long_rest"
	valueBonusAction      = "bonus_action"
	valueCharismaModifier = "charisma_modifier"
	valueSpecial          = "special"
	valueReaction         = "reaction"
	valueLight            = "light"
	valueMedium           = "medium"
	valueHeavy            = "heavy"
	valueAmmunition       = "ammunition"
	valueThrown           = "thrown"
	valueVersatile        = "versatile"
	valueMartial          = "martial"
)

var rechargeAmounts = map[string]bool{
	rechargeNone: true, rechargeOneUse: true, rechargeAllUses: true,
}

var recoveryTriggers = map[string]bool{
	"short_rest": true, "long_rest": true, "initiative": true,
}

var resourceLimits = map[string]bool{"": true, "once_per_turn": true}

var spellOptionIDs = map[string]bool{"arid": true, "polar": true, "temperate": true, "tropical": true}

var sizeIDs = map[string]bool{"small": true, "medium": true}

var damageTypeIDs = map[string]bool{
	"acid": true, "bludgeoning": true, "cold": true, "fire": true, "force": true,
	"lightning": true, "necrotic": true, "piercing": true, "poison": true,
	"psychic": true, "radiant": true, "slashing": true, "thunder": true,
}

var spellKindIDs = map[string]bool{valueCantrip: true, "spell": true}

var freeCastIDs = map[string]bool{
	valueOncePerLongRest: true, "proficiency_bonus_per_long_rest": true,
}

var spellSwapIDs = map[string]bool{"wizard_cantrip_on_long_rest": true}

var abilitySourceIDs = map[string]bool{"fiendish_legacy": true}

var deviceSizeIDs = map[string]bool{"tiny": true}

var creatureTypeIDs = map[string]bool{"humanoid": true}

var abilityIncreaseModes = map[string]int{"two_one": 2, "all_one": 3}

var toolProficiencyModes = map[string]bool{"fixed": true, "choice": true}

var featCategoryIDs = map[string]bool{
	"origin": true, "general": true, "fighting_style": true, "epic_boon": true,
}

var featPrerequisiteTypes = map[string]bool{"ability": true, "feature": true}

var featAbilityModes = map[string]int{"one_plus_two": 1, "two_plus_one": 2, "plus_one": 1}

var proficiencySources = map[string]bool{"skills": true, "tools": true}

var featRepeatDistinct = map[string]bool{"spell_list": true}

var attackTypeIDs = map[string]bool{"ranged": true, "melee": true}

var gripIDs = map[string]bool{"two_hands": true}

var peerlessAimRecharges = map[string]bool{"start_of_next_turn": true}

var teleportActionIDs = map[string]bool{"attack": true, "magic": true}

var fateRechargeIDs = map[string]bool{"initiative": true, "short_rest": true, "long_rest": true}

var spellRecallMatchIDs = map[string]bool{"slot_level": true}

var lightLevelIDs = map[string]bool{"dim": true, "darkness": true}

var invisibilityActionIDs = map[string]bool{valueBonusAction: true}

var invisibilityEndIDs = map[string]bool{"action": true, valueBonusAction: true, valueReaction: true}

var recoveryAmounts = map[string]bool{
	valueAll: true, "one": true, "half_level_round_down": true,
	"half_level_round_up": true, "to_two": true,
}

var recoveryFrequencies = map[string]bool{"": true, valueOncePerLongRest: true}

const (
	targetPactSlots  = "pact_slots"
	targetSpellSlots = "spell_slots"
)

var weaponPropertyIDs = map[string]bool{
	"ammunition": true, "finesse": true, "heavy": true, "light": true,
	"loading": true, "range": true, "reach": true, valueSpecial: true,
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

type SpeciesData struct {
	Version  string    `json:"version"`
	Source   string    `json:"source"`
	License  string    `json:"license"`
	Species  []Species `json:"species"`
	Lineages []Lineage `json:"lineages"`
}

type Species struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	CreatureType string          `json:"creature_type"`
	Sizes        []string        `json:"sizes"`
	Speed        int             `json:"speed"`
	Traits       []LevelTrait    `json:"traits"`
	Spells       []GrantedSpell  `json:"spells,omitempty"`
	Options      []SpeciesOption `json:"options,omitempty"`
}

type Lineage struct {
	ID                         string         `json:"id"`
	Name                       string         `json:"name"`
	SpeciesID                  string         `json:"species_id"`
	Traits                     []LevelTrait   `json:"traits,omitempty"`
	Spells                     []GrantedSpell `json:"spells,omitempty"`
	SpellcastingAbilityChoices []string       `json:"spellcasting_ability_choices,omitempty"`
	Device                     *LineageDevice `json:"device,omitempty"`
	Darkvision                 int            `json:"darkvision,omitempty"`
	Speed                      int            `json:"speed,omitempty"`
	DamageResistance           string         `json:"damage_resistance,omitempty"`
}

type LineageDevice struct {
	Name            string `json:"name"`
	Size            string `json:"size"`
	ArmorClass      int    `json:"armor_class"`
	HitPoints       int    `json:"hit_points"`
	DurationHours   int    `json:"duration_hours"`
	MaxActive       int    `json:"max_active"`
	CreationMinutes int    `json:"creation_minutes"`
	Spell           string `json:"spell"`
}

type LevelTrait struct {
	Level int    `json:"level"`
	Name  string `json:"name"`
}

type GrantedSpell struct {
	Level          int    `json:"level"`
	Name           string `json:"name"`
	Kind           string `json:"kind"`
	AlwaysPrepared bool   `json:"always_prepared,omitempty"`
	FreeCast       string `json:"free_cast,omitempty"`
	Swap           string `json:"swap,omitempty"`
	Source         string `json:"source,omitempty"`
	AbilitySource  string `json:"ability_source,omitempty"`
}

type SpeciesOption struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	DamageType string `json:"damage_type,omitempty"`
	Giant      string `json:"giant,omitempty"`
}

type BackgroundData struct {
	Version     string       `json:"version"`
	Source      string       `json:"source"`
	License     string       `json:"license"`
	Backgrounds []Background `json:"backgrounds"`
}

type Background struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	AbilityScores   []string          `json:"ability_scores"`
	AbilityIncrease AbilityIncrease   `json:"ability_score_increase"`
	FeatID          string            `json:"feat_id"`
	FeatOption      string            `json:"feat_option,omitempty"`
	Skills          []string          `json:"skills"`
	ToolProficiency ToolProficiency   `json:"tool_proficiency"`
	Equipment       []EquipmentOption `json:"equipment"`
}

type AbilityIncrease struct {
	Maximum int                   `json:"maximum"`
	Modes   []AbilityIncreaseMode `json:"modes"`
}

type AbilityIncreaseMode struct {
	ID     string `json:"id"`
	Values []int  `json:"values"`
}

type ToolProficiency struct {
	Mode     string `json:"mode"`
	Name     string `json:"name,omitempty"`
	Category string `json:"category,omitempty"`
	Count    int    `json:"count,omitempty"`
}

type FeatData struct {
	Version string `json:"version"`
	Source  string `json:"source"`
	License string `json:"license"`
	Feats   []Feat `json:"feats"`
}

type Feat struct {
	ID                 string               `json:"id"`
	Name               string               `json:"name"`
	Tags               []string             `json:"tags"`
	Category           string               `json:"category"`
	MinimumLevel       int                  `json:"minimum_level"`
	Prerequisites      []Prerequisite       `json:"prerequisites,omitempty"`
	Repeatable         bool                 `json:"repeatable"`
	RepeatableDistinct string               `json:"repeatable_distinct,omitempty"`
	AbilityChoices     []string             `json:"ability_choices,omitempty"`
	AbilityIncrease    *FeatAbilityIncrease `json:"ability_increase,omitempty"`
	Mechanics          *FeatMechanics       `json:"mechanics,omitempty"`
}

type Prerequisite struct {
	Type      string   `json:"type"`
	Match     string   `json:"match,omitempty"`
	Abilities []string `json:"abilities,omitempty"`
	Minimum   int      `json:"minimum,omitempty"`
	Feature   string   `json:"feature,omitempty"`
}

type FeatAbilityIncrease struct {
	Maximum int               `json:"maximum"`
	Modes   []FeatAbilityMode `json:"modes"`
}

type FeatAbilityMode struct {
	ID     string `json:"id"`
	Values []int  `json:"values"`
}

type FeatMechanics struct {
	SpellListChoices                    []string                 `json:"spell_list_choices,omitempty"`
	Cantrips                            int                      `json:"cantrips,omitempty"`
	Level1Spells                        int                      `json:"level1_spells,omitempty"`
	SpellcastingAbilityChoices          []string                 `json:"spellcasting_ability_choices,omitempty"`
	AlwaysPreparedLevel1                bool                     `json:"always_prepared_level1,omitempty"`
	FreeCast                            string                   `json:"free_cast,omitempty"`
	SpellChange                         string                   `json:"spell_change,omitempty"`
	ProficiencyChoices                  int                      `json:"proficiency_choices,omitempty"`
	ProficiencyFrom                     []string                 `json:"proficiency_from,omitempty"`
	RangedAttackBonus                   int                      `json:"ranged_attack_bonus,omitempty"`
	ArmorClassBonus                     int                      `json:"armor_class_bonus,omitempty"`
	DamageDieMinimum                    int                      `json:"damage_die_minimum,omitempty"`
	OffhandDamageModifier               bool                     `json:"offhand_damage_modifier,omitempty"`
	InitiativeProficiency               bool                     `json:"initiative_proficiency,omitempty"`
	InitiativeSwap                      bool                     `json:"initiative_swap,omitempty"`
	InitiativeSwapExcludesIncapacitated bool                     `json:"initiative_swap_excludes_incapacitated,omitempty"`
	WeaponDamageRollTwiceChooseOne      string                   `json:"weapon_damage_roll_twice_choose_one,omitempty"`
	AlsoCastWithSlots                   bool                     `json:"also_cast_with_slots,omitempty"`
	PunchAndGrabOncePerTurn             bool                     `json:"punch_and_grab_once_per_turn,omitempty"`
	AttackAdvantageVsGrappled           bool                     `json:"attack_advantage_vs_grappled,omitempty"`
	FastWrestler                        bool                     `json:"fast_wrestler,omitempty"`
	AttackType                          string                   `json:"attack_type,omitempty"`
	RequiresArmor                       bool                     `json:"requires_armor,omitempty"`
	ArmorTypes                          []string                 `json:"armor_types,omitempty"`
	Grip                                string                   `json:"grip,omitempty"`
	WeaponProperties                    []string                 `json:"weapon_properties,omitempty"`
	WeaponProperty                      string                   `json:"weapon_property,omitempty"`
	AvoidDoubleAdd                      bool                     `json:"avoid_double_add,omitempty"`
	PeerlessAim                         bool                     `json:"peerless_aim,omitempty"`
	PeerlessAimRecharge                 string                   `json:"peerless_aim_recharge,omitempty"`
	Teleport                            *TeleportMechanic        `json:"teleport,omitempty"`
	Fate                                *FateMechanic            `json:"fate,omitempty"`
	IgnoreResistance                    []string                 `json:"ignore_resistance,omitempty"`
	CriticalExtraDamage                 string                   `json:"critical_extra_damage,omitempty"`
	SpellSlotRecall                     *SpellSlotRecallMechanic `json:"spell_slot_recall,omitempty"`
	Invisibility                        *InvisibilityMechanic    `json:"invisibility,omitempty"`
	TruesightFt                         int                      `json:"truesight_ft,omitempty"`
}

type TeleportMechanic struct {
	DistanceFt   int      `json:"distance_ft"`
	AfterActions []string `json:"after_actions"`
}

type FateMechanic struct {
	Dice     string   `json:"dice"`
	RangeFt  int      `json:"range_ft"`
	Recharge []string `json:"recharge"`
}

type SpellSlotRecallMechanic struct {
	Die        string `json:"die"`
	SlotLevels []int  `json:"slot_levels"`
	Match      string `json:"match"`
}

type InvisibilityMechanic struct {
	LightLevels      []string `json:"light_levels"`
	Action           string   `json:"action"`
	EndsAfter        []string `json:"ends_after"`
	ResistanceExcept []string `json:"resistance_except"`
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

func LoadSpecies() (*SpeciesData, error) {
	raw, err := dataFS.ReadFile("data/" + Version + "/species.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog species: %w", err)
	}
	var data SpeciesData
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog species: %w", err)
	}
	if err := data.validate(); err != nil {
		return nil, err
	}
	return &data, nil
}

func MustLoadSpecies() *SpeciesData {
	data, err := LoadSpecies()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *SpeciesData) SpeciesNames() []string {
	names := make([]string, 0, len(data.Species))
	for _, species := range data.Species {
		names = append(names, species.Name)
	}
	return names
}

func (data *SpeciesData) LineageNames() []string {
	names := make([]string, 0, len(data.Lineages))
	for _, lineage := range data.Lineages {
		names = append(names, lineage.Name)
	}
	return names
}

func (data *SpeciesData) SpeciesByID(id string) (Species, bool) {
	for _, species := range data.Species {
		if species.ID == id {
			return species, true
		}
	}
	return Species{}, false
}

func (data *SpeciesData) LineageByID(id string) (Lineage, bool) {
	for _, lineage := range data.Lineages {
		if lineage.ID == id {
			return lineage, true
		}
	}
	return Lineage{}, false
}

func LoadBackgrounds() (*BackgroundData, error) {
	raw, err := dataFS.ReadFile("data/" + Version + "/backgrounds.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog backgrounds: %w", err)
	}
	var data BackgroundData
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog backgrounds: %w", err)
	}
	feats, err := LoadFeats()
	if err != nil {
		return nil, err
	}
	if err := data.validate(feats); err != nil {
		return nil, err
	}
	return &data, nil
}

func MustLoadBackgrounds() *BackgroundData {
	data, err := LoadBackgrounds()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *BackgroundData) BackgroundNames() []string {
	names := make([]string, 0, len(data.Backgrounds))
	for _, background := range data.Backgrounds {
		names = append(names, background.Name)
	}
	return names
}

func (data *BackgroundData) BackgroundByID(id string) (Background, bool) {
	for _, background := range data.Backgrounds {
		if background.ID == id {
			return background, true
		}
	}
	return Background{}, false
}

func LoadFeats() (*FeatData, error) {
	raw, err := dataFS.ReadFile("data/" + Version + "/feats.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog feats: %w", err)
	}
	var data FeatData
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog feats: %w", err)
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

func MustLoadFeats() *FeatData {
	data, err := LoadFeats()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *FeatData) FeatNames() []string {
	names := make([]string, 0, len(data.Feats))
	for _, feat := range data.Feats {
		names = append(names, feat.Name)
	}
	return names
}

func (data *FeatData) FeatByID(id string) (Feat, bool) {
	for _, feat := range data.Feats {
		if feat.ID == id {
			return feat, true
		}
	}
	return Feat{}, false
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

type catalogEntry struct {
	ID   string
	Name string
}

func validateCatalogHeader(label, version, source, license string, count, want int) error {
	if version != Version {
		return fmt.Errorf("%s catalog version %q does not match %q", label, version, Version)
	}
	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("%s catalog source is empty", label)
	}
	if strings.TrimSpace(license) == "" {
		return fmt.Errorf("%s catalog license is empty", label)
	}
	if count != want {
		return fmt.Errorf("%s catalog has %d entries, want %d", label, count, want)
	}
	return nil
}

func validateCatalogIdentities(label string, entries []catalogEntry) (map[string]bool, error) {
	ids := make(map[string]bool, len(entries))
	names := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if !slugPattern.MatchString(entry.ID) || ids[entry.ID] || entry.Name == "" || names[entry.Name] {
			return nil, fmt.Errorf("invalid %s %q", label, entry.ID)
		}
		ids[entry.ID] = true
		names[entry.Name] = true
	}
	return ids, nil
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
		if restriction.Match != valueAll && restriction.Match != valueAny {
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

func (data *SpeciesData) validate() error {
	if data.Version != Version {
		return fmt.Errorf("species catalog version %q does not match %q", data.Version, Version)
	}
	if strings.TrimSpace(data.Source) == "" {
		return fmt.Errorf("species catalog source is empty")
	}
	if strings.TrimSpace(data.License) == "" {
		return fmt.Errorf("species catalog license is empty")
	}
	if len(data.Species) != 9 {
		return fmt.Errorf("species catalog has %d species, want 9", len(data.Species))
	}
	if len(data.Lineages) != 8 {
		return fmt.Errorf("species catalog has %d lineages, want 8", len(data.Lineages))
	}
	speciesIDs, err := validateSpeciesEntries(data.Species)
	if err != nil {
		return err
	}
	return validateLineageEntries(data.Lineages, speciesIDs)
}

func validateSpeciesEntries(species []Species) (map[string]bool, error) {
	ids := make(map[string]bool, len(species))
	names := make(map[string]bool, len(species))
	for _, entry := range species {
		if !slugPattern.MatchString(entry.ID) || ids[entry.ID] || entry.Name == "" || names[entry.Name] {
			return nil, fmt.Errorf("invalid species %q", entry.ID)
		}
		if err := validateSpecies(entry); err != nil {
			return nil, fmt.Errorf("species %q: %w", entry.ID, err)
		}
		ids[entry.ID] = true
		names[entry.Name] = true
	}
	return ids, nil
}

func validateLineageEntries(lineages []Lineage, speciesIDs map[string]bool) error {
	ids := make(map[string]bool, len(lineages))
	names := make(map[string]bool, len(lineages))
	for _, lineage := range lineages {
		if !slugPattern.MatchString(lineage.ID) || ids[lineage.ID] || lineage.Name == "" || names[lineage.Name] {
			return fmt.Errorf("invalid lineage %q", lineage.ID)
		}
		if !speciesIDs[lineage.SpeciesID] {
			return fmt.Errorf("lineage %q names unknown species %q", lineage.ID, lineage.SpeciesID)
		}
		if err := validateLineage(lineage); err != nil {
			return fmt.Errorf("lineage %q: %w", lineage.ID, err)
		}
		ids[lineage.ID] = true
		names[lineage.Name] = true
	}
	return nil
}

func (data *BackgroundData) validate(feats *FeatData) error {
	if data.Version != Version {
		return fmt.Errorf("background catalog version %q does not match %q", data.Version, Version)
	}
	if strings.TrimSpace(data.Source) == "" {
		return fmt.Errorf("background catalog source is empty")
	}
	if strings.TrimSpace(data.License) == "" {
		return fmt.Errorf("background catalog license is empty")
	}
	if len(data.Backgrounds) != 4 {
		return fmt.Errorf("background catalog has %d backgrounds, want 4", len(data.Backgrounds))
	}
	ids := make(map[string]bool, len(data.Backgrounds))
	names := make(map[string]bool, len(data.Backgrounds))
	for _, background := range data.Backgrounds {
		if !slugPattern.MatchString(background.ID) || ids[background.ID] || background.Name == "" || names[background.Name] {
			return fmt.Errorf("invalid background %q", background.ID)
		}
		if err := validateBackground(background, feats); err != nil {
			return fmt.Errorf("background %q: %w", background.ID, err)
		}
		ids[background.ID] = true
		names[background.Name] = true
	}
	return nil
}

func validateBackground(background Background, feats *FeatData) error {
	if err := validateAbilities("ability scores", background.AbilityScores, 3, 3); err != nil {
		return err
	}
	if err := validateAbilityIncrease(background.AbilityIncrease); err != nil {
		return err
	}
	feat, ok := feats.FeatByID(background.FeatID)
	if !ok {
		return fmt.Errorf("has unknown feat %q", background.FeatID)
	}
	if feat.Mechanics != nil && len(feat.Mechanics.SpellListChoices) > 0 {
		if background.FeatOption == "" || !slices.Contains(feat.Mechanics.SpellListChoices, background.FeatOption) {
			return fmt.Errorf("feat %q needs a valid option", background.FeatID)
		}
	} else if background.FeatOption != "" {
		return fmt.Errorf("feat %q does not take an option", background.FeatID)
	}
	if len(background.Skills) != 2 {
		return fmt.Errorf("has %d skills, want 2", len(background.Skills))
	}
	if err := validateValues("skill", background.Skills, skillIDs); err != nil {
		return err
	}
	if err := validateToolProficiency(background.ToolProficiency); err != nil {
		return err
	}
	return validateBackgroundEquipment(background.Equipment)
}

func validateAbilityIncrease(increase AbilityIncrease) error {
	if increase.Maximum != 20 {
		return fmt.Errorf("ability increase has maximum %d, want 20", increase.Maximum)
	}
	if len(increase.Modes) != 2 {
		return fmt.Errorf("ability increase has %d modes, want 2", len(increase.Modes))
	}
	ids := make(map[string]bool, len(increase.Modes))
	for _, mode := range increase.Modes {
		want, ok := abilityIncreaseModes[mode.ID]
		if !ok || ids[mode.ID] || len(mode.Values) != want {
			return fmt.Errorf("invalid ability increase mode %q", mode.ID)
		}
		if mode.ID == "two_one" {
			if mode.Values[0] != 2 || mode.Values[1] != 1 {
				return fmt.Errorf("ability increase mode %q has invalid values", mode.ID)
			}
		} else {
			for _, value := range mode.Values {
				if value != 1 {
					return fmt.Errorf("ability increase mode %q has invalid values", mode.ID)
				}
			}
		}
		ids[mode.ID] = true
	}
	return nil
}

func validateToolProficiency(tool ToolProficiency) error {
	if !toolProficiencyModes[tool.Mode] {
		return fmt.Errorf("invalid tool proficiency mode %q", tool.Mode)
	}
	if tool.Mode == "fixed" {
		if strings.TrimSpace(tool.Name) == "" || tool.Category != "" || tool.Count != 0 {
			return fmt.Errorf("invalid fixed tool proficiency")
		}
		return nil
	}
	if tool.Name != "" || strings.TrimSpace(tool.Category) == "" || tool.Count <= 0 {
		return fmt.Errorf("invalid tool proficiency choice")
	}
	return nil
}

func validateBackgroundEquipment(equipment []EquipmentOption) error {
	if len(equipment) != 2 {
		return fmt.Errorf("has %d equipment options, want 2", len(equipment))
	}
	labels := make(map[string]bool, len(equipment))
	for _, option := range equipment {
		if option.Label == "" || option.Text == "" || option.Gold < 0 || labels[option.Label] {
			return fmt.Errorf("invalid equipment option %q", option.Label)
		}
		labels[option.Label] = true
	}
	return nil
}

func (data *FeatData) validate(classes *Data) error {
	if data.Version != Version {
		return fmt.Errorf("feat catalog version %q does not match %q", data.Version, Version)
	}
	if strings.TrimSpace(data.Source) == "" {
		return fmt.Errorf("feat catalog source is empty")
	}
	if strings.TrimSpace(data.License) == "" {
		return fmt.Errorf("feat catalog license is empty")
	}
	if len(data.Feats) != 17 {
		return fmt.Errorf("feat catalog has %d feats, want 17", len(data.Feats))
	}
	classIDs := make(map[string]bool, len(classes.Classes))
	for _, class := range classes.Classes {
		classIDs[class.ID] = true
	}
	ids := make(map[string]bool, len(data.Feats))
	names := make(map[string]bool, len(data.Feats))
	categories := make(map[string]int, len(featCategoryIDs))
	for _, feat := range data.Feats {
		if !slugPattern.MatchString(feat.ID) || ids[feat.ID] || feat.Name == "" || names[feat.Name] {
			return fmt.Errorf("invalid feat %q", feat.ID)
		}
		if err := validateFeat(feat, classIDs); err != nil {
			return fmt.Errorf("feat %q: %w", feat.ID, err)
		}
		ids[feat.ID] = true
		names[feat.Name] = true
		categories[feat.Category]++
	}
	want := map[string]int{"origin": 4, "general": 2, "fighting_style": 4, "epic_boon": 7}
	for category, count := range want {
		if categories[category] != count {
			return fmt.Errorf("feat catalog has %d %s feats, want %d", categories[category], category, count)
		}
	}
	return nil
}

func validateFeat(feat Feat, classIDs map[string]bool) error {
	if err := validateEntityTags("feat", feat.Tags); err != nil {
		return err
	}
	return validateFeatFields(feat, classIDs)
}

func validateFeatFields(feat Feat, classIDs map[string]bool) error {
	if !featCategoryIDs[feat.Category] {
		return fmt.Errorf("invalid category %q", feat.Category)
	}
	if feat.MinimumLevel < 1 || feat.MinimumLevel > 20 {
		return fmt.Errorf("invalid minimum level %d", feat.MinimumLevel)
	}
	if feat.RepeatableDistinct != "" && (!feat.Repeatable || !featRepeatDistinct[feat.RepeatableDistinct]) {
		return fmt.Errorf("invalid repeatable distinct %q", feat.RepeatableDistinct)
	}
	if err := validatePrerequisites(feat.Prerequisites); err != nil {
		return err
	}
	if len(feat.AbilityChoices) > 0 {
		if err := validateAbilities("ability choice", feat.AbilityChoices, 1, 6); err != nil {
			return err
		}
	}
	if feat.AbilityIncrease != nil {
		if len(feat.AbilityChoices) == 0 {
			return fmt.Errorf("ability increase has no ability choices")
		}
		if err := validateFeatAbilityIncrease(*feat.AbilityIncrease); err != nil {
			return err
		}
	}
	if feat.Mechanics != nil {
		if err := validateFeatMechanics(*feat.Mechanics, classIDs); err != nil {
			return err
		}
	}
	return nil
}

func validatePrerequisites(prerequisites []Prerequisite) error {
	for _, prerequisite := range prerequisites {
		if !featPrerequisiteTypes[prerequisite.Type] {
			return fmt.Errorf("invalid prerequisite type %q", prerequisite.Type)
		}
		if prerequisite.Type == "ability" {
			if (prerequisite.Match != valueAny && prerequisite.Match != valueAll) || prerequisite.Minimum <= 0 || prerequisite.Feature != "" {
				return fmt.Errorf("invalid ability prerequisite")
			}
			if err := validateAbilities("prerequisite ability", prerequisite.Abilities, 1, 6); err != nil {
				return err
			}
			continue
		}
		if strings.TrimSpace(prerequisite.Feature) == "" || len(prerequisite.Abilities) > 0 || prerequisite.Minimum != 0 {
			return fmt.Errorf("invalid feature prerequisite")
		}
	}
	return nil
}

func validateFeatAbilityIncrease(increase FeatAbilityIncrease) error {
	if increase.Maximum != 20 && increase.Maximum != 30 {
		return fmt.Errorf("ability increase has invalid maximum %d", increase.Maximum)
	}
	if len(increase.Modes) == 0 {
		return fmt.Errorf("ability increase has no modes")
	}
	ids := make(map[string]bool, len(increase.Modes))
	for _, mode := range increase.Modes {
		want, ok := featAbilityModes[mode.ID]
		if !ok || ids[mode.ID] || len(mode.Values) != want {
			return fmt.Errorf("invalid ability increase mode %q", mode.ID)
		}
		switch mode.ID {
		case "one_plus_two":
			if mode.Values[0] != 2 {
				return fmt.Errorf("ability increase mode %q has invalid values", mode.ID)
			}
		case "two_plus_one":
			if mode.Values[0] != 1 || mode.Values[1] != 1 {
				return fmt.Errorf("ability increase mode %q has invalid values", mode.ID)
			}
		case "plus_one":
			if mode.Values[0] != 1 {
				return fmt.Errorf("ability increase mode %q has invalid values", mode.ID)
			}
		}
		ids[mode.ID] = true
	}
	return nil
}

func validateFeatMechanics(mechanics FeatMechanics, classIDs map[string]bool) error {
	if err := validateFeatSpellMechanics(mechanics, classIDs); err != nil {
		return err
	}
	if err := validateFeatProficiencyMechanics(mechanics); err != nil {
		return err
	}
	if err := validateFeatBonusMechanics(mechanics); err != nil {
		return err
	}
	return validateFeatEffectMechanics(mechanics)
}

func validateFeatSpellMechanics(mechanics FeatMechanics, classIDs map[string]bool) error {
	lists := make(map[string]bool, len(mechanics.SpellListChoices))
	for _, list := range mechanics.SpellListChoices {
		if !classIDs[list] || lists[list] {
			return fmt.Errorf("invalid or duplicate spell list %q", list)
		}
		lists[list] = true
	}
	if len(lists) > 0 && (mechanics.Cantrips <= 0 || mechanics.Level1Spells <= 0) {
		return fmt.Errorf("spell list choices lack cantrip or level 1 spell counts")
	}
	if mechanics.Cantrips < 0 || mechanics.Level1Spells < 0 {
		return fmt.Errorf("feat spell mechanics have a negative value")
	}
	if err := validateAbilityChoices(mechanics.SpellcastingAbilityChoices); err != nil {
		return err
	}
	if mechanics.FreeCast != "" && !freeCastIDs[mechanics.FreeCast] {
		return fmt.Errorf("invalid free cast %q", mechanics.FreeCast)
	}
	if mechanics.SpellChange != "" && mechanics.SpellChange != "on_level_gain" {
		return fmt.Errorf("invalid spell change %q", mechanics.SpellChange)
	}
	return nil
}

func validateFeatProficiencyMechanics(mechanics FeatMechanics) error {
	if mechanics.ProficiencyChoices < 0 {
		return fmt.Errorf("feat proficiency mechanics have a negative value")
	}
	sources := make(map[string]bool, len(mechanics.ProficiencyFrom))
	for _, source := range mechanics.ProficiencyFrom {
		if !proficiencySources[source] || sources[source] {
			return fmt.Errorf("invalid or duplicate proficiency source %q", source)
		}
		sources[source] = true
	}
	return nil
}

func validateFeatBonusMechanics(mechanics FeatMechanics) error {
	if mechanics.RangedAttackBonus < 0 || mechanics.ArmorClassBonus < 0 || mechanics.DamageDieMinimum < 0 {
		return fmt.Errorf("feat bonus mechanics have a negative value")
	}
	return nil
}

func validateFeatEffectMechanics(mechanics FeatMechanics) error {
	if err := validateFeatWeaponEffects(mechanics); err != nil {
		return err
	}
	return validateFeatBoonEffects(mechanics)
}

func validateFeatWeaponEffects(mechanics FeatMechanics) error {
	if mechanics.WeaponDamageRollTwiceChooseOne != "" && mechanics.WeaponDamageRollTwiceChooseOne != "once_per_turn" {
		return fmt.Errorf("invalid weapon damage roll mode %q", mechanics.WeaponDamageRollTwiceChooseOne)
	}
	if mechanics.AttackType != "" && !attackTypeIDs[mechanics.AttackType] {
		return fmt.Errorf("invalid attack type %q", mechanics.AttackType)
	}
	if mechanics.Grip != "" && !gripIDs[mechanics.Grip] {
		return fmt.Errorf("invalid grip %q", mechanics.Grip)
	}
	if err := validateValues("armor type", mechanics.ArmorTypes, armorIDs); err != nil {
		return err
	}
	if mechanics.RequiresArmor && len(mechanics.ArmorTypes) == 0 {
		return fmt.Errorf("armor requirement has no armor types")
	}
	if err := validateValues("weapon property", mechanics.WeaponProperties, weaponPropertyIDs); err != nil {
		return err
	}
	if mechanics.WeaponProperty != "" && !weaponPropertyIDs[mechanics.WeaponProperty] {
		return fmt.Errorf("invalid weapon property %q", mechanics.WeaponProperty)
	}
	if mechanics.PeerlessAimRecharge != "" && !peerlessAimRecharges[mechanics.PeerlessAimRecharge] {
		return fmt.Errorf("invalid peerless aim recharge %q", mechanics.PeerlessAimRecharge)
	}
	return nil
}

func validateFeatBoonEffects(mechanics FeatMechanics) error {
	if err := validateTeleport(mechanics.Teleport); err != nil {
		return err
	}
	if err := validateFate(mechanics.Fate); err != nil {
		return err
	}
	if err := validateValues("ignored resistance", mechanics.IgnoreResistance, damageTypeIDs); err != nil {
		return err
	}
	if mechanics.CriticalExtraDamage != "" && mechanics.CriticalExtraDamage != "ability_modifier" {
		return fmt.Errorf("invalid critical extra damage %q", mechanics.CriticalExtraDamage)
	}
	if err := validateSpellSlotRecall(mechanics.SpellSlotRecall); err != nil {
		return err
	}
	if err := validateInvisibility(mechanics.Invisibility); err != nil {
		return err
	}
	if mechanics.TruesightFt < 0 {
		return fmt.Errorf("feat has negative truesight")
	}
	return nil
}

func validateTeleport(teleport *TeleportMechanic) error {
	if teleport == nil {
		return nil
	}
	if teleport.DistanceFt <= 0 || len(teleport.AfterActions) == 0 {
		return fmt.Errorf("invalid teleport mechanics")
	}
	if err := validateValues("teleport action", teleport.AfterActions, teleportActionIDs); err != nil {
		return err
	}
	return nil
}

func validateFate(fate *FateMechanic) error {
	if fate == nil {
		return nil
	}
	if fate.Dice != "2d4" || fate.RangeFt <= 0 || len(fate.Recharge) == 0 {
		return fmt.Errorf("invalid fate mechanics")
	}
	if err := validateValues("fate recharge", fate.Recharge, fateRechargeIDs); err != nil {
		return err
	}
	return nil
}

func validateSpellSlotRecall(recall *SpellSlotRecallMechanic) error {
	if recall == nil {
		return nil
	}
	if recall.Die != "1d4" || !spellRecallMatchIDs[recall.Match] || len(recall.SlotLevels) == 0 {
		return fmt.Errorf("invalid spell slot recall mechanics")
	}
	seen := make(map[int]bool, len(recall.SlotLevels))
	for _, level := range recall.SlotLevels {
		if level < 1 || level > 9 || seen[level] {
			return fmt.Errorf("invalid spell slot recall level %d", level)
		}
		seen[level] = true
	}
	return nil
}

func validateInvisibility(invisibility *InvisibilityMechanic) error {
	if invisibility == nil {
		return nil
	}
	if len(invisibility.LightLevels) == 0 || len(invisibility.EndsAfter) == 0 ||
		!invisibilityActionIDs[invisibility.Action] {
		return fmt.Errorf("invalid invisibility mechanics")
	}
	if err := validateValues("invisibility light", invisibility.LightLevels, lightLevelIDs); err != nil {
		return err
	}
	if err := validateValues("invisibility end", invisibility.EndsAfter, invisibilityEndIDs); err != nil {
		return err
	}
	return validateValues("invisibility resistance exception", invisibility.ResistanceExcept, damageTypeIDs)
}

func validateSpecies(species Species) error {
	if !creatureTypeIDs[species.CreatureType] {
		return fmt.Errorf("invalid creature type %q", species.CreatureType)
	}
	if len(species.Sizes) == 0 {
		return fmt.Errorf("has no size")
	}
	sizes := make(map[string]bool, len(species.Sizes))
	for _, size := range species.Sizes {
		if !sizeIDs[size] || sizes[size] {
			return fmt.Errorf("invalid or duplicate size %q", size)
		}
		sizes[size] = true
	}
	if species.Speed <= 0 {
		return fmt.Errorf("has invalid speed %d", species.Speed)
	}
	if err := validateLevelTraits(species.Traits, false); err != nil {
		return err
	}
	if err := validateGrantedSpells(species.Spells); err != nil {
		return err
	}
	if err := validateSpeciesOptions(species.Options); err != nil {
		return err
	}
	return nil
}

func validateLineage(lineage Lineage) error {
	if err := validateLevelTraits(lineage.Traits, true); err != nil {
		return err
	}
	if err := validateGrantedSpells(lineage.Spells); err != nil {
		return err
	}
	if err := validateAbilityChoices(lineage.SpellcastingAbilityChoices); err != nil {
		return err
	}
	if err := validateLineageDevice(lineage.Device); err != nil {
		return err
	}
	if len(lineage.Traits) == 0 && len(lineage.Spells) == 0 {
		return fmt.Errorf("has no traits or spells")
	}
	if lineage.Darkvision < 0 {
		return fmt.Errorf("has a negative darkvision")
	}
	if lineage.Speed < 0 {
		return fmt.Errorf("has a negative speed")
	}
	if lineage.DamageResistance != "" && !damageTypeIDs[lineage.DamageResistance] {
		return fmt.Errorf("has invalid damage resistance %q", lineage.DamageResistance)
	}
	return nil
}

func validateAbilityChoices(choices []string) error {
	seen := make(map[string]bool, len(choices))
	for _, choice := range choices {
		if !abilityIDs[choice] || seen[choice] {
			return fmt.Errorf("invalid or duplicate spellcasting ability %q", choice)
		}
		seen[choice] = true
	}
	return nil
}

func validateLineageDevice(device *LineageDevice) error {
	if device == nil {
		return nil
	}
	if strings.TrimSpace(device.Name) == "" || !deviceSizeIDs[device.Size] {
		return fmt.Errorf("invalid lineage device %q", device.Name)
	}
	if device.ArmorClass <= 0 || device.HitPoints <= 0 || device.DurationHours <= 0 ||
		device.MaxActive <= 0 || device.CreationMinutes <= 0 || strings.TrimSpace(device.Spell) == "" {
		return fmt.Errorf("lineage device %q has incomplete mechanics", device.Name)
	}
	return nil
}

func validateLevelTraits(traits []LevelTrait, allowEmpty bool) error {
	if len(traits) == 0 && !allowEmpty {
		return fmt.Errorf("has no traits")
	}
	previousLevel := 0
	seen := make(map[string]bool, len(traits))
	for _, trait := range traits {
		if trait.Level < 1 || trait.Level > 20 || trait.Level < previousLevel {
			return fmt.Errorf("trait %q has invalid level %d", trait.Name, trait.Level)
		}
		key := fmt.Sprintf("%d:%s", trait.Level, trait.Name)
		if strings.TrimSpace(trait.Name) == "" || seen[key] {
			return fmt.Errorf("trait %q is empty or duplicated", trait.Name)
		}
		seen[key] = true
		previousLevel = trait.Level
	}
	return nil
}

func validateGrantedSpells(spells []GrantedSpell) error {
	seen := make(map[string]bool, len(spells))
	for _, spell := range spells {
		if err := validateGrantedSpell(spell); err != nil {
			return err
		}
		key := fmt.Sprintf("%d:%s", spell.Level, spell.Name)
		if seen[key] {
			return fmt.Errorf("granted spell %q is duplicated", spell.Name)
		}
		seen[key] = true
	}
	return nil
}

func validateGrantedSpell(spell GrantedSpell) error {
	if spell.Level < 1 || spell.Level > 20 || strings.TrimSpace(spell.Name) == "" || !spellKindIDs[spell.Kind] {
		return fmt.Errorf("invalid granted spell %q", spell.Name)
	}
	if spell.FreeCast != "" && (!freeCastIDs[spell.FreeCast] || !spell.AlwaysPrepared) {
		return fmt.Errorf("granted spell %q has an invalid free cast", spell.Name)
	}
	if spell.Swap != "" && (!spellSwapIDs[spell.Swap] || spell.Kind != valueCantrip) {
		return fmt.Errorf("granted spell %q has an invalid swap", spell.Name)
	}
	if spell.Source != "" && !slugPattern.MatchString(spell.Source) {
		return fmt.Errorf("granted spell %q has an invalid source", spell.Name)
	}
	if spell.AbilitySource != "" && !abilitySourceIDs[spell.AbilitySource] {
		return fmt.Errorf("granted spell %q has an invalid ability source", spell.Name)
	}
	return nil
}

func validateSpeciesOptions(options []SpeciesOption) error {
	ids := make(map[string]bool, len(options))
	names := make(map[string]bool, len(options))
	for _, option := range options {
		if !slugPattern.MatchString(option.ID) || ids[option.ID] || option.Name == "" || names[option.Name] {
			return fmt.Errorf("invalid species option %q", option.ID)
		}
		if option.DamageType != "" && !damageTypeIDs[option.DamageType] {
			return fmt.Errorf("species option %q has invalid damage type %q", option.ID, option.DamageType)
		}
		ids[option.ID] = true
		names[option.Name] = true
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
