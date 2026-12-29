package gate_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type scopedWorkflow struct {
	Permissions map[string]string `yaml:"permissions"`
	Jobs        map[string]struct {
		If          string            `yaml:"if"`
		Permissions map[string]string `yaml:"permissions"`
		Steps       []struct {
			Uses string            `yaml:"uses"`
			Run  string            `yaml:"run"`
			With map[string]string `yaml:"with"`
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
