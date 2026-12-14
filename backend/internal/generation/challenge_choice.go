package generation

import (
	"fmt"
	"regexp"
	"strconv"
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

const (
	ThreatCivilian  = "civilian"
	ThreatStandard  = "standard"
	ThreatStrong    = "strong"
	ThreatLegendary = "legendary"

	threatWeakTier = "weak"

	civilianChallengeRating = "1/4"
	legendaryCRBonus        = 2
)

func ValidStatBlockThreat(threat string) bool {
	switch threat {
	case ThreatCivilian, ThreatStandard, ThreatStrong, ThreatLegendary:
		return true
	default:
		return false
	}
}

func threatOfConcept(concept string) string {
	switch {
	case threatLegendary.MatchString(concept):
		return ThreatLegendary
	case threatStrong.MatchString(concept):
		return ThreatStrong
	case threatWeak.MatchString(concept):
		return threatWeakTier
	default:
		return ""
	}
}

func resolveThreat(concept, requested string) (string, error) {
	if requested != "" && !ValidStatBlockThreat(requested) {
		return "", fmt.Errorf("unknown threat %q", requested)
	}
	word := threatOfConcept(concept)
	if word == ThreatLegendary || word == ThreatStrong {
		return word, nil
	}
	if requested != "" && requested != ThreatStandard {
		return requested, nil
	}
	if word == threatWeakTier {
		return threatWeakTier, nil
	}
	return ThreatStandard, nil
}

func resolveChallenge(concept string, level int, requested string) (challengeChoice, error) {
	data, err := challengeCatalog()
	if err != nil {
		return challengeChoice{}, fmt.Errorf("load challenge data: %w", err)
	}
	cr, explicit := catalog.ExplicitChallengeRating(concept)
	if !explicit {
		threat, err := resolveThreat(concept, requested)
		if err != nil {
			return challengeChoice{}, err
		}
		cr, err = challengeRatingForThreat(data, threat, min(max(level, challengeLevelMin), challengeLevelMax))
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

func challengeRatingForThreat(data *catalog.ChallengeData, threat string, level int) (string, error) {
	switch threat {
	case ThreatCivilian:
		return civilianChallengeRating, nil
	case ThreatStandard:
		return catalog.ChallengeRatingForParty(data, level, catalog.ThreatFair)
	case threatWeakTier:
		return catalog.ChallengeRatingForParty(data, level, catalog.ThreatWeak)
	case ThreatStrong:
		return catalog.ChallengeRatingForParty(data, level, catalog.ThreatStrong)
	case ThreatLegendary:
		strong, err := catalog.ChallengeRatingForParty(data, level, catalog.ThreatStrong)
		if err != nil {
			return "", err
		}
		return legendaryChallengeRating(strong)
	default:
		return "", fmt.Errorf("unknown threat %q", threat)
	}
}

func legendaryChallengeRating(strong string) (string, error) {
	value, ok := catalog.ChallengeRatingValue(strong)
	if !ok || value != float64(int(value)) {
		return "", fmt.Errorf("strong challenge rating %q has no whole value for legendary", strong)
	}
	target := min(int(value)+legendaryCRBonus, catalog.ChallengeBudgetCap)
	return strconv.Itoa(target), nil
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

func StatBlockSelection(tmpl *template.Template, concept string, seed int64, partyLevel *int, threat string) (Selection, error) {
	if !template.HasChallengeRating(tmpl) {
		return Selection{}, nil
	}
	choice, err := resolveChallenge(concept, challengeLevel(concept, seed, partyLevel), threat)
	if err != nil {
		return Selection{}, err
	}
	return Selection{Challenge: choice}, nil
}

func AssembleSelected(tmpl *template.Template, dag *template.DAG, kind plan.SheetKind, values map[string]any, selection Selection) (map[string]any, error) {
	return AssembleResolved(tmpl, dag, kind, values, resolvedSelectionValues(tmpl, kind, values, selection))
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
