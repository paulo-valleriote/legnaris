package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/realtime"
)

func TestNewModules_RealtimeGuards(t *testing.T) {
	modules, err := buildModules(t, "bootstrap-email-code-secret-0123456789abcdef", true)
	require.NoError(t, err)
	manager := modules.Realtime.Manager

	t.Run("Happy path: account deletion is wired to the realtime manager", func(t *testing.T) {
		assert.True(t, modules.Auth.Controller.HasRealtimeDisconnect())
	})

	t.Run("Error: the composed manager closes a socket over the message limit", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			_ = manager.Serve(context.Background(), conn, "user-1", time.Time{})
		}))
		t.Cleanup(server.Close)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		conn, response, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
		require.NoError(t, err)
		if response.Body != nil {
			_ = response.Body.Close()
		}
		t.Cleanup(func() { _ = conn.CloseNow() })

		for range realtime.MessageRateLimit + 1 {
			require.NoError(t, conn.Write(ctx, websocket.MessageText, []byte(`{"type":"ping"}`)))
		}
		for err == nil {
			_, _, err = conn.Read(ctx)
		}
		assert.Equal(t, websocket.StatusPolicyViolation, websocket.CloseStatus(err))
	})
}
