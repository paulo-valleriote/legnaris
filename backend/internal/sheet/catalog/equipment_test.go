package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadEquipment(t *testing.T) {
	data := MustLoadEquipment()
	require.Equal(t, Version, data.Version)
	require.Equal(t, "System Reference Document 5.2.1", data.Source)
	require.Equal(t, "CC-BY-4.0", data.License)
	require.Len(t, data.Weapons, 38)
	require.Len(t, data.Armors, 13)
	require.Len(t, data.Gear, 79)
	require.Len(t, data.Tools, 25)
}

func TestWeaponTable(t *testing.T) {
	data := MustLoadEquipment()
	tests := []struct {
		id         string
		category   string
		kind       string
		damage     string
		damageType string
		mastery    string
		costCP     int
		weightOZ   int
	}{
		{id: "battleaxe", category: "martial", kind: "melee", damage: "1d8", damageType: "slashing", mastery: "topple", costCP: 1000, weightOZ: 64},
		{id: "blowgun", category: "martial", kind: "ranged", damage: "1", damageType: "piercing", mastery: "vex", costCP: 1000, weightOZ: 16},
		{id: "club", category: "simple", kind: "melee", damage: "1d4", damageType: "bludgeoning", mastery: "slow", costCP: 10, weightOZ: 32},
		{id: "dagger", category: "simple", kind: "melee", damage: "1d4", damageType: "piercing", mastery: "nick", costCP: 200, weightOZ: 16},
		{id: "dart", category: "simple", kind: "ranged", damage: "1d4", damageType: "piercing", mastery: "vex", costCP: 5, weightOZ: 4},
		{id: "flail", category: "martial", kind: "melee", damage: "1d8", damageType: "bludgeoning", mastery: "sap", costCP: 1000, weightOZ: 32},
		{id: "glaive", category: "martial", kind: "melee", damage: "1d10", damageType: "slashing", mastery: "graze", costCP: 2000, weightOZ: 96},
		{id: "greataxe", category: "martial", kind: "melee", damage: "1d12", damageType: "slashing", mastery: "cleave", costCP: 3000, weightOZ: 112},
		{id: "greatclub", category: "simple", kind: "melee", damage: "1d8", damageType: "bludgeoning", mastery: "push", costCP: 20, weightOZ: 160},
		{id: "greatsword", category: "martial", kind: "melee", damage: "2d6", damageType: "slashing", mastery: "graze", costCP: 5000, weightOZ: 96},
		{id: "halberd", category: "martial", kind: "melee", damage: "1d10", damageType: "slashing", mastery: "cleave", costCP: 2000, weightOZ: 96},
		{id: "hand_crossbow", category: "martial", kind: "ranged", damage: "1d6", damageType: "piercing", mastery: "vex", costCP: 7500, weightOZ: 48},
		{id: "handaxe", category: "simple", kind: "melee", damage: "1d6", damageType: "slashing", mastery: "vex", costCP: 500, weightOZ: 32},
		{id: "heavy_crossbow", category: "martial", kind: "ranged", damage: "1d10", damageType: "piercing", mastery: "push", costCP: 5000, weightOZ: 288},
		{id: "javelin", category: "simple", kind: "melee", damage: "1d6", damageType: "piercing", mastery: "slow", costCP: 50, weightOZ: 32},
		{id: "lance", category: "martial", kind: "melee", damage: "1d10", damageType: "piercing", mastery: "topple", costCP: 1000, weightOZ: 96},
		{id: "light_crossbow", category: "simple", kind: "ranged", damage: "1d8", damageType: "piercing", mastery: "slow", costCP: 2500, weightOZ: 80},
		{id: "light_hammer", category: "simple", kind: "melee", damage: "1d4", damageType: "bludgeoning", mastery: "nick", costCP: 200, weightOZ: 32},
		{id: "longbow", category: "martial", kind: "ranged", damage: "1d8", damageType: "piercing", mastery: "slow", costCP: 5000, weightOZ: 32},
		{id: "longsword", category: "martial", kind: "melee", damage: "1d8", damageType: "slashing", mastery: "sap", costCP: 1500, weightOZ: 48},
		{id: "mace", category: "simple", kind: "melee", damage: "1d6", damageType: "bludgeoning", mastery: "sap", costCP: 500, weightOZ: 64},
		{id: "maul", category: "martial", kind: "melee", damage: "2d6", damageType: "bludgeoning", mastery: "topple", costCP: 1000, weightOZ: 160},
		{id: "morningstar", category: "martial", kind: "melee", damage: "1d8", damageType: "piercing", mastery: "sap", costCP: 1500, weightOZ: 64},
		{id: "musket", category: "martial", kind: "ranged", damage: "1d12", damageType: "piercing", mastery: "slow", costCP: 50000, weightOZ: 160},
		{id: "pike", category: "martial", kind: "melee", damage: "1d10", damageType: "piercing", mastery: "push", costCP: 500, weightOZ: 288},
		{id: "pistol", category: "martial", kind: "ranged", damage: "1d10", damageType: "piercing", mastery: "vex", costCP: 25000, weightOZ: 48},
		{id: "quarterstaff", category: "simple", kind: "melee", damage: "1d6", damageType: "bludgeoning", mastery: "topple", costCP: 20, weightOZ: 64},
		{id: "rapier", category: "martial", kind: "melee", damage: "1d8", damageType: "piercing", mastery: "vex", costCP: 2500, weightOZ: 32},
		{id: "scimitar", category: "martial", kind: "melee", damage: "1d6", damageType: "slashing", mastery: "nick", costCP: 2500, weightOZ: 48},
		{id: "shortbow", category: "simple", kind: "ranged", damage: "1d6", damageType: "piercing", mastery: "vex", costCP: 2500, weightOZ: 32},
		{id: "shortsword", category: "martial", kind: "melee", damage: "1d6", damageType: "piercing", mastery: "vex", costCP: 1000, weightOZ: 32},
		{id: "sickle", category: "simple", kind: "melee", damage: "1d4", damageType: "slashing", mastery: "nick", costCP: 100, weightOZ: 32},
		{id: "sling", category: "simple", kind: "ranged", damage: "1d4", damageType: "bludgeoning", mastery: "slow", costCP: 10, weightOZ: 0},
		{id: "spear", category: "simple", kind: "melee", damage: "1d6", damageType: "piercing", mastery: "sap", costCP: 100, weightOZ: 48},
		{id: "trident", category: "martial", kind: "melee", damage: "1d8", damageType: "piercing", mastery: "topple", costCP: 500, weightOZ: 64},
		{id: "war_pick", category: "martial", kind: "melee", damage: "1d8", damageType: "piercing", mastery: "sap", costCP: 500, weightOZ: 32},
		{id: "warhammer", category: "martial", kind: "melee", damage: "1d8", damageType: "bludgeoning", mastery: "push", costCP: 1500, weightOZ: 80},
		{id: "whip", category: "martial", kind: "melee", damage: "1d4", damageType: "slashing", mastery: "slow", costCP: 200, weightOZ: 48},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			weapon := weaponByID(t, data, test.id)
			assert.Equal(t, test.category, weapon.Category)
			assert.Equal(t, test.kind, weapon.Kind)
			assert.Equal(t, test.damage, weapon.Damage)
			assert.Equal(t, test.damageType, weapon.DamageType)
			assert.Equal(t, test.mastery, weapon.Mastery)
			assert.Equal(t, test.costCP, weapon.CostCP)
			assert.Equal(t, test.weightOZ, weapon.WeightOZ)
		})
	}
}

