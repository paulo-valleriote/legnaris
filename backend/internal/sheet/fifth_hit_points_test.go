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

func TestPreserveFifthHitPointsClampsTypedCurrent(t *testing.T) {
	t.Run("Edge: a typed current of 999 with maximum 24 is saved as 24", func(t *testing.T) {
		before := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 10.0, "max": 24.0}}}
		after := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 999.0, "max": 24.0}}}
		value, changed := preserveFifthHitPoints(fifthCharacterTemplateID, before, after, map[string]any{"combat.hp.current": 999.0})
		assert.True(t, changed)
		assert.InDelta(t, 24.0, value, 0)
		assert.InDelta(t, 24.0, after["combat"].(map[string]any)["hp"].(map[string]any)["current"], 0)
	})

	t.Run("Edge: a typed current above a lower maximum is clamped to the new maximum", func(t *testing.T) {
		before := map[string]any{"hitPoints": map[string]any{"current": 10.0, "maximum": 20.0}}
		after := map[string]any{"hitPoints": map[string]any{"current": 20.0, "maximum": 14.0}}
		value, changed := preserveFifthHitPoints(fifthStatBlockTemplateID, before, after, map[string]any{"hitPoints.current": 20.0})
		assert.True(t, changed)
		assert.InDelta(t, 14.0, value, 0)
		assert.InDelta(t, 14.0, after["hitPoints"].(map[string]any)["current"], 0)
	})

	t.Run("Happy path: a typed current within the maximum is kept", func(t *testing.T) {
		before := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 10.0, "max": 24.0}}}
		after := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 12.0, "max": 24.0}}}
		_, changed := preserveFifthHitPoints(fifthCharacterTemplateID, before, after, map[string]any{"combat.hp.current": 12.0})
		assert.False(t, changed)
		assert.InDelta(t, 12.0, after["combat"].(map[string]any)["hp"].(map[string]any)["current"], 0)
	})
}

func TestCapFifthHitPointCurrent(t *testing.T) {
	t.Run("Edge: an imported current above the maximum is capped", func(t *testing.T) {
		data := map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 999999999999.0, "max": 24.0}}}
		capFifthHitPointCurrent(fifthCharacterTemplateID, data)
		assert.InDelta(t, 24.0, data["combat"].(map[string]any)["hp"].(map[string]any)["current"], 0)
	})
	t.Run("Happy path: an imported current within the maximum is untouched", func(t *testing.T) {
		data := map[string]any{"hitPoints": map[string]any{"current": 3.0, "maximum": 24.0}}
		capFifthHitPointCurrent(fifthStatBlockTemplateID, data)
		assert.InDelta(t, 3.0, data["hitPoints"].(map[string]any)["current"], 0)
	})
}
