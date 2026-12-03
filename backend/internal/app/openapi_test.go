package app_test

import (
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"legnaris/backend/internal/app"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const openAPISpecPath = "../../../api/openapi.yaml"

var routeParameter = regexp.MustCompile(`:([A-Za-z0-9_]+)`)

var unversionedRoutes = map[string]bool{
	"/health": true, "/ready": true, "/metrics": true, "/csp-report": true,
	"/realtime/ws": true, "/billing/webhook": true, "/openapi.yaml": true,
}

type openAPIDoc struct {
	OpenAPI string `yaml:"openapi"`
	Info    struct {
		Title   string `yaml:"title"`
		Version string `yaml:"version"`
	} `yaml:"info"`
	Servers []struct {
		URL string `yaml:"url"`
	} `yaml:"servers"`
	Paths map[string]map[string]any `yaml:"paths"`
}

func loadOpenAPI(t *testing.T) (openAPIDoc, []byte) {
	t.Helper()
	raw, err := os.ReadFile(openAPISpecPath)
	require.NoError(t, err)
	var doc openAPIDoc
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	return doc, raw
}

func canonicalRoute(path string) string {
	path = strings.TrimPrefix(path, app.APIVersionPrefix)
	return routeParameter.ReplaceAllString(path, "{$1}")
}

func TestOpenAPICoverage(t *testing.T) {
	doc, _ := loadOpenAPI(t)
	router, _ := newWiringEcho(t, nil)

	t.Run("Happy path: the document identifies the v1 contract", func(t *testing.T) {
		assert.Equal(t, "3.1.0", doc.OpenAPI)
		assert.Equal(t, "Legnaris API", doc.Info.Title)
		assert.Equal(t, "1.0.0", doc.Info.Version)
		require.Len(t, doc.Servers, 1)
		assert.Equal(t, "/v1", doc.Servers[0].URL)
		require.NotEmpty(t, doc.Paths)
	})

	spec := map[string]map[string]bool{}
	for path, operations := range doc.Paths {
		spec[path] = map[string]bool{}
		for method := range operations {
			if method == "parameters" || method == "description" || method == "summary" {
				continue
			}
			spec[path][strings.ToLower(method)] = true
		}
	}

	routerRoutes := map[string]map[string]bool{}
	for _, route := range router.Router().Routes() {
		if route.Path == "" || strings.Contains(route.Path, "*") || strings.HasPrefix(route.Method, "echo_route_") {
			continue
		}
		path := canonicalRoute(route.Path)
		if unversionedRoutes[path] {
			continue
		}
		if routerRoutes[path] == nil {
			routerRoutes[path] = map[string]bool{}
		}
		routerRoutes[path][strings.ToLower(route.Method)] = true
	}

	t.Run("Happy path: every router route has a spec operation", func(t *testing.T) {
		for path, methods := range routerRoutes {
			for method := range methods {
				assert.Truef(t, spec[path][method], "route %s %s has no OpenAPI operation", method, path)
			}
		}
	})

	t.Run("Happy path: every spec operation has a router route", func(t *testing.T) {
		for path, methods := range spec {
			for method := range methods {
				assert.Truef(t, routerRoutes[path][method], "OpenAPI operation %s %s has no route", method, path)
			}
		}
	})

	t.Run("Happy path: every operation has a summary, tag and response", func(t *testing.T) {
		for path, operations := range doc.Paths {
			for method, raw := range operations {
				if method != "get" && method != "post" && method != "put" && method != "patch" && method != "delete" {
					continue
				}
				operation, ok := raw.(map[string]any)
				require.True(t, ok, "%s %s", method, path)
				assert.NotEmpty(t, operation["summary"], "%s %s", method, path)
				assert.NotNil(t, operation["tags"], "%s %s", method, path)
				assert.NotNil(t, operation["responses"], "%s %s", method, path)
			}
		}
	})
}

func TestOpenAPIServedWithoutAdminRoutes(t *testing.T) {
	full, err := os.ReadFile(openAPISpecPath)
	require.NoError(t, err)
	assert.Contains(t, string(full), "/admin/users", "the repository contract keeps the admin paths for coverage")

	router, _ := newWiringRouter(t)
	rec := doAuthRequest(t, router, "", http.MethodGet, "/v1/openapi.yaml", "")
	require.Equal(t, http.StatusOK, rec.Code)
	body, err := io.ReadAll(rec.Body)
	require.NoError(t, err)
	assert.NotContains(t, strings.ToLower(string(body)), "admin", "the public spec must not mention the admin API at all")
	assert.NotContains(t, string(body), "/admin")
	assert.Contains(t, string(body), "/sheets")
	assert.Contains(t, rec.Header().Get("Content-Type"), "yaml")

	var served map[string]any
	require.NoError(t, yaml.Unmarshal(body, &served))
	paths := served["paths"].(map[string]any)
	for path := range paths {
		assert.False(t, strings.HasPrefix(path, "/admin"), "public spec must not expose %s", path)
	}

	components := served["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	refs := map[string]bool{}
	collectSchemaRefTargets(served["paths"], refs)
	for name := range refs {
		assert.Contains(t, schemas, name, "served spec has a dangling $ref")
	}
	for name := range schemas {
		assert.NotContains(t, strings.ToLower(name), "admin", "public spec must not expose admin schema %s", name)
	}
}

func TestAdminRoutesDoNotLeakThroughTheAlias(t *testing.T) {
	router, _ := newWiringRouter(t)

	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodOptions} {
		unknown := doAuthRequest(t, router, "", method, "/zzz", "")
		require.Equal(t, http.StatusNotFound, unknown.Code, "unknown %s /zzz", method)

		for _, path := range []string{"/admin/users", "/v1/admin/users", "/admin/zzz", "/v1/admin/zzz"} {
			t.Run(method+" "+path, func(t *testing.T) {
				rec := doAuthRequest(t, router, "", method, path, "")
				assert.Equal(t, unknown.Code, rec.Code)
				assert.Equal(t, unknown.Body.String(), rec.Body.String())
				assert.Equal(t, comparableHeaders(unknown.Header()), comparableHeaders(rec.Header()),
					"admin paths must look like unknown paths before the gate")
				assert.Empty(t, rec.Header().Get("Deprecation"))
				assert.Empty(t, rec.Header().Get("Sunset"))
			})
		}
	}
}

func comparableHeaders(header http.Header) map[string]string {
	comparable := make(map[string]string, len(header))
	for key, values := range header {
		if strings.EqualFold(key, "X-Request-Id") {
			continue
		}
		comparable[strings.ToLower(key)] = strings.Join(values, "\x00")
	}
	return comparable
}

func collectSchemaRefTargets(value any, refs map[string]bool) {
	switch node := value.(type) {
	case map[string]any:
		for key, child := range node {
			if key == "$ref" {
				if ref, ok := child.(string); ok && strings.HasPrefix(ref, "#/components/schemas/") {
					refs[strings.TrimPrefix(ref, "#/components/schemas/")] = true
				}
				continue
			}
			collectSchemaRefTargets(child, refs)
		}
	case []any:
		for _, child := range node {
			collectSchemaRefTargets(child, refs)
		}
	}
}

func TestAliasDeprecationHeaders(t *testing.T) {
	router, _ := newWiringRouter(t)

	alias := doAuthRequest(t, router, "", http.MethodGet, "/licenses", "")
	require.Equal(t, http.StatusOK, alias.Code)
	assert.Equal(t, "true", alias.Header().Get("Deprecation"))
	assert.Equal(t, app.APIAliasSunset, alias.Header().Get("Sunset"))

	canonical := doAuthRequest(t, router, "", http.MethodGet, "/v1/licenses", "")
	require.Equal(t, http.StatusOK, canonical.Code)
	assert.Empty(t, canonical.Header().Get("Deprecation"))
	assert.Empty(t, canonical.Header().Get("Sunset"))

	health := doAuthRequest(t, router, "", http.MethodGet, "/health", "")
	assert.Empty(t, health.Header().Get("Deprecation"))
	assert.Empty(t, health.Header().Get("Sunset"))
}

func TestAliasAndCanonicalShareTheUserRateLimitBucket(t *testing.T) {
	router, modules := newWiringRouterWithEnv(t, map[string]string{
		"USER_RATE_LIMIT_ATTEMPTS": "1",
		"USER_RATE_LIMIT_WINDOW":   "1m",
	})
	token, err := modules.Auth.TokenManager.Issue("0190a1b2-0000-7000-8000-000000000001")
	require.NoError(t, err)

	alias := doAuthRequest(t, router, token.Value, http.MethodGet, "/auth/me", "")
	require.NotEqual(t, http.StatusTooManyRequests, alias.Code)

	canonical := doAuthRequest(t, router, token.Value, http.MethodGet, "/v1/auth/me", "")
	assert.Equal(t, http.StatusTooManyRequests, canonical.Code,
		"the alias and the canonical route must share one user bucket")
}

func TestVersionedRoutesHaveTheirAlias(t *testing.T) {
	router, _ := newWiringEcho(t, nil)
	v1 := map[string]bool{}
	aliases := map[string]bool{}
	for _, route := range router.Router().Routes() {
		if route.Path == "" || strings.Contains(route.Path, "*") || strings.HasPrefix(route.Method, "echo_route_") {
			continue
		}
		if route.Path == "/v1/openapi.yaml" || unversionedRoutes[route.Path] {
			continue
		}
		key := strings.ToLower(route.Method) + " " + route.Path
		if strings.HasPrefix(route.Path, "/v1/") {
			v1[key] = true
		} else {
			aliases[key] = true
		}
	}
	for key := range v1 {
		alias := strings.Replace(key, " /v1/", " /", 1)
		assert.Truef(t, aliases[alias], "versioned route %s has no unversioned alias", key)
	}
	for key := range aliases {
		canonical := strings.Replace(key, " /", " /v1/", 1)
		assert.Truef(t, v1[canonical], "alias %s has no /v1 route", key)
	}
}

func TestOpenAPIContractDetails(t *testing.T) {
	raw, err := os.ReadFile(openAPISpecPath)
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	errorSchema := schemas["Error"].(map[string]any)
	props := errorSchema["properties"].(map[string]any)
	assert.Contains(t, props, "error")
	assert.NotContains(t, props, "code")
	assert.Contains(t, schemas, "ErrorBody")

	paths := doc["paths"].(map[string]any)
	quota := paths["/admin/users/{id}/quota/reset"].(map[string]any)["post"].(map[string]any)
	assert.Contains(t, quota, "requestBody")

	for _, path := range []string{
		"/campaigns/{id}/members/{userId}/promote",
		"/campaigns/{id}/members/{userId}/demote",
		"/campaigns/{id}/members/{userId}/remove",
	} {
		op := paths[path].(map[string]any)["post"].(map[string]any)
		assert.NotContains(t, op, "requestBody")
	}
	reveal := paths["/campaigns/{id}/npcs/{sheetId}/reveal"].(map[string]any)
	assert.NotContains(t, reveal["put"].(map[string]any), "requestBody")
	assert.NotContains(t, reveal["delete"].(map[string]any), "requestBody")

	export := paths["/sheets/{id}/export"].(map[string]any)["get"].(map[string]any)
	response := export["responses"].(map[string]any)["200"].(map[string]any)
	assert.Contains(t, response, "headers")
	content := response["content"].(map[string]any)["application/json"].(map[string]any)
	assert.Equal(t, "#/components/schemas/ExportDocument", content["schema"].(map[string]any)["$ref"])
}
