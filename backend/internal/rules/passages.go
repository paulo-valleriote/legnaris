package rules

import (
	_ "embed"
	"fmt"
	"regexp"

	"legnaris/backend/internal/license"
	"legnaris/backend/internal/sheet/catalog"
	sharedjson "legnaris/backend/shared/json"
)

type Kind string

const (
	KindSpell           Kind = "spell"
	KindFeat            Kind = "feat"
	KindClassFeature    Kind = "class_feature"
	KindSubclassFeature Kind = "subclass_feature"
	KindInvocation      Kind = "invocation"
	KindMetamagic       Kind = "metamagic"
)

type Passage struct {
	ID          string     `json:"id"`
	EntryID     string     `json:"entry_id"`
	Kind        Kind       `json:"kind"`
	Name        string     `json:"name"`
	Page        int        `json:"page"`
	Text        string     `json:"text"`
	License     license.ID `json:"-"`
	Attribution string     `json:"-"`
}

type Missing struct {
	EntryID string `json:"entry_id"`
	Reason  string `json:"reason"`
}

type Corpus struct {
	Version   string    `json:"version"`
	License   string    `json:"license"`
	SourceSHA string    `json:"source_sha256"`
	Missing   []Missing `json:"missing"`
	Passages  []Passage `json:"passages"`
}

var passageIDPattern = regexp.MustCompile(`^[a-z_]+(/[a-z0-9_]+){1,2}(#[2-9]|#[1-9][0-9])?$`)

//go:embed data/passages.json
var passagesJSON []byte

func Load() (*Corpus, error) {
	return decode(passagesJSON)
}

func decode(raw []byte) (*Corpus, error) {
	var corpus Corpus
	if err := sharedjson.DecodeBytes(raw, &corpus); err != nil {
		return nil, fmt.Errorf("decode passages: %w", err)
	}
	if license.ID(corpus.License) != license.CCBY4 {
		return nil, fmt.Errorf("passages license %q is not %q", corpus.License, license.CCBY4)
	}
	if corpus.Version != catalog.Version {
		return nil, fmt.Errorf("passages version %q is not %q", corpus.Version, catalog.Version)
	}
	seen := make(map[string]bool, len(corpus.Passages))
	for i := range corpus.Passages {
		passage := &corpus.Passages[i]
		if !passageIDPattern.MatchString(passage.ID) || seen[passage.ID] {
			return nil, fmt.Errorf("passage id %q is invalid or repeated", passage.ID)
		}
		seen[passage.ID] = true
		if passage.EntryID == "" || passage.Name == "" || passage.Text == "" || passage.Page <= 0 {
			return nil, fmt.Errorf("passage %q is incomplete", passage.ID)
		}
		passage.License = license.CCBY4
		passage.Attribution = license.SRDAttribution
	}
	return &corpus, nil
}
