package generation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/llm"
)

type scriptedProvider struct {
	responses []llm.Response
	err       error
	requests  []llm.Request
}

func (p *scriptedProvider) call(_ context.Context, _ int, req llm.Request, budget *CallBudget) (llm.Response, error) {
	p.requests = append(p.requests, req)
	budget.Spend()
	if p.err != nil {
		return llm.Response{}, p.err
	}
	return p.responses[len(p.requests)-1], nil
}

func lookupToolCall(id, args string) llm.ToolCall {
	return llm.ToolCall{ID: id, Name: ToolLookupCatalog, Arguments: json.RawMessage(args)}
}

func testToolSession(observe func(ToolRound)) (*ToolSession, *[]json.RawMessage) {
	var seen []json.RawMessage
	handlers := map[string]ToolHandler{
		ToolLookupCatalog: func(args json.RawMessage) (json.RawMessage, error) {
			seen = append(seen, args)
			return json.RawMessage(`{"resultados":[],"total":0,"truncado":false}`), nil
		},
		ToolValidateDraft: func(args json.RawMessage) (json.RawMessage, error) {
			seen = append(seen, args)
			return nil, toolError(ToolErrInvalidDraft, "")
		},
	}
	specs := []llm.ToolSpec{{Name: ToolLookupCatalog}, {Name: ToolValidateDraft}}
	return newToolSession(specs, handlers, observe), &seen
}

