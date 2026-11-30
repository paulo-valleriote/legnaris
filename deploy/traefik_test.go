package deploy_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const dynamicFile = "traefik/dynamic.yml"

var supportedHeaderOptions = []string{
	"accessControlAllowCredentials",
	"accessControlAllowHeaders",
	"accessControlAllowMethods",
	"accessControlAllowOriginList",
	"accessControlAllowOriginListRegex",
	"accessControlExposeHeaders",
	"accessControlMaxAge",
	"addVaryHeader",
	"allowedHosts",
	"browserXssFilter",
	"contentSecurityPolicy",
	"contentSecurityPolicyReportOnly",
	"contentTypeNosniff",
	"customBrowserXSSValue",
	"customFrameOptionsValue",
	"customRequestHeaders",
	"customResponseHeaders",
	"featurePolicy",
	"forceSTSHeader",
	"frameDeny",
	"hostsProxyHeaders",
	"isDevelopment",
	"permissionsPolicy",
	"publicKey",
	"referrerPolicy",
	"sslForceHost",
	"sslHost",
	"sslProxyHeaders",
	"sslRedirect",
	"sslTemporaryRedirect",
	"stsIncludeSubdomains",
	"stsPreload",
	"stsSeconds",
}

type dynamicDoc struct {
	HTTP struct {
		Middlewares map[string]struct {
			Headers map[string]any `yaml:"headers"`
		} `yaml:"middlewares"`
	} `yaml:"http"`
}

func readDynamic(t *testing.T) dynamicDoc {
	t.Helper()

	raw, err := os.ReadFile(dynamicFile)
	require.NoErrorf(t, err, "read %s", dynamicFile)

	var doc dynamicDoc
	require.NoErrorf(t, yaml.Unmarshal(raw, &doc), "parse %s", dynamicFile)
	return doc
}

func TestTraefikHeadersMiddlewareOptions(t *testing.T) {
	doc := readDynamic(t)
	require.NotEmpty(t, doc.HTTP.Middlewares, "dynamic.yml must define middlewares")

	t.Run("Happy path: every headers option is supported by the pinned Traefik version", func(t *testing.T) {
		for name, middleware := range doc.HTTP.Middlewares {
			for option := range middleware.Headers {
				assert.Containsf(t, supportedHeaderOptions, option,
					"middleware %q uses the unsupported headers option %q; Traefik rejects the whole dynamic configuration and every router starts returning 404", name, option)
			}
		}
	})

	t.Run("Edge: COOP and CORP are delivered as custom response headers", func(t *testing.T) {
		headers, ok := doc.HTTP.Middlewares["web-security-headers"]
		require.True(t, ok, "the web client must keep a dedicated web-security-headers middleware")

		_, unsupportedCOOP := headers.Headers["crossOriginOpenerPolicy"]
		_, unsupportedCORP := headers.Headers["crossOriginResourcePolicy"]
		assert.False(t, unsupportedCOOP, "COOP must not use a dedicated option (absent in Traefik v3.3)")
		assert.False(t, unsupportedCORP, "CORP must not use a dedicated option (absent in Traefik v3.3)")

		responseHeaders, ok := headers.Headers["customResponseHeaders"].(map[string]any)
		require.True(t, ok, "customResponseHeaders must be a map")
		assert.Equal(t, "same-origin", responseHeaders["Cross-Origin-Opener-Policy"])
		assert.Equal(t, "same-origin", responseHeaders["Cross-Origin-Resource-Policy"])
	})
}

