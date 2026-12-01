package app

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmbeddedOpenAPIMatchesRepository(t *testing.T) {
	raw, err := os.ReadFile("../../../api/openapi.yaml")
	require.NoError(t, err)
	require.Equal(t, raw, openAPISpec)
}
