package rules_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/rules"
)

var vectorPassages = []rules.Passage{passage("a", "ward"), passage("b", "fire"), passage("c", "frost")}

func encoded(t *testing.T) []byte {
	t.Helper()
	raw, err := rules.EncodeVectors("model", "digest", vectorPassages, [][]float32{{1, 0}, {0, 1}, {0, 1}})
	require.NoError(t, err)
	return raw
}

func TestEncodeVectors(t *testing.T) {
	for _, test := range []struct {
		name    string
		vectors [][]float32
	}{
		{"Error: no vector", nil},
		{"Error: fewer vectors than passages", [][]float32{{1}}},
		{"Error: an empty vector", [][]float32{{}, {}, {}}},
		{"Error: vectors of different sizes", [][]float32{{1, 0}, {1}, {1, 0}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := rules.EncodeVectors("model", "digest", vectorPassages, test.vectors)

			assert.Error(t, err)
		})
	}
}

func TestDecodeVectors(t *testing.T) {
	raw := encoded(t)
	changed := []rules.Passage{passage("a", "ward"), passage("b", "fire"), passage("c", "ice")}
	for _, test := range []struct {
		name          string
		raw           []byte
		model, digest string
		passages      []rules.Passage
		valid         bool
	}{
		{"Happy path: what was encoded", raw, "model", "digest", vectorPassages, true},
		{"Error: another model", raw, "other", "digest", vectorPassages, false},
		{"Error: another build of the model", raw, "model", "other", vectorPassages, false},
		{"Error: a passage text changed", raw, "model", "digest", changed, false},
		{"Error: a cut file", raw[:len(raw)-1], "model", "digest", vectorPassages, false},
		{"Error: no header", []byte("zz"), "model", "digest", vectorPassages, false},
		{"Error: a header that is not JSON", []byte("zz\n"), "model", "digest", vectorPassages, false},
		{"Error: an empty file", nil, "model", "digest", vectorPassages, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := rules.DecodeVectors(test.raw, test.model, test.digest, test.passages)

			assert.Equal(t, test.valid, err == nil, "%v", err)
		})
	}
}

func TestVectorSearch(t *testing.T) {
	index, err := rules.DecodeVectors(encoded(t), "model", "digest", vectorPassages)
	require.NoError(t, err)
	for _, test := range []struct {
		name     string
		question []float32
		limit    int
		want     []string
		valid    bool
	}{
		{"Happy path: the closest passage comes first", []float32{1, 0}, 2, []string{"a", "b"}, true},
		{"Edge: equal scores are ordered by id", []float32{0, 1}, 9, []string{"b", "c", "a"}, true},
		{"Edge: negative limit", []float32{0, 1}, -1, nil, true},
		{"Error: a question of another size", []float32{1}, 2, nil, false},
		{"Error: a question that is not a number", []float32{float32(math.NaN()), 0}, 2, nil, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			hits, err := index.Search(test.question, test.limit)

			assert.Equal(t, test.valid, err == nil, "%v", err)
			assert.Equal(t, test.want, ids(hits))
		})
	}
}

func TestFuse(t *testing.T) {
	hits := func(names ...string) (out []rules.Hit) {
		for _, name := range names {
			out = append(out, rules.Hit{Passage: passage(name, "x")})
		}
		return out
	}
	for _, test := range []struct {
		name  string
		lists [][]rules.Hit
		limit int
		want  []string
	}{
		{"Happy path: a passage in both lists beats a first place in one", [][]rules.Hit{hits("a", "c"), hits("b", "c")}, 3, []string{"c", "a", "b"}},
		{"Edge: one empty list keeps the other order", [][]rules.Hit{nil, hits("b", "a")}, 5, []string{"b", "a"}},
		{"Edge: no list", nil, 5, nil},
		{"Edge: the limit cuts", [][]rules.Hit{hits("a", "b")}, 1, []string{"a"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, ids(rules.Fuse(test.limit, test.lists...)))
		})
	}
}