func TestWebSecurityHeadersKeepContract(t *testing.T) {
	doc := readDynamic(t)
	middleware, ok := doc.HTTP.Middlewares["web-security-headers"]
	require.True(t, ok, "web-security-headers must be defined")
	headers := middleware.Headers

	responseHeaders, ok := headers["customResponseHeaders"].(map[string]any)
	require.True(t, ok, "customResponseHeaders must be a map")

	tests := []struct {
		name   string
		option string
		value  any
	}{
		{name: "Reporting-Endpoints", option: "Reporting-Endpoints", value: responseHeaders["Reporting-Endpoints"]},
		{name: "Cross-Origin-Opener-Policy", option: "Cross-Origin-Opener-Policy", value: responseHeaders["Cross-Origin-Opener-Policy"]},
		{name: "Cross-Origin-Resource-Policy", option: "Cross-Origin-Resource-Policy", value: responseHeaders["Cross-Origin-Resource-Policy"]},
		{name: "Content-Security-Policy", option: "contentSecurityPolicy", value: headers["contentSecurityPolicy"]},
		{name: "Strict-Transport-Security", option: "stsSeconds", value: headers["stsSeconds"]},
		{name: "Referrer-Policy", option: "referrerPolicy", value: headers["referrerPolicy"]},
		{name: "Permissions-Policy", option: "permissionsPolicy", value: headers["permissionsPolicy"]},
	}
	for _, tc := range tests {
		t.Run("Happy path: "+tc.name+" is delivered", func(t *testing.T) {
			assert.NotNilf(t, tc.value, "%s must be configured", tc.option)
			assert.NotEmptyf(t, tc.value, "%s must not be empty", tc.option)
		})
	}

	t.Run("Happy path: framing and sniffing protections stay enabled", func(t *testing.T) {
		assert.Equal(t, true, headers["frameDeny"], "frameDeny must stay enabled")
		assert.Equal(t, true, headers["contentTypeNosniff"], "contentTypeNosniff must stay enabled")
	})

	t.Run("Edge: HSTS flags are pinned", func(t *testing.T) {
		assert.Equal(t, 63072000, headers["stsSeconds"])
		assert.Equal(t, true, headers["stsIncludeSubdomains"])
		assert.Equal(t, true, headers["stsPreload"])
	})
}

func TestWebSecurityHeadersAllowAdSense(t *testing.T) {
	doc := readDynamic(t)
	middleware, ok := doc.HTTP.Middlewares["web-security-headers"]
	require.True(t, ok, "web-security-headers must be defined")

	csp, ok := middleware.Headers["contentSecurityPolicy"].(string)
	require.True(t, ok, "contentSecurityPolicy must be a string")

	directives := map[string]string{}
	for _, raw := range strings.Split(csp, ";") {
		fields := strings.Fields(raw)
		if len(fields) >= 2 {
			directives[fields[0]] = strings.Join(fields[1:], " ")
		}
	}

	t.Run("Happy path: the ad and CMP origins are allowed", func(t *testing.T) {
		scriptOrigins := []string{
			"https://pagead2.googlesyndication.com",
			"https://fundingchoicesmessages.google.com",
			"https://*.adtrafficquality.google",
			"https://www.googletagservices.com",
		}
		for _, origin := range scriptOrigins {
			assert.Contains(t, directives["script-src"], origin)
		}

		frameOrigins := []string{
			"https://googleads.g.doubleclick.net",
			"https://tpc.googlesyndication.com",
			"https://*.googlesyndication.com",
			"https://fundingchoicesmessages.google.com",
			"https://www.google.com",
			"https://*.adtrafficquality.google",
		}
		assert.Equal(t, strings.Join(frameOrigins, " "), directives["frame-src"])

		assert.Contains(t, directives["img-src"], "https:")

		connectOrigins := []string{
			"https://pagead2.googlesyndication.com",
			"https://*.google.com",
			"https://*.adtrafficquality.google",
			"https://fundingchoicesmessages.google.com",
		}
		for _, origin := range connectOrigins {
			assert.Contains(t, directives["connect-src"], origin)
		}
		assert.Contains(t, directives["connect-src"], "wss://api-legnaris.paulovalleriote.io")
	})

	t.Run("Edge: framing and object protections stay closed", func(t *testing.T) {
		assert.Equal(t, "'none'", directives["object-src"])
		assert.Equal(t, "'none'", directives["frame-ancestors"])
	})
}

