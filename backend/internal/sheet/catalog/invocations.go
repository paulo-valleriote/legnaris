package catalog

import (
	"fmt"
	"strings"

	sharedjson "legnaris/backend/shared/json"
)

type InvocationData struct {
	Version     string       `json:"version"`
	Source      string       `json:"source"`
	License     string       `json:"license"`
	Invocations []Invocation `json:"invocations"`
}

type Invocation struct {
	ID             string                   `json:"id"`
	Name           string                   `json:"name"`
	MinimumLevel   int                      `json:"minimum_level"`
	Prerequisites  []InvocationPrerequisite `json:"prerequisites,omitempty"`
	Repeatable     bool                     `json:"repeatable"`
	RepeatDistinct string                   `json:"repeat_distinct,omitempty"`
	Mechanics      *InvocationMechanics     `json:"mechanics,omitempty"`
}

type InvocationPrerequisite struct {
	Type  string `json:"type"`
	Value string `json:"value,omitempty"`
}

type InvocationMechanics struct {
	Spell                     string   `json:"spell,omitempty"`
	CastWithoutSlot           string   `json:"cast_without_slot,omitempty"`
	TargetSelf                bool     `json:"target_self,omitempty"`
	DamageBonus               string   `json:"damage_bonus,omitempty"`
	RangeBonusPerLevel        int      `json:"range_bonus_per_level,omitempty"`
	PushDistanceFt            int      `json:"push_distance_ft,omitempty"`
	SeeInDarknessFt           int      `json:"see_in_darkness_ft,omitempty"`
	TruesightFt               int      `json:"truesight_ft,omitempty"`
	ExtraAttacks              int      `json:"extra_attacks,omitempty"`
	DamageDie                 string   `json:"damage_die,omitempty"`
	DamageType                string   `json:"damage_type,omitempty"`
	NameCapacity              string   `json:"name_capacity,omitempty"`
	NameCapacityMinimum       int      `json:"name_capacity_minimum,omitempty"`
	Condition                 string   `json:"condition,omitempty"`
	FamiliarSpeedFt           int      `json:"familiar_speed_ft,omitempty"`
	AdvantageConcentration    bool     `json:"advantage_concentration,omitempty"`
	OncePerTurn               bool     `json:"once_per_turn,omitempty"`
	DamageDiePerSlot          bool     `json:"damage_die_per_slot,omitempty"`
	MaximizeTempHP            bool     `json:"maximize_temp_hp,omitempty"`
	SenseLink                 bool     `json:"sense_link,omitempty"`
	DropToZeroTo1             bool     `json:"drop_to_zero_to_one,omitempty"`
	OncePerLongRest           bool     `json:"once_per_long_rest,omitempty"`
	OriginFeat                bool     `json:"origin_feat,omitempty"`
	PactWeapon                bool     `json:"pact_weapon,omitempty"`
	PactFamiliar              bool     `json:"pact_familiar,omitempty"`
	BookOfShadows             bool     `json:"book_of_shadows,omitempty"`
	SwimSpeed                 bool     `json:"swim_speed,omitempty"`
	WaterBreathing            bool     `json:"water_breathing,omitempty"`
	SeesMagicalDarkness       bool     `json:"sees_magical_darkness,omitempty"`
	FamiliarAttack            bool     `json:"familiar_attack,omitempty"`
	FamiliarSpecialForms      []string `json:"familiar_special_forms,omitempty"`
	ForgoAttackForFamiliar    bool     `json:"forgo_attack_for_familiar,omitempty"`
	FamiliarSpeeds            []string `json:"familiar_speeds,omitempty"`
	FamiliarDamageTypeChoices []string `json:"familiar_damage_type_choices,omitempty"`
	FamiliarSpellSaveDC       bool     `json:"familiar_spell_save_dc,omitempty"`
	FamiliarResistance        bool     `json:"familiar_resistance,omitempty"`
	SpellcastingFocus         bool     `json:"spellcasting_focus,omitempty"`
	CharismaAttackAndDamage   bool     `json:"charisma_attack_and_damage,omitempty"`
	DamageTypeChoices         []string `json:"damage_type_choices,omitempty"`
	BookCantrips              int      `json:"book_cantrips,omitempty"`
	BookRituals               int      `json:"book_rituals,omitempty"`
	ProneCondition            bool     `json:"prone_condition,omitempty"`
	MaxTargetSize             string   `json:"max_target_size,omitempty"`
	SenseLinkAction           string   `json:"sense_link_action,omitempty"`
	CastThroughLinkRangeFt    int      `json:"cast_through_link_range_ft,omitempty"`
	HealingHitDie             bool     `json:"healing_hit_die,omitempty"`
}

var invocationPrerequisiteTypes = map[string]bool{
	"cantrip_damage": true, "cantrip_attack": true, "cantrip_damage_range": true,
	"pact": true, "invocation": true,
}

