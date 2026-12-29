package generation_test

import (
	"encoding/json"
	"testing"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findSchemaProperty(node any, name string) (map[string]any, bool) {
	switch value := node.(type) {
	case map[string]any:
		if properties, ok := value["properties"].(map[string]any); ok {
			if property, ok := properties[name].(map[string]any); ok {
				return property, true
			}
		}
		for _, child := range value {
			if found, ok := findSchemaProperty(child, name); ok {
				return found, true
			}
		}
	case []any:
		for _, child := range value {
			if found, ok := findSchemaProperty(child, name); ok {
				return found, true
			}
		}
	}
	return nil, false
}

func TestStatBlockSaveGuidanceMatchesOfferedOptions(t *testing.T) {
	tmpl, _ := statBlockSaveTemplate(t)

	for _, kind := range []plan.SheetKind{plan.KindNPC, plan.KindEnemy} {
		t.Run("Happy path: the "+string(kind)+" guidance names the none option the schema offers", func(t *testing.T) {
			raw, err := generation.OutputSchema(tmpl, kind)
			require.NoError(t, err)
			var schema map[string]any
			require.NoError(t, json.Unmarshal(raw, &schema))

			save, ok := findSchemaProperty(schema, "saveAbility")
			require.True(t, ok, "the action schema offers saveAbility")
			enum, ok := save["enum"].([]any)
			require.True(t, ok)
			assert.Contains(t, enum, "saveNone")
			assert.Contains(t, enum, "saveStrength")
			assert.Len(t, enum, 7)

			guidance := tmpl.GuidanceFor(kind)
			assert.Contains(t, guidance, "saveNone", "guidance names the option the model sees")
			assert.NotContains(t, guidance, "leave every save empty", "guidance must not describe a missing group")
		})
	}
}
