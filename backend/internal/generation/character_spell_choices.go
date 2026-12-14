package generation

import (
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"sync"

	"legnaris/backend/internal/sheet/catalog"
)

var characterSpellNamesOnce sync.Once
var characterSpellNames map[string]catalog.Spell

func characterSpellByName(name string) (catalog.Spell, bool) {
	characterSpellNamesOnce.Do(func() {
		characterSpellNames = map[string]catalog.Spell{}
		for _, spell := range catalog.MustLoadSpells().Spells {
			characterSpellNames[spell.Name] = spell
		}
	})
	spell, ok := characterSpellNames[name]
	return spell, ok
}

func characterSpellChoiceSeed(selection Selection, cantrips bool) int64 {
	seed := selection.Seed
	if seed == 0 {
		seed = selectionHash(selection.Class + "|" + selection.Species + "|" + selection.Background + "|" + strconv.Itoa(selection.Level) + "|" + strings.Join(selection.Themes, ","))
	}
	return seed ^ selectionHash(selection.Class+"|"+strconv.Itoa(selection.Level)+"|"+strconv.FormatBool(cantrips)+"|"+strings.Join(selection.Themes, ","))
}

//nolint:gocyclo
func characterFilterSpellChoices(names []string, themes []string, seed int64, required int, blocked map[string]bool) []string {
	if required <= 0 {
		return nil
	}
	themeSet := map[string]bool{}
	for _, theme := range themes {
		if theme != "" && theme != "common" {
			themeSet[theme] = true
		}
	}
	candidates := make([]catalog.Spell, 0, len(names))
	for _, name := range names {
		if blocked[name] {
			continue
		}
		spell, ok := characterSpellByName(name)
		if !ok {
			continue
		}
		candidates = append(candidates, spell)
	}
	if len(candidates) == 0 {
		return nil
	}
	target := required * 3
	if target < 8 {
		target = 8
	}
	if target > len(candidates) {
		target = len(candidates)
	}
	selected := map[string]bool{}
	for _, spell := range candidates {
		if !characterSpellMatchesTheme(spell, themeSet) {
			continue
		}
		selected[spell.Name] = true
	}
	if len(selected) > target {
		target = len(selected)
	}
	if len(selected) < target {
		characterBalancedSpellFill(candidates, selected, target, seed)
	}
	if len(selected) < required {
		for _, spell := range candidates {
			if len(selected) >= required {
				break
			}
			selected[spell.Name] = true
		}
	}
	out := make([]string, 0, len(selected))
	for name := range selected {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func characterSpellMatchesTheme(spell catalog.Spell, themes map[string]bool) bool {
	if len(themes) == 0 {
		return false
	}
	for _, tag := range spell.Tags {
		if themes[tag] {
			return true
		}
	}
	return false
}

//nolint:gocyclo
func characterBalancedSpellFill(candidates []catalog.Spell, selected map[string]bool, target int, seed int64) {
	functionIDs := make([]string, 0, 10)
	for _, tag := range catalog.TagVocabulary() {
		if tag.Axis == "function" {
			functionIDs = append(functionIDs, tag.ID)
		}
	}
	groups := map[string][]catalog.Spell{}
	for _, spell := range candidates {
		if selected[spell.Name] {
			continue
		}
		for _, tag := range spell.Tags {
			if characterIsFunctionTag(tag) {
				groups[tag] = append(groups[tag], spell)
			}
		}
	}
	rng := rand.New(rand.NewSource(seed))
	for _, id := range functionIDs {
		group := groups[id]
		rng.Shuffle(len(group), func(i, j int) { group[i], group[j] = group[j], group[i] })
		groups[id] = group
	}
	cursor := map[string]int{}
	for len(selected) < target {
		progress := false
		for _, id := range functionIDs {
			group := groups[id]
			for cursor[id] < len(group) {
				spell := group[cursor[id]]
				cursor[id]++
				if selected[spell.Name] {
					continue
				}
				selected[spell.Name] = true
				progress = true
				break
			}
			if len(selected) >= target {
				break
			}
		}
		if !progress {
			break
		}
	}
	if len(selected) >= target {
		return
	}
	remaining := make([]catalog.Spell, 0, len(candidates))
	for _, spell := range candidates {
		if !selected[spell.Name] {
			remaining = append(remaining, spell)
		}
	}
	rng.Shuffle(len(remaining), func(i, j int) { remaining[i], remaining[j] = remaining[j], remaining[i] })
	for _, spell := range remaining {
		if len(selected) >= target {
			break
		}
		selected[spell.Name] = true
	}
}

func characterIsFunctionTag(id string) bool {
	for _, tag := range catalog.TagVocabulary() {
		if tag.ID == id {
			return tag.Axis == "function"
		}
	}
	return false
}
