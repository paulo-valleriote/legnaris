package llm_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/llm"
)

func TestInvalidOutputIsAPermanentFailure(t *testing.T) {
	t.Run("Happy path: an invalid output is permanent and carries the output error", func(t *testing.T) {
		err := fmt.Errorf("%w: output is not valid JSON", llm.ErrInvalidOutput)

		require.ErrorIs(t, err, llm.ErrInvalidOutput)
		require.ErrorIs(t, err, llm.ErrPermanent)
		require.NotErrorIs(t, err, llm.ErrTransient)
	})

	t.Run("Error: a permanent failure is not an invalid output", func(t *testing.T) {
		err := fmt.Errorf("%w: status 400", llm.ErrPermanent)

		require.NotErrorIs(t, err, llm.ErrInvalidOutput)
	})
}