func cspDirectiveOrigins(t *testing.T, doc dynamicDoc, middleware string, directive string) map[string]struct{} {
	t.Helper()

	definition, ok := doc.HTTP.Middlewares[middleware]
	require.Truef(t, ok, "middleware %q must be defined", middleware)

	csp, ok := definition.Headers["contentSecurityPolicy"].(string)
	require.Truef(t, ok, "%s must declare a string contentSecurityPolicy", middleware)

	origins := map[string]struct{}{}
	for _, raw := range strings.Split(csp, ";") {
		fields := strings.Fields(raw)
		if len(fields) >= 2 && fields[0] == directive {
			for _, origin := range fields[1:] {
				origins[origin] = struct{}{}
			}
		}
	}
	require.NotEmptyf(t, origins, "%s must declare %s", middleware, directive)
	return origins
}

func TestCSPConnectSrcNamesItsOwnAPI(t *testing.T) {
	doc := readDynamic(t)
	environments := []struct {
		name       string
		middleware string
		api        string
	}{
		{name: "production", middleware: "web-security-headers", api: "api-legnaris.paulovalleriote.io"},
		{name: "staging", middleware: "staging-web-security-headers", api: "staging-api-legnaris.paulovalleriote.io"},
	}

	for _, environment := range environments {
		t.Run("Happy path: "+environment.name+" allows its own API over https and wss", func(t *testing.T) {
			origins := cspDirectiveOrigins(t, doc, environment.middleware, "connect-src")
			assert.Contains(t, origins, "https://"+environment.api)
			assert.Contains(t, origins, "wss://"+environment.api)
		})

		t.Run("Edge: "+environment.name+" never allows the other environment's API", func(t *testing.T) {
			origins := cspDirectiveOrigins(t, doc, environment.middleware, "connect-src")
			for _, other := range environments {
				if other.name == environment.name {
					continue
				}
				assert.NotContainsf(t, origins, "https://"+other.api, "%s must not reach the %s API", environment.name, other.name)
				assert.NotContainsf(t, origins, "wss://"+other.api, "%s chat must not open a socket to the %s API", environment.name, other.name)
			}
		})
	}
}

func TestSupportedHeaderOptionsHasNoDuplicates(t *testing.T) {
	seen := make(map[string]struct{}, len(supportedHeaderOptions))
	for _, option := range supportedHeaderOptions {
		if _, exists := seen[option]; exists {
			t.Errorf("duplicate option %q in supportedHeaderOptions", option)
		}
		seen[option] = struct{}{}
	}

	assert.True(t, slices.IsSorted(supportedHeaderOptions),
		"supportedHeaderOptions must stay sorted for reviewable diffs")
}

type dynamicRoutes struct {
	HTTP struct {
		Routers map[string]struct {
			Rule        string   `yaml:"rule"`
			Service     string   `yaml:"service"`
			Middlewares []string `yaml:"middlewares"`
		} `yaml:"routers"`
		Services map[string]struct {
			LoadBalancer struct {
				Servers []struct {
					URL string `yaml:"url"`
				} `yaml:"servers"`
			} `yaml:"loadBalancer"`
		} `yaml:"services"`
	} `yaml:"http"`
}

func readRoutes(t *testing.T) dynamicRoutes {
	t.Helper()

	raw, err := os.ReadFile(dynamicFile)
	require.NoErrorf(t, err, "read %s", dynamicFile)

	var doc dynamicRoutes
	require.NoErrorf(t, yaml.Unmarshal(raw, &doc), "parse %s", dynamicFile)
	return doc
}

const opsHostRule = "Host(`{{ env \"OPS_DOMAIN\" }}`)"

