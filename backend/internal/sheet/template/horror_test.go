package template

import (
	"testing"

	"legnaris/backend/internal/license"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHorrorTemplateContract(t *testing.T) {
	tmpl := horrorTemplate

	t.Run("Happy path: the template is a non-creatable draft outside development, non-default and ORC", func(t *testing.T) {
		assert.Equal(t, horrorID, tmpl.ID)
		assert.Equal(t, StateDraft, tmpl.State)
		assert.False(t, tmpl.State.Listed(false))
		assert.False(t, tmpl.Creatable(false))
		assert.True(t, tmpl.State.Listed(true))
		assert.True(t, tmpl.Creatable(true))
		assert.False(t, tmpl.Default)
		assert.Equal(t, license.ORC, tmpl.License)
		assert.Empty(t, tmpl.GameSystemID)
		assert.Empty(t, tmpl.Actions, "BRP has no reset action in this template")
		assert.Equal(t, "identity.characterName", tmpl.NameLeaf)
	})

	t.Run("Happy path: character, NPC and enemy are accepted", func(t *testing.T) {
		for _, kind := range []plan.SheetKind{plan.KindCharacter, plan.KindNPC, plan.KindEnemy} {
			assert.True(t, tmpl.AcceptsKind(kind), kind)
		}
	})

	t.Run("Happy path: the twelve BRP skills carry their base chances", func(t *testing.T) {
		group := horrorSkillGroup()
		require.Len(t, group, len(horrorSkills))
		for _, skill := range horrorSkills {
			node, ok := group[skill.key]
			require.True(t, ok, skill.key)
			require.NotNil(t, node.Schema)
			assert.InDelta(t, skill.base, node.Schema.Default, 1e-9, skill.key)
			assert.InDelta(t, 0, *node.Schema.Min, 1e-9, skill.key)
			assert.InDelta(t, 100, *node.Schema.Max, 1e-9, skill.key)
		}
	})

	t.Run("Happy path: the three weapons are static groups, not a record list", func(t *testing.T) {
		require.Len(t, horrorWeaponKeys, 3)
		for _, key := range horrorWeaponKeys {
			node, ok := horrorTemplate.Fields["weapons"].Children[key]
			require.True(t, ok, key)
			assert.Nil(t, node.List)
			for _, field := range []string{"name", "skill", "damage", "notes"} {
				_, ok := node.Children[field]
				assert.True(t, ok, key+"."+field)
			}
		}
	})
}

func TestHorrorDerivedValues(t *testing.T) {
	dag := fifthDAG(t, horrorTemplate)

	tests := []struct {
		name    string
		con     float64
		siz     float64
		pow     float64
		wantHP  float64
		wantPP  float64
		wantSAN float64
	}{
		{name: "Edge: the minimum 3 gives HP 3, PP 3 and SAN 15", con: 3, siz: 3, pow: 3, wantHP: 3, wantPP: 3, wantSAN: 15},
		{name: "Edge: an odd CON+SIZ rounds HP up", con: 3, siz: 4, pow: 5, wantHP: 4, wantPP: 5, wantSAN: 25},
		{name: "Edge: the maximum 18 gives HP 18, PP 18 and SAN 90", con: 18, siz: 18, pow: 18, wantHP: 18, wantPP: 18, wantSAN: 90},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sheet := fifthSheet(t, horrorTemplate, map[string]any{
				"attributes.con": tc.con,
				"attributes.siz": tc.siz,
				"attributes.pow": tc.pow,
			})

			derived := sheet["derived"].(map[string]any)
			assert.InDelta(t, tc.wantHP, derived["hitPoints"], 1e-9)
			assert.InDelta(t, tc.wantPP, derived["magicPoints"], 1e-9)
			assert.InDelta(t, tc.wantSAN, derived["sanity"], 1e-9)
		})
	}

	t.Run("Edge: SAN is capped at 99 for stored values above the declared POW limit", func(t *testing.T) {
		sheet := fifthStoredSheet(t, horrorTemplate, map[string]any{
			"attributes.con": float64(10),
			"attributes.siz": float64(10),
			"attributes.pow": float64(20),
		})

		derived := sheet["derived"].(map[string]any)
		assert.InDelta(t, 10.0, derived["hitPoints"], 1e-9)
		assert.InDelta(t, 20.0, derived["magicPoints"], 1e-9)
		assert.InDelta(t, 99.0, derived["sanity"], 1e-9)
	})

	t.Run("Happy path: the DAG exposes the derived formulas", func(t *testing.T) {
		for _, key := range []string{"derived.hitPoints", "derived.magicPoints", "derived.sanity"} {
			assert.True(t, dag.HasNode(key), key)
		}
	})
}
