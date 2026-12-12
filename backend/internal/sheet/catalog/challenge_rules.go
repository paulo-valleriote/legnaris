package catalog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type ThreatTier string

const (
	ThreatWeak      ThreatTier = "weak"
	ThreatFair      ThreatTier = "fair"
	ThreatStrong    ThreatTier = "strong"
	ThreatLegendary ThreatTier = "legendary"
)

const (
	ChallengePartySize  = 4
	ChallengeMinSamples = 4
	ChallengeMaxRating  = 30
	ChallengeBudgetCap  = 17
	challengeMinLevel   = 1
	challengeMaxLevel   = 20
)

var explicitChallengeRating = regexp.MustCompile(`(?i)\b(?:cr|challenge rating)\s*(\d+(?:/\d+)?)\b`)

func (tier ThreatTier) Valid() bool {
	switch tier {
	case ThreatWeak, ThreatFair, ThreatStrong, ThreatLegendary:
		return true
	default:
		return false
	}
}

func ChallengeRatingForParty(data *ChallengeData, level int, tier ThreatTier) (string, error) {
	if level < challengeMinLevel || level > challengeMaxLevel {
		return "", fmt.Errorf("party level %d outside %d-%d", level, challengeMinLevel, challengeMaxLevel)
	}
	if !tier.Valid() {
		return "", fmt.Errorf("unknown threat tier %q", tier)
	}
	budget := data.Budgets[level-1]
	perCharacter := budget.Moderate
	switch tier {
	case ThreatWeak:
		perCharacter = budget.Low
	case ThreatStrong, ThreatLegendary:
		perCharacter = budget.High
	}
	total := perCharacter * ChallengePartySize
	chosen := ""
	for _, cr := range data.SortedCRs() {
		value, _ := ChallengeRatingValue(cr)
		if value > ChallengeBudgetCap {
			continue
		}
		xp, _ := data.XPForCR(cr)
		if xp > total {
			continue
		}
		band, ok := data.BandFor(cr)
		if !ok || band.Samples < ChallengeMinSamples {
			continue
		}
		chosen = cr
	}
	if chosen == "" {
		return "", fmt.Errorf("no supported challenge rating fits %d XP", total)
	}
	return chosen, nil
}

func ExplicitChallengeRating(concept string) (string, bool) {
	match := explicitChallengeRating.FindStringSubmatch(concept)
	if match == nil {
		return "", false
	}
	text := match[1]
	if strings.Contains(text, "/") {
		if text == challengeEighth || text == challengeQuarter || text == challengeHalf {
			return text, true
		}
		return "", false
	}
	number, err := strconv.Atoi(text)
	if err != nil {
		return "", false
	}
	if number > ChallengeMaxRating {
		number = ChallengeMaxRating
	}
	return strconv.Itoa(number), true
}

func StatBandFor(data *ChallengeData, cr string) (ChallengeBand, bool, bool) {
	value, ok := ChallengeRatingValue(cr)
	if !ok {
		return ChallengeBand{}, false, false
	}
	if value > ChallengeBudgetCap {
		band, found := data.BandFor(strconv.Itoa(ChallengeBudgetCap))
		return band, true, found
	}
	band, found := data.BandFor(cr)
	return band, false, found
}
