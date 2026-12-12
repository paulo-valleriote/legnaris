package generation

import (
	"fmt"
	"regexp"
	"strings"
	"sync"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"
)

const (
	challengeLevelMin    = 1
	challengeLevelMax    = 20
	challengeIdentityKey = "identity"
	challengeRatingKey   = "challengeRating"
)

type challengeChoice struct {
	CR        string
	Value     float64
	Band      catalog.ChallengeBand
	FloorOnly bool
}

var (
	challengeCatalog = sync.OnceValues(catalog.LoadChallenge)

	threatLegendary = regexp.MustCompile(`(?i)\b(?:legendary|legend|mythic|ancient|ancestral|lend\x{e1}ri[oa]s?|m\x{ed}ti(?:co|ca)s?)\b`)
	threatStrong    = regexp.MustCompile(`(?i)\b(?:strong|powerful|elite|boss|deadly|dangerous|forte|fortes|poderos[oa]s?|perigos[oa]s?|chefes?)\b`)
	threatWeak      = regexp.MustCompile(`(?i)\b(?:weak|minor|feeble|harmless|frail|fraco|fraca|fracos|fracas|inofensiv[oa]s?)\b`)
)

func threatTierOf(concept string) catalog.ThreatTier {
	switch {
	case threatLegendary.MatchString(concept):
		return catalog.ThreatLegendary
	case threatStrong.MatchString(concept):
		return catalog.ThreatStrong
	case threatWeak.MatchString(concept):
		return catalog.ThreatWeak
	default:
		return catalog.ThreatFair
	}
}

func resolveChallenge(concept string, level int) (challengeChoice, error) {
	data, err := challengeCatalog()
	if err != nil {
		return challengeChoice{}, fmt.Errorf("load challenge data: %w", err)
	}
	cr, explicit := catalog.ExplicitChallengeRating(concept)
	if !explicit {
		level = min(max(level, challengeLevelMin), challengeLevelMax)
		cr, err = catalog.ChallengeRatingForParty(data, level, threatTierOf(concept))
		if err != nil {
			return challengeChoice{}, err
		}
	}
	value, ok := catalog.ChallengeRatingValue(cr)
	if !ok {
		return challengeChoice{}, fmt.Errorf("challenge rating %q is not valid", cr)
	}
	band, floorOnly, ok := catalog.StatBandFor(data, cr)
	if !ok {
		return challengeChoice{}, fmt.Errorf("no stat band for challenge rating %q", cr)
	}
	return challengeChoice{CR: cr, Value: value, Band: band, FloorOnly: floorOnly}, nil
}

func resolvedChallengeValues(choice challengeChoice) map[string]any {
	if choice.CR == "" {
		return nil
	}
	return map[string]any{challengeIdentityKey: map[string]any{challengeRatingKey: choice.Value}}
}

func challengePrompt(choice challengeChoice) string {
	if choice.CR == "" {
		return ""
	}
	lines := []string{
		"The code set the challenge rating to CR " + choice.CR + ". Do not write a challenge rating or a proficiency bonus; the sheet derives them.",
	}
	if choice.FloorOnly {
		lines = append(lines, "CR "+choice.CR+" is above the SRD table, which ends at CR 17. Use at least these minimums, with no maximum:")
	} else {
		lines = append(lines, "Fit the numbers to these ranges (typical value in brackets):")
	}
	band := choice.Band
	lines = append(lines, "- Armor class: "+challengeRangeText(band.AC, choice.FloorOnly, "%d"))
	lines = append(lines, "- Hit points: "+challengeRangeText(band.HP, choice.FloorOnly, "%d"))
	if band.Attack != nil {
		lines = append(lines, "- Attack bonus: "+challengeRangeText(*band.Attack, choice.FloorOnly, "%+d"))
	}
	if band.HitDamage != nil {
		lines = append(lines, "- Damage per hit: "+challengeRangeText(*band.HitDamage, choice.FloorOnly, "%d"))
	}
	return strings.Join(lines, "\n")
}

func challengeRangeText(value catalog.ChallengeRange, floorOnly bool, format string) string {
	if floorOnly {
		return "at least " + fmt.Sprintf(format, value.Lo)
	}
	return fmt.Sprintf(format, value.Lo) + " to " + fmt.Sprintf(format, value.Hi) + " (typical " + fmt.Sprintf(format, value.Mid) + ")"
}

func StatBlockSelection(tmpl *template.Template, concept string, seed int64, partyLevel *int) (Selection, error) {
	if !template.HasChallengeRating(tmpl) {
		return Selection{}, nil
	}
	choice, err := resolveChallenge(concept, challengeLevel(concept, seed, partyLevel))
	if err != nil {
		return Selection{}, err
	}
	return Selection{Challenge: choice}, nil
}

func AssembleSelected(tmpl *template.Template, dag *template.DAG, kind plan.SheetKind, values map[string]any, selection Selection) (map[string]any, error) {
	return AssembleResolved(tmpl, dag, kind, values, resolvedChallengeValues(selection.Challenge))
}

func challengeLevel(concept string, seed int64, partyLevel *int) int {
	text := ReadSelection(concept, seed)
	if text.LevelSource == selectionSourceConcept || text.LevelSource == selectionSourceClamped {
		return text.Level
	}
	if partyLevel != nil {
		return *partyLevel
	}
	return challengeLevelMin
}
