package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadVectors(t *testing.T) {
	corpus, err := Load()
	require.NoError(t, err)
	vectors := make([][]float32, len(corpus.Passages))
	for i := range vectors {
		vectors[i] = []float32{1, 0}
	}
	encode := func(t *testing.T, model string, passages []Passage, rows [][]float32) []byte {
		raw, err := EncodeVectors(model, "digest", passages, rows)
		require.NoError(t, err)
		return raw
	}

	t.Run("Happy path: the shipped vectors load for the passages", func(t *testing.T) {
		index, err := LoadVectors(corpus)

		require.NoError(t, err)
		assert.NotEmpty(t, index.digest)
	})

	for _, test := range []struct {
		name    string
		raw     []byte
		wantErr string
	}{
		{"Happy path: vectors of the embedding model load", encode(t, EmbeddingModel, corpus.Passages, vectors), ""},
		{"Error: vectors of another model are refused", encode(t, "other:1b", corpus.Passages, vectors), "vectors are built for"},
		{"Error: vectors for other passages are refused", encode(t, EmbeddingModel, corpus.Passages[:1], vectors[:1]), "stale"},
		{"Edge: a file without a header line is refused", []byte("no header"), "no header"},
		{"Edge: a header that is not JSON is refused", []byte("{\n"), "decode vector header"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := loadVectors(test.raw, corpus)

			if test.wantErr == "" {
				require.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, test.wantErr)
		})
	}
}
