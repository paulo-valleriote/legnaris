package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	analyticsaggregates "legnaris/backend/internal/analytics/aggregates"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAggregateStore struct{}

func (fakeAggregateStore) Query(context.Context, analyticsaggregates.Request) (any, error) {
	return map[string]any{"question": "activation"}, nil
}

func TestAnalyticsMuxMountsTheInternalAggregatesPath(t *testing.T) {
	mux := analyticsMux(http.NotFoundHandler(), analyticsaggregates.NewHandler(
		fakeAggregateStore{},
		analyticsaggregates.Options{Token: "test-token"},
	))

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/internal/analytics/activation", nil)
	request.Header.Set(analyticsaggregates.TokenHeader, "test-token")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)

	missing := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/internal/analytics/activation", nil)
	response = httptest.NewRecorder()
	mux.ServeHTTP(response, missing)
	assert.Equal(t, http.StatusNotFound, response.Code)
}

func TestServeMetrics(t *testing.T) {
	t.Run("Error: an invalid listen address is refused", func(t *testing.T) {
		shutdown, err := serveMetrics("not an address", http.NewServeMux())
		require.Error(t, err)
		require.Nil(t, shutdown)
	})
}
