package catalog

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type taggedEntity struct {
	kind string
	id   string
	tags []string
}

func catalogTaggedEntities() []taggedEntity {
	entities := make([]taggedEntity, 0, 511)
	for _, spell := range MustLoadSpells().Spells {
		entities = append(entities, taggedEntity{kind: "spell", id: spell.ID, tags: spell.Tags})
	}
	equipment := MustLoadEquipment()
	for _, weapon := range equipment.Weapons {
		entities = append(entities, taggedEntity{kind: "weapon", id: weapon.ID, tags: weapon.Tags})
	}
	for _, armor := range equipment.Armors {
		entities = append(entities, taggedEntity{kind: "armor", id: armor.ID, tags: armor.Tags})
	}
	for _, item := range equipment.Gear {
		entities = append(entities, taggedEntity{kind: "gear", id: item.ID, tags: item.Tags})
	}
	for _, tool := range equipment.Tools {
		entities = append(entities, taggedEntity{kind: "tool", id: tool.ID, tags: tool.Tags})
	}
	for _, feat := range MustLoadFeats().Feats {
		entities = append(entities, taggedEntity{kind: "feat", id: feat.ID, tags: feat.Tags})
	}
	return entities
}

func TestTagVocabulary(t *testing.T) {
	tags := TagVocabulary()
	require.Len(t, tags, 22)
	require.NoError(t, validateTagVocabulary())
	ids := make(map[string]bool, len(tags))
	names := make(map[string]bool, len(tags))
	function, theme := 0, 0
	for _, tag := range tags {
		assert.NotEmpty(t, tag.ID)
		assert.NotEmpty(t, tag.Name)
		assert.False(t, ids[tag.ID], tag.ID)
		assert.False(t, names[tag.Name], tag.Name)
		ids[tag.ID] = true
		names[tag.Name] = true
		switch tag.Axis {
		case tagAxisFunction:
			function++
		case tagAxisTheme:
			theme++
		default:
			t.Errorf("tag %q has invalid axis %q", tag.ID, tag.Axis)
		}
	}
	assert.Equal(t, 10, function)
	assert.Equal(t, 12, theme)

	tags[0].Name = "Changed"
	assert.NotEqual(t, "Changed", TagVocabulary()[0].Name)
}

func TestTagCoverage(t *testing.T) {
	entities := catalogTaggedEntities()
	require.Len(t, entities, 511)

	used := make(map[string]int, len(catalogTags))
	for _, item := range entities {
		functions, themes := 0, 0
		seen := make(map[string]bool, len(item.tags))
		for _, id := range item.tags {
			tag, ok := catalogTagByID[id]
			require.True(t, ok, "%s %q has unknown tag %q", item.kind, item.id, id)
			assert.False(t, seen[id], "%s %q repeats tag %q", item.kind, item.id, id)
			seen[id] = true
			used[id]++
			switch tag.Axis {
			case tagAxisFunction:
				functions++
			case tagAxisTheme:
				themes++
			}
		}
		assert.GreaterOrEqual(t, functions, 1, "%s %q has no function tag", item.kind, item.id)
		assert.LessOrEqual(t, functions, 3, "%s %q has too many function tags", item.kind, item.id)
		assert.GreaterOrEqual(t, themes, 1, "%s %q has no theme tag", item.kind, item.id)
		assert.LessOrEqual(t, themes, 2, "%s %q has too many theme tags", item.kind, item.id)
		if seen["common"] {
			assert.Equal(t, 1, themes, "%s %q combines common with another theme", item.kind, item.id)
		}
	}
	for _, tag := range catalogTags {
		assert.Positive(t, used[tag.ID], "tag %q is not used", tag.ID)
	}
}

func TestTagReviewSample(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("review", "tags.txt"))
	require.NoError(t, err)
	text := string(raw)
	assert.Contains(t, text, "511")
	used := make(map[string]int, len(catalogTags))
	for _, item := range catalogTaggedEntities() {
		for _, id := range item.tags {
			used[id]++
		}
	}
	for _, tag := range catalogTags {
		assert.Contains(t, text, tag.ID)
		assert.Contains(t, text, tag.Name)
		pattern := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(tag.ID) + `\s+\w+\s+(\d+)$`)
		match := pattern.FindStringSubmatch(text)
		require.Len(t, match, 2, tag.ID)
		count, err := strconv.Atoi(match[1])
		require.NoError(t, err)
		assert.Equal(t, used[tag.ID], count, tag.ID)
	}
}

func TestValidateEntityTags(t *testing.T) {
	tests := []struct {
		name    string
		tags    []string
		wantErr bool
	}{
		{name: "Happy path: one function and common", tags: []string{"damage", "common"}},
		{name: "Happy path: one function and one theme", tags: []string{"damage", "fire"}},
		{name: "Happy path: three functions and two themes", tags: []string{"damage", "control", "support", "fire", "mind"}},
		{name: "Error: no tags", tags: nil, wantErr: true},
		{name: "Error: unknown tag", tags: []string{"luck"}, wantErr: true},
		{name: "Error: duplicate tag", tags: []string{"damage", "fire", "fire"}, wantErr: true},
		{name: "Error: theme only", tags: []string{"fire"}, wantErr: true},
		{name: "Error: no theme", tags: []string{"damage"}, wantErr: true},
		{name: "Error: four function tags", tags: []string{"damage", "healing", "control", "defense", "common"}, wantErr: true},
		{name: "Error: three theme tags", tags: []string{"damage", "fire", "cold", "mind"}, wantErr: true},
		{name: "Error: common with another theme", tags: []string{"damage", "common", "fire"}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateEntityTags("probe", test.tags)
			if test.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
