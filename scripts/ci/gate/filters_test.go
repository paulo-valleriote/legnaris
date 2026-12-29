package gate_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func pathFilters(t *testing.T) map[string][]string {
	t.Helper()
	var filters string
	for _, step := range readWorkflow(t, ciFile).Jobs["changes"].Steps {
		if step.ID == "filter" {
			filters = step.With["filters"]
		}
	}
	var parsed map[string][]string
	require.NoError(t, yaml.Unmarshal([]byte(filters), &parsed))
	return parsed
}

func globMatches(pattern, file string) bool {
	expression := strings.NewReplacer(`\*\*/`, `(?:.*/)?`, `\*\*`, `.*`, `\*`, `[^/]*`).Replace(regexp.QuoteMeta(pattern))
	return regexp.MustCompile("^" + expression + "$").MatchString(file)
}

func matchingFilters(filters map[string][]string, file string) []string {
	var names []string
	for name, patterns := range filters {
		if slices.ContainsFunc(patterns, func(pattern string) bool { return globMatches(pattern, file) }) {
			names = append(names, name)
		}
	}
	return names
}

func TestGlobMatches(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		file    string
		want    bool
	}{
		{name: "Edge: a star stays inside one folder", pattern: "docs/*", file: "docs/legal/a.md", want: false},
		{name: "Edge: a leading double star matches a root file", pattern: "**/*.go", file: "main.go", want: true},
		{name: "Edge: a dot is literal", pattern: "go.mod", file: "goxmod", want: false},
		{name: "Edge: a file name is not a prefix", pattern: "Makefile", file: "Makefile.bak", want: false},
		{name: "Happy path: a double star covers nested files", pattern: "docs/legal/**", file: "docs/legal/a/b.json", want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, globMatches(tc.pattern, tc.file))
		})
	}
}

func TestPathFiltersCoverOutsideReads(t *testing.T) {
	filters := pathFilters(t)

	tests := []struct {
		name  string
		file  string
		wants []string
	}{
		{name: "Edge: legal documents are read by Go and web tests", file: "docs/legal/llm-consent.json", wants: []string{"go", "web"}},
		{name: "Edge: the privacy policy sources are read by web tests", file: "docs/legal/privacy-policy.en.md", wants: []string{"web"}},
		{name: "Edge: the edge headers are read by a web test", file: "deploy/traefik/dynamic.yml", wants: []string{"go", "web"}},
		{name: "Edge: the design rules are read by a web test", file: "DESIGN.md", wants: []string{"web"}},
		{name: "Edge: the design detail files are read by a web test", file: "docs/design/sheet.md", wants: []string{"web"}},
		{name: "Edge: dice vectors are shared with the web client", file: "testdata/dice/vectors.json", wants: []string{"go", "web"}},
		{name: "Edge: error codes are shared with the web client", file: "testdata/apperr/codes.json", wants: []string{"go", "web"}},
		{name: "Edge: row identity vectors are shared with the web client", file: "testdata/records/row_identity.json", wants: []string{"go", "web"}},
		{name: "Edge: templates are shared with the web client", file: "testdata/templates/fifth_character_v1.json", wants: []string{"go", "web"}},
		{name: "Edge: catalog provenance is read by the template policy", file: "context/catalog-provenance.md", wants: []string{"go"}},
		{name: "Edge: the event catalogue is read by deploy tests", file: "context/analytics.md", wants: []string{"go"}},
		{name: "Edge: the metric specs are read by deploy tests", file: "context/product-metrics.md", wants: []string{"go"}},
		{name: "Edge: the context map is read by a hook test", file: "context/paths.yaml", wants: []string{"go"}},
		{name: "Edge: the Makefile is read by deploy tests", file: "Makefile", wants: []string{"go"}},
		{name: "Edge: the env example is read by deploy tests", file: ".env.example", wants: []string{"go"}},
		{name: "Edge: the mockery settings drive mocks-check", file: ".mockery.yaml", wants: []string{"go"}},
		{name: "Edge: the API description is read by app tests", file: "api/openapi.yaml", wants: []string{"go"}},
		{name: "Edge: the proof workflow is read by its permission test", file: ".github/workflows/proof.yml", wants: []string{"go"}},
		{name: "Edge: the risk workflow is read by its write token test", file: ".github/workflows/risk.yml", wants: []string{"go"}},
		{name: "Edge: the prompt eval workflow is read by geneval", file: ".github/workflows/prompt-evals.yml", wants: []string{"go"}},
		{name: "Edge: eval suites are read by geneval", file: "evals/generation/suites/fifth_enemy_v1/suite.json", wants: []string{"go"}},
		{name: "Edge: eval traces are read by generation tests", file: "evals/generation/baselines/standard/round-1/trace-fifth_character_v1.jsonl", wants: []string{"go"}},
		{name: "Edge: load test scripts are read by deploy tests", file: "loadtest/k6/lib/mix.js", wants: []string{"go"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := os.Stat(filepath.Join("..", "..", "..", filepath.FromSlash(tc.file)))
			require.NoError(t, err, "the guarded file moved; update the filter and this table")
			assert.Subset(t, matchingFilters(filters, tc.file), tc.wants)
		})
	}
}
