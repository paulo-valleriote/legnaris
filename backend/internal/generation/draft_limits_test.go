package generation_test

import (
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssemble_DraftKeepsValuesAboveTheDeclaredLimit(t *testing.T) {
	tmpl := fifthTemplateFixture(t, "fifth_character_v1")
	dag := fixtureDAG(t, tmpl)

	t.Run("Edge: a draft strength above 30 is assembled, the accept step refuses it", func(t *testing.T) {
		data, err := generation.Assemble(tmpl, dag, plan.KindCharacter, map[string]any{
			"abilities": map[string]any{"strength": map[string]any{"score": 31.0}},
		})
		require.NoError(t, err)
		strength := data["abilities"].(map[string]any)["strength"].(map[string]any)
		assert.InDelta(t, 31.0, strength["score"], 1e-9)
	})
}
