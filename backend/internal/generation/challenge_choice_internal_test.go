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

func TestThreatOfConceptReadsTheConceptWords(t *testing.T) {
	cases := []struct {
		name    string
		concept string
		want    string
	}{
		{name: "Happy path: a weak creature reads as the weak tier", concept: "a weak goblin scout", want: threatWeakTier},
		{name: "Happy path: an elite knight reads as strong", concept: "an elite knight of the order", want: ThreatStrong},
		{name: "Happy path: a legendary dragon reads as legendary", concept: "a legendary red dragon", want: ThreatLegendary},
		{name: "Happy path: a Portuguese threat word reads as strong", concept: "um chefe poderoso de bandidos", want: ThreatStrong},
		{name: "Happy path: an accented Portuguese legendary word reads as legendary", concept: "um drag\u00e3o lend\u00e1rio da montanha", want: ThreatLegendary},
		{name: "Happy path: a Portuguese weak word reads as the weak tier", concept: "um guarda fraco da cidade", want: threatWeakTier},
		{name: "Happy path: Portuguese plurals read as strong and weak", concept: "dois bandidos poderosos e guardas fracos", want: ThreatStrong},
		{name: "Happy path: Portuguese weak plural reads as the weak tier", concept: "guardas fracos da cidade", want: threatWeakTier},
		{name: "Edge: mortal is not a threat word", concept: "um homem mortal comum", want: ""},
		{name: "Edge: a concept with no threat word has none", concept: "a village cat", want: ""},
		{name: "Edge: legendary wins over strong and weak in one concept", concept: "a weak start, a strong fight, a legendary end", want: ThreatLegendary},
		{name: "Edge: strong wins over weak in one concept", concept: "weak at dawn, deadly at dusk", want: ThreatStrong},
		{name: "Edge: a word inside another word does not match", concept: "a weakened stone guardian", want: ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, threatOfConcept(testCase.concept))
		})
	}
}

func TestResolveThreatPrecedence(t *testing.T) {
	cases := []struct {
		name      string
		concept   string
		requested string
		want      string
		wantErr   bool
	}{
		{name: "Happy path: a legendary concept word beats a requested civilian threat", concept: "a legendary dragon", requested: ThreatCivilian, want: ThreatLegendary},
		{name: "Happy path: a strong concept word beats a requested civilian threat", concept: "a strong fight", requested: ThreatCivilian, want: ThreatStrong},
		{name: "Happy path: a weak concept word does not change a requested civilian threat", concept: "a weak guard", requested: ThreatCivilian, want: ThreatCivilian},
		{name: "Happy path: a weak concept word does not change a requested strong threat", concept: "a weak guard", requested: ThreatStrong, want: ThreatStrong},
		{name: "Happy path: a weak concept word does not change a requested legendary threat", concept: "a weak guard", requested: ThreatLegendary, want: ThreatLegendary},
		{name: "Happy path: a weak concept word with no request is the weak tier", concept: "a weak guard", requested: "", want: threatWeakTier},
		{name: "Happy path: a weak concept word with a requested standard is the weak tier", concept: "a weak guard", requested: ThreatStandard, want: threatWeakTier},
		{name: "Happy path: the requested threat applies without a concept word", concept: "a village cat", requested: ThreatStrong, want: ThreatStrong},
		{name: "Happy path: no concept word and no request is standard", concept: "a village cat", requested: "", want: ThreatStandard},
		{name: "Error: an unknown requested threat is rejected", concept: "a village cat", requested: "boss", wantErr: true},
		{name: "Error: an unknown requested threat is rejected even with a concept word", concept: "a legendary dragon", requested: "boss", wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := resolveThreat(testCase.concept, testCase.requested)
			if testCase.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, testCase.want, got)
		})
	}
}

