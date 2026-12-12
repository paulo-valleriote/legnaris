package template

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"legnaris/backend/internal/plan"
)

func TestFifthStatBlockGuidanceStatesTheChallengeRatingScale(t *testing.T) {
	scale := []string{
		"comparing the concept's power with a party of the same level",
		"CR 0 to 1/2 for a weak creature that a level 1 party beats easily",
		"CR 1 to 4 for a fair fight with a party of levels 1 to 4",
		"CR 5 to 10 for levels 5 to 10",
		"CR 11 to 16 for levels 11 to 16",
		"CR 17 or more for a legendary threat",
		"Use 1/8, 1/4 or 1/2 only for weak creatures.",
	}

	for _, kind := range []plan.SheetKind{plan.KindNPC, plan.KindEnemy} {
		t.Run("Happy path: the "+string(kind)+" guidance carries the challenge rating scale", func(t *testing.T) {
			guidance := fifthStatBlockPromptGuidance[kind]
			for _, line := range scale {
				assert.Contains(t, guidance, line)
			}
		})
	}

	t.Run("Edge: the guidance no longer asks for the rating without a scale", func(t *testing.T) {
		for kind, guidance := range fifthStatBlockPromptGuidance {
			assert.NotContains(t, guidance, "Set the challenge rating from the concept.", string(kind))
		}
	})
}
