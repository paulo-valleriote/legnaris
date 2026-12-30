package template

import (
	"fmt"
	"strings"
)

const (
	fifthAttacksSection   = "attacks"
	fifthInventorySection = "inventory"
	fifthFeaturesSection  = "features"
	fifthSpellsSection    = "spells"
	fifthResourcesSection = "resources"

	fifthRecordListKey = "list"

	fifthAttacksCapacity   = 10
	fifthInventoryCapacity = 100
	fifthFeaturesCapacity  = 50
	fifthSpellsCapacity    = 100
	fifthResourcesCapacity = 20

	fifthAttacksMaxRecords   = 6
	fifthInventoryMaxRecords = 20
	fifthFeaturesMaxRecords  = 15
	fifthSpellsMaxRecords    = 30
	fifthResourcesMaxRecords = 6

	fifthAttackAbilityGroup = "attackAbility"

	fifthAttackToHitKey       = "toHit"
	fifthAttackDamageBonusKey = "damageBonus"
	fifthAttackDamageKey      = "damage"
	fifthAttackNotesKey       = "notes"
	fifthAttackProficientKey  = "proficient"
	fifthAttackMiscKey        = "misc"

	fifthInventoryItemsKey       = "items"
	fifthInventoryQuantityKey    = "quantity"
	fifthInventoryWeightKey      = "weight"
	fifthInventoryAttunedKey     = "attuned"
	fifthInventoryNotesKey       = "notes"
	fifthInventoryLineWeightKey  = "lineWeight"
	fifthInventoryTotalWeightKey = "totalWeight"

	fifthFeatureSourceKey = "source"
	fifthFeatureTextKey   = "text"

	fifthSpellLevelKey         = "level"
	fifthSpellPreparedKey      = "prepared"
	fifthSpellConcentrationKey = "concentration"
	fifthSpellRitualKey        = "ritual"
	fifthSpellNotesKey         = "notes"

	fifthResourceLimit            = 100
	fifthResourceMaxKey           = "max"
	fifthResourceUsedKey          = "used"
	fifthResourceRechargeGroup    = "resourceRecharge"
	fifthResourceRechargeShortKey = "rechargeShort"
	fifthResourceRechargeLongKey  = "rechargeLong"
	fifthResourceRechargeNoneKey  = "rechargeNone"
)

var (
	fifthAttacksOrder = []string{fifthRecordListKey}

	fifthInventoryOrder = []string{
		fifthInventoryItemsKey, fifthInventoryTotalWeightKey, fifthInventoryAttunedKey,
	}

	fifthFeaturesOrder = []string{fifthRecordListKey}

	fifthSpellsOrder = []string{fifthRecordListKey}

	fifthResourcesOrder = []string{fifthRecordListKey}
)

func fifthAttacksGroup() FieldGroup {
	return FieldGroup{
		fifthRecordListKey: {List: &ListSchema{
			Label: "Attacks",
			Columns: []string{
				fieldNameName, fifthAttackToHitKey, fifthAttackDamageBonusKey,
				fifthAttackDamageKey, fifthAttackNotesKey,
			},
			Capacity:   fifthAttacksCapacity,
			MaxRecords: fifthAttacksMaxRecords,
			Shape:      fifthAttackShape(),
			Dice:       "1d20 + @.toHit + exhaustion.penalty",
		}},
	}
}

func fifthAttackShape() FieldGroup {
	shape := FieldGroup{
		fieldNameName:            textField("Name"),
		fifthAttackProficientKey: fifthRecordFlag("Proficient"),
		fifthAttackMiscKey:       wholeRange(numField("Misc", 0), -20, 20),
		fifthAttackDamageKey:     textField("Damage"),
		fifthAttackNotesKey:      textField("Notes"),
	}

	toHitTerms := make([]string, 0, len(abilities))
	damageTerms := make([]string, 0, len(abilities))
	dependencies := make([][]string, 0, len(abilities)*2)

	for _, ability := range abilities {
		key := fifthAbilityFlagKey(ability.key)
		def := 0.0
		if ability.key == abilityStrength {
			def = 1
		}
		shape[key] = fifthChoice("Ability", ability.label, def, fifthAttackAbilityGroup)

		modifier := Path{fifthAbilitiesSection, ability.key, fifthModKey}.EngineKey()
		toHitTerms = append(toHitTerms, fmt.Sprintf("record_%s * %s", key, modifier))
		damageTerms = append(damageTerms, fmt.Sprintf("record_%s * %s", key, modifier))
		dependencies = append(dependencies, []string{key}, []string{fifthAbilitiesSection, ability.key, fifthModKey})
	}

	proficiency := Path{fifthIdentitySection, fieldNameProficiencyBonus}.EngineKey()
	toHitFormula := strings.Join(toHitTerms, " + ") +
		fmt.Sprintf(" + record_%s * %s + record_%s", fifthAttackProficientKey, proficiency, fifthAttackMiscKey)
	toHitDependencies := append([][]string{}, dependencies...)
	toHitDependencies = append(toHitDependencies,
		[]string{fifthAttackProficientKey},
		[]string{fifthIdentitySection, fieldNameProficiencyBonus},
		[]string{fifthAttackMiscKey},
	)

	shape[fifthAttackToHitKey] = calcField("To hit", toHitFormula, toHitDependencies...)
	shape[fifthAttackDamageBonusKey] = calcField("Damage bonus", strings.Join(damageTerms, " + "), dependencies...)
	return shape
}

