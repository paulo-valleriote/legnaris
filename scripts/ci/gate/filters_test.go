package gate_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/scripts/ci/gate"
)

func pathFilters(t *testing.T) map[string][]string {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", ciFile))
	require.NoError(t, err)
	filters, err := gate.PathFilters(source)
	require.NoError(t, err)
	return filters
}

func matchingFilters(t *testing.T, filters map[string][]string, file string) []string {
	t.Helper()
	var names []string
	for name, patterns := range filters {
		if slices.ContainsFunc(patterns, func(pattern string) bool {
			matched, err := gate.Match(pattern, file)
			require.NoError(t, err)
			return matched
		}) {
			names = append(names, name)
		}
	}
	return names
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
			assert.Subset(t, matchingFilters(t, filters, tc.file), tc.wants)
		})
	}
}
