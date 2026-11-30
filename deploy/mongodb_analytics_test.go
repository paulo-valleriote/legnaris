package deploy_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const analyticsDashboardFile = "grafana/dashboards/product-analytics.json"

type analyticsDashboard struct {
	UID    string `json:"uid"`
	Panels []struct {
		Title   string `json:"title"`
		Targets []struct {
			Collection string `json:"collection"`
			QueryText  string `json:"queryText"`
			Datasource struct {
				UID  string `json:"uid"`
				Type string `json:"type"`
			} `json:"datasource"`
		} `json:"targets"`
	} `json:"panels"`
}

func readAnalyticsDashboard(t *testing.T) analyticsDashboard {
	t.Helper()
	raw, err := os.ReadFile(analyticsDashboardFile)
	require.NoError(t, err)
	var dashboard analyticsDashboard
	require.NoError(t, json.Unmarshal(raw, &dashboard))
	return dashboard
}

func TestProductAnalyticsDashboard(t *testing.T) {
	dashboard := readAnalyticsDashboard(t)

	t.Run("Happy path: the dashboard is stable and reads the MongoDB datasource", func(t *testing.T) {
		assert.Equal(t, "product-analytics", dashboard.UID)
		require.NotEmpty(t, dashboard.Panels)
		for _, panel := range dashboard.Panels {
			assert.NotEmpty(t, panel.Title)
			require.NotEmpty(t, panel.Targets)
			for _, target := range panel.Targets {
				assert.Equal(t, "mongodb-analytics", target.Datasource.UID)
				assert.Equal(t, "haohanyang-mongodb-datasource", target.Datasource.Type)
				assert.Contains(t, []string{
					"analytics_generation_events", "analytics_activation",
					"analytics_campaign_members", "analytics_chat_messages",
				}, target.Collection)
				assert.NotEmpty(t, target.QueryText)
				assert.NotContains(t, target.QueryText, `"users"`)
				assert.NotContains(t, target.QueryText, `"sheets"`)
				assert.NotContains(t, target.QueryText, `"campaigns"`)
				assert.NotContains(t, target.QueryText, `"campaign_chat_messages"`)
				assert.NotContains(t, target.QueryText, `"email"`)
				assert.NotContains(t, target.QueryText, `"username"`)
				assert.NotContains(t, target.QueryText, `"text"`)
			}
		}
	})

	t.Run("Happy path: the panels map to ADR 0014 and the view fields", func(t *testing.T) {
		for _, title := range []string{
			"Activation 24h by plan",
			"Activation 24h by template",
			"Generation adoption 7d by plan",
			"Quota exhausted by plan/day",
			"Generation success and failure",
			"Generation failures by error_code",
			"Retention D1/D7/D28 by weekly cohort",
			"Campaign and chat usage weekly",
		} {
			found := false
			for _, panel := range dashboard.Panels {
				found = found || panel.Title == title
			}
			assert.Truef(t, found, "missing panel %s", title)
		}
	})
}

func TestMongoAnalyticsDatasourceAndPlugin(t *testing.T) {
	raw, err := os.ReadFile("grafana/provisioning/datasources/datasources.yml")
	require.NoError(t, err)
	var provisioning struct {
		Datasources []struct {
			Name     string            `yaml:"name"`
			Type     string            `yaml:"type"`
			UID      string            `yaml:"uid"`
			Editable bool              `yaml:"editable"`
			JSONData map[string]string `yaml:"jsonData"`
			Secure   map[string]string `yaml:"secureJsonData"`
		} `yaml:"datasources"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &provisioning))
	found := false
	for _, datasource := range provisioning.Datasources {
		if datasource.UID != "mongodb-analytics" {
			continue
		}
		found = true
		assert.Equal(t, "haohanyang-mongodb-datasource", datasource.Type)
		assert.False(t, datasource.Editable)
		assert.Equal(t, "legnaris", datasource.JSONData["database"])
		assert.Equal(t, "legnaris_analytics", datasource.JSONData["username"])
		assert.Equal(t, "${MONGO_ANALYTICS_PASSWORD}", datasource.Secure["password"])
	}
	assert.True(t, found, "mongodb-analytics datasource missing")

	compose := readCompose(t)
	plugins, ok := compose.Services["grafana-plugins"]
	require.True(t, ok, "grafana-plugins service missing")
	command := strings.Join(plugins.Command, "\n")
	assert.Contains(t, command, "0.5.0")
	assert.Contains(t, command, "haohanyang-mongodb-datasource")
	assert.Contains(t, plugins.Volumes, "grafana_plugins:/plugins")
	grafana := compose.Services["grafana"]
	assert.Contains(t, grafana.Volumes, "grafana_plugins:/var/lib/grafana/plugins")
	assert.Equal(t, "haohanyang-mongodb-datasource", grafana.Environment["GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS"])
	assert.Equal(t, "${MONGO_ANALYTICS_PASSWORD:-}", grafana.Environment["MONGO_ANALYTICS_PASSWORD"])
	assert.Contains(t, grafana.DependsOn, "grafana-plugins")

	envExample, err := os.ReadFile(".env.example")
	require.NoError(t, err)
	assert.Contains(t, string(envExample), "# MONGO_ANALYTICS_PASSWORD=")
	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)
	for _, text := range []string{"analyticsReader", "analytics_generation_events", "analytics_activation", "analytics_campaign_members", "analytics_chat_messages", "passwordPrompt", "MONGO_ANALYTICS_PASSWORD"} {
		assert.Contains(t, string(readme), text)
	}
}