func fifthInventoryGroup() FieldGroup {
	return FieldGroup{
		fifthInventoryItemsKey: {List: &ListSchema{
			Label: "Items",
			Columns: []string{
				fieldNameName, fifthInventoryQuantityKey, fifthInventoryWeightKey,
				fifthInventoryLineWeightKey, fifthInventoryAttunedKey, fifthInventoryNotesKey,
			},
			Capacity:   fifthInventoryCapacity,
			MaxRecords: fifthInventoryMaxRecords,
			Shape:      fifthInventoryShape(),
		}},
		fifthInventoryTotalWeightKey: {Schema: &FieldSchema{
			Type:  fieldTypeNumber,
			Label: "Total weight",
			Aggregate: &AggregateSchema{
				List:  "inventory.items",
				Field: fifthInventoryLineWeightKey,
				Op:    AggregateSum,
			},
		}},
		fifthInventoryAttunedKey: {Schema: &FieldSchema{
			Type:  fieldTypeNumber,
			Label: "Attuned items",
			Aggregate: &AggregateSchema{
				List:  "inventory.items",
				Field: fifthInventoryAttunedKey,
				Op:    AggregateCount,
			},
		}},
	}
}

func fifthInventoryShape() FieldGroup {
	return FieldGroup{
		fieldNameName:             textField("Name"),
		fifthInventoryQuantityKey: wholeRange(numField("Quantity", 1), 0, 10000),
		fifthInventoryWeightKey:   rangeNumber(numField("Weight", 0), 0, 1000),
		fifthInventoryAttunedKey:  fifthRecordFlag("Attuned"),
		fifthInventoryNotesKey:    textField("Notes"),
		fifthInventoryLineWeightKey: calcField(
			"Total weight",
			"record_quantity * record_weight",
			[]string{fifthInventoryQuantityKey},
			[]string{fifthInventoryWeightKey},
		),
	}
}

func fifthFeaturesGroup() FieldGroup {
	return FieldGroup{
		fifthRecordListKey: {List: &ListSchema{
			Label:      "Features and feats",
			Columns:    []string{fieldNameName, fifthFeatureSourceKey, fifthFeatureTextKey},
			Capacity:   fifthFeaturesCapacity,
			MaxRecords: fifthFeaturesMaxRecords,
			Shape: FieldGroup{
				fieldNameName:         textField("Name"),
				fifthFeatureSourceKey: textField("Source"),
				fifthFeatureTextKey:   textFieldWithLimit("Text", fifthRecordTextMaxLength),
			},
		}},
	}
}

func fifthSpellsGroup() FieldGroup {
	return FieldGroup{
		fifthRecordListKey: {List: &ListSchema{
			Label: "Spells",
			Columns: []string{
				fieldNameName, fifthSpellLevelKey, fifthSpellPreparedKey,
				fifthSpellConcentrationKey, fifthSpellRitualKey, fifthSpellNotesKey,
			},
			Capacity:   fifthSpellsCapacity,
			MaxRecords: fifthSpellsMaxRecords,
			Shape: FieldGroup{
				fieldNameName:              textField("Name"),
				fifthSpellLevelKey:         wholeRange(numField("Level", 0), 0, 9),
				fifthSpellPreparedKey:      fifthRecordFlag("Prepared"),
				fifthSpellConcentrationKey: fifthRecordFlag("Concentration"),
				fifthSpellRitualKey:        fifthRecordFlag("Ritual"),
				fifthSpellNotesKey:         textField("Notes"),
			},
		}},
	}
}

func fifthResourcesGroup() FieldGroup {
	return FieldGroup{
		fifthRecordListKey: {List: &ListSchema{
			Label: "Resources",
			Columns: []string{
				fieldNameName, fifthResourceMaxKey, fifthResourceUsedKey,
				fifthResourceRechargeShortKey, fifthResourceRechargeLongKey,
				fifthResourceRechargeNoneKey,
			},
			Capacity:   fifthResourcesCapacity,
			MaxRecords: fifthResourcesMaxRecords,
			Shape: FieldGroup{
				fieldNameName:                 textField("Name"),
				fifthResourceMaxKey:           wholeRange(numField("Max", 0), 0, fifthResourceLimit),
				fifthResourceUsedKey:          stateField(wholeRange(numField("Used", 0), 0, fifthResourceLimit)),
				fifthResourceRechargeShortKey: fifthChoice("Recharge", "Short rest", 0, fifthResourceRechargeGroup),
				fifthResourceRechargeLongKey:  fifthChoice("Recharge", "Long rest", 0, fifthResourceRechargeGroup),
				fifthResourceRechargeNoneKey:  fifthChoice("Recharge", "None", 1, fifthResourceRechargeGroup),
			},
		}},
	}
}
