package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type repo struct {
	t   *testing.T
	dir string
}

func (r repo) git(args ...string) string {
	r.t.Helper()
	identity := []string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}
	out, err := git(context.Background(), r.dir, append(identity, args...)...)
	require.NoError(r.t, err)
	return strings.TrimSpace(out)
}

func (r repo) commit(name, content string) {
	r.t.Helper()
	require.NoError(r.t, os.MkdirAll(filepath.Dir(filepath.Join(r.dir, name)), 0o755))
	require.NoError(r.t, os.WriteFile(filepath.Join(r.dir, name), []byte(content), 0o644))
	r.git("add", "-A")
	r.git("commit", "-m", name)
}

func (r repo) advanceMain(name, content string) {
	r.t.Helper()
	r.git("checkout", "main")
	r.commit(name, content)
	r.git("update-ref", "refs/remotes/origin/main", "main")
	r.git("checkout", "feature")
}

func TestRun(t *testing.T) {
	const section = "## Review\r\n\r\n- **Reviewed commit:** `SHA`\r\n\r\n## Risk\r\n"
	later := func(names ...string) func(repo) {
		return func(r repo) {
			for _, name := range names {
				r.commit(name, "later")
			}
		}
	}
	tests := []struct {
		name     string
		body     string
		after    func(repo)
		wantCode int
		want     string
	}{
		{name: "Happy path: the reviewed commit is the head"},
		{name: "Happy path: a later commit that changes only documents passes", after: later("README.md", "PRODUCT.md", "GLOSSARY.md", "DESIGN.md", "context.md", "deploy/README.md", "docs/development.md", "context/sheets/records.md")},
		{name: "Edge: a branch updated from main with no change of its own passes", after: func(r repo) {
			r.advanceMain("other.go", "main")
			r.git("merge", "--no-edit", "main")
		}},
		{name: "Error: a later code commit fails", after: later("code.go"), wantCode: 1, want: "code.go"},
		{name: "Error: a later test commit fails", after: later("code_test.go"), wantCode: 1, want: "code_test.go"},
		{name: "Error: agent instructions are not documents", after: later("docs/AGENTS.md"), wantCode: 1, want: "docs/AGENTS.md"},
		{name: "Error: Markdown that ships in the product is not a document", after: later("web/src/legal/terms.md"), wantCode: 1, want: "terms.md"},
		{name: "Error: code renamed to a document still counts", after: func(r repo) {
			r.git("mv", "code.go", "context.md")
			r.git("commit", "-m", "rename")
		}, wantCode: 1, want: "code.go"},
		{name: "Error: a conflict resolved in a merge fails", after: func(r repo) {
			r.advanceMain("code.go", "main")
			r.git("merge", "--no-commit", "-s", "ours", "main")
			r.git("commit", "--no-edit")
		}, wantCode: 1, want: "code.go"},
		{name: "Error: an edit slipped into a clean merge fails", after: func(r repo) {
			r.advanceMain("other.go", "main")
			r.git("merge", "--no-commit", "main")
			r.commit("slipped.go", "merge")
		}, wantCode: 1, want: "slipped.go"},
		{name: "Error: a merge of three parents fails", after: func(r repo) {
			r.advanceMain("other.go", "main")
			r.git("update-ref", "HEAD", r.git("commit-tree", "HEAD^{tree}", "-p", "HEAD", "-p", "HEAD~1", "-p", "main", "-m", "octopus"))
		}, wantCode: 1, want: "more than two parents"},
		{name: "Error: a body without a Review section fails", body: "## Why\n", wantCode: 1, want: "no \"## Review\" section"},
		{name: "Error: a commented example is not a reviewed commit", body: "## Review\n<!-- **Reviewed commit:** SHA -->\n", wantCode: 1, want: "needs"},
		{name: "Edge: a commit named outside the Review section does not count", body: "**Reviewed commit:** SHA\n## Review\n", wantCode: 1, want: "needs"},
		{name: "Error: an unknown commit fails", body: "## Review\n**Reviewed commit:** 0123456789abcdef\n", wantCode: 1, want: "is unknown"},
		{name: "Error: a commit of another branch fails", after: func(r repo) {
			r.git("checkout", "-B", "feature", "main")
			r.commit("rewritten.go", "again")
		}, wantCode: 1, want: "is not part of this branch"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := repo{t: t, dir: t.TempDir()}
			r.git("init", "-b", "main")
			r.commit("base.go", "base")
			r.git("update-ref", "refs/remotes/origin/main", "main")
			r.git("checkout", "-b", "feature")
			r.commit("code.go", "reviewed")
			reviewed := r.git("rev-parse", "HEAD")
			if tc.after != nil {
				tc.after(r)
			}
			if tc.body == "" {
				tc.body = section
			}
			env := map[string]string{"PR_BODY": strings.ReplaceAll(tc.body, "SHA", reviewed[:10]), "BASE_REF": "main", "HEAD_SHA": r.git("rev-parse", "HEAD")}
			var stdout, stderr bytes.Buffer
			code := run(context.Background(), r.dir, func(key string) string { return env[key] }, &stdout, &stderr)
			require.Equal(t, tc.wantCode, code, stderr.String())
			assert.Contains(t, stderr.String(), tc.want)
		})
	}
}