func TestBrokerConsoleRouteIsTheOperators(t *testing.T) {
	doc := readRoutes(t)

	router, ok := doc.HTTP.Routers["rabbitmq"]
	require.True(t, ok, "the edge must define a rabbitmq router")

	t.Run("Happy path: the rule is the operator's domain and the console's prefix", func(t *testing.T) {
		assert.Equal(t, opsHostRule+" && PathPrefix(`/rabbitmq`)", router.Rule)
	})

	t.Run("Happy path: the gate answers first, then the security headers", func(t *testing.T) {
		assert.Equal(t, []string{"oauth", "security-headers"}, router.Middlewares)
	})

	t.Run("Happy path: the router reaches the broker's console on its internal port", func(t *testing.T) {
		assert.Equal(t, "rabbitmq", router.Service)
		service, present := doc.HTTP.Services["rabbitmq"]
		require.True(t, present, "the edge must define a rabbitmq service")
		require.Len(t, service.LoadBalancer.Servers, 1)
		assert.Equal(t, "http://rabbitmq:15672", service.LoadBalancer.Servers[0].URL)
	})

	t.Run("Edge: the prefix is the one the broker serves its console under", func(t *testing.T) {
		raw, err := os.ReadFile(brokerConfigFile)
		require.NoError(t, err)
		assert.Contains(t, string(raw), consolePrefixConf)
	})

	t.Run("Edge: no other router reaches the broker's console", func(t *testing.T) {
		for name, other := range doc.HTTP.Routers {
			if name != "rabbitmq" {
				assert.NotEqualf(t, "rabbitmq", other.Service, "router %s must not route to the broker", name)
			}
		}
	})
}

func TestOperatorRoutesKeepTheirGate(t *testing.T) {
	doc := readRoutes(t)

	t.Run("Edge: every operator route but the OAuth callback carries the gate first", func(t *testing.T) {
		checked := 0
		for name, router := range doc.HTTP.Routers {
			if !strings.HasPrefix(router.Rule, opsHostRule) || name == "oauth2-proxy" {
				continue
			}
			checked++
			require.NotEmptyf(t, router.Middlewares, "router %s must carry the sign-in gate", name)
			assert.Equalf(t, "oauth", router.Middlewares[0], "router %s must be gated before anything else", name)
			assert.Containsf(t, router.Middlewares, "security-headers", "router %s must carry the security headers", name)
		}
		require.GreaterOrEqual(t, checked, 5, "guard: the four consoles and the home must be checked")
	})

	tests := []struct {
		name    string
		router  string
		rule    string
		service string
	}{
		{name: "Happy path: grafana is unchanged", router: "grafana", rule: opsHostRule + " && PathPrefix(`/grafana`)", service: "grafana"},
		{name: "Happy path: prometheus is unchanged", router: "prometheus", rule: opsHostRule + " && PathPrefix(`/prometheus`)", service: "prometheus"},
		{name: "Happy path: mongo-express is unchanged", router: "mongo-express", rule: opsHostRule + " && PathPrefix(`/mongo`)", service: "mongo-express"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router, ok := doc.HTTP.Routers[tc.router]
			require.True(t, ok)
			assert.Equal(t, tc.rule, router.Rule)
			assert.Equal(t, tc.service, router.Service)
			assert.Equal(t, []string{"oauth", "security-headers"}, router.Middlewares)
		})
	}
}

func TestPipelineDashboardStaysBehindTheOperatorsRoute(t *testing.T) {
	doc := readRoutes(t)
	compose := readCompose(t)

	t.Run("Happy path: the dashboard host is on the operator's domain behind the gate", func(t *testing.T) {
		router, ok := doc.HTTP.Routers["grafana"]
		require.True(t, ok)
		assert.Contains(t, router.Rule, opsHostRule)
		assert.Equal(t, []string{"oauth", "security-headers"}, router.Middlewares)
	})

	t.Run("Edge: every router that reaches the dashboard host carries the gate first", func(t *testing.T) {
		reached := 0
		for name, router := range doc.HTTP.Routers {
			if router.Service != "grafana" {
				continue
			}
			reached++
			require.NotEmptyf(t, router.Middlewares, "router %s reaches the dashboard host and must carry the gate", name)
			assert.Equalf(t, "oauth", router.Middlewares[0], "router %s must gate before anything else", name)
		}
		assert.GreaterOrEqual(t, reached, 1, "guard: at least the dashboard's own router must be checked")
	})

	t.Run("Edge: the dashboard host publishes no port of its own", func(t *testing.T) {
		assert.Empty(t, compose.Services["grafana"].Ports)
	})

	t.Run("Happy path: the pipeline's dashboard directory is provisioned read-only", func(t *testing.T) {
		assert.Contains(t, compose.Services["grafana"].Volumes, "./grafana/dashboards:/var/lib/grafana/dashboards:ro")
	})
}

