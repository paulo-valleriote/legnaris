package deploy_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	productDashboardFile = "grafana/dashboards/product-overview.json"
	productMetricsFile   = "../context/product-metrics.md"
	productDataSourceUID = "prometheus"
)

type productDashboard struct {
	UID    string `json:"uid"`
	Title  string `json:"title"`
	Panels []struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Type        string `json:"type"`
		Datasource  struct {
			UID string `json:"uid"`
		} `json:"datasource"`
		FieldConfig struct {
			Defaults struct {
				Unit string `json:"unit"`
			} `json:"defaults"`
		} `json:"fieldConfig"`
		Targets []struct {
			Expr string `json:"expr"`
		} `json:"targets"`
	} `json:"panels"`
}

func readProductDashboard(t *testing.T) productDashboard {
	t.Helper()
	raw, err := os.ReadFile(productDashboardFile)
	require.NoError(t, err)
	var dashboard productDashboard
	require.NoError(t, json.Unmarshal(raw, &dashboard))
	return dashboard
}

func TestProductOverviewDashboard(t *testing.T) {
	dashboard := readProductDashboard(t)

	t.Run("Happy path: the dashboard is stable and provisioned from the repository", func(t *testing.T) {
		assert.Equal(t, "product-overview", dashboard.UID)
		assert.NotEmpty(t, dashboard.Title)
		entries, err := filepath.Glob(filepath.Join(dashboardsDir, "*.json"))
		require.NoError(t, err)
		assert.Contains(t, entries, productDashboardFile)
	})

	t.Run("Happy path: every panel is titled, typed, uniquely numbered and uses the Prometheus datasource", func(t *testing.T) {
		require.NotEmpty(t, dashboard.Panels)
		ids := map[int]bool{}
		for _, panel := range dashboard.Panels {
			assert.NotEmpty(t, panel.Title)
			assert.NotEmpty(t, panel.Type)
			assert.NotEmpty(t, panel.Description)
			assert.False(t, ids[panel.ID], "duplicate panel id %d", panel.ID)
			ids[panel.ID] = true
			assert.Equal(t, productDataSourceUID, panel.Datasource.UID)
			if panel.ID == 1 || panel.ID == 5 {
				assert.Equal(t, "percentunit", panel.FieldConfig.Defaults.Unit)
			}
			require.NotEmpty(t, panel.Targets)
			for _, target := range panel.Targets {
				assert.NotEmpty(t, target.Expr)
				assert.NotContains(t, target.Expr, "by (user_id)")
				assert.NotContains(t, target.Expr, "by (actor_id)")
				assert.NotContains(t, target.Expr, "email")
				assert.NotContains(t, target.Expr, "username")
				assert.NotContains(t, target.Expr, "sheet_name")
			}
		}
	})

	t.Run("Happy path: the panels read the series named in ADR 0014", func(t *testing.T) {
		queries := ""
		for _, panel := range dashboard.Panels {
			for _, target := range panel.Targets {
				queries += target.Expr + "\n"
			}
		}
		for _, series := range []string{
			"legnaris_funnel_first_sheet_within_24h_ratio",
			"legnaris_generation_cap_used",
			"legnaris_generation_cap_limit",
			"legnaris_gen_ai_client_operation_duration_seconds_count",
			"legnaris_gen_ai_invalid_output_total",
			"legnaris_http_requests_total",
		} {
			assert.Contains(t, queries, series)
		}
		assert.Contains(t, queries, `path="/generations"`)
		assert.Contains(t, queries, `status="429"`)
	})

	t.Run("Happy path: the funnel activation panels point to ADR 0014 Q1", func(t *testing.T) {
		raw, err := os.ReadFile("grafana/dashboards/legnaris-funnel.json")
		require.NoError(t, err)
		var funnel productDashboard
		require.NoError(t, json.Unmarshal(raw, &funnel))
		found := 0
		for _, panel := range funnel.Panels {
			if strings.Contains(panel.Description, "ADR 0014 Q1") {
				found++
				assert.Equal(t, strings.TrimSpace(panel.Description), panel.Description)
			}
		}
		assert.GreaterOrEqual(t, found, 4)
	})

	t.Run("Happy path: the Prometheus datasource uid matches the provisioning", func(t *testing.T) {
		datasources, err := os.ReadFile("grafana/provisioning/datasources/datasources.yml")
		require.NoError(t, err)
		assert.Contains(t, string(datasources), "uid: "+productDataSourceUID)
	})
}

func TestProductMetricsADR(t *testing.T) {
	raw, err := os.ReadFile(productMetricsFile)
	require.NoError(t, err)
	adr := string(raw)

	t.Run("Happy path: the ADR is titled and carries the seven catalog questions", func(t *testing.T) {
		assert.Contains(t, adr, "# ADR 0014 - Product metrics catalog")
		for _, question := range []string{
			"Activation within 24 h, by plan",
			"Activation within 24 h, by template",
			"Generation adoption in 7 days, by plan",
			"Generation success and failure types",
			"Quota exhausted by plan and day",
			"Retention D1/D7/D28 by weekly cohort",
			"Campaign and chat usage, weekly",
		} {
			assert.Contains(t, adr, question)
		}
	})

	t.Run("Happy path: each question has a formula, window, source, exclusions and panel", func(t *testing.T) {
		for _, field := range []string{"**Formula**", "**Window**", "**Source**", "**Exclusions**", "**Panel**"} {
			assert.Contains(t, adr, field)
		}
		assert.Contains(t, adr, "Suppression")
		assert.Contains(t, adr, "fewer than 5")
		assert.Contains(t, adr, "12 months")
		assert.GreaterOrEqual(t, strings.Count(adr, "**Exclusions**"), 7)
	})

	t.Run("Happy path: the 460 Mongo panels are specified for the 460 dashboard", func(t *testing.T) {
		for _, pending := range []string{
			"Activation 24h by plan",
			"Activation 24h by template",
			"Generation adoption 7d by plan",
			"Generation success and failure",
			"Generation failures by error_code",
			"Quota exhausted by plan/day",
			"Retention D1/D7/D28 by weekly cohort",
			"Campaign and chat usage weekly",
		} {
			assert.Contains(t, adr, pending)
		}
		assert.Contains(t, adr, "LGN-460")
	})
}
