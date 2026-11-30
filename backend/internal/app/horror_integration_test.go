package app_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"legnaris/backend/internal/license"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/response"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_HorrorTemplate(t *testing.T) {
	h, mdb := newIntegrationStackAllowingDrafts(t)
	token, _ := newAuthUser(t, h, mdb, "horror@example.com", "horror")

	t.Run("Happy path: the catalog exposes the ORC license", func(t *testing.T) {
		rec := doAuthRequest(t, h, token, http.MethodGet, "/templates/"+template.DefaultTemplates()[0].ID, "")
		assert.Equal(t, http.StatusOK, rec.Code)

		rec = doAuthRequest(t, h, token, http.MethodGet, "/templates/horror_v1", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var body response.Success[template.TemplateDTO]
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "horror_v1", body.Data.ID)
		assert.Equal(t, license.ORC, body.Data.License)
		assert.False(t, body.Data.Default)
	})

	t.Run("Happy path: character, NPC and enemy sheets are created with the name leaf", func(t *testing.T) {
		for _, tc := range []struct {
			kind     string
			name     string
			testName string
		}{
			{kind: "character", name: "Anna the Survivor", testName: "Happy path: character"},
			{kind: "npc", name: "The Caretaker", testName: "Happy path: npc"},
			{kind: "enemy", name: "The Thing Below", testName: "Happy path: enemy"},
		} {
			t.Run(tc.testName, func(t *testing.T) {
				created := createFifthSheet(t, h, token, "horror_v1", tc.kind, tc.name)

				assert.Equal(t, tc.name, created.Name)
				assert.Equal(t, "horror_v1", created.TemplateID)
				assert.Equal(t, tc.kind, created.Kind)
				identity := created.Data["identity"].(map[string]any)
				assert.Equal(t, tc.name, identity["characterName"])
				derived := created.Data["derived"].(map[string]any)
				assert.InDelta(t, 10.0, derived["hitPoints"], 1e-9)
				assert.InDelta(t, 10.0, derived["magicPoints"], 1e-9)
				assert.InDelta(t, 50.0, derived["sanity"], 1e-9)
			})
		}
	})
}
