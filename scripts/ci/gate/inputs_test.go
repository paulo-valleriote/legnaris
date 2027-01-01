package gate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/scripts/ci/gate"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		file    string
		want    bool
		wantErr error
	}{
		{name: "Edge: a star stays inside one folder", pattern: "docs/*", file: "docs/legal/a.md"},
		{name: "Edge: a leading double star matches a root file", pattern: "**/*.go", file: "main.go", want: true},
		{name: "Edge: a dot is literal", pattern: "go.mod", file: "goxmod"},
		{name: "Edge: a file name is not a prefix", pattern: "Makefile", file: "Makefile.bak"},
		{name: "Edge: a double star reaches a hidden folder", pattern: ".claude/**", file: ".claude/hooks/a.sh", want: true},
		{name: "Edge: a double star between folders matches no folder", pattern: "a/**/b", file: "a/b", want: true},
		{name: "Error: braces are refused rather than read literally", pattern: "web/**/*.{ts,tsx}", file: "web/a.ts", wantErr: gate.ErrUnsupportedPattern},
		{name: "Error: negation is refused rather than read literally", pattern: "!web/**", file: "web/a.ts", wantErr: gate.ErrUnsupportedPattern},
		{name: "Happy path: a double star covers nested files", pattern: "docs/legal/**", file: "docs/legal/a/b.json", want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := gate.Match(tc.pattern, tc.file)
			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestInputHash(t *testing.T) {
	const (
		source = "100644 aaa 0\tbackend/a.go\x00"
		other  = "100644 bbb 0\tbackend/b.go\x00"
		web    = "100644 ccc 0\tweb/a.ts\x00"
	)
	patterns := []string{"backend/**"}
	base, err := gate.InputHash(patterns, source+other+web)
	require.NoError(t, err)

	tests := []struct {
		name     string
		patterns []string
		index    string
		same     bool
		wantErr  error
	}{
		{name: "Edge: a file outside the patterns changes nothing", index: source + other + "100644 ddd 0\tweb/a.ts\x00", same: true},
		{name: "Edge: record order changes nothing", index: web + other + source, same: true},
		{name: "Edge: a new content changes the hash", index: "100644 eee 0\tbackend/a.go\x00" + other},
		{name: "Edge: a new file mode changes the hash", index: "100755 aaa 0\tbackend/a.go\x00" + other},
		{name: "Edge: a removed input changes the hash", index: source},
		{name: "Edge: a renamed input changes the hash", index: "100644 aaa 0\tbackend/c.go\x00" + other},
		{name: "Error: an empty index has no inputs", index: "", wantErr: gate.ErrNoInputs},
		{name: "Error: no patterns have no inputs", patterns: []string{}, index: source, wantErr: gate.ErrNoInputs},
		{name: "Error: a record without a path is refused", index: "100644 aaa 0 backend/a.go\x00", wantErr: gate.ErrMalformedIndex},
		{name: "Error: an unsupported pattern is refused", patterns: []string{"backend/?"}, index: source, wantErr: gate.ErrUnsupportedPattern},
		{name: "Happy path: the same inputs give the same hash", index: source + other, same: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			used := tc.patterns
			if used == nil {
				used = patterns
			}
			got, err := gate.InputHash(used, tc.index)
			require.ErrorIs(t, err, tc.wantErr)
			if tc.wantErr == nil {
				assert.Equal(t, tc.same, got == base)
			}
		})
	}
}

func TestPathFilters(t *testing.T) {
	tests := []struct {
		name     string
		workflow string
		wantErr  bool
	}{
		{name: "Edge: a workflow without the filter step has no filters", workflow: "jobs: {changes: {steps: []}}", wantErr: true},
		{name: "Edge: an empty filter list is refused", workflow: "jobs: {changes: {steps: [{id: filter, with: {filters: ''}}]}}", wantErr: true},
		{name: "Error: unreadable YAML is refused", workflow: "jobs: [", wantErr: true},
		{name: "Error: unreadable filters are refused", workflow: "jobs: {changes: {steps: [{id: filter, with: {filters: '['}}]}}", wantErr: true},
		{name: "Happy path: the filters of the filter step are read", workflow: "jobs: {changes: {steps: [{id: filter, with: {filters: 'go: [a]'}}]}}"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			filters, err := gate.PathFilters([]byte(tc.workflow))
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, map[string][]string{"go": {"a"}}, filters)
		})
	}
}