func TestWeaponProperties(t *testing.T) {
	data := MustLoadEquipment()
	t.Run("Happy path: dagger properties", func(t *testing.T) {
		weapon := weaponByID(t, data, "dagger")
		assert.Equal(t, []WeaponProperty{
			{ID: "finesse"},
			{ID: "light"},
			{ID: "thrown", RangeNormal: 20, RangeLong: 60},
		}, weapon.Properties)
	})
	t.Run("Happy path: light crossbow properties", func(t *testing.T) {
		weapon := weaponByID(t, data, "light_crossbow")
		assert.Equal(t, []WeaponProperty{
			{ID: "ammunition", RangeNormal: 80, RangeLong: 320, Ammunition: "bolt"},
			{ID: "loading"},
			{ID: "two_handed"},
		}, weapon.Properties)
	})
	t.Run("Happy path: quarterstaff is versatile", func(t *testing.T) {
		weapon := weaponByID(t, data, "quarterstaff")
		assert.Equal(t, []WeaponProperty{{ID: "versatile", VersatileDamage: "1d8"}}, weapon.Properties)
	})
	t.Run("Happy path: lance is two-handed unless mounted", func(t *testing.T) {
		weapon := weaponByID(t, data, "lance")
		assert.Contains(t, weapon.Properties, WeaponProperty{ID: "two_handed", Exception: "unless_mounted"})
	})
	t.Run("Happy path: sling has no weight", func(t *testing.T) {
		weapon := weaponByID(t, data, "sling")
		assert.Zero(t, weapon.WeightOZ)
		assert.Equal(t, 10, weapon.CostCP)
	})
}

