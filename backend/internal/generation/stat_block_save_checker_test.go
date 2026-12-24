package generation_test

import (
	"encoding/json"
	"strings"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func statBlockSaveRecord(t *testing.T, values map[string]any) map[string]any {
	t.Helper()
	actions, ok := values["actions"].(map[string]any)
	require.True(t, ok)
	for _, raw := range actions {
		return raw.(map[string]any)
	}
	require.FailNow(t, "no action record")
	return nil
}

func statBlockSaveRawWithNotes(t *testing.T, raw []byte, notes string) []byte {
	t.Helper()
	var object map[string]any
	require.NoError(t, json.Unmarshal(raw, &object))
	for _, item := range object["actions"].([]any) {
		item.(map[string]any)["notes"] = notes
	}
	out, err := json.Marshal(object)
	require.NoError(t, err)
	return out
}

func TestStatBlockSaveChecker(t *testing.T) {
	tmpl, dag := statBlockSaveTemplate(t)

	tests := []struct {
		name       string
		save       string
		notes      string
		mutate     func(record map[string]any)
		wantText   []string
		wantAbsent []string
	}{
		{name: "Edge: an action with no save and no DC in notes has no violation", save: "saveNone"},
		{name: "Happy path: a save with the DC stated in notes that matches the derived DC has no violation", save: "saveDexterity", notes: "Dexterity save, DC 14, on a failed roll."},
		{name: "Error: a DC in notes that contradicts the derived DC is detected", save: "saveDexterity", notes: "Dexterity save, DC 99, on a failed roll.", wantText: []string{"DC 99 in notes should be 14"}},
		{name: "Edge: a DC in notes too large for an integer is reported as written", save: "saveDexterity", notes: "Dexterity save, DC 99999999999999999999.", wantText: []string{"DC 99999999999999999999 in notes should be 14"}},
		{name: "Error: a DC in notes with no save ability is detected", save: "saveNone", notes: "DC 12 Wisdom save.", wantText: []string{"DC 12 in notes should be 0"}},
		{name: "Edge: an escape DC alone on an action with no save is not a save DC", save: "saveNone", notes: "Grappled (escape DC 14)."},
		{name: "Edge: an escape DC next to a matching save DC is not reported", save: "saveDexterity", notes: "Dexterity save, DC 14. Grappled (escape DC 12)."},
		{name: "Error: an escape DC does not hide a contradicting save DC", save: "saveDexterity", notes: "Dexterity save, DC 99. Grappled (escape DC 12).", wantText: []string{"DC 99 in notes should be 14"}, wantAbsent: []string{"DC 12 in notes"}},
		{name: "Happy path: a lower case dc equal to the derived DC has no violation", save: "saveDexterity", notes: "Dexterity save, dc 14, on a failed roll."},
		{name: "Error: a lower case dc that contradicts the derived DC is detected", save: "saveDexterity", notes: "Dexterity save, dc 13.", wantText: []string{"DC 13 in notes should be 14"}},
		{name: "Error: a save DC in notes on an action with no save is still reported", save: "saveNone", notes: "save DC 13 Wisdom.", wantText: []string{"DC 13 in notes should be 0"}},
		{name: "Error: a second save ability on the same action is detected", save: "saveDexterity", mutate: func(record map[string]any) { record["saveWisdom"] = 1.0 }, wantText: []string{"save abilities should be at most 1"}},
		{name: "Error: a saveDC that does not match the derived value is detected", save: "saveDexterity", mutate: func(record map[string]any) { record["saveDC"] = 99.0 }, wantText: []string{"actions.Spinning Blade.saveDC 99 should be 14"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw := statBlockSaveRaw(t, tc.save)
			if tc.notes != "" {
				raw = statBlockSaveRawWithNotes(t, raw, tc.notes)
			}
			sheet := statBlockSaveReview(t, tmpl, dag, raw)
			if tc.mutate != nil {
				tc.mutate(statBlockSaveRecord(t, sheet))
			}
			violations := generation.DeliveredSheetViolations(plan.KindEnemy, sheet)
			if len(tc.wantText) == 0 && len(tc.wantAbsent) == 0 {
				assert.Empty(t, violations)
				return
			}
			joined := strings.Join(violations, "\n")
			for _, want := range tc.wantText {
				assert.Contains(t, joined, want)
			}
			for _, absent := range tc.wantAbsent {
				assert.NotContains(t, joined, absent)
			}
		})
	}
}
