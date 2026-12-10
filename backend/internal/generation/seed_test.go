package generation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRandomSeed(t *testing.T) {
	t.Run("Happy path: two generations get different positive seeds", func(t *testing.T) {
		first := RandomSeed()
		second := RandomSeed()
		assert.Positive(t, first)
		assert.Positive(t, second)
		assert.NotEqual(t, first, second)
	})
}
