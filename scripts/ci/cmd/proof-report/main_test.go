package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func commit(t *testing.T, repo string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		target := filepath.Join(repo, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(target), 0o750))
		require.NoError(t, os.WriteFile(target, []byte(content), 0o600))
	}
	for _, args := range [][]string{
		{"add", "--all"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", "commit", "--quiet", "-m", "c"},
	} {
		cmd := exec.CommandContext(context.Background(), "git", args...)
		cmd.Dir = repo
		cmd.Env = cleanEnv()
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, string(output))
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	cmd := exec.CommandContext(context.Background(), "git", "init", "--quiet", "--initial-branch=main")
	cmd.Dir = repo
	cmd.Env = cleanEnv()
	require.NoError(t, cmd.Run())
	commit(t, repo, map[string]string{
		"go.mod":      "module fixture\n\ngo 1.24\n",
		"a/a.go":      "package a\n\nfunc Answer() int { return 1 }\n",
		"b/b.go":      "package b\n",
		"a/x_test.go": "package a\n\nimport \"testing\"\n\nfunc TestMoved(t *testing.T) {}\n",
	})
	cmd = exec.CommandContext(context.Background(), "git", "branch", "base")
	cmd.Dir = repo
	cmd.Env = cleanEnv()
	require.NoError(t, cmd.Run())
	return repo
}

func TestRun(t *testing.T) {
	repo := newRepo(t)
	require.NoError(t, os.Remove(filepath.Join(repo, "a/x_test.go")))
	commit(t, repo, map[string]string{
		"a/a.go":              "package a\n\nfunc Answer() int { return 2 }\n",
		"a/testdata/want.txt": "2",
		"a/a_test.go": `package a

import (
	"os"
	"strconv"
	"testing"
)

func TestMoved(t *testing.T) {}

func TestProved(t *testing.T) {
	want, err := os.ReadFile("testdata/want.txt")
	if err != nil || strconv.Itoa(Answer()) != string(want) {
		t.Fatal("wrong")
	}
}

func TestAlwaysGreen(t *testing.T) {}

func TestRed(t *testing.T) { t.Fatal("no") }
`,
		"b/b.go":      "package b\n\nfunc New() {}\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestNewSymbol(t *testing.T) { New() }\n",
	})
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), repo, "base", "", &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	for _, row := range []string{
		"| `TestProved` | `a` | failed | passed | proved |",
		"| `TestAlwaysGreen` | `a` | passed | passed | does not prove the change |",
		"| `TestRed` | `a` | failed | failed | broken test |",
		"| `TestNewSymbol` | `b` | did not compile | passed | inconclusive |",
	} {
		assert.Contains(t, stdout.String(), row)
	}
	assert.NotContains(t, stdout.String(), "TestMoved")
}

func TestRunWithoutTests(t *testing.T) {
	repo := newRepo(t)
	commit(t, repo, map[string]string{"web/src/app.ts": "export {}\n"})
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), repo, "base", "", &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	assert.Contains(t, stdout.String(), "no new or changed Go test")
	assert.Contains(t, stdout.String(), "web changes")
}

func TestRunUnknownBase(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), newRepo(t), "missing", "", &stdout, &stderr)

	assert.Equal(t, 2, code)
	assert.Contains(t, stderr.String(), "merge-base")
}

func TestRunWritesTheVerdict(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "Error: a test that passes without the change blocks", body: "func TestA(t *testing.T) {}", want: "blocked=true\n"},
		{name: "Happy path: a test that fails without the change", body: "func TestA(t *testing.T) {\n\tif Answer() != 2 {\n\t\tt.Fatal(\"wrong\")\n\t}\n}", want: "blocked=false\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := newRepo(t)
			commit(t, repo, map[string]string{
				"a/a.go":      "package a\n\nfunc Answer() int { return 2 }\n",
				"a/a_test.go": "package a\n\nimport \"testing\"\n\n" + tc.body + "\n",
			})
			verdict := filepath.Join(t.TempDir(), "verdict")
			var stdout, stderr bytes.Buffer

			code := run(context.Background(), repo, "base", verdict, &stdout, &stderr)

			require.Zero(t, code, stderr.String())
			data, err := os.ReadFile(verdict)
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(data))
		})
	}
}

func TestRunRerunsTestsAPanicSkipped(t *testing.T) {
	repo := newRepo(t)
	commit(t, repo, map[string]string{
		"a/a.go":      "package a\n\nfunc Answer() int { return 2 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestPanics(t *testing.T) {\n\tif Answer() != 2 {\n\t\tpanic(\"wrong\")\n\t}\n}\n\nfunc TestUnproven(t *testing.T) {}\n",
	})
	var stdout, stderr bytes.Buffer

	code := run(context.Background(), repo, "base", "", &stdout, &stderr)

	require.Zero(t, code, stderr.String())
	assert.Contains(t, stdout.String(), "| `TestUnproven` | `a` | passed | passed | does not prove the change |")
}
