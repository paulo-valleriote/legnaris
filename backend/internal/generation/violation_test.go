package generation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestViolationRendering(t *testing.T) {
	t.Run("Happy path: a path field renders as field then reason", func(t *testing.T) {
		violation := newViolation("abilities.strength.mod", "2 should be 1")
		assert.Equal(t, "abilities.strength.mod 2 should be 1", violation.String())
	})

	t.Run("Happy path: a group field keeps its colon", func(t *testing.T) {
		violation := newViolation("spells:", "a spell has no name")
		assert.Equal(t, "spells: a spell has no name", violation.String())
	})

	t.Run("Happy path: messages keep the order of the violations", func(t *testing.T) {
		violations := []Violation{
			newViolation("skills:", "0 proficient choices, expected 2"),
			newViolation("identity.level", "21 is outside 1-20"),
		}
		assert.Equal(t, []string{
			"skills: 0 proficient choices, expected 2",
			"identity.level 21 is outside 1-20",
		}, violationMessages(violations))
	})

	t.Run("Edge: no violations give no messages", func(t *testing.T) {
		assert.Nil(t, violationMessages(nil))
		assert.Nil(t, violationMessages([]Violation{}))
	})
}
