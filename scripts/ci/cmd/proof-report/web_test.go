package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"legnaris/scripts/ci/proof"
)

const spec = "import { describe, expect, it } from 'vitest';\nimport { answer } from '../answer';\n"

func webRepo(t *testing.T, base map[string]string) string {
	t.Helper()
	repo := newRepo(t)
	base[".gitignore"] = "node_modules\n"
	base["web/package.json"] = `{"type":"module"}`
	base["web/src/answer.ts"] = "export const answer = 1;\n"
	commit(t, repo, base)
	cmd := exec.CommandContext(context.Background(), "git", "branch", "--force", "base")
	cmd.Dir = repo
	cmd.Env = cleanEnv()
	require.NoError(t, cmd.Run())
	return repo
}

func TestRunWebWithVitest(t *testing.T) {
	modules, err := filepath.Abs("../../../../web/node_modules")
	require.NoError(t, err)
	if _, err := os.Stat(filepath.Join(modules, ".bin", "vitest")); err != nil {
		t.Skip("web/node_modules is missing: run npm ci in web/")
	}
	kept := "it('kept', () => {});\n"
	tables := func(rows string) string {
		return spec + "const rows = [" + rows + "];\nit.each(rows)('each %s', (n) => expect(n).toBeLessThanOrEqual(answer));\n" +
			"for (const n of [" + rows + "]) {\n  it(`loop ${n}`, () => expect(n).toBeLessThanOrEqual(answer));\n}\n" +
			"describe('one', () => {\n  const inner = [" + rows + "];\n  const same = inner.map((n) => n);\n  it.each(same)('scoped %s', (n) => expect(n).toBeLessThanOrEqual(answer));\n});\n" +
			"describe('two', () => {\n  const same = [1];\n  it.each(same)('untouched %s', (n) => expect(n).toBe(1));\n});\n" +
			"it('split', () => {});\nit('copied', () => {});\n"
	}
	repo := webRepo(t, map[string]string{
		"web/src/test/old.test.ts":   spec + kept,
		"web/src/test/gone.test.ts":  spec + "it('gone', () => {});\n",
		"web/src/test/table.test.ts": tables("1"),
		"web/src/test/reads.test.ts": spec,
	})
	require.NoError(t, os.Remove(filepath.Join(repo, "web/src/test/old.test.ts")))
	require.NoError(t, os.Remove(filepath.Join(repo, "web/src/test/gone.test.ts")))
	commit(t, repo, map[string]string{
		"web/src/answer.ts":             "export const answer = 2;\n",
		"web/src/added.ts":              "export const added = true;\n",
		"web/src/test/table.test.ts":    strings.Replace(tables("1, 2"), "it('split', () => {});\n", "", 1),
		"web/src/test/split.test.ts":    spec + "it('split', () => {});\nit('copied', () => {});\n",
		"web/src/api/fixtures/two.json": "2",
		"web/src/test/reads.test.ts":    spec + "import two from '../api/fixtures/two.json';\nit('fixture', () => expect(two).toBe(2));\n",
		"web/src/test/renamed.test.ts": spec + kept + `describe('answer', () => {
  it('proved', () => expect(answer).toBe(2));
  it('green', () => {});
  it('red', () => expect(answer).toBe(3));
  it.skip('skipped', () => {});
  it.each([
    [1],
    [2],
  ])('row %s', (n) => expect(n <= answer).toBe(true));
});
`,
		"web/src/test/new.test.ts": "import { expect, it } from 'vitest';\nimport { added } from '../added';\nit('loads', () => expect(added).toBe(true));\n",
	})
	require.NoError(t, os.Symlink(modules, filepath.Join(repo, "web", "node_modules")))
	var stdout, stderr bytes.Buffer

	code := runWeb(context.Background(), repo, "base", nodeTools(filepath.Join(repo, "web")), &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	for _, row := range []string{
		"| `answer > proved` | `web/src/test/renamed.test.ts` | failed | passed | proved |",
		"| `answer > green` | `web/src/test/renamed.test.ts` | passed | passed | does not prove the change |",
		"| `answer > red` | `web/src/test/renamed.test.ts` | failed | failed | broken test |",
		"| `answer > skipped` | `web/src/test/renamed.test.ts` | skipped | skipped | not verified |",
		"| `answer > row %s` | `web/src/test/renamed.test.ts` | failed | passed | proved |",
		"| `each %s` | `web/src/test/table.test.ts` | failed | passed | proved |",
		"| `'loop ${n}'` | `web/src/test/table.test.ts` | failed | passed | proved |",
		"| `one > scoped %s` | `web/src/test/table.test.ts` | failed | passed | proved |",
		"| `copied` | `web/src/test/split.test.ts` | passed | passed | does not prove the change |",
		"| `fixture` | `web/src/test/reads.test.ts` | passed | passed | does not prove the change |",
		"| `loads` | `web/src/test/new.test.ts` | did not load | passed | inconclusive |",
	} {
		assert.Contains(t, stdout.String(), row)
	}
	assert.NotContains(t, stdout.String(), "kept")
	assert.NotContains(t, stdout.String(), "gone")
	assert.NotContains(t, stdout.String(), "| `split` |")
	assert.NotContains(t, stdout.String(), "untouched")
}

func TestRunWebIsReportOnly(t *testing.T) {
	declared := proof.WebTest{Name: "a", ID: "new", Start: 1, End: 1}
	passed := map[string]proof.WebFile{"src/test/a.test.ts": {Loaded: true, Cases: []proof.WebCase{{Line: 1, Status: "passed"}}}}
	list := func(_ context.Context, tree string, _ []string) (map[string][]proof.WebTest, error) {
		if filepath.Base(tree) == "base" {
			return nil, nil
		}
		return map[string][]proof.WebTest{"src/test/a.test.ts": {declared}}, nil
	}
	tests := []struct {
		name  string
		tools webTools
		code  int
		want  []string
	}{
		{
			name: "Edge: a test that passes on both sides is only reported",
			tools: webTools{list: list, run: func(context.Context, string, []string) (map[string]proof.WebFile, error) {
				return passed, nil
			}},
			want: []string{"never block", "does not prove the change", "web/package-lock.json changed"},
		},
		{
			name: "Error: a run that fails or times out is not verified",
			tools: webTools{list: list, run: func(context.Context, string, []string) (map[string]proof.WebFile, error) {
				return nil, context.DeadlineExceeded
			}},
			want: []string{"did not run | did not run | not verified", "no report on the base", "no report on the branch"},
		},
		{
			name: "Error: tests that cannot be listed leave no section",
			tools: webTools{list: func(context.Context, string, []string) (map[string][]proof.WebTest, error) {
				return nil, errors.New("no typescript")
			}},
			code: 2,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := webRepo(t, map[string]string{})
			commit(t, repo, map[string]string{"web/src/test/a.test.ts": "x\n", "web/package-lock.json": "{}\n"})
			var stdout, stderr bytes.Buffer

			code := runWeb(context.Background(), repo, "base", tc.tools, &stdout, &stderr)

			require.Equal(t, tc.code, code, stderr.String())
			for _, fragment := range tc.want {
				assert.Contains(t, stdout.String(), fragment)
			}
			if tc.code != 0 {
				assert.Empty(t, stdout.String())
			}
		})
	}
}

