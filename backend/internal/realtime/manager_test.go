package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTicketStore_IssueAndConsume(t *testing.T) {
	t.Run("Happy path: a ticket is consumed exactly once", func(t *testing.T) {
		now := time.Unix(1_000, 0)
		store := NewTicketStore(TicketTTL, func() time.Time { return now })

		ticket, err := store.Issue("user-1")
		require.NoError(t, err)
		assert.NotEmpty(t, ticket.Value)
		assert.Equal(t, now.Add(TicketTTL), ticket.ExpiresAt)

		userID, _, ok := store.Consume(ticket.Value)
		assert.True(t, ok)
		assert.Equal(t, "user-1", userID)

		_, _, ok = store.Consume(ticket.Value)
		assert.False(t, ok)
	})

	t.Run("Edge: an expired ticket is refused", func(t *testing.T) {
		now := time.Unix(1_000, 0)
		store := NewTicketStore(TicketTTL, func() time.Time { return now })
		ticket, err := store.Issue("user-1")
		require.NoError(t, err)

		now = now.Add(TicketTTL)
		_, _, ok := store.Consume(ticket.Value)
		assert.False(t, ok)
	})

	t.Run("Happy path: the ticket carries the access-token expiry", func(t *testing.T) {
		now := time.Unix(1_000, 0)
		sessionExpiresAt := now.Add(10 * time.Minute)
		store := NewTicketStore(TicketTTL, func() time.Time { return now })
		ticket, err := store.IssueFor("user-1", sessionExpiresAt)
		require.NoError(t, err)

		_, got, ok := store.Consume(ticket.Value)
		assert.True(t, ok)
		assert.Equal(t, sessionExpiresAt, got)
	})

	t.Run("Edge: a malformed ticket is refused", func(t *testing.T) {
		store := NewTicketStore(TicketTTL, nil)
		_, _, ok := store.Consume("not-a-ticket")
		assert.False(t, ok)
	})

	t.Run("Error: an empty user is refused", func(t *testing.T) {
		store := NewTicketStore(TicketTTL, nil)
		_, err := store.Issue("")
		assert.Error(t, err)
	})

	t.Run("Edge: concurrent issues are unique", func(t *testing.T) {
		store := NewTicketStore(TicketTTL, nil)
		var wg sync.WaitGroup
		values := make(chan string, 32)
		for range 32 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ticket, err := store.Issue("user-1")
				if err == nil {
					values <- ticket.Value
				}
			}()
		}
		wg.Wait()
		close(values)
		seen := map[string]bool{}
		for value := range values {
			require.False(t, seen[value])
			seen[value] = true
		}
		assert.Len(t, seen, 32)
	})
}

type testMembership map[string]Member

func (m testMembership) Lookup(_ context.Context, campaignID, userID string) (Member, bool, error) {
	member, ok := m[campaignID+"/"+userID]
	return member, ok, nil
}

type testServer struct {
	server  *httptest.Server
	manager *Manager
}

func startTestServer(t *testing.T, membership Membership, opts ...Option) testServer {
	t.Helper()
	manager := NewManager(membership, opts...)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.URL.Query().Get("user")
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{"localhost"},
		})
		if err != nil {
			return
		}
		_ = manager.Serve(context.Background(), conn, userID, time.Time{})
	}))
	t.Cleanup(func() {
		_ = manager.Close()
		server.Close()
	})
	return testServer{server: server, manager: manager}
}

func dialTest(t *testing.T, server *httptest.Server, userID string) *websocket.Conn {
	t.Helper()
	return dialTestWithOptions(t, server, userID, nil)
}

func dialTestWithOptions(t *testing.T, server *httptest.Server, userID string, mutate func(*websocket.DialOptions)) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	options := &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"http://localhost"}},
		Subprotocols: []string{
			"legnaris.realtime",
			"legnaris.ticket.test",
		},
	}
	if mutate != nil {
		mutate(options)
	}
	conn, response, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/?user="+userID, options)
	if response != nil && response.Body != nil {
		_ = response.Body.Close()
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.CloseNow() })
	return conn
}