var invocationPacts = map[string]bool{"blade": true, "chain": true, "tome": true}

var invocationCastModes = map[string]bool{"at_will": true, valueOncePerLongRest: true}

var invocationConditions = map[string]bool{"dim_light_or_darkness": true}

var invocationRepeatDistinct = map[string]bool{valueCantrip: true, "origin_feat": true}

var invocationDamageDice = map[string]bool{"1d6": true, "1d8": true}

var invocationFamiliarSpeeds = map[string]bool{"fly": true, "swim": true}

var invocationTargetSizes = map[string]bool{"large": true, "huge": true}

func LoadInvocations() (*InvocationData, error) {
	raw, err := dataFS.ReadFile("data/" + Version + "/invocations.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog invocations: %w", err)
	}
	var data InvocationData
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog invocations: %w", err)
	}
	if err := data.validate(); err != nil {
		return nil, err
	}
	return &data, nil
}

func MustLoadInvocations() *InvocationData {
	data, err := LoadInvocations()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *InvocationData) InvocationNames() []string {
	names := make([]string, 0, len(data.Invocations))
	for _, invocation := range data.Invocations {
		names = append(names, invocation.Name)
	}
	return names
}

func (data *InvocationData) InvocationByID(id string) (Invocation, bool) {
	for _, invocation := range data.Invocations {
		if invocation.ID == id {
			return invocation, true
		}
	}
	return Invocation{}, false
}

func (data *InvocationData) validate() error {
	if data.Version != Version {
		return fmt.Errorf("invocation catalog version %q does not match %q", data.Version, Version)
	}
	if strings.TrimSpace(data.Source) == "" {
		return fmt.Errorf("invocation catalog source is empty")
	}
	if strings.TrimSpace(data.License) == "" {
		return fmt.Errorf("invocation catalog license is empty")
	}
	if len(data.Invocations) != 28 {
		return fmt.Errorf("invocation catalog has %d invocations, want 28", len(data.Invocations))
	}
	ids := make(map[string]bool, len(data.Invocations))
	names := make(map[string]bool, len(data.Invocations))
	for _, invocation := range data.Invocations {
		if !slugPattern.MatchString(invocation.ID) || ids[invocation.ID] || invocation.Name == "" || names[invocation.Name] {
			return fmt.Errorf("invalid invocation %q", invocation.ID)
		}
		ids[invocation.ID] = true
		names[invocation.Name] = true
	}
	for _, invocation := range data.Invocations {
		if err := validateInvocation(invocation, ids); err != nil {
			return fmt.Errorf("invocation %q: %w", invocation.ID, err)
		}
	}
	return nil
}

func validateInvocation(invocation Invocation, ids map[string]bool) error {
	if invocation.MinimumLevel < 1 || invocation.MinimumLevel > 20 {
		return fmt.Errorf("invalid minimum level %d", invocation.MinimumLevel)
	}
	if invocation.RepeatDistinct != "" {
		if !invocation.Repeatable || !invocationRepeatDistinct[invocation.RepeatDistinct] {
			return fmt.Errorf("invalid repeat distinct %q", invocation.RepeatDistinct)
		}
	}
	if err := validateInvocationPrerequisites(invocation.Prerequisites, ids); err != nil {
		return err
	}
	if invocation.Mechanics != nil {
		if err := validateInvocationMechanics(*invocation.Mechanics); err != nil {
			return err
		}
	}
	return nil
}

func validateInvocationPrerequisites(prerequisites []InvocationPrerequisite, ids map[string]bool) error {
	for _, prerequisite := range prerequisites {
		if !invocationPrerequisiteTypes[prerequisite.Type] {
			return fmt.Errorf("invalid prerequisite type %q", prerequisite.Type)
		}
		switch prerequisite.Type {
		case "cantrip_damage", "cantrip_attack", "cantrip_damage_range":
			if prerequisite.Value != "" {
				return fmt.Errorf("cantrip prerequisite takes no value")
			}
		case "pact":
			if !invocationPacts[prerequisite.Value] {
				return fmt.Errorf("invalid pact %q", prerequisite.Value)
			}
		case "invocation":
			if prerequisite.Value == "" || !ids[prerequisite.Value] {
				return fmt.Errorf("unknown invocation prerequisite %q", prerequisite.Value)
			}
		}
	}
	return nil
}

func validateInvocationMechanics(mechanics InvocationMechanics) error {
	if err := validateInvocationEffects(mechanics); err != nil {
		return err
	}
	if err := validateInvocationGrants(mechanics); err != nil {
		return err
	}
	return validateInvocationNumbers(mechanics)
}

func validateInvocationEffects(mechanics InvocationMechanics) error {
	if err := validateInvocationSpell(mechanics); err != nil {
		return err
	}
	if err := validateInvocationDamage(mechanics); err != nil {
		return err
	}
	return validateInvocationFamiliar(mechanics)
}