func TestToolSessionComplete(t *testing.T) {
	baseReq := llm.Request{System: "SYSTEM", Prompt: "USER", Schema: json.RawMessage(`{}`), MaxTokens: 10}

	t.Run("Happy path: a tool round is answered and the next call carries the assistant and tool messages", func(t *testing.T) {
		session, seen := testToolSession(nil)
		provider := &scriptedProvider{responses: []llm.Response{
			{ToolCalls: []llm.ToolCall{lookupToolCall("call-1", `{"classe":"Wizard","nivel":1}`)}},
			{Output: json.RawMessage(`{"ok":true}`)},
		}}

		resp, err := session.Complete(context.Background(), provider.call, 0, baseReq, newCallBudget(5))

		require.NoError(t, err)
		assert.Equal(t, `{"ok":true}`, string(resp.Output))
		require.Len(t, provider.requests, 2)
		assert.Equal(t, "USER", provider.requests[0].Prompt)
		assert.Len(t, provider.requests[0].Tools, 2)
		second := provider.requests[1]
		assert.Empty(t, second.Prompt)
		assert.Equal(t, "SYSTEM", second.System)
		require.Len(t, second.Messages, 3)
		assert.Equal(t, roleUser, second.Messages[0].Role)
		assert.Equal(t, roleAssistant, second.Messages[1].Role)
		assert.Equal(t, "call-1", second.Messages[2].ToolCallID)
		assert.Equal(t, roleTool, second.Messages[2].Role)
		assert.JSONEq(t, `{"resultados":[],"total":0,"truncado":false}`, second.Messages[2].Content)
		assert.Len(t, second.Tools, 2)
		require.Len(t, *seen, 1)
		assert.JSONEq(t, `{"classe":"Wizard","nivel":1}`, string((*seen)[0]))
	})

	t.Run("Happy path: each tool round is reported with its name and round number", func(t *testing.T) {
		var rounds []ToolRound
		session, _ := testToolSession(func(round ToolRound) { rounds = append(rounds, round) })
		provider := &scriptedProvider{responses: []llm.Response{
			{ToolCalls: []llm.ToolCall{lookupToolCall("call-1", `{"classe":"Wizard"}`)}},
			{Output: json.RawMessage(`{}`)},
		}}

		_, err := session.Complete(context.Background(), provider.call, 0, baseReq, newCallBudget(5))

		require.NoError(t, err)
		require.Len(t, rounds, 1)
		assert.Equal(t, ToolLookupCatalog, rounds[0].Name)
		assert.Equal(t, 1, rounds[0].Round)
		assert.Empty(t, rounds[0].Code)
		assert.GreaterOrEqual(t, rounds[0].Latency, time.Duration(0))
	})

	t.Run("Edge: a response without tool calls is one call with the tools offered", func(t *testing.T) {
		session, _ := testToolSession(nil)
		provider := &scriptedProvider{responses: []llm.Response{{Output: json.RawMessage(`{}`)}}}

		resp, err := session.Complete(context.Background(), provider.call, 0, baseReq, newCallBudget(5))

		require.NoError(t, err)
		assert.Equal(t, `{}`, string(resp.Output))
		require.Len(t, provider.requests, 1)
		assert.Equal(t, "USER", provider.requests[0].Prompt)
		assert.Len(t, provider.requests[0].Tools, 2)
	})

	t.Run("Edge: an unknown tool name is answered with unknown_tool and the loop continues", func(t *testing.T) {
		session, seen := testToolSession(nil)
		provider := &scriptedProvider{responses: []llm.Response{
			{ToolCalls: []llm.ToolCall{{ID: "call-9", Name: "delete_everything", Arguments: json.RawMessage(`{}`)}}},
			{Output: json.RawMessage(`{}`)},
		}}

		_, err := session.Complete(context.Background(), provider.call, 0, baseReq, newCallBudget(5))

		require.NoError(t, err)
		require.Len(t, provider.requests, 2)
		assert.Contains(t, provider.requests[1].Messages[2].Content, ToolErrUnknownTool)
		assert.Contains(t, provider.requests[1].Messages[2].Content, ToolValidateDraft)
		assert.Empty(t, *seen)
	})

	t.Run("Edge: a handler error becomes a tool result, not a job failure", func(t *testing.T) {
		session, _ := testToolSession(nil)
		provider := &scriptedProvider{responses: []llm.Response{
			{ToolCalls: []llm.ToolCall{{ID: "call-2", Name: ToolValidateDraft, Arguments: json.RawMessage(`{}`)}}},
			{Output: json.RawMessage(`{}`)},
		}}

		_, err := session.Complete(context.Background(), provider.call, 0, baseReq, newCallBudget(5))

		require.NoError(t, err)
		assert.Contains(t, provider.requests[1].Messages[2].Content, ToolErrInvalidDraft)
	})

	t.Run("Edge: after the last allowed round the next call is sent without tools", func(t *testing.T) {
		session, _ := testToolSession(nil)
		provider := &scriptedProvider{responses: []llm.Response{
			{ToolCalls: []llm.ToolCall{lookupToolCall("call-1", `{"classe":"Wizard"}`)}},
			{ToolCalls: []llm.ToolCall{lookupToolCall("call-2", `{"classe":"Cleric"}`)}},
			{Output: json.RawMessage(`{"final":true}`)},
		}}

		resp, err := session.Complete(context.Background(), provider.call, 0, baseReq, newCallBudget(5))

		require.NoError(t, err)
		assert.Equal(t, `{"final":true}`, string(resp.Output))
		require.Len(t, provider.requests, 3)
		assert.Len(t, provider.requests[1].Tools, 2)
		assert.Empty(t, provider.requests[2].Tools)
		assert.Len(t, provider.requests[2].Messages, 5)
	})

	t.Run("Error: a tool call after the last allowed round returns without another call", func(t *testing.T) {
		session, _ := testToolSession(nil)
		provider := &scriptedProvider{responses: []llm.Response{
			{ToolCalls: []llm.ToolCall{lookupToolCall("call-1", `{"classe":"Wizard"}`)}},
			{ToolCalls: []llm.ToolCall{lookupToolCall("call-2", `{"classe":"Cleric"}`)}},
			{ToolCalls: []llm.ToolCall{lookupToolCall("call-3", `{"classe":"Druid"}`)}},
		}}

		resp, err := session.Complete(context.Background(), provider.call, 0, baseReq, newCallBudget(5))

		require.NoError(t, err)
		assert.Len(t, resp.ToolCalls, 1)
		assert.Len(t, provider.requests, 3)
	})

	t.Run("Error: a tool round with no budget left ends as invalid output", func(t *testing.T) {
		session, _ := testToolSession(nil)
		provider := &scriptedProvider{responses: []llm.Response{
			{ToolCalls: []llm.ToolCall{lookupToolCall("call-1", `{"classe":"Wizard"}`)}},
		}}

		_, err := session.Complete(context.Background(), provider.call, 0, baseReq, newCallBudget(1))

		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidOutput)
		require.EqualError(t, err, "output rejected after 1 attempt: tool round exceeds the call budget")
		assert.Len(t, provider.requests, 1)
	})

	t.Run("Error: a provider failure is returned unchanged", func(t *testing.T) {
		session, _ := testToolSession(nil)
		providerErr := fmt.Errorf("%w: status 500", llm.ErrTransient)
		provider := &scriptedProvider{err: providerErr}

		_, err := session.Complete(context.Background(), provider.call, 0, baseReq, newCallBudget(5))

		require.ErrorIs(t, err, llm.ErrTransient)
		assert.Len(t, provider.requests, 1)
	})
}

