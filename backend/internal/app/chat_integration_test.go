package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"legnaris/backend/internal/campaign"
	"legnaris/backend/internal/chat"
	"legnaris/backend/internal/realtime"
	"legnaris/backend/shared/response"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeRealtime(t *testing.T, conn *websocket.Conn, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	require.NoError(t, err)
	require.NoError(t, conn.Write(t.Context(), websocket.MessageText, data))
}

func TestIntegration_ChatSendHistoryAndResume(t *testing.T) {
	h, mdb, modules := newIntegrationStack(t, nil)
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	t.Cleanup(func() { _ = modules.Close() })

	gmToken, _ := newAuthUser(t, h, mdb, "chat-gm@example.com", "chat-gm")
	rec := doAuthRequest(t, h, gmToken, http.MethodPost, "/campaigns", `{"name":"Chat Table","game_system":"fifth"}`)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created response.Success[campaign.View]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	campaignID := created.Data.ID
	require.NotEmpty(t, campaignID)
	require.NotEmpty(t, created.Data.InviteCode)

	gmTicket := issueRealtimeTicket(t, server.URL, gmToken)
	gmConn, status, err := dialRealtime(t, server.URL, gmTicket.Value, "http://localhost:5173")
	require.NoError(t, err)
	require.Equal(t, http.StatusSwitchingProtocols, status)
	t.Cleanup(func() { _ = gmConn.CloseNow() })
	_ = readRealtime[realtime.ReadyEvent](t, gmConn)
	writeRealtime(t, gmConn, realtime.ClientEnvelope{Type: realtime.ClientSubscribe, CampaignID: campaignID})
	gmSubscribed := readRealtime[realtime.SubscribedEvent](t, gmConn)
	assert.Equal(t, "gm", gmSubscribed.Member.Role)

	writeRealtime(t, gmConn, realtime.ClientEnvelope{
		Type:       realtime.ClientSend,
		CampaignID: campaignID,
		ClientID:   "gm-before",
		Text:       "before the player joined",
	})
	before := readRealtime[chat.MessageEvent](t, gmConn)
	assert.Equal(t, "before the player joined", before.Message.Text)

	time.Sleep(10 * time.Millisecond)
	playerToken, _ := newAuthUser(t, h, mdb, "chat-player@example.com", "chat-player")
	rec = doAuthRequest(t, h, playerToken, http.MethodPost, "/campaigns/join", fmt.Sprintf(`{"code":%q}`, created.Data.InviteCode))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	playerTicket := issueRealtimeTicket(t, server.URL, playerToken)
	playerConn, status, err := dialRealtime(t, server.URL, playerTicket.Value, "http://localhost:5173")
	require.NoError(t, err)
	require.Equal(t, http.StatusSwitchingProtocols, status)
	t.Cleanup(func() { _ = playerConn.CloseNow() })
	_ = readRealtime[realtime.ReadyEvent](t, playerConn)
	writeRealtime(t, playerConn, realtime.ClientEnvelope{Type: realtime.ClientSubscribe, CampaignID: campaignID})
	playerSubscribed := readRealtime[realtime.SubscribedEvent](t, playerConn)
	assert.Equal(t, "player", playerSubscribed.Member.Role)

	rec = doAuthRequest(t, h, playerToken, http.MethodGet, "/campaigns/"+campaignID+"/chat/messages", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var initial response.Success[chat.HistoryView]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &initial))
	assert.Empty(t, initial.Data.Messages)

	writeRealtime(t, gmConn, realtime.ClientEnvelope{Type: realtime.ClientSend, CampaignID: campaignID, ClientID: "gm-one", Text: "one"})
	oneForGM := readRealtime[chat.MessageEvent](t, gmConn)
	oneForPlayer := readRealtime[chat.MessageEvent](t, playerConn)
	assert.Equal(t, "one", oneForGM.Message.Text)
	assert.Equal(t, "gm-one", oneForGM.ClientID)
	assert.Equal(t, "chat-gm", oneForPlayer.Message.Author.Username)
	assert.Equal(t, "gm", oneForPlayer.Message.Author.Role)

	writeRealtime(t, gmConn, realtime.ClientEnvelope{Type: realtime.ClientSend, CampaignID: campaignID, ClientID: "gm-two", Text: "two"})
	twoForGM := readRealtime[chat.MessageEvent](t, gmConn)
	twoForPlayer := readRealtime[chat.MessageEvent](t, playerConn)
	assert.Equal(t, "two", twoForGM.Message.Text)
	assert.Equal(t, "two", twoForPlayer.Message.Text)

	rec = doAuthRequest(t, h, playerToken, http.MethodGet, "/campaigns/"+campaignID+"/chat/messages", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var history response.Success[chat.HistoryView]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &history))
	require.Len(t, history.Data.Messages, 2)
	assert.Equal(t, "one", history.Data.Messages[0].Text)
	assert.Equal(t, "two", history.Data.Messages[1].Text)
	assert.False(t, history.Data.HasMore)

	rec = doAuthRequest(t, h, playerToken, http.MethodGet, "/campaigns/"+campaignID+"/chat/messages?before="+twoForPlayer.Message.ID+"&limit=1", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var older response.Success[chat.HistoryView]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &older))
	require.Len(t, older.Data.Messages, 1)
	assert.Equal(t, "one", older.Data.Messages[0].Text)
	assert.False(t, older.Data.HasMore)

	writeRealtime(t, playerConn, realtime.ClientEnvelope{
		Type:       realtime.ClientResume,
		CampaignID: campaignID,
		After:      oneForPlayer.Message.ID,
	})
	resumed := readRealtime[chat.MessagesEvent](t, playerConn)
	require.Len(t, resumed.Messages, 1)
	assert.Equal(t, "two", resumed.Messages[0].Text)
	assert.False(t, resumed.HasMore)

	writeRealtime(t, gmConn, realtime.ClientEnvelope{
		Type:       realtime.ClientDelete,
		CampaignID: campaignID,
		MessageID:  oneForGM.Message.ID,
	})
	deletedForGM := readRealtime[chat.DeletedEvent](t, gmConn)
	deletedForPlayer := readRealtime[chat.DeletedEvent](t, playerConn)
	assert.True(t, deletedForGM.Message.Deleted)
	assert.Empty(t, deletedForGM.Message.Text)
	assert.True(t, deletedForPlayer.Message.Deleted)

	rec = doAuthRequest(t, h, gmToken, http.MethodGet, "/campaigns/"+campaignID+"/chat/messages", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var gmHistory response.Success[chat.HistoryView]
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &gmHistory))
	require.Len(t, gmHistory.Data.Messages, 3)
	assert.Equal(t, "before the player joined", gmHistory.Data.Messages[0].Text)
	assert.True(t, gmHistory.Data.Messages[1].Deleted)
	assert.Empty(t, gmHistory.Data.Messages[1].Text)
}
