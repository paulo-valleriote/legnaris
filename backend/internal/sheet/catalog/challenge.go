package catalog

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"

	sharedjson "legnaris/backend/shared/json"
)

type ChallengeData struct {
	Version     string              `json:"version"`
	Source      string              `json:"source"`
	License     string              `json:"license"`
	SourceSHA   string              `json:"source_sha256"`
	SourcePages int                 `json:"source_pages"`
	XPByCR      []ChallengeXP       `json:"xp_by_cr"`
	PBByCR      []ChallengePB       `json:"proficiency_bonus_by_cr"`
	Budgets     []ChallengeXPBudget `json:"xp_budget_per_character"`
	Bands       []ChallengeBand     `json:"stat_bands"`
}

type ChallengeXP struct {
	CR string `json:"cr"`
	XP int    `json:"xp"`
}

type ChallengePB struct {
	From int `json:"from"`
	To   int `json:"to"`
	PB   int `json:"pb"`
}

type ChallengeXPBudget struct {
	Level    int `json:"level"`
	Low      int `json:"low"`
	Moderate int `json:"moderate"`
	High     int `json:"high"`
}

type ChallengeRange struct {
	Lo  int `json:"lo"`
	Mid int `json:"mid"`
	Hi  int `json:"hi"`
}

type ChallengeBand struct {
	CR         string          `json:"cr"`
	Samples    int             `json:"samples"`
	OwnSamples int             `json:"own_samples"`
	PooledFrom []string        `json:"pooled_from,omitempty"`
	Method     string          `json:"method"`
	AC         ChallengeRange  `json:"ac"`
	HP         ChallengeRange  `json:"hp"`
	Attack     *ChallengeRange `json:"attack_bonus"`
	HitDamage  *ChallengeRange `json:"hit_damage"`
}

var (
	challengeSHA256  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	challengeMethods = map[string]bool{"quartiles": true, "range": true, "single": true}
)

func LoadChallenge() (*ChallengeData, error) {
	raw, err := dataFS.ReadFile("data/" + Version + "/challenge.json")
	if err != nil {
		return nil, fmt.Errorf("read catalog challenge: %w", err)
	}
	var data ChallengeData
	if err := sharedjson.DecodeBytesStrict(raw, &data); err != nil {
		return nil, fmt.Errorf("decode catalog challenge: %w", err)
	}
	if err := data.validate(); err != nil {
		return nil, err
	}
	return &data, nil
}

func MustLoadChallenge() *ChallengeData {
	data, err := LoadChallenge()
	if err != nil {
		panic(err)
	}
	return data
}

func (data *ChallengeData) validate() error {
	if data.Version != Version {
		return fmt.Errorf("challenge version %q, want %q", data.Version, Version)
	}
	if data.License != "CC-BY-4.0" {
		return fmt.Errorf("challenge license %q, want CC-BY-4.0", data.License)
	}
	if !challengeSHA256.MatchString(data.SourceSHA) || data.SourcePages <= 0 {
		return fmt.Errorf("challenge source fingerprint is missing")
	}
	if err := data.validateXP(); err != nil {
		return err
	}
	if err := data.validatePB(); err != nil {
		return err
	}
	if err := data.validateBudgets(); err != nil {
		return err
	}
	return data.validateBands()
}

func (data *ChallengeData) validateXP() error {
	if len(data.XPByCR) != 34 {
		return fmt.Errorf("challenge XP table has %d rows, want 34", len(data.XPByCR))
	}
	last := -1
	for _, row := range data.XPByCR {
		if _, ok := ChallengeRatingValue(row.CR); !ok {
			return fmt.Errorf("challenge XP table has invalid CR %q", row.CR)
		}
		if row.XP < last {
			return fmt.Errorf("challenge XP is not ascending at CR %q", row.CR)
		}
		last = row.XP
	}
	return nil
}

