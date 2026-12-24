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
		name     string
		save     string
		notes    string
		mutate   func(record map[string]any)
		wantText []string
	}{
		{name: "Edge: an action with no save and no DC in notes has no violation", save: "saveNone"},
		{name: "Happy path: a save with the DC stated in notes that matches the derived DC has no violation", save: "saveDexterity", notes: "Dexterity save, DC 14, on a failed roll."},
		{name: "Error: a DC in notes that contradicts the derived DC is detected", save: "saveDexterity", notes: "Dexterity save, DC 99, on a failed roll.", wantText: []string{"DC 99 in notes should be 14"}},
		{name: "Error: a DC in notes with no save ability is detected", save: "saveNone", notes: "DC 12 Wisdom save.", wantText: []string{"DC 12 in notes should be 0"}},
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
			if len(tc.wantText) == 0 {
				assert.Empty(t, violations)
				return
			}
			joined := strings.Join(violations, "\n")
			for _, want := range tc.wantText {
				assert.Contains(t, joined, want)
			}
		})
	}
}
