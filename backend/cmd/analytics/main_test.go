package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestServeMetrics(t *testing.T) {
	t.Run("Error: an invalid listen address is refused", func(t *testing.T) {
		shutdown, err := serveMetrics("not an address", http.NewServeMux())
		require.Error(t, err)
		require.Nil(t, shutdown)
	})
}
