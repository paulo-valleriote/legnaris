package gate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestRiskWorkflow(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", "risk.yml"))
	require.NoError(t, err)
	var doc scopedWorkflow
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	job := doc.Jobs["label"]

	tests := []struct {
		name  string
		check func(t *testing.T)
	}{
		{name: "Edge: the pull request is never checked out", check: func(t *testing.T) {
			assert.NotContains(t, string(raw), "pull_request.head")
			for _, step := range job.Steps {
				if step.Uses != "" {
					assert.Regexp(t, `^actions/(checkout|setup-go)@[0-9a-f]{40}$`, step.Uses)
				}
				assert.NotRegexp(t, `\b(git|checkout|clone)\b`, step.Run)
				assert.NotContains(t, step.With, "ref")
				assert.NotContains(t, step.With, "repository")
				assert.NotContains(t, step.Run, "${{")
			}
		}},
		{name: "Edge: a run that stops early leaves the pull request at high", check: func(t *testing.T) {
			require.NotEmpty(t, job.Steps)
			assert.Empty(t, job.Steps[0].Uses)
			first, _, _ := strings.Cut(job.Steps[0].Run, "\n")
			assert.Contains(t, first, "labels[]=risk:high")
		}},
		{name: "Edge: low is set only when the classifier says so", check: func(t *testing.T) {
			_, guarded, found := strings.Cut(job.Steps[len(job.Steps)-1].Run, `== "risk:low" ]]; then`)
			require.True(t, found)
			inside, outside, found := strings.Cut(guarded, "\nfi")
			require.True(t, found)
			assert.Contains(t, inside, `--method POST "$LABELS" -f "labels[]=risk:low"`)
			assert.Contains(t, inside, `--method DELETE "$LABELS/risk:high"`)
			assert.NotContains(t, outside, "gh api")
		}},
		{name: "Edge: the classifier gets every file and the fields it reads", check: func(t *testing.T) {
			assert.Contains(t, job.Steps[len(job.Steps)-1].Run, `gh api --paginate "$FILES" --jq '.[] | {filename, previous_filename, status, deletions} | @json'`)
		}},
		{name: "Edge: a new push is classified again", check: func(t *testing.T) {
			event, _ := readWorkflow(t, "risk.yml").On["pull_request_target"].(map[string]any)
			assert.ElementsMatch(t, []string{"opened", "synchronize", "reopened", "edited"}, strs(event["types"]))
		}},
		{name: "Edge: the only write permission is on pull requests", check: func(t *testing.T) {
			assert.Empty(t, doc.Permissions)
			assert.Equal(t, map[string]string{"contents": "read", "pull-requests": "write"}, job.Permissions)
		}},
		{name: "Happy path: the classifier of the base branch runs", check: func(t *testing.T) {
			assert.Contains(t, readWorkflow(t, "risk.yml").On, "pull_request_target")
			var script string
			for _, step := range job.Steps {
				script += step.Run
			}
			assert.Contains(t, script, "go run ./scripts/ci/cmd/risk-label")
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}
