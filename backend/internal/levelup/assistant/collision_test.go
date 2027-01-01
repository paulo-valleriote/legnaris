package assistant_test

import (
	"slices"
	"testing"

	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/llm/fake"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func druidRounds(t *testing.T) (*advising, []choiceAnswer, []choiceAnswer) {
	t.Helper()
	a := newAdvising(t, "Druid", 2, nil)
	first := suggest(a.plan(nil).Choices)
	at := slices.IndexFunc(first, func(c choiceAnswer) bool { return c.ChoiceID == "prepared_spells" })
	require.GreaterOrEqual(t, at, 0)
	first[at] = withSuggestion(first[at], "fog_cloud")
	opened := a.plan(picksOf(first)).Choices
	land := slices.IndexFunc(opened, func(c levelup.Choice) bool { return c.ID == "land" })
	require.GreaterOrEqual(t, land, 0)
	return a, first, []choiceAnswer{withSuggestion(choiceAnswer{ChoiceID: "land", Suggested: []string{"temperate"}}, "temperate")}
}

func withSuggestion(given choiceAnswer, id string) choiceAnswer {
	given.Suggested = slices.Clone(given.Suggested)
	given.Suggested[0] = id
	reason := given.Options
	given.Options = append(slices.Clone(reason), suggest([]levelup.Choice{{ID: given.ChoiceID, Count: 1, Options: []levelup.Option{{ID: id}}}})[0].Options...)
	return given
}

func TestAdvisor_LandTerrainCollision(t *testing.T) {
	t.Run("Happy path: a terrain that prepares an accepted spell is not offered", func(t *testing.T) {
		a, first, land := druidRounds(t)
		client := fake.New(answer(t, first), answer(t, land))

		advised, err := a.advise(client, "")

		require.NoError(t, err)
		asked := client.Requests()[1].Messages
		followUp := asked[len(asked)-1].Content
		assert.Contains(t, followUp, `"temperate"`)
		assert.NotContains(t, followUp, `"polar"`)
		assert.Equal(t, []string{"temperate"}, choiceNamed(t, advised.Result.Advice, "land").Suggested)
		assert.Contains(t, choiceNamed(t, advised.Result.Advice, "prepared_spells").Suggested, "fog_cloud")
	})

	t.Run("Error: suggesting that terrain anyway is repaired with the reason", func(t *testing.T) {
		a, first, land := druidRounds(t)
		polar := []choiceAnswer{withSuggestion(land[0], "polar")}
		client := fake.New(answer(t, first), answer(t, polar), answer(t, land))

		advised, err := a.advise(client, "")

		require.NoError(t, err)
		asked := client.Requests()[2].Messages
		assert.Contains(t, asked[len(asked)-1].Content, "may already grant")
		assert.Equal(t, []string{"temperate"}, choiceNamed(t, advised.Result.Advice, "land").Suggested)
	})
}
