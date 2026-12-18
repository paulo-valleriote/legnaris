package llm_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/llm"
)

func TestRequestValidateAcceptsMessagesWithoutPrompt(t *testing.T) {
	schema := json.RawMessage(`{"type":"object"}`)

	t.Run("Happy path: a request with messages and no prompt is valid", func(t *testing.T) {
		req := llm.Request{Messages: []llm.Message{{Role: "user", Content: "concept"}}, Schema: schema, MaxTokens: 1}
		assert.NoError(t, req.Validate())
	})

	t.Run("Error: a request with neither prompt nor messages is permanent", func(t *testing.T) {
		req := llm.Request{Schema: schema, MaxTokens: 1}
		err := req.Validate()
		require.ErrorIs(t, err, llm.ErrPermanent)
	})
}
