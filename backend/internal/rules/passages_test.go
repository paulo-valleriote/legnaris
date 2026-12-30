package rules_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"legnaris/backend/internal/license"
	"legnaris/backend/internal/rules"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCorpusCoversTheCatalog(t *testing.T) {
	corpus, err := rules.Load()
	require.NoError(t, err)
	entries, err := rules.CatalogEntries()
	require.NoError(t, err)

	covered := map[string]rules.Passage{}
	for _, passage := range corpus.Passages {
		covered[passage.EntryID] = passage
	}
	missing := map[string]bool{}
	for _, one := range corpus.Missing {
		missing[one.EntryID] = true
		assert.NotEmpty(t, one.Reason, one.EntryID)
	}

	t.Run("Happy path: every entry has a passage or is listed as missing, never both", func(t *testing.T) {
		kinds := map[rules.Kind]int{}
		for _, entry := range entries {
			passage, ok := covered[entry.ID]
			assert.NotEqual(t, ok, missing[entry.ID], entry.ID)
			if ok {
				assert.Equal(t, entry.Kind, passage.Kind, entry.ID)
				assert.Equal(t, entry.Name, passage.Name, entry.ID)
				kinds[entry.Kind]++
			}
		}
		assert.Equal(t, 339, kinds[rules.KindSpell])
		assert.Equal(t, 17, kinds[rules.KindFeat])
		assert.Equal(t, 28, kinds[rules.KindInvocation])
		assert.Equal(t, 10, kinds[rules.KindMetamagic])
		assert.Positive(t, kinds[rules.KindClassFeature])
		assert.Positive(t, kinds[rules.KindSubclassFeature])
	})

	t.Run("Edge: only the class table placeholder is missing", func(t *testing.T) {
		assert.Len(t, corpus.Missing, 12)
		for id := range missing {
			assert.True(t, strings.HasSuffix(id, "/subclass_feature"), id)
		}
	})

	t.Run("Edge: no passage or missing item points outside the catalog", func(t *testing.T) {
		known := map[string]bool{}
		for _, entry := range entries {
			assert.False(t, known[entry.ID], "repeated entry %s", entry.ID)
			known[entry.ID] = true
		}
		for id := range covered {
			assert.True(t, known[id], id)
		}
		for id := range missing {
			assert.True(t, known[id], id)
		}
	})
}

func TestPassages(t *testing.T) {
	corpus, err := rules.Load()
	require.NoError(t, err)

	t.Run("Happy path: ids are stable", func(t *testing.T) {
		byID := map[string]rules.Passage{}
		for _, passage := range corpus.Passages {
			byID[passage.ID] = passage
		}
		for id, name := range map[string]string{
			"spell/acid_arrow":                                  "Acid Arrow",
			"spell/wish#2":                                      "Wish",
			"feat/alert":                                        "Alert",
			"invocation/agonizing_blast":                        "Agonizing Blast",
			"metamagic/careful_spell":                           "Careful Spell",
			"class_feature/barbarian/rage":                      "Rage",
			"class_feature/fighter/action_surge":                "Action Surge",
			"subclass_feature/cleric_life_domain/preserve_life": "Preserve Life",
		} {
			assert.Equal(t, name, byID[id].Name, id)
		}
	})

	t.Run("Happy path: every passage carries the CC-BY-4.0 attribution", func(t *testing.T) {
		for _, passage := range corpus.Passages {
			assert.Equal(t, license.CCBY4, passage.License, passage.ID)
			assert.Equal(t, license.SRDAttribution, passage.Attribution, passage.ID)
		}
	})

	t.Run("Edge: the parts of an entry are numbered in order", func(t *testing.T) {
		parts := map[string]int{}
		for _, passage := range corpus.Passages {
			parts[passage.EntryID]++
			want := passage.EntryID
			if n := parts[passage.EntryID]; n > 1 {
				want += "#" + strconv.Itoa(n)
			}
			assert.Equal(t, want, passage.ID)
		}
	})

	t.Run("Edge: text out of the PDF visual order stays with its own entry", func(t *testing.T) {
		full := map[string]string{}
		for _, passage := range corpus.Passages {
			full[passage.EntryID] += passage.Text + " "
		}
		for _, check := range []struct{ id, has, lacks string }{
			{"spell/fireball", "8d6 Fire damage", "Steed"},
			{"spell/find_steed", "Fell Glare", "which path is the most direct"},
			{"spell/find_the_path", "which path is the most direct", "Fell Glare"},
			{"spell/antilife_shell", "pass through the barrier", "Frightened"},
			{"spell/animate_objects", "Animated Object", "through the barrier"},
			{"spell/antipathy_sympathy", "Ending the Effect", "Animated Object"},
			{"class_feature/wizard/spellcasting", "When you reach Wizard levels 4 and 10", "Copying the Book"},
			{"spell/grease", "10-foot", "10foot"},
			{"spell/contact_other_plane", "long-dead", "longdead"},
			{"spell/control_weather", "1 Heat wave 1 Calm", "wave1"},
			{"class_feature/paladin/lay_on_hands", "Poisoned condition", "Breaking Your Oath"},
		} {
			assert.Contains(t, full[check.id], check.has, check.id)
			assert.NotContains(t, full[check.id], check.lacks, check.id)
		}
	})

	t.Run("Edge: a part is not cut right before what completes it", func(t *testing.T) {
		for id, together := range map[string]string{
			"spell/teleport#2":                 "Familiarity. Here are the meanings",
			"spell/arcane_hand#2":              "Interposing Hand. The hand grants you",
			"spell/giant_insect#2":             "reach 10 ft. Hit:",
			"spell/find_steed#2":               "Fly 60 ft. (requires level 4+ spell)",
			"class_feature/druid/wild_shape#2": "Rules While Shape-Shifted. While",
		} {
			found := slices.ContainsFunc(corpus.Passages, func(passage rules.Passage) bool {
				return passage.ID == id && strings.Contains(passage.Text, together)
			})
			assert.True(t, found, "%s holds %q", id, together)
		}
	})

	t.Run("Edge: no page furniture, class table or unrelated sidebar is left in the text", func(t *testing.T) {
		for _, passage := range corpus.Passages {
			for _, leftover := range []string{"=====", "System Reference Document 5.2.1", "20 +6 ", "rEakinG", "sEllinG", "Spell School Special"} {
				assert.NotContains(t, passage.Text, leftover, passage.ID)
			}
		}
	})
}
