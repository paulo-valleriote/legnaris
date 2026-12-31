package risk_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		{"Edge: removed test lines in a sensitive area", []risk.File{{Filename: "backend/internal/auth/a_test.go", Deletions: 1}}, risk.High},
		{"Edge: renamed test in a sensitive area", []risk.File{{Filename: "backend/internal/billing/b_test.go", PreviousFilename: "backend/internal/billing/a_test.go", Status: "renamed"}}, risk.High},
		{"Edge: removed test lines of a guarded file", []risk.File{{Filename: "backend/internal/sheet/service_patch_test.go", Deletions: 1}}, risk.High},
		{"Edge: removed test file of a guarded file", []risk.File{{Filename: "backend/internal/campaign/rules_test.go", Status: "removed"}}, risk.High},
		{"Edge: removed test lines of guarded web code", []risk.File{{Filename: "web/src/test/api_models_step_up.test.ts", Deletions: 1}}, risk.High},
		{"Edge: removed web check", []risk.File{{Filename: "web/src/test/eslint_network_seam.test.ts", Status: "removed"}}, risk.High},
		{"Edge: removed secret scan of the fixtures", []risk.File{{Filename: "web/src/test/api_fixtures_secrets.test.ts", Status: "removed"}}, risk.High},
		{"Edge: removed injection check", []risk.File{{Filename: "web/src/test/engine_xss.test.tsx", Deletions: 1}}, risk.High},
		{"Edge: removed ownership check under another name", []risk.File{{Filename: "backend/internal/sheet/write_owner_test.go", Deletions: 1}}, risk.High},
		{"Edge: removed deployment script check", []risk.File{{Filename: "web/src/test/runtime_config_script.test.ts", Status: "removed"}}, risk.High},
		{"Edge: added test lines of a guarded file", []risk.File{{Filename: "backend/internal/sheet/service_test.go", Status: "modified"}}, risk.Medium},
		{"Edge: removed test lines", []risk.File{{Filename: "backend/internal/dice/a_test.go", Deletions: 1}}, risk.Medium},
		{"Edge: removed test data", []risk.File{{Filename: "testdata/dice/vectors.json", Deletions: 2}}, risk.Medium},
		{"Edge: removed empty test file", []risk.File{{Filename: "web/src/test/a.test.ts", Status: "removed"}}, risk.Medium},
		{"Edge: test renamed to source", []risk.File{{Filename: "web/src/sheet/a.ts", PreviousFilename: "web/src/test/a.ts", Deletions: 3}}, risk.Medium},
		{"Edge: test file disabled by a rename", []risk.File{{Filename: "backend/internal/dice/a_test.go.disabled", PreviousFilename: "backend/internal/dice/a_test.go", Status: "renamed"}}, risk.Medium},
		{"Edge: test renamed to a document", []risk.File{{Filename: "docs/a.md", PreviousFilename: "web/src/test/a.test.ts", Status: "renamed"}}, risk.Medium},
		{"Edge: removed lines of a shared fixture", []risk.File{{Filename: "backend/internal/sheet/sheettest/capabilities_fixture.go", Deletions: 1}}, risk.Medium},
		{"Edge: added test lines only", []risk.File{{Filename: "backend/internal/dice/a_test.go", Status: "added"}}, risk.Medium},
		{"Edge: code renamed to a document", []risk.File{{Filename: "docs/a.md", PreviousFilename: "web/src/a.ts", Status: "renamed"}}, risk.Medium},
		{"Edge: recorded document sizes", changed("context/size-allowlist.txt"), risk.Medium},
		{"Edge: a text file that the server embeds", changed("backend/internal/email/disposable/blocklist.txt"), risk.Medium},
		{"Edge: a script among the documents", changed("docs/assets/render.sh"), risk.Medium},
		{"Edge: a word that only contains an area", changed("web/src/sheet/explanation.tsx"), risk.Medium},
		{"Edge: context document of a sensitive area", changed("context/billing.md"), risk.Low},
		{"Happy path: medium for ordinary code", changed("backend/internal/dice/parse.go"), risk.Medium},
		{"Happy path: low for documents, styles and their assets", []risk.File{{Filename: "README.md"}, {Filename: "web/src/sheet/sheet.css", Deletions: 4}, {Filename: "docs/assets/hld.html"}}, risk.Low},
		{"Happy path: code outranks documents", []risk.File{{Filename: "README.md"}, {Filename: "backend/internal/dice/a.go"}}, risk.Medium},
		{"Happy path: a sensitive file outranks code and documents", []risk.File{{Filename: "README.md"}, {Filename: "backend/internal/dice/a.go"}, {Filename: "deploy/a.yml"}}, risk.High},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			label, _ := risk.Assess(tc.files)

			assert.Equal(t, tc.want, label)
		})
	}
}

func TestAssessReasons(t *testing.T) {
	_, reasons := risk.Assess([]risk.File{
		{Filename: "backend/internal/dice/a.go"},
		{Filename: "backend/internal/dice/a_test.go", Deletions: 2},
		{Filename: "backend/internal/dice/b.go"},
		{Filename: "deploy/a.yml"},
		{Filename: "backend/internal/auth/a_test.go", Deletions: 9},
	})

	assert.Equal(t, []string{
		"deploy/a.yml is in a sensitive area",
		"backend/internal/auth/a_test.go removes 9 test lines in a sensitive area",
		"backend/internal/dice/a_test.go removes 2 test lines",
		"2 changed files are ordinary code, the first is backend/internal/dice/a.go",
	}, reasons, "Happy path: high first, then lost tests, then code")
}

func TestAssessKeepsLostTestsInALongList(t *testing.T) {
	files := []risk.File{{Filename: "backend/internal/dice/a_test.go", Deletions: 1}}
	files = append(files, risk.File{Filename: "backend/internal/auth/a_test.go", Deletions: 1})
	for range 200 {
		files = append(files, risk.File{Filename: "deploy/a.yml"})
	}

	_, reasons := risk.Assess(files)

	require.Len(t, reasons, 33, "Edge: sensitive files are cut before lost tests")
	assert.Equal(t, "and 170 more sensitive files", reasons[30])
	assert.Equal(t, "backend/internal/auth/a_test.go removes 1 test lines in a sensitive area", reasons[31])
	assert.Equal(t, "backend/internal/dice/a_test.go removes 1 test lines", reasons[32])
}
