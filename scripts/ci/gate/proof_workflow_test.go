package gate_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type scopedWorkflow struct {
	Permissions map[string]string `yaml:"permissions"`
	Jobs        map[string]struct {
		If              string            `yaml:"if"`
		ContinueOnError bool              `yaml:"continue-on-error"`
		Permissions     map[string]string `yaml:"permissions"`
		Steps           []struct {
			ID   string            `yaml:"id"`
			Uses string            `yaml:"uses"`
			Run  string            `yaml:"run"`
			With map[string]string `yaml:"with"`

			ContinueOnError bool `yaml:"continue-on-error"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func TestProofWorkflow(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", "proof.yml"))
	require.NoError(t, err)
	var doc scopedWorkflow
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	tests := []struct {
		name  string
		check func(t *testing.T)
	}{
		{name: "Edge: no permission is granted to the whole workflow", check: func(t *testing.T) {
			assert.NotNil(t, doc.Permissions)
			assert.Empty(t, doc.Permissions)
		}},
		{name: "Edge: the job that runs pull request code can only read", check: func(t *testing.T) {
			job := doc.Jobs["prove"]
			assert.Equal(t, map[string]string{"contents": "read"}, job.Permissions)
			require.NotEmpty(t, job.Steps)
			assert.Equal(t, "false", job.Steps[0].With["persist-credentials"])
		}},
		{name: "Edge: the job that can write runs nothing from the pull request", check: func(t *testing.T) {
			job := doc.Jobs["comment"]
			assert.Equal(t, map[string]string{"pull-requests": "write"}, job.Permissions)
			assert.Contains(t, job.If, "head.repo.full_name == github.repository")
			require.Len(t, job.Steps, 1)
			assert.Empty(t, job.Steps[0].Uses)
			assert.NotContains(t, job.Steps[0].Run, "${{")
		}},
		{name: "Edge: no job can report a required check", check: func(t *testing.T) {
			assert.NotContains(t, doc.Jobs, "gate")
			assert.NotContains(t, doc.Jobs, "policy-gate")
		}},
		{name: "Edge: the verdict job runs nothing from the pull request", check: func(t *testing.T) {
			job := doc.Jobs["verdict"]
			assert.Equal(t, map[string]string{"pull-requests": "read"}, job.Permissions)
			require.Len(t, job.Steps, 1)
			assert.Empty(t, job.Steps[0].Uses)
			assert.NotContains(t, job.Steps[0].Run, "${{")
		}},
		{name: "Edge: the verdict travels from the report to the blocking job", check: func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", "proof.yml"))
			require.NoError(t, err)
			for _, wire := range []string{
				`-verdict "$GITHUB_OUTPUT"`,
				"blocked: ${{ steps.report.outputs.blocked }}",
				"BLOCKED: ${{ needs.prove.outputs.blocked }}",
			} {
				assert.Contains(t, string(raw), wire)
			}
			assert.Equal(t, []string{"prove"}, strs(readWorkflow(t, "proof.yml").Jobs["verdict"].Needs))
		}},
		{name: "Edge: neither a failed comment nor a failed report skips the verdict", check: func(t *testing.T) {
			assert.True(t, doc.Jobs["comment"].ContinueOnError)
			var report bool
			for _, step := range doc.Jobs["prove"].Steps {
				if step.ID == "report" {
					assert.Contains(t, step.Run, "./scripts/ci/cmd/proof-report")
					report = step.ContinueOnError
				}
			}
			assert.True(t, report)
		}},
		{name: "Edge: a failed web run cannot fail the job", check: func(t *testing.T) {
			var web bool
			for _, step := range doc.Jobs["prove"].Steps {
				if step.ID == "web" {
					web = step.ContinueOnError
				}
			}
			assert.True(t, web)
		}},
		{name: "Edge: the code gate waits for the proof", check: func(t *testing.T) {
			ci := readWorkflow(t, ciFile)
			assert.Contains(t, strs(ci.Jobs["gate"].Needs), "proof")
		}},
		{name: "Happy path: the report command runs", check: func(t *testing.T) {
			var script string
			for _, step := range doc.Jobs["prove"].Steps {
				script += step.Run
			}
			assert.Contains(t, script, "./scripts/ci/cmd/proof-report")
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func TestProofVerdict(t *testing.T) {
	steps := readWorkflow(t, "proof.yml").Jobs["verdict"].Steps
	require.Len(t, steps, 1)

	tests := []struct {
		name    string
		blocked string
		gh      string
		passes  bool
	}{
		{name: "Edge: no verdict at all blocks", blocked: "", gh: "exit 0"},
		{name: "Edge: an unreadable label list blocks", blocked: "true", gh: "exit 1"},
		{name: "Edge: a label that only looks alike blocks", blocked: "true", gh: "echo no-tests:refactor-later"},
		{name: "Error: an unproven test blocks", blocked: "true", gh: "echo risk:low"},
		{name: "Happy path: proven tests pass", blocked: "false", gh: "exit 1", passes: true},
		{name: "Happy path: the owner's label lifts the block", blocked: "true", gh: "echo no-tests:refactor", passes: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+tc.gh+"\n"), 0o755))
			cmd := exec.CommandContext(context.Background(), "bash", "-e", "-c", steps[0].Run)
			cmd.Env = []string{
				"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"),
				"BLOCKED=" + tc.blocked, "GITHUB_STEP_SUMMARY=" + filepath.Join(dir, "summary"),
			}

			output, err := cmd.CombinedOutput()

			assert.Equal(t, tc.passes, err == nil, string(output))
		})
	}
}
