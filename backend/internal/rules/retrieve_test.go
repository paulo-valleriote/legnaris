package rules_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/rules"
	sharedjson "legnaris/backend/shared/json"
)

func TestRetrieve(t *testing.T) {
	vectors, err := rules.DecodeVectors(encoded(t), "model", "digest", vectorPassages)
	require.NoError(t, err)
	text := rules.NewIndex(vectorPassages)
	down := errors.New("model down")
	answers := func(vector []float32, err error) func(context.Context, string) ([]float32, error) {
		return func(context.Context, string) ([]float32, error) { return vector, err }
	}
	built := func(context.Context) (string, error) { return "digest", nil }
	for _, test := range []struct {
		name      string
		retriever rules.Retriever
		question  string
		want      []string
		fallback  bool
	}{
		{"Happy path: the embeddings rank the passages", rules.Retriever{Text: text, Vectors: vectors, Embed: answers([]float32{1, 0}, nil), Digest: built}, "frost", []string{"a", "b"}, false},
		{"Error: a failing model falls back to text search", rules.Retriever{Text: text, Vectors: vectors, Embed: answers(nil, down), Digest: built}, "frost", []string{"c"}, true},
		{"Error: a vector of another size falls back", rules.Retriever{Text: text, Vectors: vectors, Embed: answers([]float32{1}, nil), Digest: built}, "frost", []string{"c"}, true},
		{"Edge: no vectors falls back", rules.Retriever{Text: text, Embed: answers([]float32{1, 0}, nil), Digest: built}, "frost", []string{"c"}, true},
		{"Edge: no model falls back", rules.Retriever{Text: text, Vectors: vectors}, "frost", []string{"c"}, true},
		{"Edge: no digest check falls back", rules.Retriever{Text: text, Vectors: vectors, Embed: answers([]float32{1, 0}, nil)}, "frost", []string{"c"}, true},
		{"Edge: a question with no word asks nothing", rules.Retriever{Text: text, Vectors: vectors, Embed: answers([]float32{1, 0}, nil), Digest: built}, " ?! ", nil, false},
		{"Edge: words past the length cap ask nothing", rules.Retriever{Text: text, Vectors: vectors, Embed: answers([]float32{1, 0}, nil), Digest: built}, strings.Repeat(" ", 2000) + "frost", nil, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := test.retriever.Retrieve(context.Background(), test.question, 2)

			assert.Equal(t, test.want, ids(got.Hits))
			assert.Equal(t, test.fallback, got.Fallback != nil, "%v", got.Fallback)
		})
	}

	t.Run("Edge: the digest is read on every question", func(t *testing.T) {
		live, failure := "digest", down
		retriever := rules.Retriever{Text: text, Vectors: vectors, Embed: answers([]float32{1, 0}, nil), Digest: func(context.Context) (string, error) {
			return live, failure
		}}
		semantic := func() bool { return retriever.Retrieve(context.Background(), "frost", 2).Fallback == nil }

		assert.False(t, semantic(), "the model is down")
		failure = nil
		assert.True(t, semantic(), "the model came up")
		live = "other"
		assert.False(t, semantic(), "the model was replaced")
	})

	t.Run("Edge: the digest and the vector share one deadline", func(t *testing.T) {
		var deadlines []time.Time
		seen := func(ctx context.Context) {
			deadline, ok := ctx.Deadline()
			require.True(t, ok)
			assert.LessOrEqual(t, time.Until(deadline), rules.QuestionTimeout)
			deadlines = append(deadlines, deadline)
		}
		retriever := rules.Retriever{Text: text, Vectors: vectors, Embed: func(ctx context.Context, _ string) ([]float32, error) {
			seen(ctx)
			return []float32{1, 0}, nil
		}, Digest: func(ctx context.Context) (string, error) {
			seen(ctx)
			return "digest", nil
		}}

		retriever.Retrieve(context.Background(), "frost", 2)

		require.Len(t, deadlines, 2)
		assert.Equal(t, deadlines[0], deadlines[1])
	})

	t.Run("Edge: a long question is cut and sent in the eval input format", func(t *testing.T) {
		var asked string
		retriever := rules.Retriever{Text: text, Vectors: vectors, Embed: func(_ context.Context, question string) ([]float32, error) {
			asked = question
			return []float32{1, 0}, nil
		}, Digest: built}

		retriever.Retrieve(context.Background(), strings.Repeat("\u00e7", 5000), 2)

		assert.Equal(t, rules.QuestionInput(strings.Repeat("\u00e7", 2000)), asked)
	})
}

func TestShippedVectors(t *testing.T) {
	corpus, err := rules.Load()
	require.NoError(t, err)
	raw, err := os.ReadFile("data/vectors.bin")
	require.NoError(t, err)
	line, _, found := bytes.Cut(raw, []byte{'\n'})
	require.True(t, found)
	var header rules.VectorHeader
	require.NoError(t, sharedjson.DecodeBytes(line, &header))

	_, err = rules.DecodeVectors(raw, header.Model, header.Digest, corpus.Passages)

	require.NoError(t, err, "Edge: regenerate with make eval-embeddings after the passages change")
	assert.Equal(t, "embeddinggemma:300m", header.Model)
	assert.Equal(t, 768, header.Size)
}

type countingObserver struct{ count int }

func (o *countingObserver) SearchFallback() { o.count++ }

func TestRetrieveCountsFallbacks(t *testing.T) {
	vectors, err := rules.DecodeVectors(encoded(t), "model", "digest", vectorPassages)
	require.NoError(t, err)
	text := rules.NewIndex(vectorPassages)
	embed := func(context.Context, string) ([]float32, error) { return []float32{1, 0}, nil }
	digest := func(context.Context) (string, error) { return "digest", nil }
	down := func(context.Context, string) ([]float32, error) { return nil, errors.New("model down") }

	for _, test := range []struct {
		name      string
		retriever rules.Retriever
		question  string
		want      int
	}{
		{"Happy path: embeddings answer without a fallback", rules.Retriever{Text: text, Vectors: vectors, Embed: embed, Digest: digest}, "frost", 0},
		{"Error: a failing model counts one fallback", rules.Retriever{Text: text, Vectors: vectors, Embed: down, Digest: digest}, "frost", 1},
		{"Edge: no vectors count one fallback", rules.Retriever{Text: text, Embed: embed, Digest: digest}, "frost", 1},
		{"Edge: a question with no word counts nothing", rules.Retriever{Text: text, Vectors: vectors, Embed: down, Digest: digest}, " ?! ", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			observer := &countingObserver{}
			test.retriever.Observer = observer

			test.retriever.Retrieve(context.Background(), test.question, 2)

			assert.Equal(t, test.want, observer.count)
		})
	}
}
