package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"legnaris/backend/internal/campaign"
	"legnaris/backend/shared/response"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_CampaignPasswordCeiling(t *testing.T) {
	h, mdb, _ := newIntegrationStack(t, map[string]string{"CAMPAIGN_JOIN_PASSWORD_RATE_LIMIT_ATTEMPTS": "2"})
	gmToken, _ := newAuthUser(t, h, mdb, "ceiling-gm@example.com", "ceiling-gm")

	createRec := doAuthRequest(t, h, gmToken, http.MethodPost, "/campaigns", `{"name":"Ceiling","game_system":"fifth"}`)
	require.Equal(t, http.StatusCreated, createRec.Code, createRec.Body.String())
	var created response.Success[campaign.View]
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	passwordRec := doAuthRequest(t, h, gmToken, http.MethodPut, "/campaigns/"+created.Data.ID+"/password", `{"password":"table-secret"}`)
	require.Equal(t, http.StatusOK, passwordRec.Code, passwordRec.Body.String())

	join := func(name, password string) int {
		token, _ := newAuthUser(t, h, mdb, name+"@example.com", name)
		rec := doAuthRequest(t, h, token, http.MethodPost, "/campaigns/join",
			fmt.Sprintf(`{"code":%q,"password":%q}`, created.Data.InviteCode, password))
		return rec.Code
	}

	t.Run("Error: guesses from different accounts hit the composed campaign ceiling", func(t *testing.T) {
		assert.Equal(t, http.StatusNotFound, join("ceiling-one", "wrong-secret"))
		assert.Equal(t, http.StatusNotFound, join("ceiling-two", "wrong-secret"))
		assert.Equal(t, http.StatusTooManyRequests, join("ceiling-three", "table-secret"))
	})
}
