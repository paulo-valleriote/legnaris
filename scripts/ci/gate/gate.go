package gate

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	sharedjson "legnaris/backend/shared/json"
)

const (
	resultSuccess = "success"
	resultSkipped = "skipped"
)

var ErrNoJobs = errors.New("no job results to check")

type job struct {
	Result string `json:"result"`
}

func Failures(needsJSON, skippable string) ([]string, error) {
	var jobs map[string]job
	if err := sharedjson.DecodeBytes([]byte(needsJSON), &jobs); err != nil {
		return nil, fmt.Errorf("decode job results: %w", err)
	}
	if len(jobs) == 0 {
		return nil, ErrNoJobs
	}

	allowed := strings.Fields(skippable)
	var failures []string
	for name, j := range jobs {
		if j.Result == resultSuccess || (j.Result == resultSkipped && slices.Contains(allowed, name)) {
			continue
		}
		failures = append(failures, fmt.Sprintf("%s ended as %q", name, j.Result))
	}
	slices.Sort(failures)
	return failures, nil
}
