package sheet

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFullHitPointsForNewSheet(t *testing.T) {
	t.Run("Happy path: a blank character starts full", func(t *testing.T) {
		data := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 0.0, "max": 1.0}}}
		fullHitPointsForNewSheet(fifthCharacterTemplateID, data)
		assert.InDelta(t, 1.0, data["combat"].(map[string]any)["hp"].(map[string]any)["current"], 0)
	})
	t.Run("Happy path: a blank stat block starts full", func(t *testing.T) {
		data := map[string]any{"hitPoints": map[string]any{"current": 0.0, "maximum": 4.0}}
		fullHitPointsForNewSheet(fifthStatBlockTemplateID, data)
		assert.InDelta(t, 4.0, data["hitPoints"].(map[string]any)["current"], 0)
	})
}

func TestPreserveFifthHitPointsWithExplicitCurrent(t *testing.T) {
	before := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 10.0, "max": 10.0}}}
	after := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 5.0, "max": 14.0}}}
	preserveFifthHitPoints(fifthCharacterTemplateID, before, after, map[string]any{"combat.hp.current": 5.0})
	assert.InDelta(t, 5.0, after["combat"].(map[string]any)["hp"].(map[string]any)["current"], 0)

	statBefore := map[string]any{"hitPoints": map[string]any{"current": 10.0, "maximum": 10.0}}
	statAfter := map[string]any{"hitPoints": map[string]any{"current": 3.0, "maximum": 14.0}}
	preserveFifthHitPoints(fifthStatBlockTemplateID, statBefore, statAfter, map[string]any{"hitPoints.current": 3.0})
	assert.InDelta(t, 3.0, statAfter["hitPoints"].(map[string]any)["current"], 0)
}

func TestPreserveFifthHitPoints(t *testing.T) {
	t.Run("Happy path: a full sheet follows a higher maximum", func(t *testing.T) {
		before := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 10.0, "max": 10.0}}}
		after := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 10.0, "max": 14.0}}}
		preserveFifthHitPoints(fifthCharacterTemplateID, before, after, map[string]any{})
		assert.InDelta(t, 14.0, after["combat"].(map[string]any)["hp"].(map[string]any)["current"], 0)
	})
	t.Run("Happy path: a damaged sheet keeps its current value when the maximum rises", func(t *testing.T) {
		before := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 4.0, "max": 10.0}}}
		after := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 4.0, "max": 14.0}}}
		preserveFifthHitPoints(fifthCharacterTemplateID, before, after, map[string]any{})
		assert.InDelta(t, 4.0, after["combat"].(map[string]any)["hp"].(map[string]any)["current"], 0)
	})
	t.Run("Happy path: a full sheet follows a lower maximum", func(t *testing.T) {
		before := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 10.0, "max": 10.0}}}
		after := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 10.0, "max": 8.0}}}
		preserveFifthHitPoints(fifthCharacterTemplateID, before, after, map[string]any{})
		assert.InDelta(t, 8.0, after["combat"].(map[string]any)["hp"].(map[string]any)["current"], 0)
	})
	t.Run("Happy path: damage above a lower maximum is clamped", func(t *testing.T) {
		before := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 10.0, "max": 10.0}}}
		after := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 10.0, "max": 6.0}}}
		preserveFifthHitPoints(fifthCharacterTemplateID, before, after, map[string]any{})
		assert.InDelta(t, 6.0, after["combat"].(map[string]any)["hp"].(map[string]any)["current"], 0)
	})
}