func TestRunAsksForTheWebRunOnlyWithAWebTest(t *testing.T) {
	repo := webRepo(t, map[string]string{})
	commit(t, repo, map[string]string{"web/src/test/a.test.ts": "x\n"})
	verdict := filepath.Join(t.TempDir(), "verdict")
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), repo, "base", verdict, &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	data, err := os.ReadFile(verdict)
	require.NoError(t, err)
	assert.Equal(t, "blocked=false\nweb=true\n", string(data))
	assert.NotContains(t, stdout.String(), "web changes")
}

type workflowStep struct {
	ID       string            `yaml:"id"`
	If       string            `yaml:"if"`
	Continue bool              `yaml:"continue-on-error"`
	Run      string            `yaml:"run"`
	Env      map[string]string `yaml:"env"`
	With     map[string]string `yaml:"with"`
}

type workflowJobs struct {
	Jobs map[string]struct {
		Outputs map[string]string `yaml:"outputs"`
		Steps   []workflowStep    `yaml:"steps"`
	} `yaml:"jobs"`
}

func proofWorkflow(t *testing.T) workflowJobs {
	t.Helper()
	var workflow workflowJobs
	source, err := os.ReadFile("../../../../.github/workflows/proof.yml")
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(source, &workflow))
	return workflow
}

func proveSteps(t *testing.T) []workflowStep {
	t.Helper()
	return proofWorkflow(t).Jobs["prove"].Steps
}

func stepByID(t *testing.T, id string) workflowStep {
	t.Helper()
	steps := proveSteps(t)
	at := slices.IndexFunc(steps, func(s workflowStep) bool { return s.ID == id })
	require.GreaterOrEqual(t, at, 0, id)
	return steps[at]
}

func runStep(t *testing.T, dir, script string, env ...string) string {
	t.Helper()
	output := filepath.Join(t.TempDir(), "output")
	require.NoError(t, os.WriteFile(output, nil, 0o600))
	cmd := exec.CommandContext(context.Background(), "bash", "-e", "-c", script)
	cmd.Dir = dir
	cmd.Env = append(cleanEnv(), append(env, "GITHUB_OUTPUT="+output)...)
	combined, err := cmd.CombinedOutput()
	require.NoError(t, err, string(combined))
	written, err := os.ReadFile(output)
	require.NoError(t, err)
	return string(written)
}

func TestRunInstallsNothingForADeletedWebTest(t *testing.T) {
	repo := webRepo(t, map[string]string{"web/src/test/a.test.ts": "x\n"})
	require.NoError(t, os.Remove(filepath.Join(repo, "web/src/test/a.test.ts")))
	commit(t, repo, map[string]string{})
	verdict := filepath.Join(t.TempDir(), "verdict")
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), repo, "base", verdict, &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	data, err := os.ReadFile(verdict)
	require.NoError(t, err)
	assert.Equal(t, "blocked=false\n", string(data))
	assert.Contains(t, stdout.String(), "web changes: no new or changed web test.")
}

