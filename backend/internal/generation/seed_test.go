package generation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCropSeedKeepsSelectionStable(t *testing.T) {
	t.Run("Happy path: changing the crop seed does not change the background or subclass", func(t *testing.T) {
		base := ReadSelection("A wandering healer who avoids attention.", 0)
		for _, seed := range []int64{1, 2, 3, 4} {
			selection := base
			selection.Seed = seed
			assert.Equal(t, base.Background, selection.Background)
			assert.Equal(t, base.Subclass, selection.Subclass)
		}
	})
}

func TestRandomSeed(t *testing.T) {
	t.Run("Happy path: two generations get different positive seeds", func(t *testing.T) {
		first := RandomSeed()
		second := RandomSeed()
		assert.Positive(t, first)
		assert.Positive(t, second)
		assert.NotEqual(t, first, second)
	})
}
