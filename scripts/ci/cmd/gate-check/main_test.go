package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name      string
		needs     string
		skippable string
		wantCode  int
		wantOut   string
		wantErr   string
	}{
		{name: "Edge: an unjustified skip fails", needs: `{"go-race":{"result":"skipped"}}`, wantCode: 1, wantErr: `go-race ended as "skipped"`},
		{name: "Error: unreadable results exit with a usage failure", needs: "", wantCode: 2, wantErr: "decode job results"},
		{name: "Happy path: a justified skip passes", needs: `{"go-race":{"result":"skipped"}}`, skippable: "go-race", wantCode: 0, wantOut: "every required job passed"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.needs, tc.skippable, &stdout, &stderr)
			require.Equal(t, tc.wantCode, code)
			assert.Contains(t, stdout.String(), tc.wantOut)
			assert.Contains(t, stderr.String(), tc.wantErr)
		})
	}
}
