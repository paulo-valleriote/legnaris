package sheet

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"legnaris/backend/internal/sheet/template"
)

const (
	summaryMinLevel = 1
	summaryMaxLevel = 20
	summaryMinCR    = 0
	summaryMaxCR    = 30
)

var fractionalChallengeRatings = map[float64]string{
	0.125: "1/8",
	0.25:  "1/4",
	0.5:   "1/2",
}

func Summary(tmpl *template.Template, data map[string]any) string {
	if classPath, levelPath, ok := tmpl.ClassLevelPaths(); ok {
		return classLevelSummary(data, classPath, levelPath)
	}
	if crPath, ok := template.ChallengeRatingPath(tmpl); ok {
		return challengeRatingSummary(crPath, data)
	}
	return ""
}

func classLevelSummary(data map[string]any, classPath, levelPath template.Path) string {
	rawClass, ok := valueAt(data, classPath).(string)
	if !ok {
		return ""
	}
	class := strings.TrimSpace(rawClass)
	if class == "" {
		return ""
	}
	level, ok := wholeNumber(valueAt(data, levelPath))
	if !ok || level < summaryMinLevel || level > summaryMaxLevel {
		return ""
	}
	return fmt.Sprintf("%s %d", class, level)
}

func challengeRatingSummary(path template.Path, data map[string]any) string {
	value, ok := numberValue(valueAt(data, path))
	if !ok {
		return ""
	}
	if fraction, found := fractionalChallengeRatings[value]; found {
		return "CR " + fraction
	}
	whole, ok := wholeNumber(value)
	if !ok || whole < summaryMinCR || whole > summaryMaxCR {
		return ""
	}
	return "CR " + strconv.FormatInt(whole, 10)
}

func valueAt(data map[string]any, path template.Path) any {
	value, _ := path.Get(data)
	return value
}

func numberValue(value any) (float64, bool) {
	switch v := value.(type) {
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case int:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}

func wholeNumber(value any) (int64, bool) {
	number, ok := numberValue(value)
	if !ok || math.IsNaN(number) || math.IsInf(number, 0) || number != math.Trunc(number) {
		return 0, false
	}
	return int64(number), true
}
