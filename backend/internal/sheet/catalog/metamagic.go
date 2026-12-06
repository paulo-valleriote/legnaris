package catalog

import (
	"fmt"
	"strings"

	sharedjson "legnaris/backend/shared/json"
)

type MetamagicData struct {
	Version   string            `json:"version"`
	Source    string            `json:"source"`
	License   string            `json:"license"`
	Metamagic []MetamagicOption `json:"metamagic"`
}

type MetamagicOption struct {
	ID            string              `json:"id"`
	Name          string              `json:"name"`
	SorceryPoints int                 `json:"sorcery_points"`
	Mechanics     *MetamagicMechanics `json:"mechanics,omitempty"`
}

type MetamagicMechanics struct {
	ProtectCreatures        string   `json:"protect_creatures,omitempty"`
	ProtectCreaturesMinimum int      `json:"protect_creatures_minimum,omitempty"`
	RangeMultiplier         int      `json:"range_multiplier,omitempty"`
	TouchRangeFt            int      `json:"touch_range_ft,omitempty"`
	RerollDamageDice        string   `json:"reroll_damage_dice,omitempty"`
	RerollDamageDiceMinimum int      `json:"reroll_damage_dice_minimum,omitempty"`
	DurationMultiplier      int      `json:"duration_multiplier,omitempty"`
	MaxDurationHours        int      `json:"max_duration_hours,omitempty"`
	SaveDisadvantage        bool     `json:"save_disadvantage,omitempty"`
	Targets                 int      `json:"targets,omitempty"`
	CastingTime             string   `json:"casting_time,omitempty"`
	DamageTypes             []string `json:"damage_types,omitempty"`
	EffectiveLevelIncrease  int      `json:"effective_level_increase,omitempty"`
	AllowWithOther          bool     `json:"allow_with_other,omitempty"`
	ConcentrationAdvantage  bool     `json:"concentration_advantage,omitempty"`
	NoLeveledSpellSameTurn  bool     `json:"no_leveled_spell_same_turn,omitempty"`
	RerollAttack            bool     `json:"reroll_attack,omitempty"`
	Componentless           bool     `json:"componentless,omitempty"`
	ExceptCostlyMaterials   bool     `json:"except_costly_materials,omitempty"`
}

var metamagicCastingTimes = map[string]bool{valueBonusAction: true}

func LoadMetamagic() (*MetamagicData, error) {
	raw, err := dataFS.ReadFile("data/" + Version + "/metamagic.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog metamagic: %w", err)
	}
	var data MetamagicData
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog metamagic: %w", err)
	}
	if err := data.validate(); err != nil {
		return nil, err
	}
	return &data, nil
}

func MustLoadMetamagic() *MetamagicData {
	data, err := LoadMetamagic()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *MetamagicData) MetamagicNames() []string {
	names := make([]string, 0, len(data.Metamagic))
	for _, option := range data.Metamagic {
		names = append(names, option.Name)
	}
	return names
}

func (data *MetamagicData) MetamagicByID(id string) (MetamagicOption, bool) {
	for _, option := range data.Metamagic {
		if option.ID == id {
			return option, true
		}
	}
	return MetamagicOption{}, false
}

func (data *MetamagicData) validate() error {
	if data.Version != Version {
		return fmt.Errorf("metamagic catalog version %q does not match %q", data.Version, Version)
	}
	if strings.TrimSpace(data.Source) == "" {
		return fmt.Errorf("metamagic catalog source is empty")
	}
	if strings.TrimSpace(data.License) == "" {
		return fmt.Errorf("metamagic catalog license is empty")
	}
	if len(data.Metamagic) != 10 {
		return fmt.Errorf("metamagic catalog has %d options, want 10", len(data.Metamagic))
	}
	ids := make(map[string]bool, len(data.Metamagic))
	names := make(map[string]bool, len(data.Metamagic))
	for _, option := range data.Metamagic {
		if !slugPattern.MatchString(option.ID) || ids[option.ID] || option.Name == "" || names[option.Name] {
			return fmt.Errorf("invalid metamagic option %q", option.ID)
		}
		if option.SorceryPoints <= 0 {
			return fmt.Errorf("metamagic option %q has no sorcery point cost", option.ID)
		}
		if option.Mechanics != nil {
			if err := validateMetamagicMechanics(*option.Mechanics); err != nil {
				return fmt.Errorf("metamagic option %q: %w", option.ID, err)
			}
		}
		ids[option.ID] = true
		names[option.Name] = true
	}
	return nil
}

func validateMetamagicMechanics(mechanics MetamagicMechanics) error {
	if err := validateMetamagicProtection(mechanics); err != nil {
		return err
	}
	if err := validateMetamagicReroll(mechanics); err != nil {
		return err
	}
	return validateMetamagicValues(mechanics)
}

func validateMetamagicProtection(mechanics MetamagicMechanics) error {
	if mechanics.ProtectCreatures != "" && mechanics.ProtectCreatures != valueCharismaModifier {
		return fmt.Errorf("invalid protect creatures %q", mechanics.ProtectCreatures)
	}
	if mechanics.ProtectCreatures != "" && mechanics.ProtectCreaturesMinimum < 1 {
		return fmt.Errorf("protect creatures %q has no minimum", mechanics.ProtectCreatures)
	}
	if mechanics.ProtectCreatures == "" && mechanics.ProtectCreaturesMinimum != 0 {
		return fmt.Errorf("protect creatures minimum without a protection")
	}
	return nil
}

func validateMetamagicReroll(mechanics MetamagicMechanics) error {
	if mechanics.RerollDamageDice != "" && mechanics.RerollDamageDice != valueCharismaModifier {
		return fmt.Errorf("invalid reroll damage dice %q", mechanics.RerollDamageDice)
	}
	if mechanics.RerollDamageDice != "" && mechanics.RerollDamageDiceMinimum < 1 {
		return fmt.Errorf("reroll damage dice %q has no minimum", mechanics.RerollDamageDice)
	}
	if mechanics.RerollDamageDice == "" && mechanics.RerollDamageDiceMinimum != 0 {
		return fmt.Errorf("reroll damage dice minimum without a reroll")
	}
	return nil
}

func validateMetamagicValues(mechanics MetamagicMechanics) error {
	if mechanics.CastingTime != "" && !metamagicCastingTimes[mechanics.CastingTime] {
		return fmt.Errorf("invalid casting time %q", mechanics.CastingTime)
	}
	if err := validateValues("damage type", mechanics.DamageTypes, damageTypeIDs); err != nil {
		return err
	}
	for _, value := range []int{
		mechanics.RangeMultiplier, mechanics.TouchRangeFt, mechanics.DurationMultiplier,
		mechanics.MaxDurationHours, mechanics.Targets, mechanics.EffectiveLevelIncrease,
	} {
		if value < 0 {
			return fmt.Errorf("metamagic mechanic has a negative value")
		}
	}
	if mechanics.SaveDisadvantage && mechanics.Targets <= 0 {
		return fmt.Errorf("save disadvantage has no target count")
	}
	return nil
}
