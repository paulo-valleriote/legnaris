package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/rules"
	"legnaris/backend/shared/logger"
)

const shippedEmbeddingDigest = "85462619ee721b466c5927d109d4cb765861907d5417b9109caebc4e614679f1"

type fallbackCount struct{ n int }

func (c *fallbackCount) SearchFallback() { c.n++ }

func embeddingStub(t *testing.T, digest string, embeds *atomic.Int32) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]string{{"name": rules.EmbeddingModel, "digest": digest}}})
		case "/api/embed":
			embeds.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float32{make([]float32, 768)}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func testLogger() logger.StructuredLogger {
	return logger.NewLogger(slog.LevelError)
}

func TestLevelUpRetriever(t *testing.T) {
	corpus, err := rules.Load()
	require.NoError(t, err)

	t.Run("Happy path: without OLLAMA_URL the rules are searched as text only", func(t *testing.T) {
		observer := &fallbackCount{}

		retriever := levelUpRetriever(corpus, "", observer, testLogger())
		got := retriever.Retrieve(context.Background(), "protect my allies", 3)

		assert.Nil(t, retriever.Vectors)
		assert.Nil(t, retriever.Embed)
		assert.Nil(t, retriever.Digest)
		assert.Len(t, got.Hits, 3, "text search still answers")
		assert.Equal(t, 0, observer.n, "staging asks for no embeddings, so nothing falls back")
	})

	t.Run("Happy path: the embedding model answers questions and loads at start", func(t *testing.T) {
		var embeds atomic.Int32
		server := embeddingStub(t, shippedEmbeddingDigest, &embeds)
		observer := &fallbackCount{}

		retriever := levelUpRetriever(corpus, server.URL, observer, testLogger())
		got := retriever.Retrieve(context.Background(), "protect my allies", 3)

		require.NoError(t, got.Fallback)
		assert.Len(t, got.Hits, 3)
		require.Eventually(t, func() bool { return embeds.Load() == 2 }, 5*time.Second, 10*time.Millisecond, "one warm-up call at start and one for the question")
		assert.Equal(t, 0, observer.n)
	})

	t.Run("Error: a model with another digest falls back and is counted", func(t *testing.T) {
		var embeds atomic.Int32
		server := embeddingStub(t, "other-build", &embeds)
		observer := &fallbackCount{}

		retriever := levelUpRetriever(corpus, server.URL, observer, testLogger())
		got := retriever.Retrieve(context.Background(), "protect my allies", 3)

		require.Error(t, got.Fallback)
		assert.Len(t, got.Hits, 3, "text search still answers")
		assert.Equal(t, 1, observer.n)
	})

	t.Run("Edge: an unreachable model still boots the worker and falls back", func(t *testing.T) {
		server := httptest.NewServer(http.NotFoundHandler())
		url := server.URL
		server.Close()
		observer := &fallbackCount{}

		retriever := levelUpRetriever(corpus, url, observer, testLogger())
		got := retriever.Retrieve(context.Background(), "protect my allies", 3)

		require.Error(t, got.Fallback)
		assert.Len(t, got.Hits, 3)
		assert.Equal(t, 1, observer.n)
	})
}

func TestWarmUpRetriesUntilTheModelAnswers(t *testing.T) {
	corpus, err := rules.Load()
	require.NoError(t, err)
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]string{{"name": rules.EmbeddingModel, "digest": shippedEmbeddingDigest}}})
		case "/api/embed":
			if attempts.Add(1) == 1 {
				http.Error(w, "loading", http.StatusServiceUnavailable)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float32{make([]float32, 768)}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	levelUpRetriever(corpus, server.URL, &fallbackCount{}, testLogger())

	require.Eventually(t, func() bool { return attempts.Load() >= 2 }, 15*time.Second, 50*time.Millisecond, "the warm-up retries after a failed call")
}

func TestLevelUpRetrieverDoesNotWaitForTheWarmUp(t *testing.T) {
	corpus, err := rules.Load()
	require.NoError(t, err)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/embed" {
			<-release
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]string{{"name": rules.EmbeddingModel, "digest": shippedEmbeddingDigest}}})
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })

	start := time.Now()
	levelUpRetriever(corpus, server.URL, &fallbackCount{}, testLogger())

	assert.Less(t, time.Since(start), time.Second, "a model that is still loading must not delay the worker's boot")
}
