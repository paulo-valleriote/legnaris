package ollama_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/platform/ollama"
	"legnaris/backend/internal/rules"
)

func server(t *testing.T, status int, answer string) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func stuck(t *testing.T) string {
	t.Helper()
	release := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	t.Cleanup(s.Close)
	t.Cleanup(func() { close(release) })
	return s.URL
}

func TestEmbed(t *testing.T) {
	for _, test := range []struct {
		name, url string
		want      []float32
	}{
		{"Happy path: the vector of the input", server(t, http.StatusOK, `{"model":"m","embeddings":[[1,0]]}`), []float32{1, 0}},
		{"Error: the model fails", server(t, http.StatusInternalServerError, "boom"), nil},
		{"Error: the answer is not JSON", server(t, http.StatusOK, "boom"), nil},
		{"Error: the answer has no vector", server(t, http.StatusOK, `{"embeddings":[]}`), nil},
		{"Error: the model does not answer in time", stuck(t), nil},
		{"Error: the address is invalid", "://", nil},
		{"Edge: no address", "", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := ollama.New(test.url, "m", 100*time.Millisecond).Embed(context.Background(), "q")

			assert.Equal(t, test.want, got)
			assert.Equal(t, test.want == nil, err != nil, "%v", err)
		})
	}
}

func TestEmbedRequest(t *testing.T) {
	var method, path, body string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		method, path, body = r.Method, r.URL.Path, string(sent)
		_, _ = io.WriteString(w, `{"embeddings":[[1,0]]}`)
	}))
	t.Cleanup(s.Close)

	_, err := ollama.New(s.URL, "m", time.Second).Embed(context.Background(), rules.QuestionInput("frost"))

	require.NoError(t, err, "Happy path: the request the server receives")
	assert.Equal(t, http.MethodPost, method)
	assert.Equal(t, "/api/embed", path)
	assert.JSONEq(t, `{"model":"m","input":["task: search result | query: frost"],"truncate":false,"options":{"num_gpu":0}}`, body)
}

func TestRetrieverFallback(t *testing.T) {
	passages := []rules.Passage{{ID: "a", Name: "Frost", Text: "cold"}}
	raw, err := rules.EncodeVectors("m", "built", passages, [][]float32{{1, 0}})
	require.NoError(t, err)
	vectors, err := rules.DecodeVectors(raw, "m", "built", passages)
	require.NoError(t, err)
	const built = `{"models":[{"name":"m","digest":"built"}],"embeddings":[[1,0]]}`
	for _, test := range []struct {
		name, url string
		fallback  bool
	}{
		{"Happy path: the model ranks the passages", server(t, http.StatusOK, built), false},
		{"Error: the model fails", server(t, http.StatusInternalServerError, "boom"), true},
		{"Error: the model times out", stuck(t), true},
		{"Error: the model has another digest", server(t, http.StatusOK, `{"models":[{"name":"m","digest":"other"}],"embeddings":[[1,0]]}`), true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := ollama.New(test.url, "m", 100*time.Millisecond)
			retriever := rules.Retriever{Text: rules.NewIndex(passages), Vectors: vectors, Embed: client.Embed, Digest: client.Digest}

			got := retriever.Retrieve(context.Background(), "frost", 1)

			require.Len(t, got.Hits, 1)
			assert.Equal(t, test.fallback, got.Fallback != nil, "%v", got.Fallback)
		})
	}
}

func TestModelLists(t *testing.T) {
	listed := server(t, http.StatusOK, `{"models":[{"name":"m","digest":"d","size":5}]}`)
	for _, test := range []struct {
		name, url, model string
		found            bool
	}{
		{"Happy path: the model is listed", listed, "m", true},
		{"Error: the model is not listed", listed, "other", false},
		{"Error: the list fails", server(t, http.StatusInternalServerError, "boom"), "m", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := ollama.New(test.url, test.model, time.Second)

			digest, digestErr := client.Digest(context.Background())
			size, memoryErr := client.Memory(context.Background())

			assert.Equal(t, test.found, digestErr == nil, "%v", digestErr)
			assert.Equal(t, test.found, memoryErr == nil, "%v", memoryErr)
			if test.found {
				assert.Equal(t, "d", digest)
				assert.Equal(t, int64(5), size)
			}
		})
	}
}
