package template

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"legnaris/backend/internal/plan"
)

func TestFifthStatBlockGuidanceLeavesTheChallengeRatingToTheCode(t *testing.T) {
	for _, kind := range []plan.SheetKind{plan.KindNPC, plan.KindEnemy} {
		t.Run("Happy path: the "+string(kind)+" guidance says the code sets the challenge rating", func(t *testing.T) {
			guidance := fifthStatBlockPromptGuidance[kind]
			assert.Contains(t, guidance, "The code sets the challenge rating and the proficiency bonus")
			assert.NotContains(t, guidance, "CR 0 to 1/2")
		})
	}

	t.Run("Edge: the guidance no longer asks for the rating without a scale", func(t *testing.T) {
		for kind, guidance := range fifthStatBlockPromptGuidance {
			assert.NotContains(t, guidance, "Set the challenge rating from the concept.", string(kind))
		}
	})
}
