package generation

import (
	"sort"
	"strings"
	"sync"

	"legnaris/backend/internal/sheet/catalog"
)

type conceptGear struct {
	name     string
	category string
	weapon   bool
	costCP   int
}

var (
	conceptGearOnce  sync.Once
	conceptGearItems []conceptGear
)

func conceptGearCatalog() []conceptGear {
	conceptGearOnce.Do(func() {
		equipment := catalog.MustLoadEquipment()
		for _, weapon := range equipment.Weapons {
			conceptGearItems = append(conceptGearItems, conceptGear{name: weapon.Name, category: weapon.Category, weapon: true, costCP: weapon.CostCP})
		}
		for _, armor := range equipment.Armors {
			conceptGearItems = append(conceptGearItems, conceptGear{name: armor.Name, category: armor.Category, costCP: armor.CostCP})
		}
	})
	return conceptGearItems
}

var conceptGearVerbs = map[string]bool{"club": true, "maul": true, "sling": true, "whip": true}

func pickConceptGear(plain string) []string {
	type mention struct {
		at   int
		name string
	}
	var mentions []mention
	for _, item := range conceptGearCatalog() {
		if conceptGearVerbs[strings.ToLower(item.name)] {
			continue
		}
		if at := conceptGearWordAt(plain, strings.ToLower(item.name)); at >= 0 {
			mentions = append(mentions, mention{at: at, name: item.name})
		}
	}
	sort.SliceStable(mentions, func(i, j int) bool { return mentions[i].at < mentions[j].at })
	names := make([]string, 0, len(mentions))
	for _, found := range mentions {
		names = append(names, found.name)
	}
	return names
}

func conceptGearWordAt(text, word string) int {
	offset := 0
	for offset < len(text) {
		index := strings.Index(text[offset:], word)
		if index < 0 {
			return -1
		}
		start := offset + index
		end := start + len(word)
		if end < len(text) && text[end] == 's' {
			end++
		}
		if !conceptGearLetter(text, start-1) && !conceptGearLetter(text, end) {
			return start
		}
		offset = start + 1
	}
	return -1
}

func conceptGearLetter(text string, index int) bool {
	return index >= 0 && index < len(text) && text[index] >= 'a' && text[index] <= 'z'
}

func characterConceptGearLegal(class catalog.Class, gear []string) []conceptGear {
	var legal []conceptGear
	seen := map[string]bool{}
	for _, name := range gear {
		item, ok := conceptGearByName(name)
		if !ok || seen[item.name] || !conceptGearTrained(class, item) {
			continue
		}
		seen[item.name] = true
		legal = append(legal, item)
	}
	return legal
}

func conceptGearByName(name string) (conceptGear, bool) {
	for _, item := range conceptGearCatalog() {
		if strings.EqualFold(item.name, name) {
			return item, true
		}
	}
	return conceptGear{}, false
}

func conceptGearTrained(class catalog.Class, item conceptGear) bool {
	if item.weapon {
		if _, restricted := class.WeaponRestrictions[item.category]; restricted {
			return false
		}
		return conceptGearHas(class.WeaponTraining, item.category)
	}
	if item.category == characterKeyShield {
		return conceptGearHas(class.ArmorTraining, "shields")
	}
	return conceptGearHas(class.ArmorTraining, item.category)
}

func conceptGearHas(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func characterGoldInventory(class catalog.Class, background catalog.Background, goldIndex, backgroundIndex int, legal []conceptGear, strength int) ([]any, int) {
	inventory, gold := characterInventoryAt(class, background, goldIndex, backgroundIndex)
	remaining := gold * 100
	for _, gear := range legal {
		if gear.costCP > remaining {
			continue
		}
		remaining -= gear.costCP
		inventory = conceptGearAdd(inventory, gear.name)
	}
	if !conceptGearHasArmor(inventory) {
		if armor, ok := characterAffordableArmor(class, strength, remaining); ok {
			remaining -= armor.CostCP
			inventory = conceptGearAdd(inventory, armor.Name)
		}
	}
	return inventory, remaining / 100
}

func characterAffordableArmor(class catalog.Class, strength, remainingCP int) (catalog.Armor, bool) {
	var best catalog.Armor
	found := false
	for _, armor := range catalog.MustLoadEquipment().Armors {
		if armor.Category == characterKeyShield || !armorAllowed(class, armor.Category) || armor.StrengthMin > strength || armor.CostCP > remainingCP {
			continue
		}
		if !found || armor.ACBase > best.ACBase || (armor.ACBase == best.ACBase && armor.CostCP < best.CostCP) {
			best, found = armor, true
		}
	}
	return best, found
}

func conceptGearHasArmor(inventory []any) bool {
	for _, raw := range inventory {
		gear, ok := conceptGearByName(conceptGearSortKey(raw))
		if ok && !gear.weapon && gear.category != characterKeyShield {
			return true
		}
	}
	return false
}

func characterConceptOptionIndex(class catalog.Class, legal []conceptGear) int {
	best, bestCount := -1, 0
	for index, option := range class.StartingEquipment {
		items, _ := parseEquipmentText(option.Text)
		count := 0
		for _, gear := range legal {
			if conceptGearInItems(items, gear.name) {
				count++
			}
		}
		if count > bestCount {
			best, bestCount = index, count
		}
	}
	return best
}

func characterConceptGoldIndex(class catalog.Class) int {
	for index, option := range class.StartingEquipment {
		items, gold := parseEquipmentText(option.Text)
		if len(items) == 0 && gold > 0 {
			return index
		}
	}
	return -1
}

func conceptGearInItems(items []map[string]any, name string) bool {
	for _, item := range items {
		if value, _ := item[characterKeyName].(string); strings.EqualFold(value, name) {
			return true
		}
	}
	return false
}

func conceptGearAdd(inventory []any, name string) []any {
	for _, raw := range inventory {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if value, _ := item[characterKeyName].(string); strings.EqualFold(value, name) {
			item["quantity"] = item["quantity"].(int) + 1
			return inventory
		}
	}
	items, _ := parseEquipmentText(name)
	if len(items) == 0 {
		return inventory
	}
	inventory = append(inventory, items[0])
	sort.SliceStable(inventory, func(i, j int) bool {
		return conceptGearSortKey(inventory[i]) < conceptGearSortKey(inventory[j])
	})
	return inventory
}

func conceptGearSortKey(raw any) string {
	item, _ := raw.(map[string]any)
	value, _ := item[characterKeyName].(string)
	return strings.ToLower(value)
}