func TestArmorTable(t *testing.T) {
	data := MustLoadEquipment()
	tests := []struct {
		id       string
		category string
		acBase   int
		acBonus  int
		dexBonus bool
		dexMax   int
		strength int
		stealth  bool
		costCP   int
		weightOZ int
	}{
		{id: "padded_armor", category: "light", acBase: 11, dexBonus: true, stealth: true, costCP: 500, weightOZ: 128},
		{id: "leather_armor", category: "light", acBase: 11, dexBonus: true, costCP: 1000, weightOZ: 160},
		{id: "studded_leather_armor", category: "light", acBase: 12, dexBonus: true, costCP: 4500, weightOZ: 208},
		{id: "hide_armor", category: "medium", acBase: 12, dexBonus: true, dexMax: 2, costCP: 1000, weightOZ: 192},
		{id: "chain_shirt", category: "medium", acBase: 13, dexBonus: true, dexMax: 2, costCP: 5000, weightOZ: 320},
		{id: "scale_mail", category: "medium", acBase: 14, dexBonus: true, dexMax: 2, stealth: true, costCP: 5000, weightOZ: 720},
		{id: "breastplate", category: "medium", acBase: 14, dexBonus: true, dexMax: 2, costCP: 40000, weightOZ: 320},
		{id: "half_plate_armor", category: "medium", acBase: 15, dexBonus: true, dexMax: 2, stealth: true, costCP: 75000, weightOZ: 640},
		{id: "ring_mail", category: "heavy", acBase: 14, stealth: true, costCP: 3000, weightOZ: 640},
		{id: "chain_mail", category: "heavy", acBase: 16, strength: 13, stealth: true, costCP: 7500, weightOZ: 880},
		{id: "splint_armor", category: "heavy", acBase: 17, strength: 15, stealth: true, costCP: 20000, weightOZ: 960},
		{id: "plate_armor", category: "heavy", acBase: 18, strength: 15, stealth: true, costCP: 150000, weightOZ: 1040},
		{id: "shield", category: "shield", acBonus: 2, costCP: 1000, weightOZ: 96},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			armor := armorByID(t, data, test.id)
			assert.Equal(t, test.category, armor.Category)
			assert.Equal(t, test.acBase, armor.ACBase)
			assert.Equal(t, test.acBonus, armor.ACBonus)
			assert.Equal(t, test.dexBonus, armor.DexBonus)
			assert.Equal(t, test.dexMax, armor.DexMax)
			assert.Equal(t, test.strength, armor.StrengthMin)
			assert.Equal(t, test.stealth, armor.StealthDisadvantage)
			assert.Equal(t, test.costCP, armor.CostCP)
			assert.Equal(t, test.weightOZ, armor.WeightOZ)
		})
	}
}

func TestGearVariants(t *testing.T) {
	data := MustLoadEquipment()
	t.Run("Happy path: ammunition variants carry bundle quantities", func(t *testing.T) {
		ammunition := gearByID(t, data, "ammunition")
		assert.True(t, ammunition.CostVaries)
		assert.True(t, ammunition.WeightVaries)
		require.Len(t, ammunition.Variants, 5)
		assert.Equal(t, Variant{Name: "Arrows", CostCP: 100, WeightOZ: 16, Quantity: 20, Unit: "arrows", Storage: "quiver"}, ammunition.Variants[0])
		assert.Equal(t, 4, ammunition.Variants[3].CostCP)
		assert.Equal(t, 50, ammunition.Variants[4].Quantity)
	})
	t.Run("Happy path: focus variants", func(t *testing.T) {
		assert.Len(t, gearByID(t, data, "arcane_focus").Variants, 5)
		assert.Len(t, gearByID(t, data, "druidic_focus").Variants, 3)
		assert.Len(t, gearByID(t, data, "holy_symbol").Variants, 3)
	})
	t.Run("Happy path: packs carry contents", func(t *testing.T) {
		packs := 0
		for _, item := range data.Gear {
			if item.Category == "pack" {
				packs++
				assert.NotEmpty(t, item.Contents, item.ID)
			}
		}
		assert.Equal(t, 7, packs)
		assert.Contains(t, gearByID(t, data, "burglars_pack").Contents, "Backpack")
		scholar := gearByID(t, data, "scholars_pack")
		assert.Contains(t, scholar.Contents, "Book")
		assert.Contains(t, scholar.Contents, "10 flasks of Oil")
		assert.Contains(t, scholar.Contents, "10 sheets of Parchment")
	})
	t.Run("Happy path: waterskin weight is for the full container", func(t *testing.T) {
		waterskin := gearByID(t, data, "waterskin")
		assert.Equal(t, 80, waterskin.WeightOZ)
		assert.Equal(t, "full", waterskin.WeightNote)
	})
	t.Run("Happy path: magic items are out of scope", func(t *testing.T) {
		_, ok := gearName(data, "Potion of Healing")
		assert.False(t, ok)
		_, ok = gearName(data, "Spell Scroll (Cantrip)")
		assert.False(t, ok)
	})
}

