package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	ErrNoFilters          = errors.New("the workflow has no path filters")
	ErrUnsupportedPattern = errors.New("unsupported path pattern")
	ErrNoInputs           = errors.New("no tracked file matches the path filter")
	ErrMalformedIndex     = errors.New("malformed git index record")
)

var globTokens = strings.NewReplacer(`\*\*/`, `(?:.*/)?`, `\*\*`, `.*`, `\*`, `[^/]*`)

func PathFilters(workflow []byte) (map[string][]string, error) {
	var doc struct {
		Jobs map[string]struct {
			Steps []struct {
				ID   string            `yaml:"id"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(workflow, &doc); err != nil {
		return nil, fmt.Errorf("decode workflow: %w", err)
	}
	for _, step := range doc.Jobs["changes"].Steps {
		if step.ID != "filter" {
			continue
		}
		var filters map[string][]string
		if err := yaml.Unmarshal([]byte(step.With["filters"]), &filters); err != nil {
			return nil, fmt.Errorf("decode path filters: %w", err)
		}
		if len(filters) > 0 {
			return filters, nil
		}
	}
	return nil, ErrNoFilters
}

func Match(pattern, file string) (bool, error) {
	if strings.ContainsAny(pattern, "?[]{}()!") {
		return false, fmt.Errorf("%w: %q", ErrUnsupportedPattern, pattern)
	}
	return regexp.MatchString("^"+globTokens.Replace(regexp.QuoteMeta(pattern))+"$", file)
}

func InputHash(patterns []string, index string) (string, error) {
	var inputs []string
	for _, record := range strings.Split(index, "\x00") {
		if record == "" {
			continue
		}
		_, file, found := strings.Cut(record, "\t")
		if !found {
			return "", fmt.Errorf("%w: %q", ErrMalformedIndex, record)
		}
		for _, pattern := range patterns {
			matched, err := Match(pattern, file)
			if err != nil {
				return "", err
			}
			if matched {
				inputs = append(inputs, record)
				break
			}
		}
	}
	if len(inputs) == 0 {
		return "", ErrNoInputs
	}
	slices.Sort(inputs)
	sum := sha256.Sum256([]byte(strings.Join(inputs, "\x00")))
	return hex.EncodeToString(sum[:]), nil
}
