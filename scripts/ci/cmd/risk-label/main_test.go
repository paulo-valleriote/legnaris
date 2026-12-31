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
		{"Edge: line breaks and direction overrides are blanked", `{"filename":"deploy/a\r\u2028\u202eb"}`, 0, "- deploy/a   b is in a sensitive area\n"},
		{"Edge: a fence in a file name stays inside the block", "{\"filename\":\"deploy/\\n```\\n@octocat\"}", 0, "```text\n- deploy/ ``` @octocat is in a sensitive area\n```\n"},
		{"Edge: a long file name is cut", `{"filename":"deploy/` + strings.Repeat("a", 400) + `"}`, 0, "- deploy/" + strings.Repeat("a", 293) + "\n"},
		{"Edge: a long list of reasons is cut", strings.Repeat(`{"filename":"a_test.go","deletions":1}`+"\n", 152), 0, "- and 2 more\n```\n"},
		{"Happy path: low says why", `{"filename":"a.md"}`, 0, "risk:low\n<!-- risk-label -->\n**risk:low**\n\n```text\n- every changed file is a style or a document\n```\n"},
		{"Happy path: one file per line", "{\"filename\":\"a.go\"}\n\n{\"filename\":\"b.go\",\"deletions\":3}\n", 0, "risk:medium\n"},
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
