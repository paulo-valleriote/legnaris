package generation

import (
	"strings"
	"testing"

	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterChoiceTextCoverage(t *testing.T) {
	classes := catalog.MustLoad().Classes
	species := catalog.MustLoadSpecies().Species
	subclasses := catalog.MustLoadSubclasses().Subclasses
	feats := catalog.MustLoadFeats().Feats
	backgrounds := catalog.MustLoadBackgrounds().Backgrounds
	human, ok := findSpecies(species, "Human")
	require.True(t, ok)
	acolyte, ok := findBackground(backgrounds, "Acolyte")
	require.True(t, ok)
	classByID := map[string]catalog.Class{}
	for _, class := range classes {
		classByID[class.ID] = class
	}
	checked := map[string]bool{}
	check := func(name string, class catalog.Class, sp catalog.Species, bg catalog.Background, subclass string, level int) {
		entry, ok := characterCoverage[name]
		if !ok || entry.Category != coverageChoice {
			return
		}
		checked[name] = true
		assert.NotEmpty(t, characterChoiceText(name, class, sp, bg, subclass, level), name)
	}
	for _, class := range classes {
		for _, classLevel := range class.Levels {
			for _, feature := range classLevel.Features {
				check(feature, class, human, acolyte, "", 20)
			}
		}
	}
	for _, subclass := range subclasses {
		class, ok := classByID[subclass.ClassID]
		require.True(t, ok, subclass.ClassID)
		for _, feature := range subclass.Features {
			check(feature.Name, class, human, acolyte, subclass.Name, 20)
		}
	}
	for _, sp := range species {
		for _, trait := range sp.Traits {
			check(trait.Name, classes[0], sp, acolyte, "", 20)
		}
	}
	for _, feat := range feats {
		check(feat.Name, classes[0], human, acolyte, "", 20)
	}
	for name, entry := range characterCoverage {
		if entry.Category == coverageChoice {
			assert.True(t, checked[name], "choice %q was not exercised", name)
		}
	}
}

func TestCharacterWeaponMasteryCounts(t *testing.T) {
	tests := []struct {
		class string
		level int
		want  int
	}{
		{"Fighter", 1, 3},
		{"Fighter", 4, 4},
		{"Fighter", 10, 5},
		{"Fighter", 16, 6},
		{"Barbarian", 1, 2},
		{"Barbarian", 4, 3},
		{"Barbarian", 10, 4},
		{"Barbarian", 20, 4},
		{"Paladin", 5, 2},
		{"Ranger", 5, 2},
		{"Rogue", 5, 2},
		{"Monk", 5, 0},
		{"Wizard", 5, 0},
		{"Cleric", 5, 0},
		{"Sorcerer", 5, 0},
	}
	for _, tc := range tests {
		t.Run(tc.class, func(t *testing.T) {
			class, ok := findClass(catalog.MustLoad().Classes, tc.class)
			require.True(t, ok)
			assert.Equal(t, tc.want, characterWeaponMasteryCount(class, tc.level))
		})
	}
}

func TestCharacterSpellbookCount(t *testing.T) {
	class, ok := findClass(catalog.MustLoad().Classes, "Wizard")
	require.True(t, ok)
	assert.Equal(t, 6, characterSpellbookCount(class, "", 1))
	assert.Equal(t, 10, characterSpellbookCount(class, "", 3))
	assert.Equal(t, 13, characterSpellbookCount(class, "Evoker", 3))
	assert.Equal(t, 18, characterSpellbookCount(class, "Evoker", 5))
}

func TestCharacterWeaponMasteryNotes(t *testing.T) {
	dagger := catalog.Weapon{Name: "Dagger", Kind: "melee", Category: "simple", Mastery: "nick"}
	shortbow := catalog.Weapon{Name: "Shortbow", Kind: "ranged", Category: "simple", Mastery: "vex"}
	greatsword := catalog.Weapon{Name: "Greatsword", Kind: "melee", Category: "martial", Mastery: "graze"}
	fighter, ok := findClass(catalog.MustLoad().Classes, "Fighter")
	require.True(t, ok)
	barbarian, ok := findClass(catalog.MustLoad().Classes, "Barbarian")
	require.True(t, ok)
	monk, ok := findClass(catalog.MustLoad().Classes, "Monk")
	require.True(t, ok)
	rogue, ok := findClass(catalog.MustLoad().Classes, "Rogue")
	require.True(t, ok)
	sorcerer, ok := findClass(catalog.MustLoad().Classes, "Sorcerer")
	require.True(t, ok)

	assert.Contains(t, characterWeaponNotes(dagger, fighter, 5), "not enabled; choose 4 Simple or Martial")
	assert.Contains(t, characterWeaponNotes(shortbow, barbarian, 5), "not eligible for Barbarian Weapon Mastery")
	assert.Contains(t, characterWeaponNotes(dagger, monk, 5), "catalog only; Monk has no Weapon Mastery")
	assert.Contains(t, characterWeaponNotes(dagger, rogue, 5), "not enabled; choose 2 proficient")
	assert.Contains(t, characterWeaponNotes(greatsword, rogue, 5), "not eligible for Rogue Weapon Mastery")
	assert.Contains(t, characterWeaponNotes(dagger, sorcerer, 3), "catalog only; Sorcerer has no Weapon Mastery")
	for _, notes := range []string{
		characterWeaponNotes(dagger, fighter, 5),
		characterWeaponNotes(shortbow, barbarian, 5),
		characterWeaponNotes(dagger, monk, 5),
	} {
		assert.NotContains(t, notes, "Mastery: ")
	}
}

func TestCharacterMagicInitiateChoiceText(t *testing.T) {
	human, ok := findSpecies(catalog.MustLoadSpecies().Species, "Human")
	require.True(t, ok)
	fighter, ok := findClass(catalog.MustLoad().Classes, "Fighter")
	require.True(t, ok)
	for _, name := range []string{"Acolyte", "Sage"} {
		background, ok := findBackground(catalog.MustLoadBackgrounds().Backgrounds, name)
		require.True(t, ok)
		text := characterChoiceText("Magic Initiate", fighter, human, background, "", 3)
		assert.Contains(t, text, "two cantrips")
		assert.Contains(t, text, "one level 1 spell")
		assert.Contains(t, text, "Intelligence, Wisdom, or Charisma")
		assert.True(t, strings.Contains(text, "Cleric") || strings.Contains(text, "Wizard"))
	}
}
