package deploy_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestGrafanaVersionSupportsInfinity(t *testing.T) {
	prod := readCompose(t)
	assert.Equal(t, "grafana/grafana:12.4.16", prod.Services["grafana"].Image)

	raw, err := os.ReadFile("docker-compose.dev-observability.yml")
	require.NoError(t, err)
	var dev composeDoc
	require.NoError(t, yaml.Unmarshal(raw, &dev))
	assert.Equal(t, "grafana/grafana:12.4.16", dev.Services["grafana"].Image)

	assert.NotContains(t, prod.Services["grafana"].Image, "11.4.0")
	assert.NotContains(t, dev.Services["grafana"].Image, "11.4.0")

	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)
	for _, text := range []string{"12.4.16", "Infinity", ">=11.6", "restore", "11.4.0"} {
		assert.Contains(t, string(readme), text)
	}
}
