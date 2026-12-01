package deploy_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const (
	infinityPlugin       = "yesoreyeram-infinity-datasource"
	infinityVersion      = "4.1.8"
	analyticsDatasource  = "legnaris-analytics"
	questionsDashboard   = "product-questions"
	retentionDashboard   = "product-retention"
	infinityProvisioning = "grafana/provisioning/datasources/infinity.yml"
	devDatasources       = "dev-observability/datasources.yml"
	analyticsTokenKey    = "ANALYTICS_AGGREGATES_TOKEN"
)

type grafanaDatasources struct {
	Datasources []struct {
		Name     string `yaml:"name"`
		Type     string `yaml:"type"`
		UID      string `yaml:"uid"`
		Access   string `yaml:"access"`
		URL      string `yaml:"url"`
		Editable bool   `yaml:"editable"`
		JSONData struct {
			AllowedHosts    []string `yaml:"allowedHosts"`
			HTTPHeaderName1 string   `yaml:"httpHeaderName1"`
		} `yaml:"jsonData"`
		SecureJSONData map[string]string `yaml:"secureJsonData"`
	} `yaml:"datasources"`
}

type infinityDashboard struct {
	UID         string `json:"uid"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Panels      []struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Type        string `json:"type"`
		Datasource  struct {
			Type string `json:"type"`
			UID  string `json:"uid"`
		} `json:"datasource"`
		FieldConfig struct {
			Defaults struct {
				Custom struct {
					ShowPoints string `json:"showPoints"`
				} `json:"custom"`
			} `json:"defaults"`
		} `json:"fieldConfig"`
		Targets []struct {
			RefID        string `json:"refId"`
			Type         string `json:"type"`
			Parser       string `json:"parser"`
			Source       string `json:"source"`
			Format       string `json:"format"`
			URL          string `json:"url"`
			RootSelector string `json:"root_selector"`
			URLOptions   struct {
				Method string `json:"method"`
			} `json:"url_options"`
			Columns []struct {
				Selector string `json:"selector"`
				Text     string `json:"text"`
				Type     string `json:"type"`
			} `json:"columns"`
		} `json:"targets"`
	} `json:"panels"`
}

func readGrafanaDatasources(t *testing.T, file string) grafanaDatasources {
	t.Helper()
	raw, err := os.ReadFile(file)
	require.NoError(t, err)
	var doc grafanaDatasources
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	return doc
}

func infinityDatasource(t *testing.T, file string) grafanaDatasources {
	t.Helper()
	doc := readGrafanaDatasources(t, file)
	require.Len(t, doc.Datasources, 1)
	return doc
}

func keys(values map[string]bool) []string {
	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}
	return out
}

func readInfinityDashboard(t *testing.T, name string) (infinityDashboard, []byte) {
	t.Helper()
	file := filepath.Join(dashboardsDir, name+".json")
	raw, err := os.ReadFile(file)
	require.NoError(t, err)
	var dashboard infinityDashboard
	require.NoError(t, json.Unmarshal(raw, &dashboard))
	return dashboard, raw
}

func TestInfinityDatasourceProvisioning(t *testing.T) {
	doc := infinityDatasource(t, infinityProvisioning)
	source := doc.Datasources[0]

	t.Run("Happy path: the analytics datasource is stable and reads the internal listener", func(t *testing.T) {
		assert.Equal(t, "Infinity analytics", source.Name)
		assert.Equal(t, infinityPlugin, source.Type)
		assert.Equal(t, analyticsDatasource, source.UID)
		assert.Equal(t, "proxy", source.Access)
		assert.False(t, source.Editable)
		assert.Equal(t, "http://analytics:9102/internal/analytics", source.URL)
		assert.Equal(t, []string{"http://analytics:9102"}, source.JSONData.AllowedHosts)
		assert.Equal(t, "X-Analytics-Token", source.JSONData.HTTPHeaderName1)
	})

	t.Run("Security: the token is an environment reference, never a committed literal", func(t *testing.T) {
		assert.Equal(t, "$__env{"+analyticsTokenKey+"}", source.SecureJSONData["httpHeaderValue1"])
		assert.NotContains(t, source.URL, "token")
		assert.NotContains(t, strings.ToLower(string(source.Type)), "mongo")
		assert.Empty(t, source.SecureJSONData["basicAuthPassword"])
	})

	t.Run("Happy path: the dev stack uses the same datasource against the host listener", func(t *testing.T) {
		dev := readGrafanaDatasources(t, devDatasources)
		var found bool
		for _, candidate := range dev.Datasources {
			if candidate.UID != analyticsDatasource {
				continue
			}
			found = true
			assert.Equal(t, infinityPlugin, candidate.Type)
			assert.Equal(t, "http://host.docker.internal:9102/internal/analytics", candidate.URL)
			assert.Equal(t, "X-Analytics-Token", candidate.JSONData.HTTPHeaderName1)
			assert.Equal(t, "$__env{"+analyticsTokenKey+"}", candidate.SecureJSONData["httpHeaderValue1"])
		}
		assert.True(t, found, "the dev datasources must provision %s", analyticsDatasource)
	})
}

func TestInfinityPluginInstall(t *testing.T) {
	prod := readCompose(t)
	prodGrafana := prod.Services["grafana"].Environment

	t.Run("Happy path: both Grafana services pin the signed catalog plugin", func(t *testing.T) {
		assert.Equal(t, infinityPlugin+"@"+infinityVersion, prodGrafana["GF_PLUGINS_PREINSTALL"])
		assert.NotContains(t, prodGrafana, "GF_INSTALL_PLUGINS")
		assert.Contains(t, prod.Services["grafana"].Volumes, "./grafana/provisioning:/etc/grafana/provisioning:ro")
		assert.Contains(t, prod.Services["grafana"].Volumes, "./grafana/dashboards:/var/lib/grafana/dashboards:ro")

		raw, err := os.ReadFile("docker-compose.dev-observability.yml")
		require.NoError(t, err)
		var dev composeDoc
		require.NoError(t, yaml.Unmarshal(raw, &dev))
		assert.Equal(t, infinityPlugin+"@"+infinityVersion, dev.Services["grafana"].Environment["GF_PLUGINS_PREINSTALL"])
		assert.NotContains(t, dev.Services["grafana"].Environment, "GF_INSTALL_PLUGINS")
		assert.Contains(t, string(raw), "host.docker.internal:host-gateway")
	})

	t.Run("Security: unsigned plugins are never allowed", func(t *testing.T) {
		raw, err := os.ReadFile(composeFile)
		require.NoError(t, err)
		dev, err := os.ReadFile("docker-compose.dev-observability.yml")
		require.NoError(t, err)
		for _, text := range []string{string(raw), string(dev)} {
			lower := strings.ToLower(text)
			assert.NotContains(t, lower, "allow_loading_unsigned_plugins")
			assert.NotContains(t, lower, "allow_unsigned")
		}
		for key := range prodGrafana {
			assert.NotContains(t, strings.ToLower(key), "unsigned")
		}
	})

	t.Run("Happy path: Grafana receives the aggregate token from the deployment env", func(t *testing.T) {
		assert.Contains(t, prodGrafana[analyticsTokenKey], "${"+analyticsTokenKey)
	})
}

func TestInfinityDashboards(t *testing.T) {
	t.Run("Happy path: the two dashboards have stable uids and are provisioned from the repository", func(t *testing.T) {
		questions, _ := readInfinityDashboard(t, questionsDashboard)
		retention, _ := readInfinityDashboard(t, retentionDashboard)
		assert.Equal(t, questionsDashboard, questions.UID)
		assert.Equal(t, retentionDashboard, retention.UID)
		assert.NotEmpty(t, questions.Title)
		assert.NotEmpty(t, retention.Title)

		entries, err := filepath.Glob(filepath.Join(dashboardsDir, "*.json"))
		require.NoError(t, err)
		assert.Contains(t, entries, filepath.Join(dashboardsDir, questionsDashboard+".json"))
		assert.Contains(t, entries, filepath.Join(dashboardsDir, retentionDashboard+".json"))
	})

	for _, name := range []string{questionsDashboard, retentionDashboard} {
		t.Run("Happy path: "+name+" uses only the Infinity datasource and fixed GET queries", func(t *testing.T) {
			dashboard, raw := readInfinityDashboard(t, name)
			text := strings.ToLower(string(raw))
			assert.NotContains(t, text, "mongodb")
			assert.NotContains(t, text, "rawsql")
			assert.NotContains(t, text, "analyticsreader")
			assert.NotContains(t, text, "x-analytics-token")
			require.NotEmpty(t, dashboard.Panels)

			ids := map[int]bool{}
			questions := map[string]bool{}
			for _, panel := range dashboard.Panels {
				assert.NotEmpty(t, panel.Title)
				assert.NotEmpty(t, panel.Type)
				assert.NotContains(t, strings.ToLower(panel.Title), "rolling")
				assert.False(t, ids[panel.ID], "duplicate panel id %d", panel.ID)
				ids[panel.ID] = true
				assert.Equal(t, analyticsDatasource, panel.Datasource.UID)
				assert.Equal(t, infinityPlugin, panel.Datasource.Type)
				require.NotEmpty(t, panel.Targets)
				for _, target := range panel.Targets {
					assert.Equal(t, "json", target.Type)
					assert.Equal(t, "backend", target.Parser)
					assert.Equal(t, "url", target.Source)
					assert.Equal(t, "GET", target.URLOptions.Method)
					assert.Contains(t, []string{"table", "timeseries"}, target.Format)
					assert.True(t, strings.HasPrefix(target.URL, "/"), "target URL %q must be relative to the datasource base URL", target.URL)
					assert.NotEmpty(t, target.RootSelector)
					require.NotEmpty(t, target.Columns)
					for _, column := range target.Columns {
						assert.NotEmpty(t, column.Selector)
						assert.NotEmpty(t, column.Text)
						assert.Contains(t, []string{"string", "number", "timestamp"}, column.Type)
					}
					for _, question := range []string{"activation", "adoption", "generation", "quota", "retention", "campaign"} {
						if strings.Contains(target.URL, "/"+question) {
							questions[question] = true
						}
					}
				}
			}
			if name == questionsDashboard {
				for _, question := range []string{"activation", "adoption", "generation", "quota", "campaign"} {
					assert.True(t, questions[question], "missing %s target", question)
				}
				assert.NotContains(t, questions, "retention")
			} else {
				assert.True(t, questions["retention"])
				assert.Len(t, questions, 1)
			}
		})
	}

	t.Run("Happy path: every timeseries draws isolated points", func(t *testing.T) {
		for _, name := range []string{questionsDashboard, retentionDashboard} {
			dashboard, _ := readInfinityDashboard(t, name)
			found := 0
			for _, panel := range dashboard.Panels {
				if panel.Type != "timeseries" {
					continue
				}
				found++
				assert.Equal(t, "always", panel.FieldConfig.Defaults.Custom.ShowPoints, "panel %q", panel.Title)
			}
			assert.NotZero(t, found, "dashboard %s has no timeseries panel", name)
		}
	})

	t.Run("Happy path: the panels quote the ADR questions and their suppression", func(t *testing.T) {
		questions, _ := readInfinityDashboard(t, questionsDashboard)
		descriptions := ""
		for _, panel := range questions.Panels {
			descriptions += panel.Description + "\n"
		}
		for _, marker := range []string{"ADR 0014 Q1", "ADR 0014 Q1b", "ADR 0014 Q2", "ADR 0014 Q3", "ADR 0014 Q4", "ADR 0014 Q6", "below 5"} {
			assert.Contains(t, descriptions, marker)
		}

		retention, _ := readInfinityDashboard(t, retentionDashboard)
		require.NotEmpty(t, retention.Panels)
		assert.Contains(t, retention.Panels[0].Description, "ADR 0014 Q5")
		assert.Contains(t, retention.Panels[0].Description, "below 5")
	})

	t.Run("Happy path: the activation and generation day tables keep the documented columns", func(t *testing.T) {
		questions, _ := readInfinityDashboard(t, questionsDashboard)
		roots := map[string]bool{}
		for _, panel := range questions.Panels {
			for _, target := range panel.Targets {
				roots[target.RootSelector] = true
			}
		}
		for _, root := range []string{"days", "plans", "weeks"} {
			assert.True(t, roots[root], "missing root selector %s", root)
		}
		expressions := strings.Join(keys(roots), "\n")
		assert.Contains(t, expressions, "$d.templates")
		assert.Contains(t, expressions, "$d.errors")
	})

	t.Run("Happy path: the window variable drives the fixed windows", func(t *testing.T) {
		questions, raw := readInfinityDashboard(t, questionsDashboard)
		assert.Contains(t, string(raw), `"query": "7d,28d"`)
		found := 0
		for _, panel := range questions.Panels {
			for _, target := range panel.Targets {
				if strings.Contains(target.URL, "${window}") {
					found++
				}
			}
		}
		assert.GreaterOrEqual(t, found, len(questions.Panels))
	})
}

func TestInfinityRunbook(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)
	for _, text := range []string{
		infinityPlugin,
		infinityVersion,
		analyticsDatasource,
		questionsDashboard,
		retentionDashboard,
		"host.docker.internal:9102",
		"X-Analytics-Token",
	} {
		assert.Contains(t, string(readme), text)
	}

	analytics, err := os.ReadFile("../context/analytics.md")
	require.NoError(t, err)
	for _, text := range []string{questionsDashboard, retentionDashboard, analyticsDatasource} {
		assert.Contains(t, string(analytics), text)
	}

	metrics, err := os.ReadFile("../context/product-metrics.md")
	require.NoError(t, err)
	assert.Contains(t, string(metrics), "Infinity")
}
