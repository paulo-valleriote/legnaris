package risk_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"legnaris/scripts/ci/risk"
)

func TestAssess(t *testing.T) {
	changed := func(name string) []risk.File { return []risk.File{{Filename: name, Status: "modified"}} }
	high := map[string]string{
		"authentication":         "backend/internal/auth/service.go",
		"authentication in web":  "web/src/auth/login.tsx",
		"billing controller":     "backend/internal/app/billing.go",
		"payment provider":       "backend/internal/billing/stripe/client.go",
		"licences":               "backend/internal/license/license.go",
		"quota":                  "backend/internal/quota/store.go",
		"plans":                  "web/src/plans/card.tsx",
		"account deletion":       "backend/internal/accountdeletion/service.go",
		"LLM consent":            "docs/legal/llm-consent.json",
		"stored data":            "backend/shared/db/indexes.go",
		"deployment":             "deploy/docker-compose.yml",
		"image build":            "web/Dockerfile",
		"CI workflow":            ".github/workflows/ci.yml",
		"hook":                   ".githooks/pre-commit",
		"agent configuration":    ".claude/agents/reviewer.md",
		"allow-list":             "context/markdown-allowlist.txt",
		"lint configuration":     ".golangci.yml",
		"web lint configuration": "web/eslint.config.js",
		"type checking":          "web/tsconfig.build.json",
		"the classifier":         "scripts/ci/risk/risk.go",
		"the classifier command": "scripts/ci/cmd/risk-label/main.go",
		"the classifier run":     ".github/workflows/risk.yml",
		"licences controller":    "backend/internal/app/licenses.go",
		"admin billing actions":  "backend/internal/admin/service.go",
		"plan limits":            "backend/internal/sheet/limits.go",
		"route guards":           "backend/internal/app/router.go",
		"origin check":           "backend/internal/app/origin.go",
		"CSRF in web":            "web/src/api/csrf.ts",
		"session transport":      "web/src/api/authenticated_transport.ts",
		"consent revocation":     "web/src/account/account_screen.tsx",
		"a CI check":             "backend/cmd/testnames/main.go",
		"security scan rules":    ".zap/rules.tsv",
		"web scripts":            "web/package.json",
		"paid generation gate":   "backend/internal/generation/service.go",
		"account state":          "backend/internal/user/user.go",
		"payment banner":         "web/src/shell/payment_banner.tsx",
		"campaign password":      "backend/internal/campaign/password.go",
		"allowed origins":        "backend/internal/platform/cors/cors.go",
		"classifier decoder":     "backend/shared/json/decode.go",
		"classifier build":       "go.mod",
		"image contents":         "web/.dockerignore",
		"campaign roles":         "backend/internal/campaign/rules.go",
		"sheet ownership":        "backend/internal/sheet/service.go",
		"secrets loading":        "backend/shared/env/env.go",
		"rate limit identity":    "backend/internal/platform/clientip/clientip.go",
	}
	for area, file := range high {
		t.Run("Happy path: high for "+area, func(t *testing.T) {
			label, reasons := risk.Assess(changed(file))

			assert.Equal(t, risk.High, label)
			assert.Len(t, reasons, 1)
		})
	}

	tests := []struct {
		name  string
		files []risk.File
		want  string
	}{
		{"Edge: nothing listed", nil, risk.High},
		{"Edge: list at the API limit", make([]risk.File, 3000), risk.High},
		{"Edge: renamed out of a sensitive area", []risk.File{{Filename: "backend/internal/sheet/a.go", PreviousFilename: "backend/internal/auth/a.go", Status: "renamed"}}, risk.High},
		{"Edge: removed test lines", []risk.File{{Filename: "backend/internal/dice/a_test.go", Deletions: 1}}, risk.High},
		{"Edge: removed test data", []risk.File{{Filename: "testdata/dice/vectors.json", Deletions: 2}}, risk.High},
		{"Edge: removed empty test file", []risk.File{{Filename: "web/src/test/a.test.ts", Status: "removed"}}, risk.High},
		{"Edge: test renamed to source", []risk.File{{Filename: "web/src/sheet/a.ts", PreviousFilename: "web/src/test/a.ts", Deletions: 3}}, risk.High},
		{"Edge: test file disabled by a rename", []risk.File{{Filename: "backend/internal/dice/a_test.go.disabled", PreviousFilename: "backend/internal/dice/a_test.go", Status: "renamed"}}, risk.High},
		{"Edge: test renamed out of the runner's pattern", []risk.File{{Filename: "web/src/test/a.ts", PreviousFilename: "web/src/test/a.test.ts", Status: "renamed"}}, risk.High},
		{"Edge: removed lines of a shared fixture", []risk.File{{Filename: "backend/internal/sheet/sheettest/capabilities_fixture.go", Deletions: 1}}, risk.High},
		{"Edge: added test lines only", []risk.File{{Filename: "backend/internal/dice/a_test.go", Status: "added"}}, risk.Low},
		{"Edge: removed source lines", []risk.File{{Filename: "backend/internal/dice/a.go", Deletions: 900}}, risk.Low},
		{"Edge: context document of a sensitive area", changed("context/billing.md"), risk.Low},
		{"Edge: a word that only contains an area", changed("web/src/sheet/explanation.tsx"), risk.Low},
		{"Happy path: low for an ordinary change", changed("backend/internal/dice/parse.go"), risk.Low},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			label, _ := risk.Assess(tc.files)

			assert.Equal(t, tc.want, label)
		})
	}
}
