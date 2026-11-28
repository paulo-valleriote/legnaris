package deploy_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const stagingComposeFile = "docker-compose.staging.yml"

type limitsDoc struct {
	Services map[string]struct {
		MemLimit any      `yaml:"mem_limit"`
		CPUs     any      `yaml:"cpus"`
		Profiles []string `yaml:"profiles"`
		Networks any      `yaml:"networks"`
	} `yaml:"services"`
}

func readLimits(t *testing.T, path string) limitsDoc {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoErrorf(t, err, "read %s", path)
	var doc limitsDoc
	require.NoErrorf(t, yaml.Unmarshal(raw, &doc), "parse %s", path)
	return doc
}

func networkNames(v any) []string {
	switch n := v.(type) {
	case []any:
		out := make([]string, 0, len(n))
		for _, x := range n {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case map[string]any:
		out := make([]string, 0, len(n))
		for k := range n {
			out = append(out, k)
		}
		return out
	}
	return nil
}

func TestEveryServiceHasResourceCeilings(t *testing.T) {
	prod := readLimits(t, composeFile)
	staging := readLimits(t, stagingComposeFile)

	t.Run("Happy path: every production service declares mem_limit and cpus", func(t *testing.T) {
		for name, svc := range prod.Services {
			assert.NotNilf(t, svc.MemLimit, "%s must declare mem_limit", name)
			assert.NotNilf(t, svc.CPUs, "%s must declare cpus", name)
		}
	})

	t.Run("Happy path: every service staging runs declares its own lower ceilings", func(t *testing.T) {
		for name := range prod.Services {
			svc, ok := staging.Services[name]
			require.Truef(t, ok, "staging override must mention %s (limits or the production-only profile)", name)
			if len(svc.Profiles) > 0 {
				continue
			}
			assert.NotNilf(t, svc.MemLimit, "staging %s must declare mem_limit", name)
			assert.NotNilf(t, svc.CPUs, "staging %s must declare cpus", name)
		}
	})
}

func TestStagingStaysIsolated(t *testing.T) {
	prod := readLimits(t, composeFile)
	staging := readLimits(t, stagingComposeFile)

	t.Run("Happy path: the shared edge, sign-in for ops and observability stay production-only", func(t *testing.T) {
		for _, name := range []string{"traefik", "prometheus", "loki", "alloy", "grafana", "mongo-express", "mongodb-exporter"} {
			assert.Equalf(t, []string{"production-only"}, staging.Services[name].Profiles, "staging must not run %s", name)
		}
	})

	t.Run("Edge: no data store joins the shared network", func(t *testing.T) {
		for _, name := range []string{"mongodb", "redis", "rabbitmq"} {
			assert.NotContainsf(t, networkNames(prod.Services[name].Networks), "staging-edge", "production %s", name)
			assert.NotContainsf(t, networkNames(staging.Services[name].Networks), "staging-edge", "staging %s", name)
		}
	})

	t.Run("Edge: in production only Traefik and Prometheus join the shared network", func(t *testing.T) {
		for name, svc := range prod.Services {
			if name == "traefik" || name == "prometheus" {
				assert.Containsf(t, networkNames(svc.Networks), "staging-edge", "%s must reach staging", name)
				continue
			}
			assert.NotContainsf(t, networkNames(svc.Networks), "staging-edge", "production %s must stay off the shared network", name)
		}
	})
}
