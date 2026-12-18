package openrouter

import (
	"encoding/json"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/llm"
	"legnaris/backend/shared/logger"
)

func TestBuildRequestWithoutToolsMatchesGolden(t *testing.T) {
	t.Run("Happy path: a request without tools keeps the recorded body byte for byte", func(t *testing.T) {
		client, err := New(Config{
			BaseURL:         DefaultBaseURL,
			APIKey:          "key",
			Model:           DefaultModel,
			ReasoningEffort: "none",
			Timeout:         time.Second,
			Logger:          logger.NewLogger(slog.LevelError),
		})
		require.NoError(t, err)
		temperature := 1.0
		req := llm.Request{
			System:      "SYSTEM TEXT",
			Prompt:      "USER TEXT",
			Schema:      json.RawMessage(`{"type":"object","properties":{"a":{"type":"integer"}},"required":["a"],"additionalProperties":false}`),
			MaxTokens:   1234,
			Temperature: &temperature,
		}
		payload, err := json.Marshal(client.buildRequest(req))
		require.NoError(t, err)
		golden, err := os.ReadFile("testdata/request_without_tools.json")
		require.NoError(t, err)
		assert.Equal(t, string(golden), string(payload))
	})
}
