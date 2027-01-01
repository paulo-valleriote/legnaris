package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	sharedjson "legnaris/backend/shared/json"
	"legnaris/scripts/ci/proof"
)

const (
	webTests    = "web/src/test/"
	webFixtures = "web/src/api/fixtures/"
	runTimeout  = 4 * time.Minute
)

//go:embed web_tests.cjs
var webScript string

type webTools struct {
	list func(ctx context.Context, tree string, files []string) (map[string][]proof.WebTest, error)
	run  func(ctx context.Context, webDir string, files []string) (map[string]proof.WebFile, error)
}

func isChangedWebTest(c change) bool { return !c.deleted && isWebTest(c.path) }

func isWebInput(p string) bool {
	return strings.HasPrefix(p, webTests) || strings.HasPrefix(p, webFixtures) || isTestInput(p)
}

func isWebTest(p string) bool {
	return strings.HasPrefix(p, webTests) && (strings.HasSuffix(p, ".test.ts") || strings.HasSuffix(p, ".test.tsx"))
}

func runWeb(ctx context.Context, repo, base string, tools webTools, stdout, stderr io.Writer) int {
	results, notes, err := buildWeb(ctx, repo, base, tools)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "proof-report:", err)
		return 2
	}
	_, _ = io.WriteString(stdout, proof.WebMarkdown(results, notes))
	return 0
}

func buildWeb(ctx context.Context, repo, base string, tools webTools) ([]proof.Result, []string, error) {
	t, err := prepare(ctx, repo, base)
	if err != nil {
		return nil, nil, err
	}
	defer t.remove()

	tests, err := changedWebTests(ctx, t, tools)
	if err != nil || len(tests) == 0 {
		return nil, nil, err
	}
	var notes []string
	if slices.ContainsFunc(t.changes, func(c change) bool { return c.path == "web/package-lock.json" }) {
		notes = append(notes, "web/package-lock.json changed: the base ran with the branch's dependencies.")
	}

	if err := overlay(t.base, t.head, t.changes, isWebInput); err != nil {
		return nil, nil, err
	}
	run := func(tree, side string) (map[string]proof.WebFile, error) {
		modules := filepath.Join(t.root, "web", "node_modules")
		if err := os.Symlink(modules, filepath.Join(tree, "web", "node_modules")); err != nil {
			return nil, err
		}
		bounded, cancel := context.WithTimeout(ctx, runTimeout)
		defer cancel()
		report, err := tools.run(bounded, filepath.Join(tree, "web"), sortedKeys(tests))
		if err != nil {
			notes = append(notes, fmt.Sprintf("Vitest gave no report on the %s.", side))
		}
		return report, nil
	}
	baseReport, err := run(t.base, "base")
	if err != nil {
		return nil, nil, err
	}
	headReport, err := run(t.head, "branch")
	if err != nil {
		return nil, nil, err
	}

	var results []proof.Result
	for _, file := range sortedKeys(tests) {
		for _, test := range tests[file] {
			results = append(results, proof.Result{
				Package: "web/" + file,
				Test:    test.Name,
				Base:    proof.WebOutcome(baseReport, file, test),
				Head:    proof.WebOutcome(headReport, file, test),
			})
		}
	}
	return results, notes, nil
}

func node[T any](ctx context.Context, webDir string, into *T, args ...string) error {
	cmd := exec.CommandContext(ctx, "node", append([]string{"-"}, args...)...)
	cmd.Dir = webDir
	cmd.Env = cleanEnv()
	cmd.Stdin = strings.NewReader(webScript)
	output, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return fmt.Errorf("node %s: %w: %s", args[0], err, exit.Stderr)
		}
		return fmt.Errorf("node %s: %w", args[0], err)
	}
	return sharedjson.DecodeBytes(output, into)
}

func nodeTools(webDir string) webTools {
	installed, err := filepath.Abs(webDir)
	if err != nil {
		installed = webDir
	}
	return webTools{
		list: func(ctx context.Context, tree string, files []string) (map[string][]proof.WebTest, error) {
			var tests map[string][]proof.WebTest
			err := node(ctx, installed, &tests, append([]string{"list", filepath.Join(tree, "web")}, files...)...)
			return tests, err
		},
		run: func(ctx context.Context, dir string, files []string) (map[string]proof.WebFile, error) {
			out := dir + ".vitest.json"
			args := append([]string{"run", "--includeTaskLocation", "--reporter=json", "--outputFile=" + out}, files...)
			cmd := exec.CommandContext(ctx, filepath.Join(dir, "node_modules", ".bin", "vitest"), args...)
			cmd.Dir = dir
			cmd.Env = cleanEnv()
			cmd.WaitDelay = 10 * time.Second
			runErr := cmd.Run()
			var report map[string]proof.WebFile
			if err := node(ctx, installed, &report, "results", dir, out); err != nil {
				return nil, errors.Join(runErr, err)
			}
			return report, nil
		},
	}
}

func changedWebTests(ctx context.Context, t trees, tools webTools) (map[string][]proof.WebTest, error) {
	var files, deleted []string
	for _, c := range t.changes {
		switch file := strings.TrimPrefix(c.path, "web/"); {
		case !isWebTest(c.path):
		case c.deleted:
			deleted = append(deleted, file)
		default:
			files = append(files, file)
		}
	}
	if len(files) == 0 {
		return nil, nil
	}
	before, err := tools.list(ctx, t.base, slices.Concat(files, deleted))
	if err != nil {
		return nil, err
	}
	after, err := tools.list(ctx, t.head, files)
	if err != nil {
		return nil, err
	}
	var moved []proof.WebTest
	for _, file := range slices.Concat(files, deleted) {
		moved = append(moved, proof.ChangedWeb(after[file], before[file])...)
	}
	tests := map[string][]proof.WebTest{}
	for _, file := range files {
		if changed := proof.ChangedWeb(slices.Concat(before[file], moved), after[file]); len(changed) > 0 {
			tests[file] = changed
		}
	}
	return tests, nil
}
