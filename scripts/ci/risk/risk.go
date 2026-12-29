package risk

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

const (
	High = "risk:high"
	Low  = "risk:low"
)

const apiFileLimit = 3000

type File struct {
	Filename         string `json:"filename"`
	PreviousFilename string `json:"previous_filename"`
	Status           string `json:"status"`
	Deletions        int    `json:"deletions"`
}

var areaWords = []string{
	"accountdeletion", "admin", "auth", "authenticated", "authentication", "authorization", "billing",
	"consent", "cors", "csrf", "deletion", "jwt", "licence", "licences", "license", "licenses", "limiters",
	"limits", "llmconsent", "middleware", "origin", "password", "payment", "plan", "plans", "quota",
	"ratelimit", "session", "sessions", "stripe", "upgrade",
}

var listWords = []string{"allowlist", "denylist"}

var guardedTrees = []string{
	".claude/", ".githooks/", ".github/", "deploy/", "scripts/",
	"backend/cmd/context-check/", "backend/cmd/markdown-check/", "backend/cmd/nocomments/",
	"backend/internal/contextdocs/", "backend/shared/db/", "backend/tools/rules/", "web/docker-entrypoint.d/",
	".zap/", "backend/cmd/english-check/", "backend/cmd/testnames/", "backend/internal/app/router.go",
	"backend/internal/app/bootstrap.go", "backend/internal/app/generation.go", "backend/internal/app/realtime.go",
	"backend/internal/generation/", "backend/internal/user/", "backend/shared/json/", "web/src/api/models/step_up.ts",
	"backend/internal/app/campaign_scope.go", "backend/internal/campaign/join.go", "backend/internal/campaign/rules.go",
	"backend/internal/campaign/settle.go", "backend/internal/platform/clientip/", "backend/internal/sheet/service.go",
	"backend/shared/env/", "web/lighthouserc.json", "web/package.json", "web/playwright.config.ts", "web/src/account/", "web/vite.config.ts",
}

var guardedNames = []string{
	".dockerignore", ".env.example", ".gitleaks.toml", ".golangci.yml", ".mockery.yaml", ".prettierignore", ".prettierrc.json",
	"Dockerfile", "Makefile", "eslint.config.js", "go.mod", "go.sum", "nginx.conf", "osv-scanner.toml", "paths.yaml",
}

func Assess(files []File) (string, []string) {
	var reasons []string
	switch {
	case len(files) == 0:
		reasons = append(reasons, "no changed file was listed")
	case len(files) >= apiFileLimit:
		reasons = append(reasons, "the file list reached the API limit and may be incomplete")
	}
	for _, f := range files {
		if reason := reasonFor(f); reason != "" {
			reasons = append(reasons, reason)
		}
	}
	if len(reasons) > 0 {
		return High, reasons
	}
	return Low, nil
}

func reasonFor(f File) string {
	if isTest(f.PreviousFilename) {
		return fmt.Sprintf("%s is a renamed test file", f.PreviousFilename)
	}
	for _, p := range []string{f.Filename, f.PreviousFilename} {
		if p == "" {
			continue
		}
		if sensitive(p) {
			return fmt.Sprintf("%s is in a sensitive area", p)
		}
		if isTest(p) && f.Deletions > 0 {
			return fmt.Sprintf("%s removes %d test lines", p, f.Deletions)
		}
		if isTest(p) && f.Status == "removed" {
			return fmt.Sprintf("%s removes a test file", p)
		}
	}
	return ""
}

func sensitive(p string) bool {
	if slices.ContainsFunc(guardedTrees, func(tree string) bool { return strings.HasPrefix(p, tree) }) {
		return true
	}
	base := path.Base(p)
	if slices.Contains(guardedNames, base) || (strings.HasPrefix(base, "tsconfig") && strings.HasSuffix(base, ".json")) {
		return true
	}
	words := strings.FieldsFunc(strings.ToLower(p), func(r rune) bool { return strings.ContainsRune("/._-", r) })
	if slices.ContainsFunc(words, func(w string) bool { return slices.Contains(listWords, w) }) {
		return true
	}
	if strings.HasSuffix(p, ".md") {
		return false
	}
	return slices.ContainsFunc(words, func(w string) bool { return slices.Contains(areaWords, w) })
}

func isTest(p string) bool {
	segments := strings.Split(p, "/")
	fixtures := slices.ContainsFunc(segments[:len(segments)-1], func(s string) bool { return strings.HasSuffix(s, "test") })
	if fixtures || slices.Contains(segments, "testdata") || strings.HasPrefix(p, "web/src/test/") || strings.HasPrefix(p, "web/e2e/") {
		return true
	}
	base := path.Base(p)
	return strings.HasSuffix(base, "_test.go") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.")
}
