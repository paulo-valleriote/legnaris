package rules_test

import (
	"errors"
	"os"
	"strings"
	"testing"
	"unicode"

	"legnaris/backend/internal/rules"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func passage(id, text string) rules.Passage {
	return rules.Passage{ID: id, EntryID: id, Name: id, Text: text}
}

func ids(hits []rules.Hit) []string {
	var found []string
	for _, hit := range hits {
		found = append(found, hit.Passage.ID)
	}
	return found
}

func TestSearch(t *testing.T) {
	index := rules.NewIndex([]rules.Passage{
		passage("b", "a ward that protects allies"),
		passage("a", "a ward that protects allies"),
		passage("c", "fire burns the target and the fire spreads"),
		passage("d", "Prote\u00e7\u00e3o against fire"),
	})
	for _, test := range []struct {
		name     string
		question string
		limit    int
		want     []string
	}{
		{"Happy path: the passage with more of the word comes first", "fire", 5, []string{"c", "d"}},
		{"Edge: equal scores are ordered by id", "ward", 5, []string{"a", "b"}},
		{"Edge: case, punctuation and accents are ignored", "PROTECAO!?", 5, []string{"d"}},
		{"Edge: an empty question", "", 5, nil},
		{"Edge: only spaces and punctuation", "  ?! ", 5, nil},
		{"Edge: no match", "zzzz", 5, nil},
		{"Edge: a very long question", strings.Repeat("fire ", 100000), 5, []string{"c", "d"}},
		{"Edge: words past the length cap are not read", strings.Repeat("z", 2000) + " fire", 5, nil},
		{"Edge: zero limit", "fire", 0, nil},
		{"Edge: negative limit", "fire", -1, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, ids(index.Search(test.question, test.limit)))
		})
	}

	t.Run("Edge: a repeated word counts once, scores included", func(t *testing.T) {
		assert.Equal(t, index.Search("ward", 5), index.Search("ward ward ward", 5))
	})

	filler := strings.Repeat("filler ", 30)
	for _, test := range []struct {
		name     string
		passages []rules.Passage
		question string
	}{
		{"Happy path: more occurrences of the word rank higher", []rules.Passage{passage("a", "fire one two"), passage("z", "fire fire fire")}, "fire"},
		{"Happy path: a rare word outweighs a common one", []rules.Passage{passage("a", "common one"), passage("b", "common two"), passage("c", "common three"), passage("z", "rare four")}, "common rare"},
		{"Happy path: a shorter passage ranks higher", []rules.Passage{passage("a", "fire "+filler), passage("z", "fire")}, "fire"},
	} {
		t.Run(test.name, func(t *testing.T) {
			hits := rules.NewIndex(test.passages).Search(test.question, 1)

			require.Len(t, hits, 1)
			assert.Equal(t, "z", hits[0].Passage.ID)
		})
	}

	t.Run("Edge: an empty index", func(t *testing.T) {
		assert.Empty(t, rules.NewIndex(nil).Search("fire", 5))
	})

	t.Run("Happy path: the embedded passages are searchable and keep their attribution", func(t *testing.T) {
		corpus, err := rules.Load()
		require.NoError(t, err)

		hits := rules.NewIndex(corpus.Passages).Search("Acid Arrow", rules.EvalDepth)

		require.NotEmpty(t, hits)
		assert.Equal(t, "spell/acid_arrow", hits[0].Passage.ID)
		assert.NotEmpty(t, hits[0].Passage.Attribution)
		assert.Positive(t, hits[0].Score)
	})
}

func TestEvaluate(t *testing.T) {
	var passages []rules.Passage
	for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
		passages = append(passages, passage(id, "fire"))
	}

	index := rules.NewIndex(passages)
	search := func(question string) ([]rules.Hit, error) { return index.Search(question, 50), nil }

	scores, err := rules.Evaluate(search, []rules.Intent{
		{EntryID: "e", English: "fire", Portuguese: "fire"},
		{EntryID: "f", English: "fire", Portuguese: "fire"},
	})

	require.NoError(t, err)
	require.Len(t, scores, 2)
	for _, score := range scores {
		assert.Equal(t, 1, score.Hits, "Edge: the fifth result counts and the sixth does not")
		assert.Equal(t, []string{"f"}, score.Missed)
	}
}

func TestEvaluateStopsOnError(t *testing.T) {
	down := errors.New("model down")
	for _, test := range []struct {
		name  string
		after int
	}{
		{"Error: the first question fails", 0},
		{"Error: a later question fails", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			asked := 0
			search := func(string) ([]rules.Hit, error) {
				if asked++; asked > test.after {
					return nil, down
				}
				return nil, nil
			}

			scores, err := rules.Evaluate(search, []rules.Intent{{EntryID: "a", English: "x", Portuguese: "y"}})

			require.ErrorIs(t, err, down)
			assert.Empty(t, scores)
		})
	}
}

func words(text string) string {
	return " " + strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }), " ") + " "
}

func TestShippedIntents(t *testing.T) {
	corpus, err := rules.Load()
	require.NoError(t, err)
	raw, err := os.ReadFile("../../../evals/retrieval/intents.json")
	require.NoError(t, err)
	intents, err := rules.DecodeIntents(raw, corpus.Passages)
	require.NoError(t, err)
	names := map[string]string{}
	for _, one := range corpus.Passages {
		names[one.EntryID] = one.Name
	}

	t.Run("Happy path: about forty intents, one per entry", func(t *testing.T) {
		assert.GreaterOrEqual(t, len(intents), 40)
		seen := map[string]bool{}
		for _, intent := range intents {
			assert.False(t, seen[intent.EntryID], intent.EntryID)
			seen[intent.EntryID] = true
		}
	})

	t.Run("Edge: no intent names its target", func(t *testing.T) {
		for _, intent := range intents {
			assert.NotContains(t, words(intent.English), words(names[intent.EntryID]), intent.EntryID)
			assert.NotContains(t, words(intent.Portuguese), words(names[intent.EntryID]), intent.EntryID)
		}
	})
}
