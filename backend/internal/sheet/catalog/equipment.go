package catalog

import (
	"fmt"
	"strings"

	sharedjson "legnaris/backend/shared/json"
)

type EquipmentData struct {
	Version string     `json:"version"`
	Source  string     `json:"source"`
	License string     `json:"license"`
	Weapons []Weapon   `json:"weapons"`
	Armors  []Armor    `json:"armor"`
	Gear    []GearItem `json:"gear"`
	Tools   []Tool     `json:"tools"`
}

type Weapon struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Tags       []string         `json:"tags"`
	Category   string           `json:"category"`
	Kind       string           `json:"kind"`
	Damage     string           `json:"damage"`
	DamageType string           `json:"damage_type"`
	Properties []WeaponProperty `json:"properties,omitempty"`
	Mastery    string           `json:"mastery"`
	WeightOZ   int              `json:"weight_oz"`
	CostCP     int              `json:"cost_cp"`
}

type WeaponProperty struct {
	ID              string `json:"id"`
	RangeNormal     int    `json:"range_normal,omitempty"`
	RangeLong       int    `json:"range_long,omitempty"`
	Ammunition      string `json:"ammunition,omitempty"`
	VersatileDamage string `json:"versatile_damage,omitempty"`
	Exception       string `json:"exception,omitempty"`
}

type Armor struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Tags                []string `json:"tags"`
	Category            string   `json:"category"`
	ACBase              int      `json:"ac_base,omitempty"`
	ACBonus             int      `json:"ac_bonus,omitempty"`
	DexBonus            bool     `json:"dex_bonus"`
	DexMax              int      `json:"dex_max,omitempty"`
	StrengthMin         int      `json:"strength_min,omitempty"`
	StealthDisadvantage bool     `json:"stealth_disadvantage,omitempty"`
	DonMinutes          int      `json:"don_minutes,omitempty"`
	DoffMinutes         int      `json:"doff_minutes,omitempty"`
	DonAction           string   `json:"don_action,omitempty"`
	WeightOZ            int      `json:"weight_oz"`
	CostCP              int      `json:"cost_cp"`
}

type GearItem struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Tags         []string  `json:"tags"`
	Category     string    `json:"category"`
	CostCP       int       `json:"cost_cp"`
	CostVaries   bool      `json:"cost_varies,omitempty"`
	WeightOZ     int       `json:"weight_oz"`
	WeightVaries bool      `json:"weight_varies,omitempty"`
	WeightNote   string    `json:"weight_note,omitempty"`
	Variants     []Variant `json:"variants,omitempty"`
	Contents     []string  `json:"contents,omitempty"`
}

type Tool struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Tags         []string  `json:"tags"`
	Category     string    `json:"category"`
	Ability      string    `json:"ability"`
	CostCP       int       `json:"cost_cp"`
	CostVaries   bool      `json:"cost_varies,omitempty"`
	WeightOZ     int       `json:"weight_oz"`
	WeightVaries bool      `json:"weight_varies,omitempty"`
	Variants     []Variant `json:"variants,omitempty"`
}

type Variant struct {
	Name     string `json:"name"`
	CostCP   int    `json:"cost_cp"`
	WeightOZ int    `json:"weight_oz"`
	Quantity int    `json:"quantity,omitempty"`
	Unit     string `json:"unit,omitempty"`
	Storage  string `json:"storage,omitempty"`
}

var equipmentWeaponCategories = map[string]bool{"simple": true, valueMartial: true}

var equipmentWeaponKinds = map[string]bool{"melee": true, "ranged": true}

var equipmentMasteries = map[string]bool{
	"cleave": true, "graze": true, "nick": true, "push": true,
	"sap": true, "slow": true, "topple": true, "vex": true,
}

var equipmentWeaponProperties = map[string]bool{
	valueAmmunition: true, "finesse": true, valueHeavy: true, valueLight: true, "loading": true,
	"reach": true, valueThrown: true, "two_handed": true, valueVersatile: true,
}

var equipmentArmorCategories = map[string]bool{valueLight: true, valueMedium: true, valueHeavy: true, "shield": true}

var equipmentGearCategories = map[string]bool{"gear": true, "ammunition": true, "focus": true, "pack": true}

var equipmentWeightNotes = map[string]bool{"full": true}

var equipmentToolCategories = map[string]bool{"artisan": true, "gaming": true, "musical": true, "other": true}

