package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	const workflow = "jobs: {changes: {steps: [{id: filter, with: {filters: 'go: [\"**/*.go\"]\n\n  web: [\"web/**\"]'}}]}}"
	path := filepath.Join(t.TempDir(), "ci.yml")
	require.NoError(t, os.WriteFile(path, []byte(workflow), 0o600))
	const index = "100644 aaa 0\ta.go\x00100644 bbb 0\tweb/a.ts\x00"

	tests := []struct {
		name     string
		workflow string
		index    string
		wantCode int
		wantErr  string
	}{
		{name: "Edge: an area without inputs fails", workflow: path, index: "100644 aaa 0\ta.go\x00", wantCode: 1, wantErr: "web: no tracked file"},
		{name: "Error: an empty index fails", workflow: path, wantCode: 1, wantErr: "go: no tracked file"},
		{name: "Error: a missing workflow fails", workflow: path + ".missing", index: index, wantCode: 1, wantErr: "input-hash:"},
		{name: "Happy path: one output line per area", workflow: path, index: index},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.workflow, strings.NewReader(tc.index), &stdout, &stderr)
			require.Equal(t, tc.wantCode, code, stderr.String())
			assert.Contains(t, stderr.String(), tc.wantErr)
			if tc.wantCode == 0 {
				assert.Regexp(t, "^go=[0-9a-f]{64}\nweb=[0-9a-f]{64}\n$", stdout.String())
			}
		})
	}
}
