package license_test

import (
	"encoding/json"
	"testing"

	"legnaris/backend/internal/license"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSections(t *testing.T) {
	sections := license.Sections()

	t.Run("Happy path: the two legal blocks are served in order", func(t *testing.T) {
		require.Len(t, sections, 2)
		assert.Equal(t, license.CCBY4, sections[0].ID)
		assert.Equal(t, license.ORC, sections[1].ID)
	})

	t.Run("Happy path: the ORC notice and attribution are literal", func(t *testing.T) {
		orc := sections[1]
		assert.Equal(t, "This product is licensed under the ORC License held in the Library of Congress at TX 9-307-067 and available online at various locations including www.chaosium.com/orclicense, www.azoralaw.com/orclicense, www.gencon.com/orclicense and others. All warranties are disclaimed as set forth therein.", orc.Notice)
		assert.Equal(t, "This product is based on the following Licensed Material: \"Basic Roleplaying: Universal Game Engine,\" copyright \u00a9 2024 Chaosium Inc., by Jason Durall and Steve Perrin.", orc.Attribution)
		assert.Contains(t, orc.ReservedMaterial, "Reserved Material")
		assert.Contains(t, orc.ReservedMaterial, "Chaosium")
	})

	t.Run("Happy path: the CC-BY block carries the SRD 5.2.1 notice and the changes text", func(t *testing.T) {
		cc := sections[0]
		assert.Contains(t, cc.Notice, "System Reference Document 5.2.1")
		assert.Contains(t, cc.Notice, "Creative Commons Attribution 4.0")
		assert.Contains(t, cc.Changes, "Legnaris adapts")
		assert.Empty(t, cc.Attribution, "the CC-BY attribution is the notice; the adaptation lives in changes")
	})

	t.Run("Happy path: the JSON omits the CC-BY attribution and carries changes", func(t *testing.T) {
		raw, err := json.Marshal(sections[0])
		require.NoError(t, err)
		assert.NotContains(t, string(raw), `"attribution"`)
		assert.Contains(t, string(raw), `"changes"`)

		orcRaw, err := json.Marshal(sections[1])
		require.NoError(t, err)
		assert.Contains(t, string(orcRaw), `"attribution"`)
		assert.NotContains(t, string(orcRaw), `"changes"`)
	})

	t.Run("Edge: the returned slice is a copy", func(t *testing.T) {
		sections[0].Title = "mutated"
		assert.NotEqual(t, "mutated", license.Sections()[0].Title)
	})
}

func TestValidAndNormalize(t *testing.T) {
	t.Run("Happy path: empty normalizes to own", func(t *testing.T) {
		assert.Equal(t, license.Own, license.Normalize(""))
		assert.True(t, license.Valid(""))
	})

	t.Run("Happy path: the three closed values are accepted", func(t *testing.T) {
		for _, id := range []license.ID{license.Own, license.CCBY4, license.ORC} {
			assert.True(t, license.Valid(id))
		}
	})

	t.Run("Error: an unknown license is refused", func(t *testing.T) {
		assert.False(t, license.Valid("ogl-1.0a"))
	})
}
