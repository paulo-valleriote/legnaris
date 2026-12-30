package rules

import (
	"fmt"
	"slices"
	"strings"

	sharedjson "legnaris/backend/shared/json"
)

const EvalDepth = 5

type Intent struct {
	EntryID    string `json:"entry_id"`
	English    string `json:"en"`
	Portuguese string `json:"pt"`
}

type Score struct {
	Language string
	Hits     int
	Total    int
	Missed   []string
}

func (score Score) String() string {
	rate := 0.0
	if score.Total > 0 {
		rate = 100 * float64(score.Hits) / float64(score.Total)
	}
	return fmt.Sprintf("%s: %d/%d in the first %d (%.1f%%), missed: %s", score.Language, score.Hits, score.Total, EvalDepth, rate, strings.Join(score.Missed, " "))
}

func DecodeIntents(raw []byte, passages []Passage) ([]Intent, error) {
	var intents []Intent
	if err := sharedjson.DecodeBytes(raw, &intents); err != nil {
		return nil, fmt.Errorf("decode intents: %w", err)
	}
	if len(intents) == 0 {
		return nil, fmt.Errorf("no intents")
	}
	for _, intent := range intents {
		known := slices.ContainsFunc(passages, func(passage Passage) bool { return passage.EntryID == intent.EntryID })
		if !known || strings.TrimSpace(intent.English) == "" || strings.TrimSpace(intent.Portuguese) == "" {
			return nil, fmt.Errorf("intent for %q is incomplete or has no passage", intent.EntryID)
		}
	}
	return intents, nil
}

func Evaluate(search func(question string) ([]Hit, error), intents []Intent) ([]Score, error) {
	scores := []Score{{Language: "en"}, {Language: "pt"}}
	for _, intent := range intents {
		for i, question := range []string{intent.English, intent.Portuguese} {
			scores[i].Total++
			hits, err := search(question)
			if err != nil {
				return nil, fmt.Errorf("search %q: %w", question, err)
			}
			found := slices.ContainsFunc(hits[:min(EvalDepth, len(hits))], func(hit Hit) bool { return hit.Passage.EntryID == intent.EntryID })
			if found {
				scores[i].Hits++
			} else {
				scores[i].Missed = append(scores[i].Missed, intent.EntryID)
			}
		}
	}
	return scores, nil
}
