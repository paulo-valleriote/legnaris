package levelup_test

import (
	"slices"
	"testing"

	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/rules"
	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCites(t *testing.T) {
	cases := []struct {
		name, class, choice, option, entry string
		want                               bool
	}{
		{"Happy path: a spell", "Cleric", "cantrips", "light", "spell/light", true},
		{"Happy path: a feat", "Fighter", "feat", "alert", "feat/alert", true},
		{"Happy path: a Wizard mastering a spell", "Wizard", "mastery_level1", "shield", "spell/shield", true},
		{"Happy path: a second level mastery", "Wizard", "mastery_level2", "misty_step", "spell/misty_step", true},
		{"Happy path: a signature spell", "Wizard", "signature", "fireball", "spell/fireball", true},
		{"Happy path: a fighting style", "Fighter", "fighting_style", "archery", "feat/archery", true},
		{"Happy path: a feature of a subclass", "Cleric", "subclass", "cleric_life_domain", "subclass_feature/cleric_life_domain/disciple_of_life", true},
		{"Happy path: a Metamagic option", "Sorcerer", "metamagic", "quickened_spell", "metamagic/quickened_spell", true},
		{"Happy path: an invocation", "Warlock", "eldritch_invocations", "devils_sight", "invocation/devils_sight", true},
		{"Happy path: a Land spell list", "Druid", "land", "arid", "subclass_feature/druid_circle_of_the_land/circle_of_the_land_spells", true},
		{"Happy path: an option of a class feature", "Cleric", "feature_option", "divine strike", "class_feature/cleric/blessed_strikes", true},
		{"Happy path: an option of a subclass feature", "Ranger", "feature_option", "colossus slayer", "subclass_feature/ranger_hunter/hunter_s_prey", true},
		{"Edge: the same option under the feature of another class", "Cleric", "feature_option", "potent spellcasting", "class_feature/druid/elemental_fury", false},
		{"Edge: the feature that does not offer the option", "Cleric", "feature_option", "divine strike", "class_feature/cleric/channel_divinity", false},
		{"Edge: an option of a class outside the catalog", "Gunslinger", "feature_option", "divine strike", "class_feature/cleric/blessed_strikes", false},
		{"Edge: a subclass whose id only starts the same", "Cleric", "subclass", "cleric_life", "subclass_feature/cleric_life_domain/disciple_of_life", false},
		{"Error: the passage of another spell", "Cleric", "cantrips", "light", "spell/guidance", false},
		{"Error: a feat with the name of the spell", "Cleric", "cantrips", "light", "feat/light", false},
		{"Error: a choice with no rules entry", "Rogue", "expertise", "stealth", "spell/stealth", false},
		{"Error: no entry", "Cleric", "cantrips", "light", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, levelup.Cites(levelup.Plan{Class: tc.class}, tc.choice, tc.option, tc.entry))
		})
	}
}

func TestCites_EveryChoiceWithRulesCanBeCited(t *testing.T) {
	r := newRig(t)
	corpus, err := rules.Load()
	require.NoError(t, err)
	without := []string{"ability_increase", "expertise", "skills", "weapon_mastery"}
	cited, seen := map[string]bool{}, map[string]bool{}
	for _, class := range catalog.MustLoad().Classes {
		for _, subclass := range catalog.MustLoadSubclasses().Subclasses {
			if subclass.ClassID != class.ID {
				continue
			}
			for _, level := range []int{1, 2, 3, 5, 9, 10, 17, 19} {
				data := r.sheet(t, map[string]any{"identity.class": class.Name, "identity.subclass": subclass.Name, "identity.level": level})
				if level < 3 {
					data = r.sheet(t, map[string]any{"identity.class": class.Name, "identity.level": level})
				}
				plan, _ := fill(t, data)
				for _, choice := range plan.Choices {
					seen[choice.ID] = true
					for _, option := range choice.Options {
						cited[choice.ID] = cited[choice.ID] || slices.ContainsFunc(corpus.Passages, func(p rules.Passage) bool {
							return levelup.Cites(plan, choice.ID, option.ID, p.EntryID)
						})
					}
				}
			}
		}
	}
	require.Len(t, seen, 15)
	for id := range seen {
		assert.Equal(t, !slices.Contains(without, id), cited[id], id)
	}
}

func TestCatalogNames(t *testing.T) {
	r := newRig(t)
	cases := []struct {
		name, class, subclass, species string
		wantSpecies, wantSubclass      string
	}{
		{"Happy path: both in the catalog, whatever the case typed", "cleric", "life domain", "DWARF", "Dwarf", "Life Domain"},
		{"Edge: typed text outside the catalog is not returned", "Cleric", "my own order", "my own folk", "", ""},
		{"Edge: a subclass of another class is not returned", "Wizard", "Life Domain", "Elf", "Elf", ""},
		{"Edge: a class outside the catalog has no subclass", "Gunslinger", "Life Domain", "Elf", "Elf", ""},
		{"Edge: nothing typed", "", "", "", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			species, subclass := levelup.CatalogNames(r.sheet(t, map[string]any{
				"identity.class": tc.class, "identity.subclass": tc.subclass, "identity.species": tc.species,
			}))
			assert.Equal(t, tc.wantSpecies, species)
			assert.Equal(t, tc.wantSubclass, subclass)
		})
	}
}
