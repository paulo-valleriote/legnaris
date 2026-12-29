package realtime

import (
	"context"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/platform/ratelimit"
)

func requireClosed(t *testing.T, conn *websocket.Conn, reason string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		_, _, err := conn.Read(ctx)
		if err == nil {
			continue
		}
		var closeErr websocket.CloseError
		require.ErrorAs(t, err, &closeErr)
		assert.Equal(t, websocket.StatusPolicyViolation, closeErr.Code)
		assert.Equal(t, reason, closeErr.Reason)
		return
	}
}

func subscribeTo(t *testing.T, conn *websocket.Conn, campaignID string) {
	t.Helper()
	writeJSON(t, conn, ClientEnvelope{Type: ClientSubscribe, CampaignID: campaignID})
	require.Equal(t, EventSubscribed, readJSON[SubscribedEvent](t, conn, 2*time.Second).Type)
}

func TestManager_RemovalDuringSubscribe(t *testing.T) {
	var manager *Manager
	membership := MembershipFunc(func(_ context.Context, campaignID, userID string) (Member, bool, error) {
		manager.DisconnectMember(campaignID, userID)
		return Member{UserID: userID, Role: "player"}, true, nil
	})
	stack := startTestServer(t, membership)
	manager = stack.manager

	t.Run("Edge: a member removed between the check and the registration receives nothing", func(t *testing.T) {
		conn := dialTest(t, stack.server, "user-1")
		_ = readJSON[ReadyEvent](t, conn, 2*time.Second)

		writeJSON(t, conn, ClientEnvelope{Type: ClientSubscribe, CampaignID: "campaign-1"})
		refused := readJSON[UnsubscribedEvent](t, conn, 2*time.Second)
		assert.Equal(t, EventUnsubscribed, refused.Type)
		assert.Equal(t, "membership_ended", refused.Reason)

		stack.manager.Broadcast("campaign-1", map[string]any{"type": EventMessage})
		writeJSON(t, conn, ClientEnvelope{Type: ClientPing})
		assert.Equal(t, EventPong, readJSON[PongEvent](t, conn, 2*time.Second).Type)
	})
}

func TestManager_DisconnectUser(t *testing.T) {
	membership := testMembership{
		"campaign-1/user-1": {UserID: "user-1", Role: "player"},
		"campaign-1/user-2": {UserID: "user-2", Role: "gm"},
	}
	stack := startTestServer(t, membership)
	deleted := dialTest(t, stack.server, "user-1")
	other := dialTest(t, stack.server, "user-2")
	_ = readJSON[ReadyEvent](t, deleted, 2*time.Second)
	_ = readJSON[ReadyEvent](t, other, 2*time.Second)
	subscribeTo(t, deleted, "campaign-1")
	subscribeTo(t, other, "campaign-1")

	t.Run("Edge: an empty or unknown user changes nothing", func(t *testing.T) {
		stack.manager.DisconnectUser("")
		stack.manager.DisconnectUser("nobody")
		assert.Equal(t, 1, stack.manager.ConnectionCount("user-1"))
	})

	t.Run("Happy path: the deleted account is closed and the others keep receiving", func(t *testing.T) {
		stack.manager.DisconnectUser("user-1")
		stack.manager.Broadcast("campaign-1", map[string]any{"type": EventMessage})
		requireClosed(t, deleted, reasonAccountUnavailable)
		assert.Equal(t, EventMessage, readJSON[map[string]any](t, other, 2*time.Second)["type"])
	})

	t.Run("Edge: a repeated disconnect is harmless and a new connection is refused", func(t *testing.T) {
		stack.manager.DisconnectUser("user-1")
		requireClosed(t, dialTest(t, stack.server, "user-1"), reasonAccountUnavailable)
	})
}

func TestManager_MessageRateLimit(t *testing.T) {
	membership := testMembership{"campaign-1/user-1": {UserID: "user-1", Role: "player"}}
	handled := HandlerFunc(func(_ context.Context, client Connection, _ ClientEnvelope) error {
		return client.Send(PongEvent{Type: EventPong})
	})
	start := func(t *testing.T, max int) testServer {
		t.Helper()
		stack := startTestServer(t, membership, WithMessageLimiter(ratelimit.New(max, time.Minute, time.Now)))
		stack.manager.SetHandler(handled)
		return stack
	}

	for _, kind := range []string{ClientSubscribe, ClientResume} {
		t.Run("Error: a flood of "+kind+" closes the socket", func(t *testing.T) {
			stack := start(t, 3)
			conn := dialTest(t, stack.server, "user-1")
			_ = readJSON[ReadyEvent](t, conn, 2*time.Second)
			for range 4 {
				writeJSON(t, conn, ClientEnvelope{Type: kind, CampaignID: "campaign-1"})
			}
			requireClosed(t, conn, reasonMessageRate)
		})
	}

	t.Run("Edge: the budget is shared across one user's connections", func(t *testing.T) {
		stack := start(t, 1)
		first := dialTest(t, stack.server, "user-1")
		_ = readJSON[ReadyEvent](t, first, 2*time.Second)
		subscribeTo(t, first, "campaign-1")

		second := dialTest(t, stack.server, "user-1")
		_ = readJSON[ReadyEvent](t, second, 2*time.Second)
		writeJSON(t, second, ClientEnvelope{Type: ClientPing})
		requireClosed(t, second, reasonMessageRate)
	})

	t.Run("Happy path: a reconnect subscribes and resumes under the real limit", func(t *testing.T) {
		stack := start(t, MessageRateLimit)
		for range 2 {
			conn := dialTest(t, stack.server, "user-1")
			_ = readJSON[ReadyEvent](t, conn, 2*time.Second)
			subscribeTo(t, conn, "campaign-1")
			writeJSON(t, conn, ClientEnvelope{Type: ClientResume, CampaignID: "campaign-1"})
			assert.Equal(t, EventPong, readJSON[PongEvent](t, conn, 2*time.Second).Type)
			require.NoError(t, conn.Close(websocket.StatusNormalClosure, "bye"))
		}
	})
}

func TestManager_SubscribeDroppedIsSilent(t *testing.T) {
	tests := []struct {
		name string
		drop func(m *Manager)
	}{
		{name: "Edge: an account deleted during subscribe is not registered", drop: func(m *Manager) {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.blocked["user-1"] = struct{}{}
		}},
		{name: "Edge: a shutdown during subscribe does not end the membership", drop: func(m *Manager) {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.closed = true
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var manager *Manager
			membership := MembershipFunc(func(_ context.Context, _, userID string) (Member, bool, error) {
				tc.drop(manager)
				return Member{UserID: userID, Role: "player"}, true, nil
			})
			stack := startTestServer(t, membership)
			manager = stack.manager
			t.Cleanup(func() {
				manager.mu.Lock()
				defer manager.mu.Unlock()
				manager.closed = false
			})
			conn := dialTest(t, stack.server, "user-1")
			_ = readJSON[ReadyEvent](t, conn, 2*time.Second)

			writeJSON(t, conn, ClientEnvelope{Type: ClientSubscribe, CampaignID: "campaign-1"})
			writeJSON(t, conn, ClientEnvelope{Type: ClientPing})

			assert.Equal(t, EventPong, readJSON[PongEvent](t, conn, 2*time.Second).Type)
			manager.mu.Lock()
			defer manager.mu.Unlock()
			assert.Empty(t, manager.byCampaign["campaign-1"])
		})
	}
}
