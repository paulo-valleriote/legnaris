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
)

type workflowStep struct {
	ID              string            `yaml:"id"`
	If              string            `yaml:"if"`
	Uses            string            `yaml:"uses"`
	Run             string            `yaml:"run"`
	Env             map[string]string `yaml:"env"`
	With            map[string]string `yaml:"with"`
	ContinueOnError any               `yaml:"continue-on-error"`
}

type workflowJob struct {
	Name    string            `yaml:"name"`
	If      string            `yaml:"if"`
	Needs   any               `yaml:"needs"`
	Env     map[string]string `yaml:"env"`
	Outputs map[string]string `yaml:"outputs"`
	Steps   []workflowStep    `yaml:"steps"`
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
	filterIf := regexp.MustCompile(`^needs\.changes\.outputs\.\w+ == 'true'( \|\| needs\.changes\.outputs\.\w+ == 'true')*$`)
	filterName := regexp.MustCompile(`needs\.changes\.outputs\.(\w+) ==`)
	filtersOf := func(expression string) string {
		var names []string
		for _, match := range filterName.FindAllStringSubmatch(expression, -1) {
			names = append(names, match[1])
		}
		return strings.Join(names, " ")
	}

	tests := []struct {
		name  string
		check func(t *testing.T)
	}{
		{name: "Edge: only events that change the code can start a run", check: func(t *testing.T) {
			assert.Equal(t, []string{"pull_request"}, slices.Collect(maps.Keys(ci.On)))
			assert.ElementsMatch(t, []string{"opened", "synchronize", "reopened"}, eventTypes(ci))
		}},
		{name: "Edge: a newer run of the pull request replaces the older one", check: func(t *testing.T) {
			assert.Equal(t, "ci-${{ github.ref }}", ci.Concurrency.Group)
			assert.True(t, ci.Concurrency.CancelInProgress)
		}},
		{name: "Edge: the path filter and the gate run for every event", check: func(t *testing.T) {
			assert.Empty(t, ci.Jobs["changes"].If)
			for _, step := range ci.Jobs["gate"].Steps {
				assert.Emptyf(t, step.If, "step %s%s", step.ID, step.Run)
			}
		}},
		{name: "Edge: whole-tree checks run inside the gate", check: func(t *testing.T) {
			var runs []string
			for _, step := range ci.Jobs["gate"].Steps {
				runs = append(runs, step.Run)
			}
			script := strings.Join(runs, "\n")
			for _, command := range []string{
				"go run ./backend/cmd/markdown-check",
				"go test ./backend/internal/contextdocs ./scripts/ci/mongouri",
				"make english",
				"gitleaks\" dir",
			} {
				assert.Contains(t, script, command)
			}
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
		{name: "Edge: the proof runs for Go and for web changes", check: func(t *testing.T) {
			assert.Equal(t, "needs.changes.outputs.go == 'true' || needs.changes.outputs.web == 'true'", ci.Jobs["proof"].If)
		}},
		{name: "Edge: a suite is skippable only when every filter it runs for is false", check: func(t *testing.T) {
			wanted := map[string][]string{}
			for id, job := range ci.Jobs {
				if filterIf.MatchString(job.If) {
					wanted[filtersOf(job.If)] = append(wanted[filtersOf(job.If)], id)
				}
			}
			require.NotEmpty(t, wanted)
			expression := gateStep(t, ci.Jobs["gate"]).Env["SKIPPABLE"]
			clause := regexp.MustCompile(`\$\{\{ ((?:needs\.changes\.outputs\.\w+ == 'false' && )+)'([^']*)' \|\| '' \}\}`)
			got := map[string][]string{}
			for _, match := range clause.FindAllStringSubmatch(expression, -1) {
				got[filtersOf(match[1])] = strings.Fields(match[2])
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

func TestRequiredCheckNames(t *testing.T) {
	baseName := regexp.MustCompile(`^\$\{\{ github\.base_ref == 'main' && '([^']+)' \|\| '([^']+)' \}\}$`)
	workflows := map[string]workflow{"gate": readWorkflow(t, ciFile), "policy-gate": readWorkflow(t, policyFile)}

	names := func(t *testing.T, required string) (string, string) {
		t.Helper()
		match := baseName.FindStringSubmatch(workflows[required].Jobs[required].Name)
		require.Lenf(t, match, 3, "job %s must be named after the base branch", required)
		return match[1], match[2]
	}

	tests := []struct {
		name  string
		check func(t *testing.T, required string)
	}{
		{name: "Edge: a pull request into another base cannot report the required name", check: func(t *testing.T, required string) {
			_, other := names(t, required)
			assert.NotContains(t, slices.Collect(maps.Keys(workflows)), other)
		}},
		{name: "Edge: no other job can report the required name", check: func(t *testing.T, required string) {
			for _, w := range workflows {
				for id, job := range w.Jobs {
					if id != required {
						assert.NotEqual(t, required, id)
						assert.NotEqual(t, required, job.Name)
					}
				}
			}
		}},
		{name: "Happy path: a pull request into main reports the required name", check: func(t *testing.T, required string) {
			main, _ := names(t, required)
			assert.Equal(t, required, main)
		}},
	}

	for _, tc := range tests {
		for required := range workflows {
			t.Run(tc.name+" ("+required+")", func(t *testing.T) { tc.check(t, required) })
		}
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
				"${{ github.event.pull_request.user.login == 'dependabot[bot]' && '"+strings.Join([]string{"context-docs", "pr-title", "review-covers-head"}, " ")+"' || '' }}",
				gateStep(t, policy.Jobs["policy-gate"]).Env["SKIPPABLE"])
			assert.Equal(t, []string{"context-docs", "pr-title", "review-covers-head"}, excluded)
		}},
		{name: "Edge: the review check reads the body and the head of the pull request", check: func(t *testing.T) {
			step := policy.Jobs["review-covers-head"].Steps[2]
			assert.Contains(t, step.Run, "go run ./scripts/ci/cmd/review-check")
			assert.Equal(t, map[string]string{"BASE_REF": "${{ github.base_ref }}", "HEAD_SHA": "${{ github.event.pull_request.head.sha }}", "PR_BODY": "${{ github.event.pull_request.body }}"}, step.Env)
		}},
		{name: "Edge: the two workflows never share a check name or a concurrency group", check: func(t *testing.T) {
			for id := range policy.Jobs {
				assert.NotContainsf(t, slices.Collect(maps.Keys(ci.Jobs)), id, "job %s", id)
			}
			assert.Equal(t, "pr-policy-${{ github.ref }}", policy.Concurrency.Group)
		}},
		{name: "Happy path: the policy gate aggregates every job of the workflow", check: func(t *testing.T) {
			assertAggregates(t, policy, "policy-gate")
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func TestSuiteReuse(t *testing.T) {
	const miss = "steps.passed.outputs.cache-hit != 'true'"
	ci := readWorkflow(t, ciFile)
	suites := map[string]string{"go-race": "go", "go-test-nodb": "go", "web-quality": "web", "web-e2e": "web"}
	alwaysRuns := map[string][]string{"web-quality": {"actions/setup-go@", "./backend/cmd/nocomments"}}

	tests := []struct {
		name  string
		check func(t *testing.T, id, area string, steps []workflowStep)
	}{
		{name: "Edge: the key is the hash of the area that decides whether the suite runs", check: func(t *testing.T, id, area string, steps []workflowStep) {
			assert.Equal(t, "needs.changes.outputs."+area+" == 'true'", ci.Jobs[id].If)
			assert.Equal(t, "passed", steps[1].ID)
			assert.True(t, strings.HasPrefix(steps[1].Uses, "actions/cache@"))
			assert.Equal(t, map[string]string{
				"path": ".ci-passed",
				"key":  "passed-" + id + "-${{ needs.changes.outputs." + area + "-inputs }}",
			}, steps[1].With)
			assert.Equal(t, "${{ steps.inputs.outputs."+area+" }}", ci.Jobs["changes"].Outputs[area+"-inputs"])
		}},
		{name: "Edge: the pass is recorded last, after every other step succeeded", check: func(t *testing.T, _, _ string, steps []workflowStep) {
			last := steps[len(steps)-1]
			assert.Equal(t, "touch .ci-passed", last.Run)
			assert.Equal(t, miss, last.If)
			for _, step := range steps {
				assert.Nilf(t, step.ContinueOnError, "step %s%s", step.Uses, step.Run)
			}
		}},
		{name: "Edge: only the listed steps run again on a reused pass", check: func(t *testing.T, id, _ string, steps []workflowStep) {
			for _, step := range steps[2:] {
				action := step.Uses + step.Run
				always := slices.ContainsFunc(alwaysRuns[id], func(part string) bool { return strings.Contains(action, part) })
				if always {
					assert.Emptyf(t, step.If, "step %s", action)
					continue
				}
				assert.Truef(t, step.If == miss || step.If == "always() && "+miss, "step %s runs on a reused pass", action)
			}
		}},
	}

	t.Run("Edge: the hash covers the whole tracked index", func(t *testing.T) {
		var runs []string
		for _, step := range ci.Jobs["changes"].Steps {
			if step.ID == "inputs" {
				runs = append(runs, step.Run)
			}
		}
		assert.Equal(t, []string{`git ls-files -s -z | go run ./scripts/ci/cmd/input-hash >> "$GITHUB_OUTPUT"`}, runs)
	})

	for _, tc := range tests {
		for id, area := range suites {
			t.Run(tc.name+" ("+id+")", func(t *testing.T) {
				steps := ci.Jobs[id].Steps
				require.Greater(t, len(steps), 3)
				tc.check(t, id, area, steps)
			})
		}
	}
}
