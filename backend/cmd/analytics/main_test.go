package main

import (
	"context"
	"net/http"
	"testing"

	"legnaris/backend/shared/env"

	"github.com/stretchr/testify/require"
)

func TestRunRejectsAnEmptyBrokerURL(t *testing.T) {
	cfg := env.Env{}
	require.Error(t, run(context.Background(), cfg))
}

func TestServeMetrics(t *testing.T) {
	t.Run("Error: an invalid listen address is refused", func(t *testing.T) {
		shutdown, err := serveMetrics("not an address", http.NewServeMux())
		require.Error(t, err)
		require.Nil(t, shutdown)
	})
}
