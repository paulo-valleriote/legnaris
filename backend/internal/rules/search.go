package rules

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	saturation       = 1.2
	lengthWeight     = 0.75
	maxQuestionRunes = 2000
)

type Hit struct {
	Passage Passage
	Score   float64
}

type Index struct {
	passages []Passage
	terms    []map[string]int
	lengths  []int
	spread   map[string]int
	average  float64
}

func tokenize(text string) []string {
	plain := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(text))
	return strings.FieldsFunc(plain, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func NewIndex(passages []Passage) *Index {
	index := &Index{passages: passages, spread: map[string]int{}}
	total := 0
	for _, passage := range passages {
		words := tokenize(passage.Name + " " + passage.Text)
		counts := map[string]int{}
		for _, word := range words {
			counts[word]++
		}
		for word := range counts {
			index.spread[word]++
		}
		index.terms = append(index.terms, counts)
		index.lengths = append(index.lengths, len(words))
		total += len(words)
	}
	if len(passages) > 0 {
		index.average = float64(total) / float64(len(passages))
	}
	return index
}

func (index *Index) Search(question string, limit int) []Hit {
	if runes := []rune(question); len(runes) > maxQuestionRunes {
		question = string(runes[:maxQuestionRunes])
	}
	words := tokenize(question)
	slices.Sort(words)
	words = slices.Compact(words)
	var hits []Hit
	for i, counts := range index.terms {
		score := 0.0
		for _, word := range words {
			frequency := float64(counts[word])
			if frequency == 0 {
				continue
			}
			with := float64(index.spread[word])
			rarity := math.Log(1 + (float64(len(index.passages))-with+0.5)/(with+0.5))
			length := 1 - lengthWeight + lengthWeight*float64(index.lengths[i])/index.average
			score += rarity * frequency * (saturation + 1) / (frequency + saturation*length)
		}
		if score > 0 {
			hits = append(hits, Hit{Passage: index.passages[i], Score: score})
		}
	}
	slices.SortFunc(hits, func(a, b Hit) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Passage.ID, b.Passage.ID))
	})
	return hits[:max(0, min(limit, len(hits)))]
}
