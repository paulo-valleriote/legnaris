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
			name:    "Happy path: a class transition locks the later class",
			concept: "A human who started as a fighter and later became a wizard, wearing light armor and protection spells.",
			class:   "Wizard", classes: []string{"Wizard"},
		},
		{
			name:    "Happy path: a rogue to ranger transition locks the later class",
			concept: "A halfling who started as a rogue and later became a ranger, using a shortbow and knowing the forest trails.",
			class:   "Ranger", classes: []string{"Ranger"},
		},
		{
			name:    "Happy path: a Portuguese fighter to wizard transition locks the later class",
			concept: "Um humano que comecou como guerreiro e depois virou mago, usando armadura leve e magias de protecao.",
			class:   "Wizard", classes: []string{"Wizard"},
		},
		{
			name:    "Happy path: a Portuguese rogue to ranger transition locks the later class",
			concept: "Uma halfling que comecou como ladina e depois virou patrulheira, usando um arco curto e conhecendo as trilhas da floresta.",
			class:   "Ranger", classes: []string{"Ranger"},
		},
		{
			name:    "Happy path: a present marker locks the current class when it comes first",
			concept: "A human, now a wizard, formerly a fighter, wearing light armor and protection spells.",
			class:   "Wizard", classes: []string{"Wizard"},
		},
		{
			name:    "Happy path: a Portuguese present marker locks the current class after a comma",
			concept: "Uma humana, antiga guerreira, hoje maga, usando armadura leve e magias de protecao.",
			class:   "Wizard", classes: []string{"Wizard"},
		},
		{
			name:    "Happy path: a present marker locks the later class without an origin phrase",
			concept: "A fighter who is now a wizard, wearing light armor and protection spells.",
			class:   "Wizard", classes: []string{"Wizard"},
		},
		{
			name:    "Happy path: a fighter who became a wizard locks the later class",
			concept: "A fighter who became a wizard.",
			class:   "Wizard", classes: []string{"Wizard"},
		},
		{
			name:    "Happy path: a Portuguese guerreiro who virou mago locks the later class",
			concept: "Um guerreiro que virou mago.",
			class:   "Wizard", classes: []string{"Wizard"},
		},
		{
			name:    "Happy path: a Portuguese ladina who virou patrulheira locks the later class",
			concept: "Uma ladina que virou patrulheira.",
			class:   "Ranger", classes: []string{"Ranger"},
		},
		{
			name:    "Happy path: a Portuguese guerreiro who se tornou mago locks the later class",
			concept: "Um guerreiro que se tornou mago.",
			class:   "Wizard", classes: []string{"Wizard"},
		},
		{
			name:    "Happy path: a Portuguese hoje e uma phrase locks the current class",
			concept: "Uma humana que antes era guerreira e hoje e uma maga.",
			class:   "Wizard", classes: []string{"Wizard"},
		},
		{
			name:    "Edge: a present verb between the marker and the class keeps the class open",
			concept: "A fighter who now teaches wizards.",
			classes: []string{"Fighter", "Wizard"},
		},
		{
			name:    "Edge: a Portuguese depois with a verb before the class keeps the class open",
			concept: "Um guerreiro que depois lutou contra um mago.",
			classes: []string{"Fighter", "Wizard"},
		},
		{
			name:    "Edge: a Portuguese agora with a verb before the class keeps the class open",
			concept: "Uma ladina que agora caca com um patrulheiro.",
			classes: []string{"Rogue", "Ranger"},
		},
		{
			name:    "Edge: a verb between the marker and an object class keeps the class open",
			concept: "A wizard who now serves a fighter.",
			classes: []string{"Wizard", "Fighter"},
		},
		{
			name:    "Edge: a has phrase between the marker and an object class keeps the class open",
			concept: "A wizard who now has a fighter as a bodyguard.",
			classes: []string{"Wizard", "Fighter"},
		},
		{
			name:    "Edge: a follows verb between the marker and an object class keeps the class open",
			concept: "A rogue who now follows a paladin.",
			classes: []string{"Rogue", "Paladin"},
		},
		{
			name:    "Edge: a Portuguese serve a phrase between the marker and an object class keeps the class open",
			concept: "Um mago que agora serve a um guerreiro.",
			classes: []string{"Wizard", "Fighter"},
		},
		{
			name:    "Edge: a Portuguese viaja com phrase between the marker and an object class keeps the class open",
			concept: "Um mago que agora viaja com um ladino.",
			classes: []string{"Wizard", "Rogue"},
		},
		{
			name:    "Edge: a negated transition does not lock the negated class",
			concept: "A fighter who never became a wizard.",
			class:   "Fighter", classes: []string{"Fighter"},
		},
		{
			name:    "Edge: an ambiguous transition keeps every mentioned class open",
			concept: "A human who started as a fighter and later became a wizard or a rogue.",
			classes: []string{"Fighter", "Wizard", "Rogue"},
		},
		{
			name:    "Happy path: a concept without a class keeps every class available",
			concept: "A tiefling who reads fortunes for travelers and hides a dagger under the tavern counter.",
			classes: classNamesForTest(),
		},
		{
			name:    "Edge: a class noun with a generic role still locks the class",
			concept: "A druid who guards the grove at level 7",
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
	t.Run("Happy path: a transition locks the current class branch", func(t *testing.T) {
		selection := ReadSelection("A human who started as a fighter and later became a wizard, wearing light armor and protection spells.", 7)
		schema, err := CharacterBuildSchema(selection)
		require.NoError(t, err)
		branches, required := buildBranchesForTest(t, schema)
		require.Len(t, branches, 1)
		properties := branches[0]["properties"].(map[string]any)
		assert.Equal(t, []any{"Wizard"}, properties["class"].(map[string]any)["enum"])
		assert.Contains(t, properties, "conceptNotes")
		assert.Contains(t, required, "class")
	})

	t.Run("Edge: an ambiguous transition offers every mentioned class branch", func(t *testing.T) {
		selection := ReadSelection("A human who started as a fighter and later became a wizard or a rogue.", 7)
		schema, err := CharacterBuildSchema(selection)
		require.NoError(t, err)
		branches, _ := buildBranchesForTest(t, schema)
		classes := map[string]bool{}
		for _, branch := range branches {
			class := branch["properties"].(map[string]any)["class"].(map[string]any)["enum"].([]any)
			classes[class[0].(string)] = true
		}
		assert.Len(t, branches, 3)
		assert.True(t, classes["Fighter"])
		assert.True(t, classes["Wizard"])
		assert.True(t, classes["Rogue"])
	})

	t.Run("Happy path: a vague concept offers every class branch", func(t *testing.T) {
		selection := ReadSelection("A tiefling who reads fortunes for travelers and hides a dagger under the tavern counter.", 7)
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
	t.Run("Edge: an ambiguous transition lists the suggestions", func(t *testing.T) {
		selection := ReadSelection("A human who started as a fighter and later became a wizard or a rogue.", 7)
		prompt := CharacterBuildPrompt(selection)
		assert.Contains(t, prompt, "leaves the class open")
		assert.Contains(t, prompt, "Fighter, Wizard, Rogue")
		assert.Contains(t, prompt, "build.conceptNotes")
	})

	t.Run("Happy path: a transition resolves the class line to the current class", func(t *testing.T) {
		selection := ReadSelection("A human who started as a fighter and later became a wizard.", 7)
		prompt := CharacterBuildPrompt(selection)
		assert.Contains(t, prompt, "The resolved class is Wizard")
		assert.NotContains(t, prompt, "leaves the class open")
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