func TestToolRoundsShareTheJobBudget(t *testing.T) {
	t.Run("Happy path: three schema attempts with two tool rounds use exactly the five calls of the tools budget", func(t *testing.T) {
		session, _ := testToolSession(nil)
		budget := newCallBudget(MaxToolCalls)
		provider := &scriptedProvider{responses: []llm.Response{
			{ToolCalls: []llm.ToolCall{lookupToolCall("c1", `{"classe":"Wizard"}`)}},
			{Output: json.RawMessage(`{}`)},
			{Output: json.RawMessage(`{}`)},
			{ToolCalls: []llm.ToolCall{lookupToolCall("c2", `{"classe":"Cleric"}`)}},
			{Output: json.RawMessage(`{}`)},
		}}
		req := llm.Request{System: "S", Prompt: "P", Schema: json.RawMessage(`{}`), MaxTokens: 1}

		for attempt := 0; attempt < 3; attempt++ {
			_, err := session.Complete(context.Background(), provider.call, attempt, req, budget)
			require.NoError(t, err)
		}

		assert.Len(t, provider.requests, MaxToolCalls)
		assert.True(t, budget.Exhausted())
	})
}

func TestToolsBudgetAndLease(t *testing.T) {
	t.Run("Happy path: with tools off the call count and lease stay as they were", func(t *testing.T) {
		assert.Equal(t, MaxProviderCalls, ProviderCallsFor(false))
		assert.Equal(t, 61*time.Second, LeaseDurationFor(10*time.Second))
		assert.Equal(t, LeaseDurationFor(10*time.Second), LeaseDurationForCalls(10*time.Second, ProviderCallsFor(false)))
	})

	t.Run("Happy path: with tools on the job allows five calls and a longer lease", func(t *testing.T) {
		assert.Equal(t, 5, ProviderCallsFor(true))
		assert.Equal(t, 82*time.Second, LeaseDurationForCalls(10*time.Second, ProviderCallsFor(true)))
		assert.Equal(t, 52*time.Second, jobBudgetForCalls(10*time.Second, ProviderCallsFor(true)))
	})
}

func TestPromptVersionForTools(t *testing.T) {
	t.Run("Happy path: with tools off the prompt version is the plain version", func(t *testing.T) {
		assert.Equal(t, PromptVersion("sheet prompt"), ToolsPromptVersion(PromptVersion("sheet prompt"), false))
	})

	t.Run("Edge: with tools on the version carries the tools marker", func(t *testing.T) {
		version := ToolsPromptVersion(PromptVersion("sheet prompt"), true)
		assert.True(t, strings.HasSuffix(version, toolsVersionMarker))
		assert.True(t, strings.HasPrefix(version, PromptVersion("sheet prompt")))
	})
}
