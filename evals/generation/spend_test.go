package generation

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSpendTotalsLedgers(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	requireNoError(t, os.MkdirAll(sub, 0o700))
	requireNoError(t, os.WriteFile(filepath.Join(dir, "cost-a.jsonl"), []byte(
		`{"known":true,"cost_usd":0.01}`+"\n"+
			`{"known":true,"cost_usd":0.02}`+"\n"+
			`{"known":false}`+"\n",
	), 0o600))
	requireNoError(t, os.WriteFile(filepath.Join(sub, "cost-b.jsonl"), []byte(
		`{"known":true,"cost_usd":0.03}`+"\n",
	), 0o600))
	requireNoError(t, os.WriteFile(filepath.Join(dir, "notes.jsonl"), []byte(
		`{"known":true,"cost_usd":99}`+"\n",
	), 0o600))

	cmd := exec.CommandContext(t.Context(), node, "spend.mjs", dir)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("run spend: %v", err)
	}
	var result struct {
		Total   float64 `json:"total"`
		Unknown int     `json:"unknown"`
		Entries int     `json:"entries"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("decode spend: %v", err)
	}
	if result.Total < 0.0599 || result.Total > 0.0601 {
		t.Fatalf("total = %v, want 0.06", result.Total)
	}
	if result.Unknown != 1 {
		t.Fatalf("unknown = %d, want 1", result.Unknown)
	}
	if result.Entries != 4 {
		t.Fatalf("entries = %d, want 4", result.Entries)
	}
}