func (data *ChallengeData) validatePB() error {
	if len(data.PBByCR) != 8 {
		return fmt.Errorf("challenge PB table has %d ranges, want 8", len(data.PBByCR))
	}
	for _, row := range data.PBByCR {
		for _, cr := range []int{row.From, row.To} {
			if want := ProficiencyBonusForCR(float64(cr)); want != row.PB {
				return fmt.Errorf("challenge PB %d for CR %d, want %d", row.PB, cr, want)
			}
		}
	}
	return nil
}

func (data *ChallengeData) validateBudgets() error {
	if len(data.Budgets) != 20 {
		return fmt.Errorf("challenge XP budget has %d rows, want 20", len(data.Budgets))
	}
	for index, row := range data.Budgets {
		if row.Level != index+1 {
			return fmt.Errorf("challenge XP budget row %d has level %d", index+1, row.Level)
		}
		if row.Low > row.Moderate || row.Moderate > row.High {
			return fmt.Errorf("challenge XP budget at level %d is not ordered", row.Level)
		}
	}
	return nil
}

func (data *ChallengeData) validateBands() error {
	last := -1.0
	for _, band := range data.Bands {
		value, ok := ChallengeRatingValue(band.CR)
		if !ok {
			return fmt.Errorf("challenge band has invalid CR %q", band.CR)
		}
		if value <= last {
			return fmt.Errorf("challenge bands are not ascending at CR %q", band.CR)
		}
		last = value
		if band.Samples <= 0 || !challengeMethods[band.Method] {
			return fmt.Errorf("challenge band CR %q has no samples or an unknown method", band.CR)
		}
		if band.OwnSamples < 0 || band.OwnSamples > band.Samples || (len(band.PooledFrom) > 0) != (band.Samples > band.OwnSamples) {
			return fmt.Errorf("challenge band CR %q has inconsistent pooled samples", band.CR)
		}
		for _, r := range []ChallengeRange{band.AC, band.HP} {
			if r.Lo > r.Mid || r.Mid > r.Hi {
				return fmt.Errorf("challenge band CR %q is not ordered", band.CR)
			}
		}
	}
	return nil
}

var challengeRatingLevels = []string{"0", challengeEighth, challengeQuarter, challengeHalf}

const (
	challengeEighth  = "1/8"
	challengeQuarter = "1/4"
	challengeHalf    = "1/2"
)

func ChallengeRatingValue(cr string) (float64, bool) {
	for _, known := range challengeRatingLevels {
		if cr == known {
			return challengeRatingNumber(cr), true
		}
	}
	number, err := strconv.Atoi(cr)
	if err != nil || number < 1 || number > 30 {
		return 0, false
	}
	return float64(number), true
}

func challengeRatingNumber(cr string) float64 {
	switch cr {
	case challengeEighth:
		return 0.125
	case challengeQuarter:
		return 0.25
	case challengeHalf:
		return 0.5
	default:
		return 0
	}
}

func ProficiencyBonusForCR(cr float64) int {
	return 2 + int(math.Floor((math.Max(cr, 1)-1)/4))
}

func (data *ChallengeData) XPForCR(cr string) (int, bool) {
	for _, row := range data.XPByCR {
		if row.CR == cr {
			return row.XP, true
		}
	}
	return 0, false
}

func (data *ChallengeData) BandFor(cr string) (ChallengeBand, bool) {
	for _, band := range data.Bands {
		if band.CR == cr {
			return band, true
		}
	}
	return ChallengeBand{}, false
}

func (data *ChallengeData) SortedCRs() []string {
	crs := make([]string, 0, len(data.XPByCR))
	for _, row := range data.XPByCR {
		crs = append(crs, row.CR)
	}
	sort.SliceStable(crs, func(i, j int) bool {
		a, _ := ChallengeRatingValue(crs[i])
		b, _ := ChallengeRatingValue(crs[j])
		return a < b
	})
	return crs
}
