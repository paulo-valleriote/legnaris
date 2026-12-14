package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFifthCharacterConceptNotes(t *testing.T) {
	t.Run("Happy path: the free concept notes are editable and survive a save", func(t *testing.T) {
		tmpl := fifthTemplateByID(t, "fifth_character_v1")
		data := fifthSheet(t, tmpl, map[string]any{
			"identity.conceptNotes": "Longsword and shield; served in the city guard.",
		})
		assert.Equal(t, "Longsword and shield; served in the city guard.", data["identity"].(map[string]any)["conceptNotes"])
	})
}
