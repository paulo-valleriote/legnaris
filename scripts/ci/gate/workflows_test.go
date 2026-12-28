package gate_test

import (
	"maps"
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

const (
	ciFile     = "ci.yml"
	policyFile = "pr-policy.yml"

	titleOnlyEdit = "github.event.action == 'edited' && !github.event.changes.base"
)

type workflowStep struct {
	ID   string            `yaml:"id"`
	If   string            `yaml:"if"`
	Run  string            `yaml:"run"`
	Env  map[string]string `yaml:"env"`
	With map[string]string `yaml:"with"`
}

type workflowJob struct {
	Name  string            `yaml:"name"`
	If    string            `yaml:"if"`
	Needs any               `yaml:"needs"`
	Env   map[string]string `yaml:"env"`
	Steps []workflowStep    `yaml:"steps"`
}

type workflow struct {
	On          map[string]any `yaml:"on"`
	Concurrency struct {
		Group            string `yaml:"group"`
		CancelInProgress bool   `yaml:"cancel-in-progress"`
	} `yaml:"concurrency"`
	Jobs map[string]workflowJob `yaml:"jobs"`
}

func readWorkflow(t *testing.T, name string) workflow {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", name))
	require.NoError(t, err)
	var doc workflow
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	return doc
}

func strs(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func eventTypes(w workflow) []string {
	pr, _ := w.On["pull_request"].(map[string]any)
	return strs(pr["types"])
}

func gateStep(t *testing.T, job workflowJob) workflowStep {
	t.Helper()
	for _, step := range job.Steps {
		if strings.Contains(step.Run, "./scripts/ci/cmd/gate-check") {
			return step
		}
	}
	require.FailNow(t, "the aggregate job does not run gate-check")
	return workflowStep{}
}

func assertAggregates(t *testing.T, w workflow, aggregate string) {
	t.Helper()
	job, ok := w.Jobs[aggregate]
	require.True(t, ok, "missing job %s", aggregate)
	others := slices.DeleteFunc(slices.Collect(maps.Keys(w.Jobs)), func(id string) bool { return id == aggregate })
	assert.ElementsMatch(t, others, strs(job.Needs))
	assert.Equal(t, "always()", job.If)
	assert.Equal(t, "${{ toJSON(needs) }}", gateStep(t, job).Env["NEEDS"])
}

func TestCodeGate(t *testing.T) {
	ci := readWorkflow(t, ciFile)
	filterIf := regexp.MustCompile(`^needs\.changes\.outputs\.(\w+) == 'true'$`)

	tests := []struct {
		name  string
		check func(t *testing.T)
	}{
		{name: "Edge: no label event or manual run can report the gate", check: func(t *testing.T) {
			assert.Equal(t, []string{"pull_request"}, slices.Collect(maps.Keys(ci.On)))
			assert.ElementsMatch(t, []string{"opened", "edited", "synchronize", "reopened"}, eventTypes(ci))
		}},
		{name: "Edge: a title or body edit does not report a check named gate", check: func(t *testing.T) {
			assert.Equal(t, "${{ ("+titleOnlyEdit+") && 'gate (title or body edit)' || 'gate' }}", ci.Jobs["gate"].Name)
		}},
		{name: "Edge: a title or body edit cannot cancel a running suite", check: func(t *testing.T) {
			assert.Equal(t, "ci-${{ github.ref }}-${{ "+titleOnlyEdit+" && github.run_id || 'code' }}", ci.Concurrency.Group)
			assert.True(t, ci.Concurrency.CancelInProgress)
		}},
		{name: "Edge: retargeting the base runs the path filter again", check: func(t *testing.T) {
			assert.Equal(t, "github.event.action != 'edited' || github.event.changes.base", ci.Jobs["changes"].If)
		}},
		{name: "Edge: the gate is only silenced for a title or body edit", check: func(t *testing.T) {
			job := ci.Jobs["gate"]
			assert.Equal(t, "${{ "+titleOnlyEdit+" }}", job.Env["TITLE_ONLY"])
			assert.Equal(t, "env.TITLE_ONLY != 'true'", gateStep(t, job).If)
		}},
		{name: "Edge: every suite depends on its path filter alone", check: func(t *testing.T) {
			for id, job := range ci.Jobs {
				if id == "changes" || id == "gate" {
					continue
				}
				assert.Regexpf(t, filterIf, job.If, "job %s", id)
				assert.Equalf(t, []string{"changes"}, strs(job.Needs), "job %s", id)
			}
		}},
		{name: "Edge: a suite is skippable only when its own filter is false", check: func(t *testing.T) {
			wanted := map[string][]string{}
			for id, job := range ci.Jobs {
				if match := filterIf.FindStringSubmatch(job.If); match != nil {
					wanted[match[1]] = append(wanted[match[1]], id)
				}
			}
			require.NotEmpty(t, wanted)
			expression := gateStep(t, ci.Jobs["gate"]).Env["SKIPPABLE"]
			clause := regexp.MustCompile(`needs\.changes\.outputs\.(\w+) == 'false' && '([^']*)'`)
			got := map[string][]string{}
			for _, match := range clause.FindAllStringSubmatch(expression, -1) {
				got[match[1]] = strings.Fields(match[2])
			}
			assert.ElementsMatch(t, slices.Collect(maps.Keys(wanted)), slices.Collect(maps.Keys(got)))
			for filter, ids := range wanted {
				assert.ElementsMatchf(t, ids, got[filter], "filter %s", filter)
			}
		}},
		{name: "Edge: a change to either workflow runs these tests", check: func(t *testing.T) {
			var filters string
			for _, step := range ci.Jobs["changes"].Steps {
				if step.ID == "filter" {
					filters = step.With["filters"]
				}
			}
			var parsed map[string][]string
			require.NoError(t, yaml.Unmarshal([]byte(filters), &parsed))
			assert.Contains(t, parsed["go"], ".github/workflows/"+ciFile)
			assert.Contains(t, parsed["go"], ".github/workflows/"+policyFile)
		}},
		{name: "Happy path: the gate aggregates every job of the workflow", check: func(t *testing.T) {
			assertAggregates(t, ci, "gate")
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func TestPolicyGate(t *testing.T) {
	policy := readWorkflow(t, policyFile)
	ci := readWorkflow(t, ciFile)

	tests := []struct {
		name  string
		check func(t *testing.T)
	}{
		{name: "Edge: titles, labels and base changes are all rechecked", check: func(t *testing.T) {
			assert.ElementsMatch(t, []string{"opened", "edited", "synchronize", "reopened", "labeled", "unlabeled"}, eventTypes(policy))
			for id, job := range policy.Jobs {
				assert.NotContainsf(t, job.If, "github.event.action", "job %s", id)
			}
		}},
		{name: "Edge: only dependabot may skip, and only the jobs that exclude it", check: func(t *testing.T) {
			var excluded []string
			for id, job := range policy.Jobs {
				if strings.Contains(job.If, "github.event.pull_request.user.login != 'dependabot[bot]'") {
					excluded = append(excluded, id)
				}
			}
			slices.Sort(excluded)
			require.NotEmpty(t, excluded)
			assert.Equal(t,
				"${{ github.event.pull_request.user.login == 'dependabot[bot]' && '"+strings.Join([]string{"context-docs", "pr-title"}, " ")+"' || '' }}",
				gateStep(t, policy.Jobs["policy-gate"]).Env["SKIPPABLE"])
			assert.Equal(t, []string{"context-docs", "pr-title"}, excluded)
		}},
		{name: "Edge: the two workflows never share a check name or a concurrency group", check: func(t *testing.T) {
			for id := range policy.Jobs {
				assert.NotContainsf(t, slices.Collect(maps.Keys(ci.Jobs)), id, "job %s", id)
			}
			assert.Equal(t, "pr-policy-${{ github.ref }}", policy.Concurrency.Group)
		}},
		{name: "Happy path: the policy gate aggregates every job of the workflow", check: func(t *testing.T) {
			assertAggregates(t, policy, "policy-gate")
			assert.Equal(t, "policy-gate", policy.Jobs["policy-gate"].Name)
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}