var equipmentArmorActions = map[string]bool{"utilize": true}

func LoadEquipment() (*EquipmentData, error) {
	raw, err := dataFS.ReadFile("data/" + Version + "/equipment.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog equipment: %w", err)
	}
	var data EquipmentData
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog equipment: %w", err)
	}
	if err := data.validate(); err != nil {
		return nil, err
	}
	return &data, nil
}

func MustLoadEquipment() *EquipmentData {
	data, err := LoadEquipment()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *EquipmentData) validate() error {
	if err := validateEquipmentCounts(data); err != nil {
		return err
	}
	entries := make([]catalogEntry, 0, 155)
	for _, weapon := range data.Weapons {
		entries = append(entries, catalogEntry{ID: weapon.ID, Name: weapon.Name})
	}
	for _, armor := range data.Armors {
		entries = append(entries, catalogEntry{ID: armor.ID, Name: armor.Name})
	}
	for _, item := range data.Gear {
		entries = append(entries, catalogEntry{ID: item.ID, Name: item.Name})
	}
	for _, tool := range data.Tools {
		entries = append(entries, catalogEntry{ID: tool.ID, Name: tool.Name})
	}
	if _, err := validateCatalogIdentities("equipment", entries); err != nil {
		return err
	}
	for _, weapon := range data.Weapons {
		if err := validateWeapon(weapon); err != nil {
			return fmt.Errorf("weapon %q: %w", weapon.ID, err)
		}
	}
	for _, armor := range data.Armors {
		if err := validateArmor(armor); err != nil {
			return fmt.Errorf("armor %q: %w", armor.ID, err)
		}
	}
	for _, item := range data.Gear {
		if err := validateGear(item); err != nil {
			return fmt.Errorf("gear %q: %w", item.ID, err)
		}
	}
	for _, tool := range data.Tools {
		if err := validateTool(tool); err != nil {
			return fmt.Errorf("tool %q: %w", tool.ID, err)
		}
	}
	return nil
}

func validateEquipmentCounts(data *EquipmentData) error {
	total := len(data.Weapons) + len(data.Armors) + len(data.Gear) + len(data.Tools)
	if err := validateCatalogHeader("equipment", data.Version, data.Source, data.License, total, 155); err != nil {
		return err
	}
	if len(data.Weapons) != 38 {
		return fmt.Errorf("equipment catalog has %d weapons, want 38", len(data.Weapons))
	}
	if len(data.Armors) != 13 {
		return fmt.Errorf("equipment catalog has %d armor entries, want 13", len(data.Armors))
	}
	if len(data.Gear) != 79 {
		return fmt.Errorf("equipment catalog has %d gear entries, want 79", len(data.Gear))
	}
	if len(data.Tools) != 25 {
		return fmt.Errorf("equipment catalog has %d tools, want 25", len(data.Tools))
	}
	return nil
}

func validateWeapon(weapon Weapon) error {
	if err := validateEntityTags("weapon", weapon.Tags); err != nil {
		return err
	}
	if !equipmentWeaponCategories[weapon.Category] {
		return fmt.Errorf("invalid category %q", weapon.Category)
	}
	if !equipmentWeaponKinds[weapon.Kind] {
		return fmt.Errorf("invalid kind %q", weapon.Kind)
	}
	if weapon.Damage == "" || !damageTypeIDs[weapon.DamageType] {
		return fmt.Errorf("invalid damage %q %q", weapon.Damage, weapon.DamageType)
	}
	if !equipmentMasteries[weapon.Mastery] {
		return fmt.Errorf("invalid mastery %q", weapon.Mastery)
	}
	if weapon.CostCP < 0 || weapon.WeightOZ < 0 {
		return fmt.Errorf("negative cost or weight")
	}
	return validateWeaponProperties(weapon.Properties)
}

func validateWeaponProperties(properties []WeaponProperty) error {
	seen := make(map[string]bool, len(properties))
	for _, property := range properties {
		if !equipmentWeaponProperties[property.ID] || seen[property.ID] {
			return fmt.Errorf("invalid property %q", property.ID)
		}
		seen[property.ID] = true
		if err := validateWeaponProperty(property); err != nil {
			return err
		}
	}
	return nil
}

