package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/realtime"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func issueRealtimeTicket(t *testing.T, baseURL, accessToken string) realtime.Ticket {
	t.Helper()
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, baseURL+"/realtime/ticket", nil)
	require.NoError(t, err)
	if accessToken != "" {
		request.Header.Set("Authorization", "Bearer "+accessToken)
	}
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()
	require.Equal(t, http.StatusOK, response.StatusCode)

	var envelope struct {
		Data realtime.Ticket `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
	return envelope.Data
}

func dialRealtime(t *testing.T, baseURL, ticket, origin string) (*websocket.Conn, int, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	protocols := []string{"legnaris.realtime"}
	if ticket != "" {
		protocols = append(protocols, "legnaris.ticket."+ticket)
	}
	options := &websocket.DialOptions{Subprotocols: protocols}
	if origin != "" {
		options.HTTPHeader = http.Header{"Origin": []string{origin}}
	}
	conn, response, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(baseURL, "http")+"/realtime/ws", options)
	status := 0
	if response != nil {
		status = response.StatusCode
		if response.Body != nil {
			_ = response.Body.Close()
		}
	}
	return conn, status, err
}

func readRealtime[T any](t *testing.T, conn *websocket.Conn) T {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, data, err := conn.Read(ctx)
	require.NoError(t, err)
	var value T
	require.NoError(t, json.Unmarshal(data, &value))
	return value
}

func TestRealtimeTicketAndWebSocket(t *testing.T) {
	t.Run("Happy path: a ticket upgrades the socket and the session is announced", func(t *testing.T) {
		router, modules := newWiringEcho(t, nil)
		t.Cleanup(func() { _ = modules.Close() })
		server := httptest.NewServer(router)
		t.Cleanup(server.Close)

		access, err := modules.Auth.TokenManager.Issue("user-1")
		require.NoError(t, err)
		ticket := issueRealtimeTicket(t, server.URL, access.Value)
		assert.NotEmpty(t, ticket.Value)
		assert.WithinDuration(t, time.Now().Add(realtime.TicketTTL), ticket.ExpiresAt, 3*time.Second)

		conn, status, err := dialRealtime(t, server.URL, ticket.Value, "http://localhost:5173")
		require.NoError(t, err)
		assert.Equal(t, http.StatusSwitchingProtocols, status)
		t.Cleanup(func() { _ = conn.CloseNow() })
		assert.Equal(t, "legnaris.realtime", conn.Subprotocol())

		ready := readRealtime[realtime.ReadyEvent](t, conn)
		assert.Equal(t, realtime.EventReady, ready.Type)
		assert.Equal(t, "user-1", ready.UserID)
		assert.WithinDuration(t, time.Now().Add(15*time.Minute), ready.SessionExpiresAt, 3*time.Second)
	})

	t.Run("Error: the sixth connection is accepted and closed with 4002 without closing the first five", func(t *testing.T) {
		router, modules := newWiringEcho(t, nil)
		t.Cleanup(func() { _ = modules.Close() })
		server := httptest.NewServer(router)
		t.Cleanup(server.Close)

		access, err := modules.Auth.TokenManager.Issue("user-1")
		require.NoError(t, err)
		connections := make([]*websocket.Conn, 0, 5)
		for i := 0; i < 5; i++ {
			ticket := issueRealtimeTicket(t, server.URL, access.Value)
			conn, status, err := dialRealtime(t, server.URL, ticket.Value, "http://localhost:5173")
			require.NoError(t, err)
			require.Equal(t, http.StatusSwitchingProtocols, status)
			t.Cleanup(func() { _ = conn.CloseNow() })
			_ = readRealtime[realtime.ReadyEvent](t, conn)
			connections = append(connections, conn)
		}

		ticket := issueRealtimeTicket(t, server.URL, access.Value)
		conn, status, err := dialRealtime(t, server.URL, ticket.Value, "http://localhost:5173")
		require.NoError(t, err)
		require.NotNil(t, conn)
		assert.Equal(t, http.StatusSwitchingProtocols, status)
		t.Cleanup(func() { _ = conn.CloseNow() })

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _, readErr := conn.Read(ctx)
		require.Error(t, readErr)
		assert.Equal(t, realtime.CloseConnectionLimit, websocket.CloseStatus(readErr))
		var closeErr websocket.CloseError
		require.ErrorAs(t, readErr, &closeErr)
		assert.Equal(t, "CONNECTION_LIMIT", closeErr.Reason)

		writeRealtime(t, connections[0], realtime.ClientEnvelope{Type: realtime.ClientPing})
		pong := readRealtime[realtime.PongEvent](t, connections[0])
		assert.Equal(t, realtime.EventPong, pong.Type)
	})

	t.Run("Error: a ticket is single use", func(t *testing.T) {
		router, modules := newWiringEcho(t, nil)
		t.Cleanup(func() { _ = modules.Close() })
		server := httptest.NewServer(router)
		t.Cleanup(server.Close)

		access, err := modules.Auth.TokenManager.Issue("user-1")
		require.NoError(t, err)
		ticket := issueRealtimeTicket(t, server.URL, access.Value)

		first, _, err := dialRealtime(t, server.URL, ticket.Value, "http://localhost:5173")
		require.NoError(t, err)
		t.Cleanup(func() { _ = first.CloseNow() })
		_ = readRealtime[realtime.ReadyEvent](t, first)

		second, status, err := dialRealtime(t, server.URL, ticket.Value, "http://localhost:5173")
		require.Error(t, err)
		require.Nil(t, second)
		assert.Equal(t, http.StatusUnauthorized, status)
	})

	t.Run("Error: the ticket endpoint requires an access token", func(t *testing.T) {
		router, modules := newWiringEcho(t, nil)
		t.Cleanup(func() { _ = modules.Close() })
		server := httptest.NewServer(router)
		t.Cleanup(server.Close)

		request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL+"/realtime/ticket", nil)
		require.NoError(t, err)
		response, err := http.DefaultClient.Do(request)
		require.NoError(t, err)
		defer func() { _ = response.Body.Close() }()
		assert.Equal(t, http.StatusUnauthorized, response.StatusCode)
	})

	t.Run("Error: a disallowed origin is refused", func(t *testing.T) {
		router, modules := newWiringEcho(t, nil)
		t.Cleanup(func() { _ = modules.Close() })
		server := httptest.NewServer(router)
		t.Cleanup(server.Close)

		access, err := modules.Auth.TokenManager.Issue("user-1")
		require.NoError(t, err)
		ticket := issueRealtimeTicket(t, server.URL, access.Value)

		conn, status, err := dialRealtime(t, server.URL, ticket.Value, "http://evil.example")
		require.Error(t, err)
		require.Nil(t, conn)
		assert.Equal(t, http.StatusForbidden, status)
	})

	t.Run("Error: an invalid ticket is refused", func(t *testing.T) {
		router, modules := newWiringEcho(t, nil)
		t.Cleanup(func() { _ = modules.Close() })
		server := httptest.NewServer(router)
		t.Cleanup(server.Close)

		conn, status, err := dialRealtime(t, server.URL, "invalid-ticket", "http://localhost:5173")
		require.Error(t, err)
		require.Nil(t, conn)
		assert.Equal(t, http.StatusUnauthorized, status)
	})

	t.Run("Error: a missing origin is refused", func(t *testing.T) {
		router, modules := newWiringEcho(t, nil)
		t.Cleanup(func() { _ = modules.Close() })
		server := httptest.NewServer(router)
		t.Cleanup(server.Close)

		access, err := modules.Auth.TokenManager.Issue("user-1")
		require.NoError(t, err)
		ticket := issueRealtimeTicket(t, server.URL, access.Value)

		conn, status, err := dialRealtime(t, server.URL, ticket.Value, "")
		require.Error(t, err)
		require.Nil(t, conn)
		assert.Equal(t, http.StatusForbidden, status)
	})
}
