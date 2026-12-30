package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/rules"
)

func server(t *testing.T, broken string) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == broken {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		if r.URL.Path != "/api/embed" {
			_, _ = io.WriteString(w, `{"models":[{"name":"m","digest":"d","size":5000000}]}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		sent := string(body)
		assert.Contains(t, sent, `"truncate":false`)
		assert.Contains(t, sent, `"num_gpu":0`)
		if broken == "question" && strings.Contains(sent, "task: search result | query: ") {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		count := max(1, strings.Count(sent, "title: "))
		if broken == "short" {
			count = 0
		}
		_, _ = io.WriteString(w, `{"embeddings":[`+strings.TrimSuffix(strings.Repeat("[1,0],", count), ",")+`]}`)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func first(t *testing.T) string {
	t.Helper()
	corpus, err := rules.Load()
	require.NoError(t, err)
	passages := slices.Clone(corpus.Passages)
	slices.SortFunc(passages, func(a, b rules.Passage) int { return strings.Compare(a.ID, b.ID) })
	return passages[0].EntryID
}

func TestEmbeddings(t *testing.T) {
	dir := t.TempDir()
	intents := filepath.Join(dir, "intents.json")
	require.NoError(t, os.WriteFile(intents, []byte(`[{"entry_id":"spell/fireball","en":"Fireball","pt":"qqqq"},{"entry_id":"`+first(t)+`","en":"qqqq","pt":"qqqq"}]`), 0o600))
	o := options{intents: intents, vectors: filepath.Join(dir, "vectors.bin"), model: "m", url: server(t, ""), build: true}
	require.NoError(t, run(context.Background(), o, &strings.Builder{}))
	o.build, o.embeddings = false, true

	t.Run("Happy path: three rankings, memory and latency", func(t *testing.T) {
		var out strings.Builder

		require.NoError(t, run(context.Background(), o, &out))

		for _, want := range []string{"text en: 1/2", "text pt: 0/2", "embeddings en: 1/2", "embeddings pt: 1/2", "combined en: 2/2", "combined pt: 1/2", "m: 5 MB loaded", "median"} {
			assert.Contains(t, out.String(), want)
		}
	})

	for _, test := range []struct {
		name   string
		change func(*options)
	}{
		{"Error: the model fails to embed", func(o *options) { o.url = server(t, "/api/embed") }},
		{"Error: the model fails on a question after the warm up", func(o *options) { o.url = server(t, "question") }},
		{"Error: the model returns too few vectors", func(o *options) { o.url = server(t, "short") }},
		{"Error: the model list fails", func(o *options) { o.url = server(t, "/api/tags") }},
		{"Error: the memory report fails", func(o *options) { o.url = server(t, "/api/ps") }},
		{"Error: the model is not pulled", func(o *options) { o.model = "other" }},
		{"Error: the vectors were not built", func(o *options) { o.vectors = filepath.Join(dir, "absent") }},
		{"Error: the build cannot embed", func(o *options) { o.build, o.url = true, server(t, "/api/embed") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			changed := o
			test.change(&changed)

			assert.Error(t, run(context.Background(), changed, &strings.Builder{}))
		})
	}
}
