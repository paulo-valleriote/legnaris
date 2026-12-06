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
	Spell                  string `json:"spell,omitempty"`
	CastWithoutSlot        string `json:"cast_without_slot,omitempty"`
	DamageBonus            string `json:"damage_bonus,omitempty"`
	RangeBonusPerLevel     int    `json:"range_bonus_per_level,omitempty"`
	PushDistanceFt         int    `json:"push_distance_ft,omitempty"`
	DarkvisionFt           int    `json:"darkvision_ft,omitempty"`
	TruesightFt            int    `json:"truesight_ft,omitempty"`
	ExtraAttacks           int    `json:"extra_attacks,omitempty"`
	DamageDie              string `json:"damage_die,omitempty"`
	NameCapacity           string `json:"name_capacity,omitempty"`
	Condition              string `json:"condition,omitempty"`
	FamiliarSpeedFt        int    `json:"familiar_speed_ft,omitempty"`
	AdvantageConcentration bool   `json:"advantage_concentration,omitempty"`
	OncePerTurn            bool   `json:"once_per_turn,omitempty"`
	DamageDiePerSlot       bool   `json:"damage_die_per_slot,omitempty"`
	MaximizeTempHP         bool   `json:"maximize_temp_hp,omitempty"`
	SenseLink              bool   `json:"sense_link,omitempty"`
	DropToZeroTo1          bool   `json:"drop_to_zero_to_one,omitempty"`
	OncePerLongRest        bool   `json:"once_per_long_rest,omitempty"`
	OriginFeat             bool   `json:"origin_feat,omitempty"`
	PactWeapon             bool   `json:"pact_weapon,omitempty"`
	PactFamiliar           bool   `json:"pact_familiar,omitempty"`
	BookOfShadows          bool   `json:"book_of_shadows,omitempty"`
	SwimSpeed              bool   `json:"swim_speed,omitempty"`
	WaterBreathing         bool   `json:"water_breathing,omitempty"`
	FamiliarAttack         bool   `json:"familiar_attack,omitempty"`
	HealingHitDie          bool   `json:"healing_hit_die,omitempty"`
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
	if mechanics.CastWithoutSlot != "" {
		if !invocationCastModes[mechanics.CastWithoutSlot] || strings.TrimSpace(mechanics.Spell) == "" {
			return fmt.Errorf("invalid cast without slot")
		}
	}
	if mechanics.DamageBonus != "" && mechanics.DamageBonus != valueCharismaModifier {
		return fmt.Errorf("invalid damage bonus %q", mechanics.DamageBonus)
	}
	if mechanics.NameCapacity != "" && mechanics.NameCapacity != valueCharismaModifier {
		return fmt.Errorf("invalid name capacity %q", mechanics.NameCapacity)
	}
	if mechanics.Condition != "" && !invocationConditions[mechanics.Condition] {
		return fmt.Errorf("invalid condition %q", mechanics.Condition)
	}
	if mechanics.DamageDie != "" && !invocationDamageDice[mechanics.DamageDie] {
		return fmt.Errorf("invalid damage die %q", mechanics.DamageDie)
	}
	for _, value := range []int{
		mechanics.RangeBonusPerLevel, mechanics.PushDistanceFt, mechanics.DarkvisionFt,
		mechanics.TruesightFt, mechanics.ExtraAttacks, mechanics.FamiliarSpeedFt,
	} {
		if value < 0 {
			return fmt.Errorf("invocation mechanic has a negative value")
		}
	}
	return nil
}
