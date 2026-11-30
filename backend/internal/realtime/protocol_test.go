package realtime

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProtocolJSON(t *testing.T) {
	t.Run("Happy path: the ready event carries the user and session expiry", func(t *testing.T) {
		expires := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
		data, err := json.Marshal(ReadyEvent{Type: EventReady, UserID: "user-1", SessionExpiresAt: expires})
		require.NoError(t, err)
		assert.JSONEq(t, `{"type":"ready","user_id":"user-1","session_expires_at":"2026-11-28T18:00:00Z"}`, string(data))
	})

	t.Run("Happy path: a subscription carries the role, entry instant and sync time", func(t *testing.T) {
		joined := time.Date(2026, 11, 28, 17, 0, 0, 0, time.UTC)
		synced := time.Date(2026, 11, 28, 17, 30, 0, 0, time.UTC)
		data, err := json.Marshal(SubscribedEvent{
			Type:       EventSubscribed,
			CampaignID: "campaign-1",
			Member:     Member{UserID: "user-1", Role: "gm", JoinedAt: joined},
			SyncedAt:   synced,
		})
		require.NoError(t, err)
		assert.JSONEq(t, `{"type":"subscribed","campaign_id":"campaign-1","member":{"user_id":"user-1","role":"gm","joined_at":"2026-11-28T17:00:00Z"},"synced_at":"2026-11-28T17:30:00Z"}`, string(data))
	})

	t.Run("Edge: a membership-end reason is reported and an empty retry is omitted", func(t *testing.T) {
		unsubscribed, err := json.Marshal(UnsubscribedEvent{Type: EventUnsubscribed, CampaignID: "campaign-1", Reason: "membership_ended"})
		require.NoError(t, err)
		assert.JSONEq(t, `{"type":"unsubscribed","campaign_id":"campaign-1","reason":"membership_ended"}`, string(unsubscribed))

		event, err := json.Marshal(ErrorEvent{Type: EventError, Code: CodeCampaignNotFound, Message: "campaign not found", CampaignID: "campaign-1", ClientID: "client-1"})
		require.NoError(t, err)
		assert.JSONEq(t, `{"type":"error","code":"CAMPAIGN_NOT_FOUND","message":"campaign not found","campaign_id":"campaign-1","client_id":"client-1"}`, string(event))
	})

	t.Run("Edge: a rate limit error carries the retry in seconds", func(t *testing.T) {
		event := ErrorEvent{
			Type:              EventError,
			Code:              CodeRateLimited,
			Message:           "slow down",
			CampaignID:        "campaign-1",
			ClientID:          "client-1",
			RetryAfterSeconds: 7,
		}
		data, err := json.Marshal(event)
		require.NoError(t, err)
		assert.JSONEq(t, `{"type":"error","code":"RATE_LIMITED","message":"slow down","campaign_id":"campaign-1","client_id":"client-1","retry_after_seconds":7}`, string(data))
	})

	t.Run("Happy path: a client envelope keeps the contract fields", func(t *testing.T) {
		var message ClientEnvelope
		require.NoError(t, json.Unmarshal([]byte(`{"type":"send","campaign_id":"campaign-1","client_id":"client-1","text":"hello"}`), &message))
		assert.Equal(t, ClientSend, message.Type)
		assert.Equal(t, "campaign-1", message.CampaignID)
		assert.Equal(t, "client-1", message.ClientID)
		assert.Equal(t, "hello", message.Text)
	})
}
