package gate_test

import (
	"context"
	"os"
	"os/exec"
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

func TestRiskLabelStep(t *testing.T) {
	steps := readWorkflow(t, "risk.yml").Jobs["label"].Steps
	require.NotEmpty(t, steps)

	tests := []struct {
		name       string
		classifier string
		comments   string
		passes     bool
		label      string
		comment    string
	}{
		{name: "Edge: a failed classifier changes nothing", classifier: "exit 1"},
		{name: "Edge: an unknown level leaves high", classifier: "echo risk:none", passes: true, comment: "--method POST COMMENTS"},
		{name: "Edge: a level further down is ignored", classifier: "echo risk:high; echo risk:low", passes: true, comment: "--method POST COMMENTS"},
		{name: "Edge: the earlier comment is edited", classifier: "echo risk:high", comments: "echo 7; echo 8", passes: true, comment: "--method PATCH REPO/issues/comments/7 "},
		{name: "Happy path: medium replaces high", classifier: "echo risk:medium", passes: true, label: "risk:medium", comment: "--method POST COMMENTS"},
		{name: "Happy path: low replaces high", classifier: "echo risk:low", passes: true, label: "risk:low", comment: "--method POST COMMENTS"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			calls := filepath.Join(dir, "calls")
			gh := "#!/bin/sh\necho \"$*\" >> \"$CALLS\"\ncase \"$*\" in *COMMENTS\\ --jq*) " + tc.comments + ";; esac\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "go"), []byte("#!/bin/sh\n"+tc.classifier+"\n"), 0o755))
			cmd := exec.CommandContext(context.Background(), "bash", "-e", "-c", steps[len(steps)-1].Run)
			cmd.Env = []string{
				"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"),
				"CALLS=" + calls, "RUNNER_TEMP=" + dir, "GITHUB_STEP_SUMMARY=" + filepath.Join(dir, "summary"),
				"FILES=FILES", "LABELS=LABELS", "COMMENTS=COMMENTS", "REPO=REPO",
			}

			output, err := cmd.CombinedOutput()

			require.Equal(t, tc.passes, err == nil, string(output))
			raw, err := os.ReadFile(calls)
			require.NoError(t, err)
			log := string(raw)
			if tc.label == "" {
				assert.NotContains(t, log, "LABELS")
			} else {
				assert.Contains(t, log, "--method POST LABELS -f labels[]="+tc.label+" ")
				assert.Contains(t, log, "--method DELETE LABELS/risk:high ")
			}
			if tc.comment == "" {
				assert.NotContains(t, log, "COMMENTS")
			} else {
				assert.Contains(t, log, tc.comment)
			}
		})
	}
}