func readJSON[T any](t *testing.T, conn *websocket.Conn, timeout time.Duration) T {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, data, err := conn.Read(ctx)
	require.NoError(t, err)
	var value T
	require.NoError(t, json.Unmarshal(data, &value))
	return value
}

func writeJSON(t *testing.T, conn *websocket.Conn, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	require.NoError(t, conn.Write(ctx, websocket.MessageText, data))
}

func TestManager_SubscribeAndBroadcast(t *testing.T) {
	membership := testMembership{
		"campaign-1/user-1": {UserID: "user-1", Role: "gm", JoinedAt: time.Unix(100, 0)},
	}
	stack := startTestServer(t, membership)
	conn := dialTest(t, stack.server, "user-1")

	ready := readJSON[ReadyEvent](t, conn, 2*time.Second)
	assert.Equal(t, EventReady, ready.Type)
	assert.Equal(t, "user-1", ready.UserID)
	assert.WithinDuration(t, time.Now().Add(DefaultConnectionTTL), ready.SessionExpiresAt, 2*time.Second)

	writeJSON(t, conn, ClientEnvelope{Type: ClientSubscribe, CampaignID: "campaign-1"})
	subscribed := readJSON[SubscribedEvent](t, conn, 2*time.Second)
	assert.Equal(t, EventSubscribed, subscribed.Type)
	assert.Equal(t, "campaign-1", subscribed.CampaignID)
	assert.Equal(t, "gm", subscribed.Member.Role)

	stack.manager.Broadcast("campaign-1", map[string]any{"type": EventMessage, "campaign_id": "campaign-1", "text": "hello"})
	message := readJSON[map[string]any](t, conn, 2*time.Second)
	assert.Equal(t, EventMessage, message["type"])
	assert.Equal(t, "hello", message["text"])

	stack.manager.DisconnectMember("campaign-1", "user-1")
	unsubscribed := readJSON[UnsubscribedEvent](t, conn, 2*time.Second)
	assert.Equal(t, EventUnsubscribed, unsubscribed.Type)
	assert.Equal(t, "membership_ended", unsubscribed.Reason)
}

func TestManager_BroadcastSinceVisibility(t *testing.T) {
	joinedOld := time.Unix(100, 0)
	joinedNew := joinedOld.Add(time.Hour)
	membership := testMembership{
		"campaign-1/user-old": {UserID: "user-old", Role: "player", JoinedAt: joinedOld},
		"campaign-1/user-new": {UserID: "user-new", Role: "player", JoinedAt: joinedNew},
	}
	stack := startTestServer(t, membership, WithHeartbeat(time.Hour, time.Hour))
	oldConn := dialTest(t, stack.server, "user-old")
	newConn := dialTest(t, stack.server, "user-new")
	for _, conn := range []*websocket.Conn{oldConn, newConn} {
		_ = readJSON[ReadyEvent](t, conn, 2*time.Second)
		writeJSON(t, conn, ClientEnvelope{Type: ClientSubscribe, CampaignID: "campaign-1"})
		_ = readJSON[SubscribedEvent](t, conn, 2*time.Second)
	}

	stack.manager.BroadcastSince("campaign-1", map[string]string{
		"type":        EventDeleted,
		"campaign_id": "campaign-1",
	}, joinedOld.Add(30*time.Minute))

	event := readJSON[map[string]any](t, oldConn, 2*time.Second)
	assert.Equal(t, EventDeleted, event["type"])

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	_, _, err := newConn.Read(ctx)
	require.Error(t, err)
}

func TestManager_SubscribeRequiresMembership(t *testing.T) {
	stack := startTestServer(t, testMembership{})
	conn := dialTest(t, stack.server, "user-1")
	_ = readJSON[ReadyEvent](t, conn, 2*time.Second)

	writeJSON(t, conn, ClientEnvelope{Type: ClientSubscribe, CampaignID: "campaign-1", ClientID: "client-1"})
	failure := readJSON[ErrorEvent](t, conn, 2*time.Second)
	assert.Equal(t, CodeCampaignNotFound, failure.Code)
	assert.Equal(t, "client-1", failure.ClientID)
}

