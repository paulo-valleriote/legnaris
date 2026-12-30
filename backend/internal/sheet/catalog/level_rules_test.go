package catalog_test

import (
	"testing"

	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func classNamed(t *testing.T, id string) catalog.Class {
	t.Helper()
	class, ok := catalog.MustLoad().ClassByID(id)
	require.True(t, ok)
	return class
}

func TestClass_AtLevelAndMaxSpellLevel(t *testing.T) {
	cases := []struct {
		name    string
		class   string
		level   int
		found   bool
		highest int
	}{
		{name: "Edge: level 0 has no row", class: "wizard", level: 0},
		{name: "Edge: level 21 has no row", class: "wizard", level: 21},
		{name: "Edge: a class without spells has no spell level", class: "barbarian", level: 20, found: true},
		{name: "Happy path: a full caster at level 5", class: "wizard", level: 5, found: true, highest: 3},
		{name: "Happy path: Pact Magic counts its slot level", class: "warlock", level: 5, found: true, highest: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			class := classNamed(t, tc.class)
			row, ok := class.AtLevel(tc.level)
			assert.Equal(t, tc.found, ok)
			if ok {
				assert.Equal(t, tc.level, row.Level)
			}
			assert.Equal(t, tc.highest, class.MaxSpellLevel(tc.level))
		})
	}
}

func TestCharacterResources(t *testing.T) {
	cases := []struct {
		name    string
		class   string
		species string
		level   int
		scores  map[string]int
		want    []catalog.CharacterResource
	}{
		{name: "Edge: level 0 grants nothing", class: "rogue", level: 0},
		{
			name: "Edge: a low ability still grants the minimum", class: "bard", level: 1, scores: map[string]int{"charisma": 6},
			want: []catalog.CharacterResource{{Name: "Bardic Inspiration", Max: 1, Long: true}},
		},
		{
			name: "Happy path: species and class feature resources add up", class: "wizard", species: "orc", level: 5,
			want: []catalog.CharacterResource{
				{Name: "Adrenaline Rush", Max: 3, Short: true},
				{Name: "Relentless Endurance", Max: 1, Long: true},
				{Name: "Arcane Recovery", Max: 1, Long: true},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := catalog.CharacterResources(classNamed(t, tc.class), catalog.Species{ID: tc.species}, tc.scores, tc.level)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSpeedBonus(t *testing.T) {
	cases := []struct {
		name  string
		class string
		armor catalog.WornArmor
		level int
		want  int
	}{
		{name: "Edge: a Barbarian in heavy armor gets nothing", class: "barbarian", armor: catalog.WornArmor{Heavy: true}, level: 5},
		{name: "Edge: a Monk with a shield gets nothing", class: "monk", armor: catalog.WornArmor{Unarmored: true, Shield: true}, level: 6},
		{name: "Happy path: a Barbarian at level 5", class: "barbarian", level: 5, want: 10},
		{name: "Happy path: an unarmored Monk at level 14", class: "monk", armor: catalog.WornArmor{Unarmored: true}, level: 14, want: 25},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, catalog.SpeedBonus(tc.class, tc.armor, tc.level))
		})
	}
}
