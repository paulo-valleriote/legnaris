package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	htmlComment   = regexp.MustCompile(`(?s)<!--.*?-->`)
	reviewSection = regexp.MustCompile(`(?ms)^## Review[ \t\r]*$(.*?)(^## |\z)`)
	reviewedLine  = regexp.MustCompile("\\*\\*Reviewed commit:\\*\\*[ \t`]*([0-9a-f]{7,40})\\b")
)

var documents = []string{"README.md", "PRODUCT.md", "GLOSSARY.md", "DESIGN.md", "context.md", "deploy/README.md"}

func main() {
	os.Exit(run(context.Background(), ".", os.Getenv, os.Stdout, os.Stderr))
}

func run(ctx context.Context, dir string, getenv func(string) string, stdout, stderr io.Writer) int {
	files, err := unreviewed(ctx, dir, getenv("PR_BODY"), "origin/"+getenv("BASE_REF"), getenv("HEAD_SHA"))
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "review-check:", err)
		return 1
	}
	if len(files) > 0 {
		_, _ = fmt.Fprintf(stderr, "review-check: changed after the reviewed commit:\n  %s\n", strings.Join(files, "\n  "))
		_, _ = fmt.Fprintln(stderr, "review-check: have these reviewed, then update \"Reviewed commit\" in the pull request")
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "review-check: nothing but documents changed after the reviewed commit")
	return 0
}

func unreviewed(ctx context.Context, dir, body, base, head string) ([]string, error) {
	section := reviewSection.FindStringSubmatch(htmlComment.ReplaceAllString(body, ""))
	if section == nil {
		return nil, errors.New("the pull request has no \"## Review\" section")
	}
	match := reviewedLine.FindStringSubmatch(section[1])
	if match == nil {
		return nil, errors.New("the Review section needs \"**Reviewed commit:** <sha>\"")
	}
	reviewed, err := git(ctx, dir, "rev-parse", "--verify", match[1]+"^{commit}")
	if err != nil || !strings.HasPrefix(reviewed, match[1]) {
		return nil, fmt.Errorf("reviewed commit %s is unknown", match[1])
	}
	reviewed = strings.TrimSpace(reviewed)
	if _, err := git(ctx, dir, "merge-base", "--is-ancestor", reviewed, head); err != nil {
		return nil, fmt.Errorf("reviewed commit %s is not part of this branch: %w", match[1], err)
	}
	commits, err := git(ctx, dir, "rev-list", "--parents", head, "^"+reviewed, "^"+base)
	if err != nil {
		return nil, err
	}
	var files []string
	for line := range strings.Lines(commits) {
		changed, err := changedBy(ctx, dir, strings.Fields(line))
		if err != nil {
			return nil, err
		}
		files = append(files, slices.DeleteFunc(changed, document)...)
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}

func changedBy(ctx context.Context, dir string, commit []string) ([]string, error) {
	switch len(commit) {
	case 1, 2:
		out, err := git(ctx, dir, "diff-tree", "-r", "--root", "--no-commit-id", "--no-renames", "--name-only", "-z", commit[0])
		return paths(out), err
	case 3:
		out, err := git(ctx, dir, "merge-tree", "--write-tree", "--no-messages", "--name-only", "-z", commit[1], commit[2])
		var exit *exec.ExitError
		if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
			return nil, err
		}
		merged := paths(out)
		if len(merged) == 0 {
			return nil, fmt.Errorf("git merge-tree printed no tree for %s", commit[0])
		}
		edited, err := git(ctx, dir, "diff-tree", "-r", "--no-renames", "--name-only", "-z", merged[0], commit[0])
		return append(merged[1:], paths(edited)...), err
	default:
		return nil, fmt.Errorf("commit %s merges more than two parents; review it", commit[0])
	}
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return string(out), fmt.Errorf("git %s: %w", args[0], err)
	}
	return string(out), nil
}

func paths(nulSeparated string) []string {
	return slices.DeleteFunc(strings.Split(nulSeparated, "\x00"), func(p string) bool { return p == "" })
}

func document(p string) bool {
	if slices.Contains(documents, p) {
		return true
	}
	if base := path.Base(p); base == "AGENTS.md" || base == "CLAUDE.md" {
		return false
	}
	return strings.HasSuffix(p, ".md") && (strings.HasPrefix(p, "context/") || strings.HasPrefix(p, "docs/"))
}
