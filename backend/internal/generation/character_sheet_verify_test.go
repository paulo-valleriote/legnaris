//go:build !race

package generation

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func legalSheetForVerify(t *testing.T) map[string]any {
	t.Helper()
	selection := Selection{Class: "Wizard", Species: "Human", Background: "Sage", Level: 3, Subclass: "Evoker", Seed: 7}
	order := CharacterOrder{Name: "Iria", Species: "Human", Order: []string{"intelligence", "dexterity", "constitution", "wisdom", "charisma", "strength"}, Build: &CharacterBuild{Class: "Wizard"}}
	values, _, err := buildCharacterWithChoices(selection, order, true)
	require.NoError(t, err)
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	require.NoError(t, err)
	tmpl, ok := registry.FetchByID("fifth_character_v1")
	require.True(t, ok)
	dag, ok := registry.DAG("fifth_character_v1")
	require.True(t, ok)
	assembled, err := AssembleCharacter(tmpl, dag, plan.KindCharacter, values)
	require.NoError(t, err)
	return assembled
}

func TestCharacterSheetViolationsAcceptsLegalSheet(t *testing.T) {
	sheet := legalSheetForVerify(t)
	assert.Empty(t, CharacterSheetViolations(sheet))
}

func TestCharacterBaselineSheetsDeliveredLegality(t *testing.T) {
	for _, round := range []string{"round-1", "round-2"} {
		path := filepath.Join("..", "..", "..", "evals", "generation", "baselines", "standard", round, "trace-fifth_character_v1.jsonl")
		file, err := os.Open(path)
		require.NoError(t, err)
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 1024*1024), 16*1024*1024)
		sheets, legal := 0, 0
		for scanner.Scan() {
			var entry struct {
				Status         string         `json:"status"`
				AssembledSheet map[string]any `json:"assembled_sheet"`
			}
			require.NoError(t, json.Unmarshal(scanner.Bytes(), &entry))
			if entry.Status != "success" || entry.AssembledSheet == nil {
				continue
			}
			sheets++
			if len(CharacterSheetViolations(entry.AssembledSheet)) == 0 {
				legal++
			}
		}
		require.NoError(t, scanner.Err())
		require.NoError(t, file.Close())
		assert.Equal(t, 79, sheets)
		t.Logf("%s delivered legality: %d/%d sheets", round, legal, sheets)
	}
}

func TestCharacterSheetViolationsCatchesIllegalChoices(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(map[string]any)
		want   string
	}{
		{
			name: "Error: illegal spell",
			mutate: func(sheet map[string]any) {
				rows := sheetRows(sheetObject(sheet["spells"])["list"])
				sheetObject(rows[0])["name"] = "Cure Wounds"
			},
			want: "not legal for Wizard",
		},
		{
			name: "Error: duplicate spell",
			mutate: func(sheet map[string]any) {
				rows := sheetRows(sheetObject(sheet["spells"])["list"])
				sheetObject(rows[1])["name"] = sheetText(sheetObject(rows[0])["name"])
			},
			want: "duplicate",
		},
		{
			name: "Error: illegal feature",
			mutate: func(sheet map[string]any) {
				rows := sheetRows(sheetObject(sheet["features"])["list"])
				sheetObject(rows[0])["name"] = "Divine Strike"
			},
			want: "not legal for Wizard",
		},
		{
			name: "Error: illegal subclass",
			mutate: func(sheet map[string]any) {
				sheetObject(sheet["identity"])["subclass"] = "Life Domain"
			},
			want: "identity.subclass",
		},
		{
			name: "Error: illegal size",
			mutate: func(sheet map[string]any) {
				sheetObject(sheet["identity"])["size"] = "Large"
			},
			want: "identity.size",
		},
		{
			name: "Error: illegal save",
			mutate: func(sheet map[string]any) {
				sheetObject(sheetObject(sheet["saves"])["strength"])["prof"] = 1
			},
			want: "saves.strength",
		},
		{
			name: "Error: extra skill proficiency",
			mutate: func(sheet map[string]any) {
				sheetObject(sheetObject(sheet["skills"])["athletics"])["rank"] = 1
			},
			want: "6 proficient choices",
		},
		{
			name: "Error: illegal language",
			mutate: func(sheet map[string]any) {
				identity := sheetObject(sheet["identity"])
				identity["languages"] = sheetText(identity["languages"]) + ", Klingon"
			},
			want: "Klingon",
		},
		{
			name: "Error: illegal tool",
			mutate: func(sheet map[string]any) {
				identity := sheetObject(sheet["identity"])
				identity["tools"] = "Poisoner's Kit"
			},
			want: "Poisoner's Kit",
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			sheet := legalSheetForVerify(t)
			testCase.mutate(sheet)
			issues := CharacterSheetViolations(sheet)
			require.NotEmpty(t, issues)
			assert.Contains(t, strings.Join(issues, "\n"), testCase.want)
		})
	}
}