func TestTools(t *testing.T) {
	data := MustLoadEquipment()
	t.Run("Happy path: tool counts and variants", func(t *testing.T) {
		assert.Len(t, data.Tools, 25)
		assert.Len(t, toolByID(t, data, "gaming_set").Variants, 4)
		assert.Len(t, toolByID(t, data, "musical_instrument").Variants, 10)
	})
	t.Run("Happy path: artisan tool values", func(t *testing.T) {
		tool := toolByID(t, data, "alchemists_supplies")
		assert.Equal(t, "artisan", tool.Category)
		assert.Equal(t, "intelligence", tool.Ability)
		assert.Equal(t, 5000, tool.CostCP)
		assert.Equal(t, 128, tool.WeightOZ)
	})
	t.Run("Happy path: thieves' tools values", func(t *testing.T) {
		tool := toolByID(t, data, "thieves_tools")
		assert.Equal(t, "dexterity", tool.Ability)
		assert.Equal(t, 2500, tool.CostCP)
		assert.Equal(t, 16, tool.WeightOZ)
	})
}

func TestEquipmentValidation(t *testing.T) {
	t.Run("Error: ammunition property without range", func(t *testing.T) {
		weapon := Weapon{Tags: []string{"damage", "common"}, Category: "simple", Kind: "ranged", Damage: "1d4", DamageType: "piercing", Mastery: "slow",
			Properties: []WeaponProperty{{ID: "ammunition"}}}
		require.Error(t, validateWeapon(weapon))
	})
	t.Run("Error: shield without an AC bonus", func(t *testing.T) {
		require.Error(t, validateArmor(Armor{Tags: []string{"defense", "common"}, Category: "shield"}))
	})
	t.Run("Error: ammunition variant without quantity", func(t *testing.T) {
		require.Error(t, validateGear(GearItem{Tags: []string{"damage", "common"}, Category: "ammunition", Variants: []Variant{{Name: "Arrows"}}}))
	})
	t.Run("Error: tool with an unknown ability", func(t *testing.T) {
		require.Error(t, validateTool(Tool{Tags: []string{"utility", "common"}, Category: "other", Ability: "luck"}))
	})
	t.Run("Error: gear with an unknown weight note", func(t *testing.T) {
		require.Error(t, validateGear(GearItem{Tags: []string{"utility", "common"}, Category: "gear", WeightNote: "empty"}))
	})
}

func weaponByID(t *testing.T, data *EquipmentData, id string) Weapon {
	t.Helper()
	for _, weapon := range data.Weapons {
		if weapon.ID == id {
			return weapon
		}
	}
	t.Fatalf("weapon %q not found", id)
	return Weapon{}
}

func armorByID(t *testing.T, data *EquipmentData, id string) Armor {
	t.Helper()
	for _, armor := range data.Armors {
		if armor.ID == id {
			return armor
		}
	}
	t.Fatalf("armor %q not found", id)
	return Armor{}
}

func gearByID(t *testing.T, data *EquipmentData, id string) GearItem {
	t.Helper()
	for _, item := range data.Gear {
		if item.ID == id {
			return item
		}
	}
	t.Fatalf("gear %q not found", id)
	return GearItem{}
}

func gearName(data *EquipmentData, name string) (GearItem, bool) {
	for _, item := range data.Gear {
		if item.Name == name {
			return item, true
		}
	}
	return GearItem{}, false
}

func toolByID(t *testing.T, data *EquipmentData, id string) Tool {
	t.Helper()
	for _, tool := range data.Tools {
		if tool.ID == id {
			return tool
		}
	}
	t.Fatalf("tool %q not found", id)
	return Tool{}
}
