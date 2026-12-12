package generation

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"
)

func challengeStatBlockTemplate(t *testing.T) *template.Template {
	t.Helper()
	for _, tmpl := range template.DefaultTemplates() {
		if template.HasChallengeRating(&tmpl) {
			return &tmpl
		}
	}
	require.FailNow(t, "missing stat block template with a challenge rating")
	return nil
}

func TestThreatTierOfReadsTheConceptWords(t *testing.T) {
	cases := []struct {
		name    string
		concept string
		want    catalog.ThreatTier
	}{
		{name: "Happy path: a weak creature reads as weak", concept: "a weak goblin scout", want: catalog.ThreatWeak},
		{name: "Happy path: an elite knight reads as strong", concept: "an elite knight of the order", want: catalog.ThreatStrong},
		{name: "Happy path: a legendary dragon reads as legendary", concept: "a legendary red dragon", want: catalog.ThreatLegendary},
		{name: "Happy path: a Portuguese threat word reads as strong", concept: "um chefe poderoso de bandidos", want: catalog.ThreatStrong},
		{name: "Happy path: an accented Portuguese legendary word reads as legendary", concept: "um drag\u00e3o lend\u00e1rio da montanha", want: catalog.ThreatLegendary},
		{name: "Happy path: a Portuguese weak word reads as weak", concept: "um guarda fraco da cidade", want: catalog.ThreatWeak},
		{name: "Happy path: Portuguese plurals read as strong and weak", concept: "dois bandidos poderosos e guardas fracos", want: catalog.ThreatStrong},
		{name: "Happy path: Portuguese weak plural reads as weak", concept: "guardas fracos da cidade", want: catalog.ThreatWeak},
		{name: "Edge: mortal is not a threat word", concept: "um homem mortal comum", want: catalog.ThreatFair},
		{name: "Edge: a concept with no threat word is fair", concept: "a village cat", want: catalog.ThreatFair},
		{name: "Edge: legendary wins over strong and weak in one concept", concept: "a weak start, a strong fight, a legendary end", want: catalog.ThreatLegendary},
		{name: "Edge: strong wins over weak in one concept", concept: "weak at dawn, deadly at dusk", want: catalog.ThreatStrong},
		{name: "Edge: a word inside another word does not match", concept: "a weakened stone guardian", want: catalog.ThreatFair},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, threatTierOf(testCase.concept))
		})
	}
}

func TestResolveChallengeTakesTheExplicitCROrTheParty(t *testing.T) {
	data, err := catalog.LoadChallenge()
	require.NoError(t, err)

	t.Run("Happy path: an explicit CR in the concept wins over the party level", func(t *testing.T) {
		choice, err := resolveChallenge("CR 3 bandit captain for a level 11 party", 11)
		require.NoError(t, err)
		assert.Equal(t, "3", choice.CR)
		assert.InDelta(t, 3.0, choice.Value, 1e-9)
		assert.False(t, choice.FloorOnly)
	})

	t.Run("Happy path: without a CR the party level and threat tier set the CR", func(t *testing.T) {
		want, err := catalog.ChallengeRatingForParty(data, 5, catalog.ThreatStrong)
		require.NoError(t, err)
		choice, err := resolveChallenge("an elite bandit captain", 5)
		require.NoError(t, err)
		assert.Equal(t, want, choice.CR)
		assert.NotEmpty(t, choice.Band.CR)
	})

	t.Run("Edge: an explicit CR above 17 keeps the CR and marks the band as a floor", func(t *testing.T) {
		choice, err := resolveChallenge("CR 20 ancient wyrm", 1)
		require.NoError(t, err)
		assert.Equal(t, "20", choice.CR)
		assert.True(t, choice.FloorOnly)
		assert.Equal(t, "17", choice.Band.CR)
	})

	t.Run("Edge: an out-of-range party level is clamped before the CR is chosen", func(t *testing.T) {
		want, err := catalog.ChallengeRatingForParty(data, 20, catalog.ThreatFair)
		require.NoError(t, err)
		choice, err := resolveChallenge("a wolf pack", 99)
		require.NoError(t, err)
		assert.Equal(t, want, choice.CR)
	})
}

func TestChallengePromptStatesTheCodeCRAndRanges(t *testing.T) {
	choice, err := resolveChallenge("CR 5 orc chief", 1)
	require.NoError(t, err)
	prompt := UserPromptWithSelection(plan.KindEnemy, "CR 5 orc chief", nil, Selection{Challenge: choice})

	assert.Contains(t, prompt, "The code set the challenge rating to CR 5.")
	assert.Contains(t, prompt, "Fit the numbers to these ranges")
	assert.Contains(t, prompt, "- Armor class: ")
	assert.Contains(t, prompt, "- Hit points: ")
	assert.Contains(t, prompt, "- Attack bonus: ")
	assert.Contains(t, prompt, "- Damage per hit: ")

	floor, err := resolveChallenge("CR 20 ancient wyrm", 1)
	require.NoError(t, err)
	floorPrompt := UserPromptWithSelection(plan.KindEnemy, "CR 20 ancient wyrm", nil, Selection{Challenge: floor})
	assert.Contains(t, floorPrompt, "above the SRD table, which ends at CR 17. Use at least these minimums, with no maximum:")
	assert.Contains(t, floorPrompt, "- Hit points: at least ")
	assert.NotContains(t, floorPrompt, "(typical")

	plain := UserPromptWithSelection(plan.KindNPC, "a village cat", nil, Selection{})
	assert.NotContains(t, plain, "challenge rating")
}

func TestChallengeRatingIsSetByTheCodeNotTheModel(t *testing.T) {
	tmpl := challengeStatBlockTemplate(t)
	dag, err := template.BuildDAG(tmpl.ID, tmpl.Fields, engine.NewFormulaEngine())
	require.NoError(t, err)

	schema, err := OutputSchema(tmpl, plan.KindNPC)
	require.NoError(t, err)
	assert.NotContains(t, string(schema), `"challengeRating"`)
	assert.NotContains(t, string(schema), `"proficiencyBonus"`)

	prompt, err := SystemPrompt(tmpl, plan.KindNPC)
	require.NoError(t, err)
	assert.NotContains(t, prompt, "Set the challenge rating by comparing")

	t.Run("Happy path: the code CR sets the sheet challenge rating and derives the proficiency bonus", func(t *testing.T) {
		choice, err := resolveChallenge("CR 5 orc chief", 1)
		require.NoError(t, err)
		values, err := AssembleResolved(tmpl, dag, plan.KindNPC, map[string]any{}, resolvedChallengeValues(choice))
		require.NoError(t, err)
		identity := values["identity"].(map[string]any)
		assert.InDelta(t, 5.0, identity["challengeRating"], 1e-9)
		assert.InDelta(t, 3.0, identity["proficiencyBonus"], 1e-9)
	})

	t.Run("Edge: without a resolved CR the sheet keeps the default CR and proficiency bonus", func(t *testing.T) {
		values, err := Assemble(tmpl, dag, plan.KindNPC, map[string]any{})
		require.NoError(t, err)
		identity := values["identity"].(map[string]any)
		assert.InDelta(t, 0.0, identity["challengeRating"], 1e-9)
		assert.InDelta(t, 2.0, identity["proficiencyBonus"], 1e-9)
	})
}

func TestResolvedChallengeValuesAreEmptyWithoutAChoice(t *testing.T) {
	assert.Nil(t, resolvedChallengeValues(challengeChoice{}))
	assert.Empty(t, challengePrompt(challengeChoice{}))
}
