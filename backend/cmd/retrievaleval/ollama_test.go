package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		count := strings.Count(string(body), "title: ")
		if count == 0 {
			count = 1
		}
		_, _ = io.WriteString(w, `{"embeddings":[`+strings.TrimSuffix(strings.Repeat("[1,0],", count), ",")+`]}`)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func TestEmbeddings(t *testing.T) {
	dir := t.TempDir()
	intents := filepath.Join(dir, "intents.json")
	require.NoError(t, os.WriteFile(intents, []byte(`[{"entry_id":"spell/fireball","en":"Fireball","pt":"qqqq"}]`), 0o600))
	o := options{intents: intents, vectors: filepath.Join(dir, "vectors.bin"), model: "m", url: server(t, ""), build: true}
	require.NoError(t, run(context.Background(), o, &strings.Builder{}))
	o.build, o.embeddings = false, true

	t.Run("Happy path: three rankings, memory and latency", func(t *testing.T) {
		var out strings.Builder

		require.NoError(t, run(context.Background(), o, &out))

		for _, want := range []string{"text en:", "text pt:", "embeddings en:", "embeddings pt:", "combined en:", "combined pt:", "m: 5 MB loaded", "median"} {
			assert.Contains(t, out.String(), want)
		}
	})

	for _, test := range []struct {
		name   string
		change func(*options)
	}{
		{"Error: the model fails to embed", func(o *options) { o.url = server(t, "/api/embed") }},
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
