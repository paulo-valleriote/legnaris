package risk

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

const (
	High   = "risk:high"
	Medium = "risk:medium"
	Low    = "risk:low"
)

const CommentMarker = "<!-- risk-label -->"

const apiFileLimit = 3000

const maxSensitive = 30

var guardedTests = []string{
	"backend/internal/app/client_ip", "backend/internal/app/cookie_scope", "backend/internal/sheet/write_owner",
	"web/src/test/l10n_copy_guard", "web/src/test/runtime_config",
	"web/src/test/account_", "web/src/test/api_fixtures_secrets", "web/src/test/api_models_step_up",
	"web/src/test/api_no_copy", "web/src/test/api_no_logging", "web/src/test/engine_xss", "web/src/test/eslint_",
	"web/src/test/nginx_conf", "web/src/test/no_inline_assets", "web/src/test/security_headers",
	"web/src/test/self_hosted_assets", "web/src/test/sw_cache_rules", "web/src/test/test_layout_guard",
	"web/src/test/trusted_types_sink", "web/src/test/web_image_sources",
}

const recordedSizes = "context/size-allowlist.txt"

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
	var high, lostSensitive, lostTests, code []string
	switch {
	case len(files) == 0:
		high = append(high, "no changed file was listed")
	case len(files) >= apiFileLimit:
		high = append(high, "the file list reached the API limit and may be incomplete")
	}
	for _, f := range files {
		paths := slices.DeleteFunc([]string{f.Filename, f.PreviousFilename}, func(p string) bool { return p == "" })
		lost := lostTest(f)
		switch i := slices.IndexFunc(paths, sensitive); {
		case lost != "" && (i >= 0 || slices.ContainsFunc(paths, testsGuardedFile)):
			lostSensitive = append(lostSensitive, lost+" in a sensitive area")
		case i >= 0:
			high = append(high, paths[i]+" is in a sensitive area")
		case lost != "":
			lostTests = append(lostTests, lost)
		case slices.ContainsFunc(paths, func(p string) bool { return !styleOrDocument(p) }):
			code = append(code, f.Filename)
		}
	}
	reasons := high
	if hidden := len(high) - maxSensitive; hidden > 0 {
		reasons = append(high[:maxSensitive:maxSensitive], fmt.Sprintf("and %d more sensitive files", hidden))
	}
	reasons = slices.Concat(reasons, lostSensitive, lostTests)
	if len(code) > 0 {
		reasons = append(reasons, fmt.Sprintf("%d changed files are ordinary code, the first is %s", len(code), code[0]))
	}
	switch {
	case len(high)+len(lostSensitive) > 0:
		return High, reasons
	case len(reasons) > 0:
		return Medium, reasons
	}
	return Low, nil
}

func lostTest(f File) string {
	if isTest(f.PreviousFilename) {
		return fmt.Sprintf("%s is a renamed test file, now %s", f.PreviousFilename, f.Filename)
	}
	switch {
	case !isTest(f.Filename):
		return ""
	case f.Deletions > 0:
		return fmt.Sprintf("%s removes %d test lines", f.Filename, f.Deletions)
	case f.Status == "removed":
		return f.Filename + " removes a test file"
	}
	return ""
}

func testsGuardedFile(p string) bool {
	if slices.ContainsFunc(guardedTests, func(prefix string) bool { return strings.HasPrefix(p, prefix) }) {
		return true
	}
	return strings.HasSuffix(p, "_test.go") && slices.ContainsFunc(guardedTrees, func(guarded string) bool {
		stem, isGoFile := strings.CutSuffix(guarded, ".go")
		return isGoFile && strings.HasPrefix(p, stem+"_")
	})
}

func styleOrDocument(p string) bool {
	switch path.Ext(p) {
	case ".md", ".css":
		return true
	case ".html", ".png":
		return strings.HasPrefix(p, "docs/")
	}
	return false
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
	if p != recordedSizes && slices.ContainsFunc(words, func(w string) bool { return slices.Contains(listWords, w) }) {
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