func TestWorkflowKeepsTheWebReportOnly(t *testing.T) {
	reported := false
	for _, s := range proveSteps(t) {
		if reported && s.ID != "body" {
			assert.True(t, s.Continue, "a web step may not fail the job")
			assert.NotContains(t, s.Run, "-verdict")
			assert.NotEmpty(t, s.If, "nothing is installed or run unconditionally")
		}
		reported = reported || s.ID == "report"
	}
	require.True(t, reported)
	web := stepByID(t, "web")
	assert.Contains(t, web.Run, `./scripts/ci/cmd/proof-report -web -base "origin/$BASE_REF" > "$RUNNER_TEMP/web.md"`)
	assert.Equal(t, "steps.install.outcome == 'success' && steps.report.outputs.web == 'true'", web.If)
	assert.Equal(t, "${{ steps.body.outputs.body }}", proofWorkflow(t).Jobs["prove"].Outputs["report"])
	assert.Equal(t, map[string]string{
		"WEB":      "${{ steps.report.outputs.web }}",
		"SELFTEST": "${{ steps.selftest.outputs.needed }}",
		"VITEST":   "${{ steps.vitest.outcome }}",
	}, stepByID(t, "body").Env)
	needed := "steps.report.outputs.web == 'true' || steps.selftest.outputs.needed == 'true'"
	assert.Equal(t, needed, stepByID(t, "node").If)
	assert.Equal(t, "false", stepByID(t, "node").With["package-manager-cache"])
	assert.Equal(t, "steps.node.outcome == 'success'", stepByID(t, "install").If)
	assert.Equal(t, "npm ci", stepByID(t, "install").Run)
	vitest := stepByID(t, "vitest")
	assert.Equal(t, "steps.install.outcome == 'success' && steps.selftest.outputs.needed == 'true'", vitest.If)
	assert.Contains(t, vitest.Run, "-run '^TestRunWebWithVitest$' ./scripts/ci/cmd/proof-report")
	assert.Contains(t, vitest.Run, "grep -q -e '--- PASS: TestRunWebWithVitest'")
}

func TestWorkflowPublishesTheReport(t *testing.T) {
	tests := []struct {
		name   string
		env    []string
		web    string
		want   []string
		absent []string
	}{
		{name: "Happy path: no web change", want: []string{"## Test proof"}, absent: []string{"self-test", "web tests did not run"}},
		{name: "Happy path: the web report reaches the comment", env: []string{"WEB=true"}, web: "web verdicts\n", want: []string{"## Test proof", "web verdicts"}, absent: []string{"did not run"}},
		{name: "Error: the web run left no report", env: []string{"WEB=true"}, want: []string{"## Test proof", "the web tests did not run"}},
		{name: "Happy path: the self-test passed", env: []string{"SELFTEST=true", "VITEST=success"}, want: []string{"Vitest: passed"}},
		{name: "Error: the self-test failed", env: []string{"SELFTEST=true", "VITEST=failure"}, want: []string{"failed or did not run"}},
		{name: "Error: the install left the self-test skipped", env: []string{"SELFTEST=true", "VITEST=skipped"}, want: []string{"failed or did not run"}},
	}
	publish := stepByID(t, "body").Run
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			temp := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(temp, "proof.md"), []byte("## Test proof\n"), 0o600))
			if tc.web != "" {
				require.NoError(t, os.WriteFile(filepath.Join(temp, "web.md"), []byte(tc.web), 0o600))
			}
			env := append([]string{"WEB=", "SELFTEST=", "VITEST=", "RUNNER_TEMP=" + temp, "GITHUB_STEP_SUMMARY=" + filepath.Join(temp, "summary")}, tc.env...)

			body := runStep(t, temp, publish, env...)

			for _, fragment := range tc.want {
				assert.Contains(t, body, fragment)
			}
			for _, fragment := range tc.absent {
				assert.NotContains(t, body, fragment)
			}
		})
	}
}

func TestWorkflowSelfTestsOnlyAChangedWebProof(t *testing.T) {
	tests := []struct {
		name string
		file string
		want string
	}{
		{name: "Happy path: the command changed", file: "scripts/ci/cmd/proof-report/x.cjs", want: "needed=true\n"},
		{name: "Happy path: the package changed", file: "scripts/ci/proof/x.go", want: "needed=true\n"},
		{name: "Edge: another change installs nothing", file: "scripts/ci/gate/x.go"},
	}
	script := stepByID(t, "selftest").Run
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newRepo(t)
			cmd := exec.CommandContext(context.Background(), "git", "update-ref", "refs/remotes/origin/main", "HEAD")
			cmd.Dir = repo
			cmd.Env = cleanEnv()
			require.NoError(t, cmd.Run())
			commit(t, repo, map[string]string{tc.file: "x\n"})

			assert.Equal(t, tc.want, runStep(t, repo, script, "BASE_REF=main"))
		})
	}
}