func validateWeaponProperty(property WeaponProperty) error {
	switch property.ID {
	case valueAmmunition:
		if property.RangeNormal <= 0 || property.RangeLong <= property.RangeNormal || property.Ammunition == "" {
			return fmt.Errorf("invalid ammunition property")
		}
	case valueThrown:
		if property.RangeNormal <= 0 || property.RangeLong <= property.RangeNormal {
			return fmt.Errorf("invalid thrown property")
		}
	case valueVersatile:
		if property.VersatileDamage == "" {
			return fmt.Errorf("versatile property without damage")
		}
	}
	if property.Exception != "" && property.Exception != "unless_mounted" {
		return fmt.Errorf("invalid property exception %q", property.Exception)
	}
	return nil
}

func validateArmor(armor Armor) error {
	if err := validateEntityTags("armor", armor.Tags); err != nil {
		return err
	}
	if !equipmentArmorCategories[armor.Category] {
		return fmt.Errorf("invalid category %q", armor.Category)
	}
	if err := validateArmorAC(armor); err != nil {
		return err
	}
	if armor.DexMax < 0 || armor.DexMax > 2 || armor.StrengthMin < 0 || armor.StrengthMin > 20 {
		return fmt.Errorf("invalid armor values")
	}
	if armor.DonMinutes < 0 || armor.DoffMinutes < 0 {
		return fmt.Errorf("negative don or doff time")
	}
	if armor.DonAction != "" && !equipmentArmorActions[armor.DonAction] {
		return fmt.Errorf("invalid don action %q", armor.DonAction)
	}
	if armor.CostCP < 0 || armor.WeightOZ < 0 {
		return fmt.Errorf("negative cost or weight")
	}
	return nil
}

func validateArmorAC(armor Armor) error {
	if armor.Category == "shield" {
		if armor.ACBonus <= 0 || armor.ACBase != 0 {
			return fmt.Errorf("shield without an AC bonus")
		}
		return nil
	}
	if armor.ACBase <= 0 {
		return fmt.Errorf("armor without an AC base")
	}
	return nil
}

func validateGear(item GearItem) error {
	if err := validateEntityTags("gear item", item.Tags); err != nil {
		return err
	}
	if !equipmentGearCategories[item.Category] {
		return fmt.Errorf("invalid category %q", item.Category)
	}
	if item.CostCP < 0 || item.WeightOZ < 0 {
		return fmt.Errorf("negative cost or weight")
	}
	if item.WeightNote != "" && !equipmentWeightNotes[item.WeightNote] {
		return fmt.Errorf("invalid weight note %q", item.WeightNote)
	}
	if item.Category == valueAmmunition {
		if len(item.Variants) == 0 {
			return fmt.Errorf("ammunition without variants")
		}
		for _, variant := range item.Variants {
			if variant.Quantity <= 0 || variant.Unit == "" {
				return fmt.Errorf("ammunition variant without a quantity or unit")
			}
		}
	}
	if item.Category == "pack" && len(item.Contents) == 0 {
		return fmt.Errorf("pack without contents")
	}
	return validateVariants(item.Variants)
}

func validateTool(tool Tool) error {
	if err := validateEntityTags("tool", tool.Tags); err != nil {
		return err
	}
	if !equipmentToolCategories[tool.Category] {
		return fmt.Errorf("invalid category %q", tool.Category)
	}
	if !abilityIDs[tool.Ability] {
		return fmt.Errorf("invalid ability %q", tool.Ability)
	}
	if tool.CostCP < 0 || tool.WeightOZ < 0 {
		return fmt.Errorf("negative cost or weight")
	}
	if (tool.Category == "gaming" || tool.Category == "musical") && len(tool.Variants) == 0 {
		return fmt.Errorf("tool without variants")
	}
	return validateVariants(tool.Variants)
}

func validateVariants(variants []Variant) error {
	seen := make(map[string]bool, len(variants))
	for _, variant := range variants {
		if strings.TrimSpace(variant.Name) == "" || seen[variant.Name] {
			return fmt.Errorf("invalid variant %q", variant.Name)
		}
		if variant.CostCP < 0 || variant.WeightOZ < 0 || variant.Quantity < 0 {
			return fmt.Errorf("variant %q has a negative value", variant.Name)
		}
		if variant.Quantity > 0 && variant.Unit == "" {
			return fmt.Errorf("variant %q has a quantity without a unit", variant.Name)
		}
		if variant.Quantity == 0 && variant.Unit != "" {
			return fmt.Errorf("variant %q has a unit without a quantity", variant.Name)
		}
		seen[variant.Name] = true
	}
	return nil
}
