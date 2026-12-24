package generation

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func statBlockSheet() map[string]any {
	abilities := map[string]any{}
	saves := map[string]any{}
	for _, ability := range []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"} {
		abilities[ability] = map[string]any{"score": 10, "mod": 0}
		saves[ability] = map[string]any{"total": 0}
	}
	return map[string]any{
		"identity":  map[string]any{"name": "Veteran", "challengeRating": 0.125},
		"abilities": abilities,
		"saves":     saves,
		"hitPoints": map[string]any{"maximum": 20},
		"armor":     map[string]any{"armorClass": 16},
		"traits":    map[string]any{"0": map[string]any{"name": "Pack tactics", "text": "Advantage nearby."}},
		"actions":   map[string]any{},
	}
}

func statBlockSheetWithAction(fields map[string]any) map[string]any {
	sheet := statBlockSheet()
	sheet["identity"] = map[string]any{"name": "Veteran", "challengeRating": 0.125, "proficiencyBonus": 2}
	action := map[string]any{"name": "Breath", "abilityStrength": 0, "abilityDexterity": 0, "saveMisc": 0}
	for key, value := range fields {
		action[key] = value
	}
	sheet["actions"] = map[string]any{"r0": action}
	return sheet
}

func TestStatBlockAssertion(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	tests := []struct {
		name       string
		sheet      func() map[string]any
		expected   map[string]any
		wantPass   bool
		wantReason string
	}{
		{
			name:     "Happy path: direct trait and action maps pass",
			sheet:    statBlockSheet,
			expected: map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantPass: true,
		},
		{
			name: "Happy path: a wrapped list also passes",
			sheet: func() map[string]any {
				sheet := statBlockSheet()
				sheet["traits"] = map[string]any{"list": map[string]any{"0": map[string]any{"name": "Pack tactics", "text": "Advantage nearby."}}}
				return sheet
			},
			expected: map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantPass: true,
		},
		{
			name: "Error: no trait or action fails",
			sheet: func() map[string]any {
				sheet := statBlockSheet()
				sheet["traits"] = map[string]any{}
				return sheet
			},
			expected:   map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantReason: "at least one trait or action is required",
		},
		{
			name:       "Error: a wrong exact challenge rating fails",
			sheet:      statBlockSheet,
			expected:   map[string]any{"challengeRating": 2},
			wantReason: "should be 2",
		},
		{
			name:       "Error: a challenge rating outside the range fails",
			sheet:      statBlockSheet,
			expected:   map[string]any{"challengeRatingMin": 0.5, "challengeRatingMax": 1},
			wantReason: "should be between 0.5 and 1",
		},
		{
			name: "Error: missing abilities, hit points and armor fail",
			sheet: func() map[string]any {
				sheet := statBlockSheet()
				delete(sheet, "abilities")
				delete(sheet, "hitPoints")
				delete(sheet, "armor")
				return sheet
			},
			expected:   map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantReason: "abilities are missing",
		},
		{
			name: "Happy path: an action with a dexterity save and the derived DC passes",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveDexterity": 1, "saveDC": 10, "saveMisc": 0, "saveNone": 0, "notes": "Dexterity save, DC 10, or take the damage."})
			},
			expected: map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25, "requiresActionSave": true},
			wantPass: true,
		},
		{
			name: "Edge: an action with no save and a DC of 0 passes",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveNone": 1, "saveDC": 0, "notes": "A plain strike."})
			},
			expected: map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantPass: true,
		},
		{
			name: "Error: two save abilities on one action fail",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveDexterity": 1, "saveWisdom": 1, "saveDC": 10, "notes": ""})
			},
			expected:   map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantReason: "2 save abilities should be at most 1",
		},
		{
			name: "Error: a saveDC that does not match the derived value fails",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveDexterity": 1, "saveDC": 15, "notes": ""})
			},
			expected:   map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantReason: "save DC 15 should be 10",
		},
		{
			name: "Error: a DC in notes that contradicts the derived DC fails",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveDexterity": 1, "saveDC": 10, "notes": "Dexterity save, DC 13."})
			},
			expected:   map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantReason: "DC 13 in notes should be 10",
		},
		{
			name: "Edge: an escape DC alone is not a save DC and passes",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveNone": 1, "saveDC": 0, "notes": "Grappled (escape DC 14)."})
			},
			expected: map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantPass: true,
		},
		{
			name: "Error: an escape DC does not hide a contradicting save DC",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveDexterity": 1, "saveDC": 10, "notes": "Dexterity save, DC 13. Grappled (escape DC 10)."})
			},
			expected:   map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantReason: "DC 13 in notes should be 10",
		},
		{
			name: "Happy path: a lower case dc equal to the derived DC passes",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveDexterity": 1, "saveDC": 10, "notes": "Dexterity save, dc 10."})
			},
			expected: map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantPass: true,
		},
		{
			name: "Error: a save DC in notes on an action with no save is still reported",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveNone": 1, "saveDC": 0, "notes": "save DC 13 Wisdom."})
			},
			expected:   map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25},
			wantReason: "DC 13 in notes should be 0",
		},
		{
			name: "Error: a sheet with no save action fails when the concept forces one",
			sheet: func() map[string]any {
				return statBlockSheetWithAction(map[string]any{"saveNone": 1, "saveDC": 0, "notes": "A plain strike."})
			},
			expected:   map[string]any{"challengeRatingMin": 0, "challengeRatingMax": 0.25, "requiresActionSave": true},
			wantReason: "at least one action must force a save",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sheetJSON, err := json.Marshal(tc.sheet())
			require.NoError(t, err)
			expectedJSON, err := json.Marshal(tc.expected)
			require.NoError(t, err)

			script := `const check = require(process.argv[1]); const result = check(process.argv[2], {test: {metadata: {expected: JSON.parse(process.argv[3])}}}); process.stdout.write(JSON.stringify(result));`
			assertionPath, err := filepath.Abs(filepath.Join("assertions", "stat_block.js"))
			require.NoError(t, err)
			cmd := exec.CommandContext(t.Context(), node, "-e", script, assertionPath, string(sheetJSON), string(expectedJSON))
			out, err := cmd.CombinedOutput()
			require.NoErrorf(t, err, "node: %s", out)

			var result struct {
				Pass   bool   `json:"pass"`
				Reason string `json:"reason"`
			}
			require.NoError(t, json.Unmarshal(out, &result))
			assert.Equal(t, tc.wantPass, result.Pass, result.Reason)
			if tc.wantReason != "" {
				assert.Contains(t, result.Reason, tc.wantReason)
			}
		})
	}
}
