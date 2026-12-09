package generation

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestC7ReportDoesNotPassWithoutMeasurements(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	dir := t.TempDir()
	outMD := filepath.Join(dir, "c7-report.md")
	outJSON := filepath.Join(dir, "c7-summary.json")
	cmd := exec.CommandContext(t.Context(), node, "c7-report.mjs",
		"--work", dir, "--cap", "0.60", "--out-md", outMD, "--out-json", outJSON)
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr, string(out))
	raw, readErr := os.ReadFile(outJSON)
	require.NoError(t, readErr)
	var summary struct {
		Overall string `json:"overall"`
	}
	require.NoError(t, json.Unmarshal(raw, &summary))
	assert.Equal(t, "not measured", summary.Overall)
	assert.Contains(t, string(out), "Overall: NOT MEASURED")
	assert.Contains(t, string(out), "A criterion with no measurement is never a pass.")
	assert.True(t, strings.Contains(string(out), "NOT MEASURED"))
}
