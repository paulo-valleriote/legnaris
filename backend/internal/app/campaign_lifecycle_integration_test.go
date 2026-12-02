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

func TestIntegration_CampaignLifecycle(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	gmToken, _ := newAuthUser(t, h, mdb, "campaign-gm@example.com", "campaign-gm")
	playerToken, _ := newAuthUser(t, h, mdb, "campaign-player@example.com", "campaign-player")

	createRec := doAuthRequest(t, h, gmToken, http.MethodPost, "/campaigns", `{"name":"The Road Wardens","game_system":"fifth"}`)
	require.Equal(t, http.StatusCreated, createRec.Code, createRec.Body.String())

	var created response.Success[campaign.View]
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	campaignID := created.Data.ID
	require.NotEmpty(t, campaignID)
	require.NotEmpty(t, created.Data.InviteCode)

	passwordRec := doAuthRequest(t, h, gmToken, http.MethodPut, "/campaigns/"+campaignID+"/password", `{"password":"table-secret"}`)
	require.Equal(t, http.StatusOK, passwordRec.Code, passwordRec.Body.String())

	missingPassword := doAuthRequest(t, h, playerToken, http.MethodPost, "/campaigns/join",
		fmt.Sprintf(`{"code":%q}`, created.Data.InviteCode))
	require.Equal(t, http.StatusForbidden, missingPassword.Code, missingPassword.Body.String())
	assert.Contains(t, missingPassword.Body.String(), "PASSWORD_REQUIRED")

	joinRec := doAuthRequest(t, h, playerToken, http.MethodPost, "/campaigns/join",
		fmt.Sprintf(`{"code":%q,"password":"table-secret"}`, created.Data.InviteCode))
	require.Equal(t, http.StatusOK, joinRec.Code, joinRec.Body.String())

	var joined response.Success[campaign.View]
	require.NoError(t, json.Unmarshal(joinRec.Body.Bytes(), &joined))
	assert.Equal(t, campaign.RolePlayer, joined.Data.ViewerRole)

	character := createFifthSheet(t, h, playerToken, "fifth_character_v1", "character", "Aria")
	linkRec := doAuthRequest(t, h, playerToken, http.MethodPut, "/campaigns/"+campaignID+"/character",
		fmt.Sprintf(`{"sheet_id":%q}`, character.ID))
	require.Equal(t, http.StatusOK, linkRec.Code, linkRec.Body.String())

	npc := createFifthSheet(t, h, gmToken, "fifth_stat_block_v1", "npc", "Brom the Ooze")
	npcLinkRec := doAuthRequest(t, h, gmToken, http.MethodPut, "/campaigns/"+campaignID+"/npcs",
		fmt.Sprintf(`{"sheet_id":%q}`, npc.ID))
	require.Equal(t, http.StatusOK, npcLinkRec.Code, npcLinkRec.Body.String())

	revealRec := doAuthRequest(t, h, gmToken, http.MethodPut, "/campaigns/"+campaignID+"/npcs/"+npc.ID+"/reveal", "")
	require.Equal(t, http.StatusOK, revealRec.Code, revealRec.Body.String())

	playerNpcsRec := doAuthRequest(t, h, playerToken, http.MethodGet, "/campaigns/"+campaignID+"/npcs", "")
	require.Equal(t, http.StatusOK, playerNpcsRec.Code, playerNpcsRec.Body.String())

	var playerNpcs response.Success[[]campaign.NpcLinkView]
	require.NoError(t, json.Unmarshal(playerNpcsRec.Body.Bytes(), &playerNpcs))
	require.Len(t, playerNpcs.Data, 1)
	assert.Equal(t, npc.ID, playerNpcs.Data[0].SheetID)
	assert.True(t, playerNpcs.Data[0].Revealed)

	playerNpcRead := doAuthRequest(t, h, playerToken, http.MethodGet, "/campaigns/"+campaignID+"/npcs/"+npc.ID, "")
	assert.Equal(t, http.StatusNotFound, playerNpcRead.Code, "the player must not read the NPC sheet")

	gmSheetsRec := doAuthRequest(t, h, gmToken, http.MethodGet, "/campaigns/"+campaignID+"/sheets", "")
	require.Equal(t, http.StatusOK, gmSheetsRec.Code, gmSheetsRec.Body.String())

	var linked response.Success[[]campaign.LinkedSheetSummary]
	require.NoError(t, json.Unmarshal(gmSheetsRec.Body.Bytes(), &linked))
	require.Len(t, linked.Data, 1)
	assert.Equal(t, character.ID, linked.Data[0].ID)
	assert.Equal(t, "Aria", linked.Data[0].Name)

	playerSheetsRec := doAuthRequest(t, h, playerToken, http.MethodGet, "/campaigns/"+campaignID+"/sheets", "")
	assert.Equal(t, http.StatusForbidden, playerSheetsRec.Code, "only the GM lists the linked sheets")
	assert.Contains(t, playerSheetsRec.Body.String(), "CAMPAIGN_FORBIDDEN")

	gmNpcRead := doAuthRequest(t, h, gmToken, http.MethodGet, "/campaigns/"+campaignID+"/npcs/"+npc.ID, "")
	require.Equal(t, http.StatusOK, gmNpcRead.Code, gmNpcRead.Body.String())
}
