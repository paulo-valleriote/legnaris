package template

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplate_ClassLevelPaths(t *testing.T) {
	t.Run("Edge: a nil template has no class and level paths", func(t *testing.T) {
		var tmpl *Template
		_, _, ok := tmpl.ClassLevelPaths()
		assert.False(t, ok)
	})

	unavailable := map[string]func(tmpl *Template){
		"Edge: no class rule":            func(tmpl *Template) { tmpl.ClassSubclass = nil },
		"Edge: an empty class path":      func(tmpl *Template) { tmpl.ClassSubclass.Class = nil },
		"Edge: the class leaf is absent": func(tmpl *Template) { tmpl.ClassSubclass.Class = []string{fifthIdentitySection, "absent"} },
		"Edge: the level leaf is absent": func(tmpl *Template) { tmpl.ClassSubclass.Level = []string{fifthIdentitySection, "absent"} },
		"Edge: the class path is a group": func(tmpl *Template) {
			tmpl.ClassSubclass.Class = []string{fifthIdentitySection}
		},
		"Edge: the class leaf is not text": func(tmpl *Template) {
			tmpl.ClassSubclass.Class = tmpl.ClassSubclass.Level
		},
		"Edge: the level leaf is not a number": func(tmpl *Template) {
			tmpl.ClassSubclass.Level = tmpl.ClassSubclass.Class
		},
	}
	for name, mutate := range unavailable {
		t.Run(name, func(t *testing.T) {
			tmpl := newFifthCharacterTemplate()
			mutate(&tmpl)
			_, _, ok := tmpl.ClassLevelPaths()
			assert.False(t, ok)
		})
	}

	t.Run("Happy path: the 5E Character names its class and level leaves", func(t *testing.T) {
		tmpl := newFifthCharacterTemplate()
		class, level, ok := tmpl.ClassLevelPaths()
		require.True(t, ok)
		assert.Equal(t, Path{fifthIdentitySection, fifthClassKey}, class)
		assert.Equal(t, Path{fifthIdentitySection, fifthLevelKey}, level)
	})
}

func TestChallengeRatingPath(t *testing.T) {
	character := newFifthCharacterTemplate()
	unavailable := map[string]*Template{
		"Edge: a nil template has no challenge rating":       nil,
		"Edge: a template without fields has none":           {},
		"Edge: a character template has no challenge rating": &character,
	}
	for name, tmpl := range unavailable {
		t.Run(name, func(t *testing.T) {
			_, ok := ChallengeRatingPath(tmpl)
			assert.False(t, ok)
		})
	}

	t.Run("Happy path: the 5E Stat Block names its challenge rating leaf", func(t *testing.T) {
		path, ok := ChallengeRatingPath(&fifthStatBlockTemplate)
		require.True(t, ok)
		assert.Equal(t, Path{fifthIdentitySection, fifthChallengeRatingKey}, path)
	})
}
