package fake_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/llm/fake"
)

var schema = json.RawMessage(`{"type":"object"}`)

func TestFakeClientReplaysScript(t *testing.T) {
	t.Run("Happy path: scripted answers come back in order and each request is recorded", func(t *testing.T) {
		client := fake.New(
			fake.Step{Response: llm.Response{ToolCalls: []llm.ToolCall{{ID: "call_1", Name: "lookup_catalog"}}, FinishReason: "tool_calls"}},
			fake.Step{Response: llm.Response{Output: json.RawMessage(`{"name":"Aria"}`), FinishReason: "stop"}},
		)

		first, err := client.Generate(context.Background(), llm.Request{Prompt: "one", Schema: schema, MaxTokens: 1})
		require.NoError(t, err)
		assert.Equal(t, "lookup_catalog", first.ToolCalls[0].Name)

		second, err := client.Generate(context.Background(), llm.Request{Messages: []llm.Message{{Role: "tool", ToolCallID: "call_1", Content: "{}"}}, Schema: schema, MaxTokens: 1})
		require.NoError(t, err)
		assert.JSONEq(t, `{"name":"Aria"}`, string(second.Output))

		requests := client.Requests()
		require.Len(t, requests, 2)
		assert.Equal(t, "one", requests[0].Prompt)
		assert.Equal(t, "tool", requests[1].Messages[0].Role)
	})

	t.Run("Edge: an invalid request is refused and does not use a scripted step", func(t *testing.T) {
		client := fake.New(fake.Step{Response: llm.Response{Output: json.RawMessage(`{}`)}})

		_, err := client.Generate(context.Background(), llm.Request{Schema: schema, MaxTokens: 1})
		require.ErrorIs(t, err, llm.ErrPermanent)
		assert.Empty(t, client.Requests())

		_, err = client.Generate(context.Background(), llm.Request{Prompt: "ok", Schema: schema, MaxTokens: 1})
		require.NoError(t, err)
	})

	t.Run("Error: a scripted error is returned as scripted", func(t *testing.T) {
		client := fake.New(fake.Step{Err: llm.ErrTransient})

		_, err := client.Generate(context.Background(), llm.Request{Prompt: "x", Schema: schema, MaxTokens: 1})
		require.ErrorIs(t, err, llm.ErrTransient)
	})

	t.Run("Error: running out of script is permanent", func(t *testing.T) {
		client := fake.New()

		_, err := client.Generate(context.Background(), llm.Request{Prompt: "x", Schema: schema, MaxTokens: 1})
		require.ErrorIs(t, err, llm.ErrPermanent)
	})
}
