package generation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"
)

func partyLevelPtr(value int) *int {
	return &value
}

func TestStatBlockSelectionPicksTheLevelByPrecedence(t *testing.T) {
	data, err := catalog.LoadChallenge()
	require.NoError(t, err)
	tmpl := challengeStatBlockTemplate(t)
	crAt := func(level int, tier catalog.ThreatTier) string {
		cr, err := catalog.ChallengeRatingForParty(data, level, tier)
		require.NoError(t, err)
		return cr
	}
	cases := []struct {
		name       string
		concept    string
		partyLevel *int
		want       string
	}{
		{name: "Happy path: a partyLevel sets the level when the concept names none", concept: "an elite bandit captain", partyLevel: partyLevelPtr(11), want: crAt(11, catalog.ThreatStrong)},
		{name: "Happy path: a level in the concept beats the partyLevel", concept: "an elite bandit captain for a level 5 party", partyLevel: partyLevelPtr(11), want: crAt(5, catalog.ThreatStrong)},
		{name: "Happy path: an explicit CR beats both the concept level and the partyLevel", concept: "CR 3 bandit captain for a level 11 party", partyLevel: partyLevelPtr(11), want: "3"},
		{name: "Happy path: without a partyLevel or a concept level the level is 1", concept: "a village cat", want: crAt(1, catalog.ThreatFair)},
		{name: "Edge: a partyLevel of 20 reads the top of the budget table", concept: "a village cat", partyLevel: partyLevelPtr(20), want: crAt(20, catalog.ThreatFair)},
		{name: "Edge: a concept level above 20 is clamped before the CR is chosen", concept: "a village cat for a level 25 party", partyLevel: partyLevelPtr(3), want: crAt(20, catalog.ThreatFair)},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			selection, err := StatBlockSelection(tmpl, testCase.concept, 0, testCase.partyLevel, "")
			require.NoError(t, err)
			assert.Equal(t, testCase.want, selection.Challenge.CR)
		})
	}
}

func TestStatBlockSelectionIsEmptyForTemplatesWithoutAChallengeRating(t *testing.T) {
	var plain *template.Template
	for _, tmpl := range template.DefaultTemplates() {
		if !template.HasChallengeRating(&tmpl) {
			plain = &tmpl
			break
		}
	}
	require.NotNil(t, plain)
	selection, err := StatBlockSelection(plain, "a village cat", 0, partyLevelPtr(20), "")
	require.NoError(t, err)
	assert.Empty(t, selection.Challenge.CR)
}

func TestValidateCreateChecksThePartyLevelRange(t *testing.T) {
	base := CreateCommand{UserID: "user", Kind: string(plan.KindNPC), Concept: "a village guard captain"}
	cases := []struct {
		name    string
		level   *int
		wantErr bool
	}{
		{name: "Happy path: no partyLevel is accepted", level: nil},
		{name: "Happy path: the lowest partyLevel is accepted", level: partyLevelPtr(1)},
		{name: "Happy path: the highest partyLevel is accepted", level: partyLevelPtr(20)},
		{name: "Error: a partyLevel of 0 is refused", level: partyLevelPtr(0), wantErr: true},
		{name: "Error: a partyLevel of 21 is refused", level: partyLevelPtr(21), wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			cmd := base
			cmd.PartyLevel = testCase.level
			_, err := validateCreate(cmd)
			if testCase.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestPartyLevelIsKeptOnlyForStatBlockKinds(t *testing.T) {
	assert.Nil(t, partyLevelFor(plan.KindCharacter, partyLevelPtr(5)))
	assert.Nil(t, partyLevelFor(plan.KindNPC, nil))

	level := partyLevelPtr(7)
	kept := partyLevelFor(plan.KindEnemy, level)
	require.NotNil(t, kept)
	assert.Equal(t, 7, *kept)
	*level = 9
	assert.Equal(t, 7, *kept, "the kept level is a copy")
}
