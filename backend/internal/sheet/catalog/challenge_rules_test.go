package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChallengeDataLoadsFromSRDTables(t *testing.T) {
	t.Run("Happy path: the embedded SRD tables load and validate", func(t *testing.T) {
		data, err := LoadChallenge()
		require.NoError(t, err)
		assert.Equal(t, "CC-BY-4.0", data.License)
		assert.Len(t, data.XPByCR, 34)
		assert.Len(t, data.Budgets, 20)
		xp, ok := data.XPForCR("30")
		require.True(t, ok)
		assert.Equal(t, 155000, xp)
		assert.Equal(t, 375, data.Budgets[3].Moderate)
	})

	t.Run("Happy path: the stored bands cover the CRs with stat blocks", func(t *testing.T) {
		data := MustLoadChallenge()
		band, ok := data.BandFor("1")
		require.True(t, ok)
		assert.Equal(t, 27, band.Samples)
		assert.Equal(t, "quartiles", band.Method)
		_, ok = data.BandFor("18")
		assert.False(t, ok)
	})

	t.Run("Edge: the proficiency bonus formula matches every SRD range end", func(t *testing.T) {
		data := MustLoadChallenge()
		for _, row := range data.PBByCR {
			assert.Equal(t, row.PB, ProficiencyBonusForCR(float64(row.From)))
			assert.Equal(t, row.PB, ProficiencyBonusForCR(float64(row.To)))
		}
	})
}

func TestChallengeRatingForPartyFollowsTheXPBudget(t *testing.T) {
	data := MustLoadChallenge()

	t.Run("Happy path: a fair fight at level 1 for four characters is CR 1", func(t *testing.T) {
		cr, err := ChallengeRatingForParty(data, 1, ThreatFair)
		require.NoError(t, err)
		assert.Equal(t, "1", cr)
	})

	t.Run("Happy path: a weak creature at level 1 uses the low budget and fits CR 1", func(t *testing.T) {
		cr, err := ChallengeRatingForParty(data, 1, ThreatWeak)
		require.NoError(t, err)
		assert.Equal(t, "1", cr)
	})

	t.Run("Happy path: a strong creature at level 5 is the highest CR under the high budget", func(t *testing.T) {
		cr, err := ChallengeRatingForParty(data, 5, ThreatStrong)
		require.NoError(t, err)
		assert.Equal(t, "8", cr)
	})

	t.Run("Edge: CRs with fewer than four stat blocks are skipped", func(t *testing.T) {
		cr, err := ChallengeRatingForParty(data, 11, ThreatStrong)
		require.NoError(t, err)
		assert.Equal(t, "16", cr)
	})

	t.Run("Edge: a level-20 legendary threat is capped at CR 17 by the budget rule", func(t *testing.T) {
		cr, err := ChallengeRatingForParty(data, 20, ThreatLegendary)
		require.NoError(t, err)
		assert.Equal(t, "17", cr)
	})

	t.Run("Happy path: legendary and high use the same budget, so they give the same CR", func(t *testing.T) {
		strong, err := ChallengeRatingForParty(data, 11, ThreatStrong)
		require.NoError(t, err)
		legendary, err := ChallengeRatingForParty(data, 11, ThreatLegendary)
		require.NoError(t, err)
		assert.Equal(t, strong, legendary)
	})
}

func TestChallengeRatingForPartyRejectsUnknownInput(t *testing.T) {
	data := MustLoadChallenge()

	t.Run("Error: a level outside 1 to 20 is rejected", func(t *testing.T) {
		_, err := ChallengeRatingForParty(data, 0, ThreatFair)
		require.Error(t, err)
		_, err = ChallengeRatingForParty(data, 21, ThreatFair)
		require.Error(t, err)
	})

	t.Run("Error: an unknown threat tier is rejected", func(t *testing.T) {
		_, err := ChallengeRatingForParty(data, 1, ThreatTier("boss"))
		require.Error(t, err)
	})
}

func TestExplicitChallengeRatingInConcept(t *testing.T) {
	t.Run("Happy path: a CR written in the concept wins", func(t *testing.T) {
		cr, ok := ExplicitChallengeRating("A bandit captain, CR 5, who leads the raiders.")
		require.True(t, ok)
		assert.Equal(t, "5", cr)
	})

	t.Run("Happy path: a fractional challenge rating in words is read", func(t *testing.T) {
		cr, ok := ExplicitChallengeRating("A rat with challenge rating 1/4 in the cellar")
		require.True(t, ok)
		assert.Equal(t, "1/4", cr)
	})

	t.Run("Edge: a CR above 30 is clamped to 30", func(t *testing.T) {
		cr, ok := ExplicitChallengeRating("An ancient dragon, CR 40")
		require.True(t, ok)
		assert.Equal(t, "30", cr)
	})

	t.Run("Edge: a fraction that is not a CR is ignored", func(t *testing.T) {
		_, ok := ExplicitChallengeRating("A goblin, CR 1/3")
		assert.False(t, ok)
	})

	t.Run("Edge: a concept without a CR gives none", func(t *testing.T) {
		_, ok := ExplicitChallengeRating("A guard captain who patrols the city walls.")
		assert.False(t, ok)
	})
}

func TestStatBandsPoolThinRatingsAndFloorAboveTheCap(t *testing.T) {
	data := MustLoadChallenge()

	t.Run("Happy path: CR 12 has two blocks of its own and borrows CR 11 to reach four", func(t *testing.T) {
		band, floorOnly, ok := StatBandFor(data, "12")
		require.True(t, ok)
		assert.False(t, floorOnly)
		assert.Equal(t, 2, band.OwnSamples)
		assert.Equal(t, 9, band.Samples)
		assert.Equal(t, []string{"11"}, band.PooledFrom)
	})

	t.Run("Happy path: a CR with enough blocks is not pooled", func(t *testing.T) {
		band, _, ok := StatBandFor(data, "5")
		require.True(t, ok)
		assert.Equal(t, band.OwnSamples, band.Samples)
		assert.Empty(t, band.PooledFrom)
	})

	t.Run("Edge: an explicit CR above 17 keeps the CR 17 floor and no ceiling", func(t *testing.T) {
		floor, floorOnly, ok := StatBandFor(data, "25")
		require.True(t, ok)
		assert.True(t, floorOnly)
		cr17, _ := data.BandFor("17")
		assert.Equal(t, cr17.AC.Lo, floor.AC.Lo)
		assert.Equal(t, cr17.HP.Lo, floor.HP.Lo)
	})
}
