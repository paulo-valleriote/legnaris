package app_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"legnaris/backend/internal/license"
	"legnaris/backend/shared/response"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_Licenses(t *testing.T) {
	h, _ := newIntegrationRouter(t)

	rec := doRequest(t, h, http.MethodGet, "/licenses", "")

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body response.Success[[]license.Section]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Data, 2)
	assert.Equal(t, license.CCBY4, body.Data[0].ID)
	assert.Equal(t, license.ORC, body.Data[1].ID)
	assert.Contains(t, body.Data[1].Notice, "TX 9-307-067")
	assert.Contains(t, body.Data[1].Attribution, "Basic Roleplaying: Universal Game Engine")
}
