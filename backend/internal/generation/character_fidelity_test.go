package generation

import (
	"encoding/json"
	"testing"

	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadSelectionOpenClass(t *testing.T) {
	tests := []struct {
		name    string
		concept string
		class   string
		classes []string
	}{
		{
			name:    "Happy path: an explicit class stays locked",
			concept: "A disciplined human fighter who served in a city guard, favors a longsword and shield, and keeps his armor in good repair.",
			class:   "Fighter", classes: []string{"Fighter"},
		},
		{
			name:    "Happy path: a class transition leaves both classes open",
			concept: "Um humano que começou como guerreiro e depois virou mago, usando armadura leve e magias de proteção.",
			classes: []string{"Fighter", "Wizard"},
		},
		{
			name:    "Happy path: a rogue to ranger transition leaves both classes open",
			concept: "Uma halfling que começou como ladina e depois virou patrulheira, usando um arco curto e conhecendo as trilhas da floresta.",
			classes: []string{"Rogue", "Ranger"},
		},
		{
			name:    "Happy path: a concept without a class keeps every class available",
			concept: "Uma tiefling que lê a sorte para viajantes e esconde uma adaga sob o balcão da taverna.",
			classes: classNamesForTest(),
		},
		{
			name:    "Edge: a class noun with a generic role still locks the class",
			concept: "Um druida guardião do bosque de nível 7",
			class:   "Druid", classes: []string{"Druid"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			selection := ReadSelection(tc.concept, 7)
			assert.Equal(t, tc.class, selection.Class)
			assert.Equal(t, tc.classes, selection.Classes)
		})
	}
}

func TestCharacterBuildSchemaOpenClass(t *testing.T) {
	t.Run("Happy path: a transition offers the two mentioned class branches", func(t *testing.T) {
		selection := ReadSelection("Um humano que começou como guerreiro e depois virou mago, usando armadura leve e magias de proteção.", 7)
		schema, err := CharacterBuildSchema(selection)
		require.NoError(t, err)
		branches, required := buildBranchesForTest(t, schema)
		assert.Len(t, branches, 2)
		classes := map[string]bool{}
		for _, branch := range branches {
			properties := branch["properties"].(map[string]any)
			class := properties["class"].(map[string]any)["enum"].([]any)
			classes[class[0].(string)] = true
			assert.Contains(t, properties, "conceptNotes")
			assert.Contains(t, required, "class")
		}
		assert.True(t, classes["Fighter"])
		assert.True(t, classes["Wizard"])
	})

	t.Run("Happy path: a vague concept offers every class branch", func(t *testing.T) {
		selection := ReadSelection("Uma tiefling que lê a sorte para viajantes e esconde uma adaga sob o balcão da taverna.", 7)
		schema, err := CharacterBuildSchema(selection)
		require.NoError(t, err)
		branches, _ := buildBranchesForTest(t, schema)
		assert.Len(t, branches, len(classNamesForTest()))
	})

	t.Run("Happy path: an explicit class offers one branch", func(t *testing.T) {
		selection := ReadSelection("A disciplined human fighter who served in a city guard, favors a longsword and shield, and keeps his armor in good repair.", 7)
		schema, err := CharacterBuildSchema(selection)
		require.NoError(t, err)
		branches, _ := buildBranchesForTest(t, schema)
		assert.Len(t, branches, 1)
	})
}

func TestCharacterBuildPromptOpenClass(t *testing.T) {
	t.Run("Happy path: an open class lists the suggestions", func(t *testing.T) {
		selection := ReadSelection("Um humano que começou como guerreiro e depois virou mago.", 7)
		prompt := CharacterBuildPrompt(selection)
		assert.Contains(t, prompt, "leaves the class open")
		assert.Contains(t, prompt, "Fighter, Wizard")
		assert.Contains(t, prompt, "build.conceptNotes")
	})

	t.Run("Happy path: an explicit class keeps the resolved line", func(t *testing.T) {
		selection := ReadSelection("A disciplined human fighter.", 7)
		prompt := CharacterBuildPrompt(selection)
		assert.Contains(t, prompt, "The resolved class is Fighter")
		assert.NotContains(t, prompt, "leaves the class open")
		assert.Contains(t, prompt, "build.conceptNotes")
	})
}

func buildBranchesForTest(t *testing.T, schema json.RawMessage) ([]map[string]any, []string) {
	t.Helper()
	var object map[string]any
	require.NoError(t, json.Unmarshal(schema, &object))
	build := object["properties"].(map[string]any)["build"].(map[string]any)
	rawBranches := build["anyOf"].([]any)
	branches := make([]map[string]any, 0, len(rawBranches))
	for _, raw := range rawBranches {
		branches = append(branches, raw.(map[string]any))
	}
	required := make([]string, 0)
	for _, raw := range branches[0]["required"].([]any) {
		required = append(required, raw.(string))
	}
	return branches, required
}

func classNamesForTest() []string {
	classes := catalog.MustLoad().Classes
	out := make([]string, 0, len(classes))
	for _, class := range classes {
		out = append(out, class.Name)
	}
	return out
}
