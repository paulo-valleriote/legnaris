package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMeasureLayersWithinSnapshot(t *testing.T) {
	snapshot := map[string]int{
		"character": 5349,
		"npc":       3860,
		"enemy":     3850,
	}

	tokens, err := measureLayers()
	require.NoError(t, err)
	for kind, limit := range snapshot {
		t.Run("Happy path: "+kind+" prompt stays within the recorded token total", func(t *testing.T) {
			layers, ok := tokens[kind]
			require.True(t, ok)
			assert.LessOrEqual(t, layers.Total, limit)
			assert.Equal(t, layers.Preamble+layers.Brief+layers.Guidance+layers.Fields+layers.Schema, layers.Total)
		})
	}
}

func TestPrintLayersWritesEveryKind(t *testing.T) {
	var stdout, stderr bytes.Buffer
	require.Zero(t, printLayers(&stdout, &stderr), stderr.String())

	var tokens map[string]layerTokens
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &tokens))
	assert.Len(t, tokens, len(measuredTemplates))
	for _, m := range measuredTemplates {
		assert.Positive(t, tokens[string(m.kind)].Total, m.kind)
	}
}

func TestSummarizeTraces(t *testing.T) {
	writeTrace := func(t *testing.T, lines ...traceEntry) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "trace.jsonl")
		var data []byte
		for _, line := range lines {
			encoded, err := json.Marshal(line)
			require.NoError(t, err)
			data = append(append(data, encoded...), '\n')
		}
		require.NoError(t, os.WriteFile(path, data, 0o600))
		return path
	}

	t.Run("Happy path: lines are grouped into generations by the first attempt", func(t *testing.T) {
		path := writeTrace(t,
			traceEntry{Kind: "character", Attempt: 1, Status: traceStatusRetry, PromptTokens: 100, CompletionTokens: 10},
			traceEntry{Kind: "character", Attempt: 2, Status: traceStatusSuccess, FinishReason: "stop", RawOutput: "{}", PromptTokens: 100, CompletionTokens: 10},
			traceEntry{Kind: "character", Attempt: 1, Status: traceStatusSuccess, FinishReason: "stop", RawOutput: "{}", PromptTokens: 50, CompletionTokens: 5},
		)

		totals, err := summarizeTraces([]string{path})
		require.NoError(t, err)
		character := totals["character"]
		require.NotNil(t, character)
		assert.Equal(t, 2, character.Cases)
		assert.Equal(t, 3, character.Calls)
		assert.Equal(t, 2, character.MaxCalls)
		assert.Equal(t, map[int]int{1: 1, 2: 1}, character.Histogram)
		assert.Equal(t, 250, character.PromptTokens)
		assert.Equal(t, 25, character.CompletionTokens)
		assert.Equal(t, 83, character.PromptPerCall)
	})

	t.Run("Edge: the summary line after a rejected generation is not a call", func(t *testing.T) {
		path := writeTrace(t,
			traceEntry{Kind: "npc", Attempt: 1, Status: traceStatusRepair},
			traceEntry{Kind: "npc", Attempt: 3, Status: traceStatusFailed, Error: "output rejected after 3 attempts: name"},
		)

		totals, err := summarizeTraces([]string{path})
		require.NoError(t, err)
		assert.Equal(t, 1, totals["npc"].Cases)
		assert.Equal(t, 1, totals["npc"].Calls)
	})

	t.Run("Edge: an empty trace has no generations", func(t *testing.T) {
		path := writeTrace(t)

		totals, err := summarizeTraces([]string{path})
		require.NoError(t, err)
		assert.Empty(t, totals)
	})

	t.Run("Edge: a deterministic fallback entry after the calls is not a call", func(t *testing.T) {
		path := writeTrace(t,
			traceEntry{Kind: "character", Attempt: 1, Status: traceStatusRepair, FinishReason: "stop", RawOutput: "{}", PromptTokens: 100},
			traceEntry{Kind: "character", Attempt: 3, Status: traceStatusSuccess, PromptTokens: 0},
		)

		totals, err := summarizeTraces([]string{path})
		require.NoError(t, err)
		character := totals["character"]
		assert.Equal(t, 1, character.Cases)
		assert.Equal(t, 1, character.Calls)
		assert.Equal(t, 1, character.MaxCalls)
		assert.Equal(t, 100, character.PromptPerCall)
	})

	t.Run("Error: a line that is not JSON fails the summary", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "trace.jsonl")
		require.NoError(t, os.WriteFile(path, []byte("not json\n"), 0o600))

		_, err := summarizeTraces([]string{path})
		require.Error(t, err)
	})
}
