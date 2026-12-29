package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name  string
		input string
		code  int
		want  string
	}{
		{"Edge: no input", "", 0, "risk:high"},
		{"Edge: a newline in a file name stays in one reason", `{"filename":"deploy/a\nrisk:low"}`, 0, "- deploy/a risk:low is in a sensitive area"},
		{"Error: not JSON", "boom", 2, "decode changed file"},
		{"Error: an entry without a name", `{"status":"modified"}`, 2, "without a name"},
		{"Happy path: one file per line", "{\"filename\":\"a.go\"}\n\n{\"filename\":\"b.go\",\"deletions\":3}\n", 0, "risk:low\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(strings.NewReader(tc.input), &stdout, &stderr)

			assert.Equal(t, tc.code, code)
			assert.Contains(t, stdout.String()+stderr.String(), tc.want)
		})
	}
}
