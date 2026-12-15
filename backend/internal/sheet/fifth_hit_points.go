package sheet

import (
	"legnaris/backend/shared/maputils"
)

const (
	fifthCharacterTemplateID = "fifth_character_v1"
	fifthStatBlockTemplateID = "fifth_stat_block_v1"
)

func fifthHitPointValues(templateID string, data map[string]any) (current, maximum float64, ok bool) {
	var group map[string]any
	switch templateID {
	case fifthCharacterTemplateID:
		combat, _ := data["combat"].(map[string]any)
		group, _ = combat["hp"].(map[string]any)
		if group == nil {
			return 0, 0, false
		}
		current, _ = maputils.ToFloat64(group["current"])
		maximum, _ = maputils.ToFloat64(group["max"])
	case fifthStatBlockTemplateID:
		group, _ = data["hitPoints"].(map[string]any)
		if group == nil {
			return 0, 0, false
		}
		current, _ = maputils.ToFloat64(group["current"])
		maximum, _ = maputils.ToFloat64(group["maximum"])
	default:
		return 0, 0, false
	}
	return current, maximum, true
}

func setFifthHitPointCurrent(templateID string, data map[string]any, current float64) {
	switch templateID {
	case fifthCharacterTemplateID:
		combat, _ := data["combat"].(map[string]any)
		group, _ := combat["hp"].(map[string]any)
		if group != nil {
			group["current"] = current
		}
	case fifthStatBlockTemplateID:
		group, _ := data["hitPoints"].(map[string]any)
		if group != nil {
			group["current"] = current
		}
	}
}

func fifthHitPointCurrentEdited(templateID string, updates map[string]any) bool {
	path := ""
	switch templateID {
	case fifthCharacterTemplateID:
		path = "combat.hp.current"
	case fifthStatBlockTemplateID:
		path = "hitPoints.current"
	default:
		return false
	}
	_, edited := updates[path]
	return edited
}

func fullHitPointsForNewSheet(templateID string, data map[string]any) {
	_, maximum, ok := fifthHitPointValues(templateID, data)
	if ok && maximum > 0 {
		setFifthHitPointCurrent(templateID, data, maximum)
	}
}

func fifthHitPointCurrentPath(templateID string) []string {
	switch templateID {
	case fifthCharacterTemplateID:
		return []string{"combat", "hp", "current"}
	case fifthStatBlockTemplateID:
		return []string{"hitPoints", "current"}
	default:
		return nil
	}
}

func preserveFifthHitPoints(templateID string, before, after, updates map[string]any) (float64, bool) {
	newCurrent, newMaximum, ok := fifthHitPointValues(templateID, after)
	if !ok || newMaximum <= 0 {
		return 0, false
	}
	if fifthHitPointCurrentEdited(templateID, updates) {
		if newCurrent <= newMaximum {
			return 0, false
		}
		setFifthHitPointCurrent(templateID, after, newMaximum)
		return newMaximum, true
	}
	oldCurrent, oldMaximum, ok := fifthHitPointValues(templateID, before)
	if !ok {
		return 0, false
	}
	switch {
	case oldMaximum > 0 && oldCurrent == oldMaximum:
		newCurrent = newMaximum
	case oldCurrent > newMaximum:
		newCurrent = newMaximum
	}
	setFifthHitPointCurrent(templateID, after, newCurrent)
	return newCurrent, true
}

func capFifthHitPointCurrent(templateID string, data map[string]any) {
	current, maximum, ok := fifthHitPointValues(templateID, data)
	if ok && maximum > 0 && current > maximum {
		setFifthHitPointCurrent(templateID, data, maximum)
	}
}

func fifthHitPointTypedDiffers(templateID string, updates map[string]any, saved float64) bool {
	var path string
	switch templateID {
	case fifthCharacterTemplateID:
		path = "combat.hp.current"
	case fifthStatBlockTemplateID:
		path = "hitPoints.current"
	default:
		return false
	}
	raw, edited := updates[path]
	if !edited {
		return false
	}
	typed, ok := maputils.ToFloat64(raw)
	return !ok || typed != saved
}
