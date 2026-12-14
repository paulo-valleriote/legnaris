package generation

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecProviderPassesThePartyLevelOfTheDatasetCase(t *testing.T) {
	script, err := filepath.Abs("exec-provider.sh")
	require.NoError(t, err)
	dataset, err := filepath.Abs(filepath.Join("suites", "fifth_enemy_v1", "dataset.json"))
	require.NoError(t, err)
	echo, err := exec.LookPath("echo")
	require.NoError(t, err)

	run := func(t *testing.T, concept string) string {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "bash", script, concept)
		cmd.Env = []string{
			"GENEVAL_BIN=" + echo,
			"GENEVAL_TEMPLATE=fifth_stat_block_v1",
			"GENEVAL_KIND=enemy",
			"GENEVAL_DATASET=" + dataset,
			"PATH=" + os.Getenv("PATH"),
		}
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		return strings.TrimSpace(string(out))
	}

	t.Run("Happy path: a case with a partyLevel reaches geneval as --party-level", func(t *testing.T) {
		got := run(t, "A young green dragon that lairs in a flooded forest and breathes poisonous gas on intruders.")
		assert.Contains(t, got, "--party-level 6")
	})

	t.Run("Happy path: a civilian case reaches geneval as --threat without a party level", func(t *testing.T) {
		got := run(t, "A single goblin scout with a crude bow and a jagged blade that ambushes travelers on a forest road.")
		assert.Contains(t, got, "--threat civilian")
		assert.NotContains(t, got, "--party-level")
	})

	t.Run("Edge: a concept that is not in the dataset reaches geneval without a party level", func(t *testing.T) {
		got := run(t, "A concept that no dataset case has at all.")
		assert.NotContains(t, got, "--party-level")
		assert.NotContains(t, got, "--threat")
	})
}
