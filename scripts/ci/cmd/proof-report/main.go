package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"legnaris/scripts/ci/proof"
)

func main() {
	base := flag.String("base", "origin/main", "ref the branch is compared with")
	verdict := flag.String("verdict", "", "file that receives blocked=true or blocked=false")
	web := flag.Bool("web", false, "report the web tests; never writes a verdict")
	flag.Parse()
	if *web {
		os.Exit(runWeb(context.Background(), ".", *base, nodeTools("web"), os.Stdout, os.Stderr))
	}
	os.Exit(run(context.Background(), ".", *base, *verdict, os.Stdout, os.Stderr))
}

func run(ctx context.Context, repo, base, verdict string, stdout, stderr io.Writer) int {
	results, notes, web, err := build(ctx, repo, base)
	if err == nil && verdict != "" {
		err = writeVerdict(verdict, proof.Blocks(results), web)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "proof-report:", err)
		return 2
	}
	_, _ = io.WriteString(stdout, proof.Markdown(results, notes))
	return 0
}

func writeVerdict(file string, blocked, web bool) error {
	out, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "blocked=%t\n", blocked)
	if err == nil && web {
		_, err = io.WriteString(out, "web=true\n")
	}
	return errors.Join(err, out.Close())
}

type change struct {
	deleted bool
	path    string
}

type trees struct {
	root, work, base, head string
	changes                []change
}

func (t trees) remove() { _ = os.RemoveAll(t.work) }

func prepare(ctx context.Context, repo, base string) (trees, error) {
	var t trees
	var err error
	if t.root, err = filepath.Abs(repo); err != nil {
		return t, err
	}
	mergeBase, err := git(ctx, t.root, "merge-base", base, "HEAD")
	if err != nil {
		return t, err
	}
	commit := strings.TrimSpace(string(mergeBase))
	if t.changes, err = diff(ctx, t.root, commit); err != nil {
		return t, err
	}
	if t.work, err = os.MkdirTemp("", "proof-"); err != nil {
		return t, err
	}
	t.base, t.head = filepath.Join(t.work, "base"), filepath.Join(t.work, "head")
	if err = checkout(ctx, t.root, t.base, commit); err == nil {
		err = checkout(ctx, t.root, t.head, "HEAD")
	}
	if err != nil {
		t.remove()
	}
	return t, err
}

func build(ctx context.Context, repo, base string) ([]proof.Result, []string, bool, error) {
	t, err := prepare(ctx, repo, base)
	if err != nil {
		return nil, nil, false, err
	}
	defer t.remove()
	baseDir, headDir, changes := t.base, t.head, t.changes

	tests, err := changedTests(baseDir, headDir, changes)
	if err != nil {
		return nil, nil, false, err
	}
	if err := overlay(baseDir, headDir, changes, isTestInput); err != nil {
		return nil, nil, false, err
	}

	var results []proof.Result
	for _, dir := range sortedKeys(tests) {
		names := tests[dir]
		before := runTests(ctx, baseDir, dir, names)
		after := runTests(ctx, headDir, dir, names)
		rerunMissing(ctx, baseDir, dir, before)
		for _, name := range names {
			results = append(results, proof.Result{Package: dir, Test: name, Base: before[name], Head: after[name]})
		}
	}
	return results, uncovered(changes), slices.ContainsFunc(changes, isChangedWebTest), nil
}

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = cleanEnv()
	output, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("git %s: %w: %s", args[0], err, exit.Stderr)
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return output, nil
}

func cleanEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(entry string) bool {
		return strings.HasPrefix(entry, "GIT_")
	})
}

func diff(ctx context.Context, root, commit string) ([]change, error) {
	output, err := git(ctx, root, "diff", "--name-status", "--no-renames", "-z", commit, "HEAD")
	if err != nil {
		return nil, err
	}
	fields := strings.Split(strings.TrimSuffix(string(output), "\x00"), "\x00")
	var changes []change
	for i := 0; i+1 < len(fields); i += 2 {
		changes = append(changes, change{deleted: fields[i] == "D", path: fields[i+1]})
	}
	return changes, nil
}

func checkout(ctx context.Context, root, dir, ref string) error {
	commit, err := git(ctx, root, "rev-parse", ref)
	if err != nil {
		return err
	}
	if _, err := git(ctx, root, "clone", "--quiet", "--shared", "--no-checkout", root, dir); err != nil {
		return err
	}
	_, err = git(ctx, dir, "checkout", "--quiet", "--detach", strings.TrimSpace(string(commit)))
	return err
}

func isTestFile(p string) bool { return strings.HasSuffix(p, "_test.go") }

func isTestInput(p string) bool {
	return isTestFile(p) || slices.Contains(strings.Split(path.Dir(p), "/"), "testdata")
}

func changedTests(baseDir, headDir string, changes []change) (map[string][]string, error) {
	before := map[string]map[string]string{}
	after := map[string]map[string]string{}
	for _, c := range changes {
		if !isTestFile(c.path) {
			continue
		}
		dir := path.Dir(c.path)
		if err := collect(before, dir, filepath.Join(baseDir, c.path)); err != nil {
			return nil, err
		}
		if err := collect(after, dir, filepath.Join(headDir, c.path)); err != nil {
			return nil, err
		}
	}
	tests := map[string][]string{}
	for dir, head := range after {
		if names := proof.Changed(before[dir], head); len(names) > 0 {
			tests[dir] = names
		}
	}
	return tests, nil
}

func collect(into map[string]map[string]string, dir, file string) error {
	source, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	tests, err := proof.Tests(source)
	if err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	if into[dir] == nil {
		into[dir] = map[string]string{}
	}
	for name, body := range tests {
		into[dir][name] = body
	}
	return nil
}

func overlay(baseDir, headDir string, changes []change, input func(string) bool) error {
	for _, c := range changes {
		if !input(c.path) {
			continue
		}
		target := filepath.Join(baseDir, c.path)
		if c.deleted {
			if err := os.Remove(target); err != nil {
				return err
			}
			continue
		}
		content, err := os.ReadFile(filepath.Join(headDir, c.path))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(target, content, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func runTests(ctx context.Context, root, dir string, names []string) map[string]proof.Outcome {
	pattern := "^(" + strings.Join(names, "|") + ")$"
	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-count=1", "-timeout=10m", "-run", pattern, "./"+dir)
	cmd.Dir = root
	cmd.Env = cleanEnv()
	output, _ := cmd.Output()
	return proof.Outcomes(output, names)
}

func rerunMissing(ctx context.Context, root, dir string, outcomes map[string]proof.Outcome) {
	for _, name := range sortedKeys(outcomes) {
		if outcomes[name] == proof.NotRun {
			outcomes[name] = runTests(ctx, root, dir, []string{name})[name]
		}
	}
}

func uncovered(changes []change) []string {
	if slices.ContainsFunc(changes, isChangedWebTest) {
		return nil
	}
	for _, c := range changes {
		if strings.HasPrefix(c.path, "web/src/") {
			return []string{"web changes: no new or changed web test."}
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
