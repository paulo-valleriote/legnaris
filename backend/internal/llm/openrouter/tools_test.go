package openrouter_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/llm"
)

func toolCallBody(t *testing.T, name, arguments string) string {
	t.Helper()
	body := map[string]any{
		"model":         testModel,
		"usage":         map[string]any{"prompt_tokens": 10, "completion_tokens": 4, "total_tokens": 14},
		"finish_reason": "tool_calls",
		"choices": []any{map[string]any{
			"finish_reason": "tool_calls",
			"message": map[string]any{
				"role":    "assistant",
				"content": nil,
				"tool_calls": []any{map[string]any{
					"id":       "call_1",
					"type":     "function",
					"function": map[string]any{"name": name, "arguments": arguments},
				}},
			},
		}},
	}
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	return string(raw)
}

func toolRequest() llm.Request {
	return llm.Request{
		System: "sys",
		Messages: []llm.Message{
			{Role: "user", Content: "concept"},
			{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "call_1", Name: "lookup_catalog", Arguments: json.RawMessage(`{"termo":"fogo"}`)}}},
			{Role: "tool", ToolCallID: "call_1", Content: `{"total":1}`},
		},
		Tools: []llm.ToolSpec{{
			Name:        "lookup_catalog",
			Description: "Looks up the catalog",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"termo":{"type":"string"}}}`),
		}},
		Schema:    testSchema,
		MaxTokens: 256,
	}
}

func TestGenerateSendsToolsAndToolMessages(t *testing.T) {
	t.Run("Happy path: tools, assistant tool calls and tool results reach the gateway", func(t *testing.T) {
		var gotBody map[string]any
		client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
			_, _ = fmt.Fprint(w, chatBody(t, `{"name":"Aria"}`))
		})

		_, err := client.Generate(context.Background(), toolRequest())
		require.NoError(t, err)

		assert.Equal(t, "auto", gotBody["tool_choice"])
		tools, ok := gotBody["tools"].([]any)
		require.True(t, ok)
		require.Len(t, tools, 1)
		assert.Equal(t, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        "lookup_catalog",
				"description": "Looks up the catalog",
				"parameters": map[string]any{
					"type":       "object",
					"properties": map[string]any{"termo": map[string]any{"type": "string"}},
				},
			},
		}, tools[0])

		messages, ok := gotBody["messages"].([]any)
		require.True(t, ok)
		require.Len(t, messages, 4)
		assert.Equal(t, map[string]any{"role": "system", "content": "sys"}, messages[0])
		assert.Equal(t, map[string]any{"role": "user", "content": "concept"}, messages[1])
		assert.Equal(t, map[string]any{
			"role":    "assistant",
			"content": "",
			"tool_calls": []any{map[string]any{
				"id":       "call_1",
				"type":     "function",
				"function": map[string]any{"name": "lookup_catalog", "arguments": `{"termo":"fogo"}`},
			}},
		}, messages[2])
		assert.Equal(t, map[string]any{"role": "tool", "content": `{"total":1}`, "tool_call_id": "call_1"}, messages[3])
	})

	t.Run("Happy path: a tool_calls answer with empty content is returned, not retried", func(t *testing.T) {
		client := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, toolCallBody(t, "lookup_catalog", `{"termo":"fogo"}`))
		})

		resp, err := client.Generate(context.Background(), toolRequest())
		require.NoError(t, err)
		require.Len(t, resp.ToolCalls, 1)
		assert.Equal(t, "call_1", resp.ToolCalls[0].ID)
		assert.Equal(t, "lookup_catalog", resp.ToolCalls[0].Name)
		assert.JSONEq(t, `{"termo":"fogo"}`, string(resp.ToolCalls[0].Arguments))
	})

	t.Run("Edge: a plain request sends no tools field", func(t *testing.T) {
		var gotBody map[string]any
		client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
			_, _ = fmt.Fprint(w, chatBody(t, `{"name":"Aria"}`))
		})

		_, err := client.Generate(context.Background(), testRequest())
		require.NoError(t, err)
		assert.NotContains(t, gotBody, "tools")
		assert.NotContains(t, gotBody, "tool_choice")
	})

	t.Run("Edge: a tool call with arguments that are not JSON is invalid output", func(t *testing.T) {
		client := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, toolCallBody(t, "lookup_catalog", `{"termo":`))
		})

		_, err := client.Generate(context.Background(), toolRequest())
		require.ErrorIs(t, err, llm.ErrInvalidOutput)
	})

	t.Run("Edge: a tool call with empty arguments reads as an empty object", func(t *testing.T) {
		client := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, toolCallBody(t, "lookup_catalog", ""))
		})

		resp, err := client.Generate(context.Background(), toolRequest())
		require.NoError(t, err)
		require.Len(t, resp.ToolCalls, 1)
		assert.JSONEq(t, `{}`, string(resp.ToolCalls[0].Arguments))
	})

	t.Run("Edge: an empty answer without tool calls stays transient", func(t *testing.T) {
		client := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, chatBody(t, ""))
		})

		_, err := client.Generate(context.Background(), toolRequest())
		require.ErrorIs(t, err, llm.ErrTransient)
	})
}