func TestResolveChallengeFourThreatOptions(t *testing.T) {
	data, err := catalog.LoadChallenge()
	require.NoError(t, err)

	t.Run("Happy path: civilian is CR 1/4 and ignores the party level", func(t *testing.T) {
		choice, err := resolveChallenge("a village cat", 20, ThreatCivilian)
		require.NoError(t, err)
		assert.Equal(t, civilianChallengeRating, choice.CR)
		assert.Equal(t, "1/4", choice.CR)
		assert.InDelta(t, 0.25, choice.Value, 1e-9)
	})

	t.Run("Happy path: standard follows the party level fair rule", func(t *testing.T) {
		want, err := catalog.ChallengeRatingForParty(data, 5, catalog.ThreatFair)
		require.NoError(t, err)
		choice, err := resolveChallenge("a village cat", 5, ThreatStandard)
		require.NoError(t, err)
		assert.Equal(t, want, choice.CR)
	})

	t.Run("Happy path: strong follows the party level strong rule", func(t *testing.T) {
		want, err := catalog.ChallengeRatingForParty(data, 5, catalog.ThreatStrong)
		require.NoError(t, err)
		choice, err := resolveChallenge("a village cat", 5, ThreatStrong)
		require.NoError(t, err)
		assert.Equal(t, want, choice.CR)
	})

	t.Run("Happy path: legendary is the strong CR plus two at the party level", func(t *testing.T) {
		strong, err := catalog.ChallengeRatingForParty(data, 5, catalog.ThreatStrong)
		require.NoError(t, err)
		choice, err := resolveChallenge("a village cat", 5, ThreatLegendary)
		require.NoError(t, err)
		assert.Equal(t, "10", choice.CR)
		assert.Equal(t, "8", strong)
	})

	t.Run("Happy path: legendary at level 1 is strong CR 1 plus two, CR 3", func(t *testing.T) {
		choice, err := resolveChallenge("a village cat", 1, ThreatLegendary)
		require.NoError(t, err)
		assert.Equal(t, "3", choice.CR)
	})

	t.Run("Edge: legendary is capped at CR 17", func(t *testing.T) {
		choice, err := resolveChallenge("a village cat", 12, ThreatLegendary)
		require.NoError(t, err)
		assert.Equal(t, "17", choice.CR)
		assert.False(t, choice.FloorOnly)
	})

	t.Run("Edge: civilian stays below standard at level 1, the civilian and standard boundary", func(t *testing.T) {
		civilian, err := resolveChallenge("a village cat", 1, ThreatCivilian)
		require.NoError(t, err)
		standard, err := resolveChallenge("a village cat", 1, ThreatStandard)
		require.NoError(t, err)
		assert.Less(t, civilian.Value, standard.Value)
		assert.Equal(t, "1", standard.CR)
	})

	t.Run("Edge: a weak concept word with no request uses the weak tier", func(t *testing.T) {
		want, err := catalog.ChallengeRatingForParty(data, 5, catalog.ThreatWeak)
		require.NoError(t, err)
		choice, err := resolveChallenge("a weak guard", 5, "")
		require.NoError(t, err)
		assert.Equal(t, want, choice.CR)
	})

	t.Run("Edge: a civilian field keeps CR 1/4 over a weak concept word", func(t *testing.T) {
		choice, err := resolveChallenge("a weak guard", 5, ThreatCivilian)
		require.NoError(t, err)
		assert.Equal(t, civilianChallengeRating, choice.CR)
	})

	t.Run("Edge: a strong concept word beats a legendary field", func(t *testing.T) {
		want, err := catalog.ChallengeRatingForParty(data, 5, catalog.ThreatStrong)
		require.NoError(t, err)
		choice, err := resolveChallenge("a strong guard", 5, ThreatLegendary)
		require.NoError(t, err)
		assert.Equal(t, want, choice.CR)
	})

	t.Run("Edge: an explicit CR beats the requested threat", func(t *testing.T) {
		choice, err := resolveChallenge("CR 3 bandit captain", 5, ThreatLegendary)
		require.NoError(t, err)
		assert.Equal(t, "3", choice.CR)
	})

	t.Run("Error: an unknown requested threat fails", func(t *testing.T) {
		_, err := resolveChallenge("a village cat", 5, "boss")
		assert.Error(t, err)
	})
}

func TestChallengePromptStatesTheCodeCRAndRanges(t *testing.T) {
	choice, err := resolveChallenge("CR 5 orc chief", 1, "")
	require.NoError(t, err)
	prompt := UserPromptWithSelection(plan.KindEnemy, "CR 5 orc chief", nil, Selection{Challenge: choice})

	assert.Contains(t, prompt, "The code set the challenge rating to CR 5.")
	assert.Contains(t, prompt, "Fit the numbers to these ranges")
	assert.Contains(t, prompt, "- Armor class: ")
	assert.Contains(t, prompt, "- Hit points: ")
	assert.Contains(t, prompt, "- Attack bonus: ")
	assert.Contains(t, prompt, "- Damage per hit: ")

	floor, err := resolveChallenge("CR 20 ancient wyrm", 1, "")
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
		choice, err := resolveChallenge("CR 5 orc chief", 1, "")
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
