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

// LGN-617 regression: the judge flagged R05's Nature total (4) as 6 by reading
// Nature with Wisdom. The checker uses Intelligence (SRD), so the sheet is legal.
func TestStatBlockSkillTotalsFollowTheSrdAbility(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "stat_block_checker", "r05_halfling_herbalist_sheet.json"))
	require.NoError(t, err)
	var sheet map[string]any
	require.NoError(t, json.Unmarshal(raw, &sheet))
	assert.Empty(t, generation.DeliveredSheetViolations(plan.KindNPC, sheet))
}
