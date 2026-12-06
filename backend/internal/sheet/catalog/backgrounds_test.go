package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadBackgrounds(t *testing.T) {
	data := MustLoadBackgrounds()
	require.Equal(t, Version, data.Version)
	require.Equal(t, "System Reference Document 5.2.1", data.Source)
	require.Equal(t, "CC-BY-4.0", data.License)
	require.Len(t, data.Backgrounds, 4)
	assert.Equal(t, []string{"Acolyte", "Criminal", "Sage", "Soldier"}, data.BackgroundNames())
}

func TestBackgroundTable(t *testing.T) {
	data := MustLoadBackgrounds()
	tests := []struct {
		id         string
		abilities  []string
		featID     string
		featOption string
		skills     []string
		tool       ToolProficiency
		equipment  []EquipmentOption
	}{
		{
			id: "acolyte", abilities: []string{"intelligence", "wisdom", "charisma"},
			featID: "magic_initiate", featOption: "cleric", skills: []string{"insight", "religion"},
			tool: ToolProficiency{Mode: "fixed", Name: "Calligrapher's Supplies"},
			equipment: []EquipmentOption{
				{Label: "A", Text: "Calligrapher's Supplies, Book (prayers), Holy Symbol, Parchment (10 sheets), Robe, and 8 GP", Gold: 8},
				{Label: "B", Text: "50 GP", Gold: 50},
			},
		},
		{
			id: "criminal", abilities: []string{"dexterity", "constitution", "intelligence"},
			featID: "alert", skills: []string{"sleightOfHand", "stealth"},
			tool: ToolProficiency{Mode: "fixed", Name: "Thieves' Tools"},
			equipment: []EquipmentOption{
				{Label: "A", Text: "2 Daggers, Thieves' Tools, Crowbar, 2 Pouches, Traveler's Clothes, and 16 GP", Gold: 16},
				{Label: "B", Text: "50 GP", Gold: 50},
			},
		},
		{
			id: "sage", abilities: []string{"constitution", "intelligence", "wisdom"},
			featID: "magic_initiate", featOption: "wizard", skills: []string{"arcana", "history"},
			tool: ToolProficiency{Mode: "fixed", Name: "Calligrapher's Supplies"},
			equipment: []EquipmentOption{
				{Label: "A", Text: "Quarterstaff, Calligrapher's Supplies, Book (history), Parchment (8 sheets), Robe, and 8 GP", Gold: 8},
				{Label: "B", Text: "50 GP", Gold: 50},
			},
		},
		{
			id: "soldier", abilities: []string{"strength", "dexterity", "constitution"},
			featID: "savage_attacker", skills: []string{"athletics", "intimidation"},
			tool: ToolProficiency{Mode: "choice", Category: "Gaming Set", Count: 1},
			equipment: []EquipmentOption{
				{Label: "A", Text: "Spear, Shortbow, 20 Arrows, Gaming Set (same as above), Healer's Kit, Quiver, Traveler's Clothes, and 14 GP", Gold: 14},
				{Label: "B", Text: "50 GP", Gold: 50},
			},
		},
	}
	for _, test := range tests {
		t.Run("Happy path: "+test.id, func(t *testing.T) {
			background := backgroundByID(t, data, test.id)
			assert.Equal(t, test.abilities, background.AbilityScores)
			assert.Equal(t, test.featID, background.FeatID)
			assert.Equal(t, test.featOption, background.FeatOption)
			assert.Equal(t, test.skills, background.Skills)
			assert.Equal(t, test.tool, background.ToolProficiency)
			assert.Equal(t, test.equipment, background.Equipment)
		})
	}
}

func TestBackgroundAbilityIncrease(t *testing.T) {
	data := MustLoadBackgrounds()
	want := AbilityIncrease{
		Maximum: 20,
		Modes: []AbilityIncreaseMode{
			{ID: "two_one", Values: []int{2, 1}},
			{ID: "all_one", Values: []int{1, 1, 1}},
		},
	}
	for _, background := range data.Backgrounds {
		t.Run("Happy path: "+background.ID, func(t *testing.T) {
			assert.Equal(t, want, background.AbilityIncrease)
		})
	}
}

func TestBackgroundByIDRejectsUnknown(t *testing.T) {
	data := MustLoadBackgrounds()
	_, ok := data.BackgroundByID("noble")
	assert.False(t, ok)
}

func backgroundByID(t *testing.T, data *BackgroundData, id string) Background {
	t.Helper()
	background, ok := data.BackgroundByID(id)
	require.True(t, ok, id)
	return background
}
