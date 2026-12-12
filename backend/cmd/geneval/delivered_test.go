package main

import (
	"strings"
	"testing"

	"legnaris/backend/internal/plan"
)

func TestRecordDeliveredProblemsUsesStatBlockChecker(t *testing.T) {
	abilities := map[string]any{}
	saves := map[string]any{}
	skills := map[string]any{}
	for _, ability := range []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"} {
		abilities[ability] = map[string]any{"score": 10.0, "mod": 0.0}
		saves[ability] = map[string]any{"prof": 0.0, "misc": 0.0, "total": 0.0}
	}
	for _, skill := range []string{
		"acrobatics", "animalHandling", "arcana", "athletics", "deception", "history",
		"insight", "intimidation", "investigation", "medicine", "nature", "perception",
		"performance", "persuasion", "religion", "sleightOfHand", "stealth", "survival",
	} {
		skills[skill] = map[string]any{"rank": 0.0, "misc": 0.0, "total": 0.0}
	}
	sheet := map[string]any{
		"identity":   map[string]any{"challengeRating": 1.0, "proficiencyBonus": 2.0},
		"abilities":  abilities,
		"saves":      saves,
		"skills":     skills,
		"hitPoints":  map[string]any{"count": 2.0, "size": 8.0, "conBonus": 0.0, "maximum": 9.0, "current": 0.0},
		"armor":      map[string]any{"choiceNone": 1.0, "base": 0.0, "shield": 0.0, "misc": 0.0, "armorClass": 10.0},
		"initiative": map[string]any{"modifier": 0.0, "score": 10.0},
		"actions":    map[string]any{},
	}
	entry := &traceEntry{}
	recordDeliveredProblems(entry, plan.KindEnemy, sheet)
	if entry.DeliveredViolations == nil || *entry.DeliveredViolations == 0 {
		t.Fatalf("stat block violations were not recorded: %+v", entry)
	}
	if joined := strings.Join(entry.DeliveredProblems, "; "); !strings.Contains(joined, "hitPoints.current") {
		t.Fatalf("stat block checker did not report hitPoints.current: %s", joined)
	}
}
