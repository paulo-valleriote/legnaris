package realtime

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConnectionContract(t *testing.T) {
	var (
		_ Connection = (*Client)(nil)
		_ Handler    = HandlerFunc(func(context.Context, Connection, ClientEnvelope) error { return nil })
	)

	t.Run("Happy path: a client satisfies the handler connection contract", func(t *testing.T) {
		client := &Client{userID: "user-1"}
		var connection Connection = client
		assert.Equal(t, "user-1", connection.UserID())
	})
}