func TestManager_Ping(t *testing.T) {
	stack := startTestServer(t, testMembership{})
	conn := dialTest(t, stack.server, "user-1")
	_ = readJSON[ReadyEvent](t, conn, 2*time.Second)

	writeJSON(t, conn, ClientEnvelope{Type: ClientPing})
	pong := readJSON[PongEvent](t, conn, 2*time.Second)
	assert.Equal(t, EventPong, pong.Type)
}

func TestManager_SessionExpiry(t *testing.T) {
	stack := startTestServer(t, testMembership{}, WithConnectionTTL(80*time.Millisecond), WithHeartbeat(time.Hour, time.Hour))
	conn := dialTest(t, stack.server, "user-1")
	_ = readJSON[ReadyEvent](t, conn, 2*time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _, err := conn.Read(ctx)
	require.Error(t, err)
	assert.Equal(t, CloseSessionExpired, websocket.CloseStatus(err))
}

func TestManager_ConnectionLimit(t *testing.T) {
	stack := startTestServer(t, testMembership{}, WithMaxConnectionsPerUser(1), WithHeartbeat(time.Hour, time.Hour))
	first := dialTest(t, stack.server, "user-1")
	_ = readJSON[ReadyEvent](t, first, 2*time.Second)

	second := dialTest(t, stack.server, "user-1")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _, err := second.Read(ctx)
	require.Error(t, err)
	assert.Equal(t, CloseConnectionLimit, websocket.CloseStatus(err))
	var closeErr websocket.CloseError
	require.ErrorAs(t, err, &closeErr)
	assert.Equal(t, "CONNECTION_LIMIT", closeErr.Reason)

	writeJSON(t, first, ClientEnvelope{Type: ClientPing})
	pong := readJSON[PongEvent](t, first, 2*time.Second)
	assert.Equal(t, EventPong, pong.Type)
}

func TestManager_HeartbeatTimeout(t *testing.T) {
	stack := startTestServer(t, testMembership{}, WithHeartbeat(20*time.Millisecond, 30*time.Millisecond))
	conn := dialTestWithOptions(t, stack.server, "user-1", func(options *websocket.DialOptions) {
		options.OnPingReceived = func(context.Context, []byte) bool { return false }
	})
	_ = readJSON[ReadyEvent](t, conn, 2*time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _, err := conn.Read(ctx)
	require.Error(t, err)
	assert.Equal(t, CloseHeartbeatTimeout, websocket.CloseStatus(err))
}

func TestManager_NotImplemented(t *testing.T) {
	stack := startTestServer(t, testMembership{})
	conn := dialTest(t, stack.server, "user-1")
	_ = readJSON[ReadyEvent](t, conn, 2*time.Second)

	writeJSON(t, conn, ClientEnvelope{Type: ClientSend, CampaignID: "campaign-1", ClientID: "client-1", Text: "hello"})
	failure := readJSON[ErrorEvent](t, conn, 2*time.Second)
	assert.Equal(t, CodeNotImplemented, failure.Code)
	assert.Equal(t, "client-1", failure.ClientID)
}

func TestManager_HeartbeatKeepsConnectionOpen(t *testing.T) {
	stack := startTestServer(t, testMembership{}, WithHeartbeat(20*time.Millisecond, 100*time.Millisecond))
	conn := dialTest(t, stack.server, "user-1")
	_ = readJSON[ReadyEvent](t, conn, 2*time.Second)

	time.Sleep(80 * time.Millisecond)
	writeJSON(t, conn, ClientEnvelope{Type: ClientPing})
	pong := readJSON[PongEvent](t, conn, 2*time.Second)
	assert.Equal(t, EventPong, pong.Type)
}

func TestManager_Close(t *testing.T) {
	stack := startTestServer(t, testMembership{})
	conn := dialTest(t, stack.server, "user-1")
	_ = readJSON[ReadyEvent](t, conn, 2*time.Second)

	closed := make(chan struct{})
	go func() {
		_ = stack.manager.Close()
		close(closed)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _, err := conn.Read(ctx)
	require.Error(t, err)
	assert.Equal(t, websocket.StatusGoingAway, websocket.CloseStatus(err))
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("manager close did not return")
	}
}
