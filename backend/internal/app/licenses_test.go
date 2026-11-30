package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"legnaris/backend/internal/license"
	"legnaris/backend/shared/response"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLicenseRoutes(t *testing.T) {
	router := echo.New()
	router.HTTPErrorHandler = HTTPErrorHandler
	router.GET("/licenses", NewLicenseController().List)

	t.Run("Happy path: the public endpoint serves the legal sections without a session", func(t *testing.T) {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/licenses", nil)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)

		require.Equal(t, http.StatusOK, recorder.Code)
		var body response.Success[[]license.Section]
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
		require.Len(t, body.Data, 2)

		cc := body.Data[0]
		assert.Contains(t, cc.Changes, "Legnaris adapts")
		assert.Empty(t, cc.Attribution)

		orc := body.Data[1]
		assert.Equal(t, license.ORC, orc.ID)
		assert.Empty(t, orc.Changes)
		assert.Contains(t, orc.Notice, "TX 9-307-067")
		assert.Contains(t, orc.Attribution, "Basic Roleplaying: Universal Game Engine")
	})
}
