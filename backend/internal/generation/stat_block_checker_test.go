package generation_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatBlockSkillTotalsFollowTheSrdAbility(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "stat_block_checker", "r05_halfling_herbalist_sheet.json"))
	require.NoError(t, err)
	var sheet map[string]any
	require.NoError(t, json.Unmarshal(raw, &sheet))
	assert.Empty(t, generation.DeliveredSheetViolations(plan.KindNPC, sheet))
}
