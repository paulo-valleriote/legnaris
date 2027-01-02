package generation

import (
	"context"
	"log/slog"
	"testing"

	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/plan"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type buildResultObserver struct {
	reportObserver
	results []string
	invalid int
	retries int
}

func (o *buildResultObserver) GenerationInvalidOutput(string, string) {
	o.invalid++
}

func (o *buildResultObserver) GenerationSchemaRetry(string, string) {
	o.retries++
}

func (o *buildResultObserver) GenerationCharacterBuild(_, _, result string) {
	o.results = append(o.results, result)
}

func TestCorrectCharacterFailure(t *testing.T) {
	cases := []struct {
		name      string
		number    int
		wantError string
	}{
		{name: "Error: a correction that fails on the first call counts once and reports 1 attempt", number: 1, wantError: "output rejected after 1 attempt: "},
		{name: "Error: a correction that fails on the third call reports 3 attempts", number: 3, wantError: "output rejected after 3 attempts: "},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			observer := &buildResultObserver{}
			worker := &Worker{observer: observer, logger: logger.NewLogger(slog.LevelDebug)}
			meta := Metadata{}
			report := Attempt{Number: testCase.number, Kind: plan.KindCharacter, Response: llm.Response{Model: "probe/model"}, Violations: 2}
			in := CharacterInput{Report: worker.reportAttempt(context.Background(), Document{ID: "probe"}, &meta, true)}

			_, err := correctCharacter(in, report, CharacterOrder{}, "probe/model")

			require.ErrorIs(t, err, ErrInvalidOutput)
			assert.Contains(t, err.Error(), testCase.wantError)
			assert.Equal(t, ErrorCodeInvalidOutput, failureCode(err))
			assert.Equal(t, []string{CharacterBuildCorrectionFailed}, observer.results)
			assert.Equal(t, 1, observer.invalid)
			assert.Zero(t, observer.retries)
			assert.Equal(t, 2, meta.MechanicalViolations)
		})
	}
}
