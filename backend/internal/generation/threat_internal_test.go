package generation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/plan"
)

func TestValidateCreateChecksTheThreatValue(t *testing.T) {
	base := CreateCommand{UserID: "user", Kind: string(plan.KindNPC), Concept: "a village guard captain"}
	cases := []struct {
		name    string
		threat  string
		wantErr bool
	}{
		{name: "Happy path: no threat is accepted", threat: ""},
		{name: "Happy path: civilian is accepted", threat: ThreatCivilian},
		{name: "Happy path: standard is accepted", threat: ThreatStandard},
		{name: "Happy path: strong is accepted", threat: ThreatStrong},
		{name: "Happy path: legendary is accepted", threat: ThreatLegendary},
		{name: "Error: an unknown threat is refused", threat: "boss", wantErr: true},
		{name: "Error: a threat in another case is refused", threat: "Strong", wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			cmd := base
			cmd.Threat = testCase.threat
			_, err := validateCreate(cmd)
			if testCase.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestThreatIsKeptOnlyForStatBlockKinds(t *testing.T) {
	assert.Empty(t, threatFor(plan.KindCharacter, ThreatStrong))
	assert.Empty(t, threatFor(plan.KindNPC, ""))
	assert.Equal(t, ThreatCivilian, threatFor(plan.KindNPC, ThreatCivilian))
	assert.Equal(t, ThreatLegendary, threatFor(plan.KindEnemy, ThreatLegendary))
}

func TestValidStatBlockThreatAcceptsOnlyTheFourOptions(t *testing.T) {
	for _, threat := range []string{ThreatCivilian, ThreatStandard, ThreatStrong, ThreatLegendary} {
		assert.True(t, ValidStatBlockThreat(threat), threat)
	}
	for _, threat := range []string{"", "weak", "elite", "Strong"} {
		assert.False(t, ValidStatBlockThreat(threat), threat)
	}
}