func validateInvocationSpell(mechanics InvocationMechanics) error {
	if err := validateInvocationCast(mechanics); err != nil {
		return err
	}
	if err := validateInvocationCapacity(mechanics); err != nil {
		return err
	}
	if mechanics.TargetSelf && strings.TrimSpace(mechanics.Spell) == "" {
		return fmt.Errorf("target self requires a spell")
	}
	if mechanics.SenseLinkAction != "" && (!mechanics.SenseLink || mechanics.SenseLinkAction != valueBonusAction) {
		return fmt.Errorf("invalid sense link action %q", mechanics.SenseLinkAction)
	}
	return nil
}

func validateInvocationCast(mechanics InvocationMechanics) error {
	if mechanics.CastWithoutSlot != "" {
		if !invocationCastModes[mechanics.CastWithoutSlot] || strings.TrimSpace(mechanics.Spell) == "" {
			return fmt.Errorf("invalid cast without slot")
		}
	}
	if mechanics.Condition != "" && !invocationConditions[mechanics.Condition] {
		return fmt.Errorf("invalid condition %q", mechanics.Condition)
	}
	return nil
}

func validateInvocationCapacity(mechanics InvocationMechanics) error {
	if mechanics.NameCapacity != "" && mechanics.NameCapacity != valueCharismaModifier {
		return fmt.Errorf("invalid name capacity %q", mechanics.NameCapacity)
	}
	if mechanics.NameCapacity != "" && mechanics.NameCapacityMinimum < 1 {
		return fmt.Errorf("name capacity %q has no minimum", mechanics.NameCapacity)
	}
	if mechanics.NameCapacity == "" && mechanics.NameCapacityMinimum != 0 {
		return fmt.Errorf("name capacity minimum without a capacity")
	}
	return nil
}

func validateInvocationDamage(mechanics InvocationMechanics) error {
	if mechanics.DamageBonus != "" && mechanics.DamageBonus != valueCharismaModifier {
		return fmt.Errorf("invalid damage bonus %q", mechanics.DamageBonus)
	}
	if mechanics.DamageDie != "" && !invocationDamageDice[mechanics.DamageDie] {
		return fmt.Errorf("invalid damage die %q", mechanics.DamageDie)
	}
	if mechanics.DamageType != "" && !damageTypeIDs[mechanics.DamageType] {
		return fmt.Errorf("invalid damage type %q", mechanics.DamageType)
	}
	if mechanics.MaxTargetSize != "" && !invocationTargetSizes[mechanics.MaxTargetSize] {
		return fmt.Errorf("invalid target size %q", mechanics.MaxTargetSize)
	}
	if err := validateValues("damage type choice", mechanics.DamageTypeChoices, damageTypeIDs); err != nil {
		return err
	}
	return validateValues("familiar damage type choice", mechanics.FamiliarDamageTypeChoices, damageTypeIDs)
}

func validateInvocationFamiliar(mechanics InvocationMechanics) error {
	if err := validateValues("familiar speed", mechanics.FamiliarSpeeds, invocationFamiliarSpeeds); err != nil {
		return err
	}
	return validateInvocationFamiliarForms(mechanics.FamiliarSpecialForms)
}

func validateInvocationFamiliarForms(forms []string) error {
	seen := make(map[string]bool, len(forms))
	for _, form := range forms {
		if !slugPattern.MatchString(form) || seen[form] {
			return fmt.Errorf("invalid familiar special form %q", form)
		}
		seen[form] = true
	}
	return nil
}

func validateInvocationGrants(mechanics InvocationMechanics) error {
	if mechanics.CharismaAttackAndDamage && !mechanics.PactWeapon {
		return fmt.Errorf("charisma attack and damage requires a pact weapon")
	}
	if mechanics.SpellcastingFocus && !mechanics.PactWeapon && !mechanics.BookOfShadows {
		return fmt.Errorf("spellcasting focus requires a pact weapon or the Book of Shadows")
	}
	if mechanics.ForgoAttackForFamiliar && !mechanics.PactFamiliar {
		return fmt.Errorf("forgo attack for familiar requires a pact familiar")
	}
	if (mechanics.BookCantrips > 0 || mechanics.BookRituals > 0) && !mechanics.BookOfShadows {
		return fmt.Errorf("book spells require the Book of Shadows")
	}
	return nil
}

func validateInvocationNumbers(mechanics InvocationMechanics) error {
	for _, value := range []int{
		mechanics.RangeBonusPerLevel, mechanics.PushDistanceFt, mechanics.SeeInDarknessFt,
		mechanics.TruesightFt, mechanics.ExtraAttacks, mechanics.FamiliarSpeedFt,
		mechanics.BookCantrips, mechanics.BookRituals, mechanics.CastThroughLinkRangeFt,
		mechanics.NameCapacityMinimum,
	} {
		if value < 0 {
			return fmt.Errorf("invocation mechanic has a negative value")
		}
	}
	return nil
}