const apiHostRule = "Host(`{{ env \"API_DOMAIN\" }}`)"

func TestPublicProbeExposure(t *testing.T) {
	routes := readRoutes(t)

	t.Run("Happy path: the public api router excludes /metrics and /ready", func(t *testing.T) {
		router, ok := routes.HTTP.Routers["app"]
		require.True(t, ok)
		assert.Equal(t, apiHostRule+" && !PathPrefix(`/metrics`) && !PathPrefix(`/ready`)", router.Rule)
	})

	t.Run("Edge: no router other than the api catch-all matches /ready", func(t *testing.T) {
		for name, router := range routes.HTTP.Routers {
			if name == "app" || name == "staging-app" || !strings.Contains(router.Rule, "API_DOMAIN") {
				continue
			}
			assert.NotContainsf(t, router.Rule, "/ready", "router %s must not expose /ready", name)
		}
	})

	t.Run("Happy path: /health is public behind the probe rate limit", func(t *testing.T) {
		router, ok := routes.HTTP.Routers["app-health"]
		require.True(t, ok, "the edge must define an app-health router")
		assert.Equal(t, apiHostRule+" && Path(`/health`)", router.Rule)
		assert.Equal(t, "app", router.Service)
		assert.Equal(t, []string{"probe-rate-limit"}, router.Middlewares)
	})

	t.Run("Edge: the health router outranks the api catch-all", func(t *testing.T) {
		raw, err := os.ReadFile(dynamicFile)
		require.NoError(t, err)
		var doc struct {
			HTTP struct {
				Routers map[string]struct {
					Priority int `yaml:"priority"`
				} `yaml:"routers"`
				Middlewares map[string]struct {
					RateLimit struct {
						Average int    `yaml:"average"`
						Period  string `yaml:"period"`
						Burst   int    `yaml:"burst"`
					} `yaml:"rateLimit"`
				} `yaml:"middlewares"`
			} `yaml:"http"`
		}
		require.NoError(t, yaml.Unmarshal(raw, &doc))

		assert.Greater(t, doc.HTTP.Routers["app-health"].Priority, doc.HTTP.Routers["app"].Priority)

		limit := doc.HTTP.Middlewares["probe-rate-limit"].RateLimit
		assert.Equal(t, 100, limit.Average)
		assert.Equal(t, "1s", limit.Period)
		assert.Equal(t, 200, limit.Burst)
	})
}

func TestEdgeLeavesTheApexDomainToItsOwnHost(t *testing.T) {
	routes := readRoutes(t)

	t.Run("Edge: no router claims the apex domain or its www name", func(t *testing.T) {
		require.NotEmpty(t, routes.HTTP.Routers, "guard: the edge must define routers")
		for name, router := range routes.HTTP.Routers {
			assert.NotContainsf(t, router.Rule, "ROOT_DOMAIN", "router %s must not claim the apex domain", name)
		}
	})

	t.Run("Edge: the proxy no longer receives the apex domain", func(t *testing.T) {
		traefik, ok := readCompose(t).Services["traefik"]
		require.True(t, ok, "guard: the traefik service must exist")
		assert.NotContains(t, traefik.Environment, "ROOT_DOMAIN")
	})
}
