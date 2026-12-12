package generation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"
)

func TestMeasurePromptLayers(t *testing.T) {
	t.Run("Happy path: each measured layer is a part of the system prompt", func(t *testing.T) {
		tmpl := defaultTemplateFixture(t, "fifth_stat_block_v1")

		layers, err := generation.MeasurePromptLayers(tmpl, plan.KindEnemy)
		require.NoError(t, err)
		system, err := generation.SystemPrompt(tmpl, plan.KindEnemy)
		require.NoError(t, err)

		assert.Contains(t, system, layers.Preamble)
		assert.Contains(t, system, layers.Brief)
		assert.Contains(t, system, layers.Guidance)
		assert.Contains(t, system, layers.Fields)
		assert.NotEmpty(t, layers.Schema)
	})

	t.Run("Edge: NPC and enemy share the fields and the schema but not the guidance", func(t *testing.T) {
		tmpl := defaultTemplateFixture(t, "fifth_stat_block_v1")

		npc, err := generation.MeasurePromptLayers(tmpl, plan.KindNPC)
		require.NoError(t, err)
		enemy, err := generation.MeasurePromptLayers(tmpl, plan.KindEnemy)
		require.NoError(t, err)

		assert.NotEqual(t, npc.Guidance, enemy.Guidance)
		assert.Equal(t, npc.Fields, enemy.Fields)
		assert.Equal(t, npc.Schema, enemy.Schema)
	})

	t.Run("Error: a nil template is rejected", func(t *testing.T) {
		_, err := generation.MeasurePromptLayers(nil, plan.KindEnemy)
		require.ErrorIs(t, err, generation.ErrNoTemplate)
	})
}
