package generation_test

import (
	"context"
	"encoding/json"
	"hash/fnv"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/plan"
)

const (
	characterBuildTemplate = "fifth_character_v1"
	characterBuildConcept  = "Um guerreiro humano de nivel 5"
	incompleteBuild        = `{"name":"Bran","species":"Human","order":["strength","dexterity","constitution","intelligence","wisdom","charisma"],"build":{"class":"Fighter"}}`
)

func cleanBuild(t *testing.T) string {
	t.Helper()
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(jobID + "\x00" + characterBuildConcept))
	selection := generation.ReadSelection(characterBuildConcept, int64(hash.Sum64()))
	build := characterBuildFromSchema(t, selection)
	raw, err := json.Marshal(generation.CharacterOrder{
		Name: "Bran", Species: selection.Species,
		Order: []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"},
		Build: &build,
	})
	require.NoError(t, err)
	return string(raw)
}

func (f workerFixture) expectCharacterBuildJob(t *testing.T) {
	t.Helper()
	tmpl := fifthTemplateFixture(t, characterBuildTemplate)
	f.catalog.EXPECT().FetchByID(characterBuildTemplate).Return(tmpl, true).Once()
	f.catalog.EXPECT().DAG(characterBuildTemplate).Return(fixtureDAG(t, tmpl), true).Once()
	f.jobs.EXPECT().ClaimQueued(mock.Anything, jobID, mock.Anything, f.lease()).Return(generation.Document{
		ID: jobID, UserID: userID, TemplateID: characterBuildTemplate, Kind: "character",
		Concept: characterBuildConcept, Status: generation.StatusRunning, Quota: dailyReservation, SpellSeed: 7,
	}, true, nil).Once()
}

func TestWorkerObserver_CharacterBuilds(t *testing.T) {
	cases := []struct {
		name    string
		replies []string
		result  string
		invalid int
		retries int
	}{
		{name: "Happy path: a clean build counts as accepted", replies: []string{"clean"}, result: generation.CharacterBuildAccepted},
		{name: "Happy path: a corrected build counts as corrected", replies: []string{incompleteBuild}, result: generation.CharacterBuildCorrected},
		{name: "Edge: a rejected reply then a corrected build counts one corrected build", replies: []string{"not json", incompleteBuild}, result: generation.CharacterBuildCorrected, invalid: 1, retries: 1},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newWorkerFixture(t, 5)
			observer := f.attachObserver(t)
			f.expectCharacterBuildJob(t)
			for _, reply := range testCase.replies {
				if reply == "clean" {
					reply = cleanBuild(t)
				}
				f.generateResponse(llm.Response{Output: json.RawMessage(reply), Model: attemptModel}, nil)
			}
			f.completeWith(true)
			observer.EXPECT().GenerationAttempt(attemptModel, mock.Anything, mock.Anything, llm.Usage{}, generation.AttemptResultSuccess).
				Times(len(testCase.replies))
			observer.EXPECT().GenerationBreakerState(false).Times(len(testCase.replies))
			if testCase.invalid > 0 {
				observer.EXPECT().GenerationInvalidOutput(attemptModel, mock.Anything).Times(testCase.invalid)
				observer.EXPECT().GenerationSchemaRetry(attemptModel, mock.Anything).Times(testCase.retries)
			}
			observer.EXPECT().GenerationCharacterBuild(attemptModel, mock.Anything, testCase.result).Once()

			require.NoError(t, f.worker.Process(context.Background(), jobID))
		})
	}

	t.Run("Error: a build rejected on every attempt has no result", func(t *testing.T) {
		f := newWorkerFixture(t, 5)
		observer := f.attachObserver(t)
		f.expectCharacterBuildJob(t)
		for range generation.MaxSchemaRetries + 1 {
			f.generateResponse(llm.Response{Output: json.RawMessage("not json"), Model: attemptModel}, nil)
		}
		f.expectTerminalTx(generation.ErrorCodeInvalidOutput, true, dailyReservation)
		f.expectDailyRefund()
		observer.EXPECT().GenerationAttempt(attemptModel, mock.Anything, mock.Anything, llm.Usage{}, generation.AttemptResultSuccess).
			Times(generation.MaxSchemaRetries + 1)
		observer.EXPECT().GenerationBreakerState(false).Times(generation.MaxSchemaRetries + 1)
		observer.EXPECT().GenerationInvalidOutput(attemptModel, mock.Anything).Times(generation.MaxSchemaRetries + 1)
		observer.EXPECT().GenerationSchemaRetry(attemptModel, mock.Anything).Times(generation.MaxSchemaRetries)

		require.NoError(t, f.worker.Process(context.Background(), jobID))
	})
}

func TestWorkerObserver_CharacterBuildsSkipOtherKinds(t *testing.T) {
	for _, kind := range []plan.SheetKind{plan.KindNPC, plan.KindEnemy} {
		t.Run("Edge: a "+string(kind)+" job counts no character build", func(t *testing.T) {
			f := newWorkerFixture(t, 5)
			observer := f.attachObserver(t)
			tmpl := kindFixtureTemplate()
			f.catalog.EXPECT().FetchByID(fixtureID).Return(tmpl, true).Once()
			f.catalog.EXPECT().DAG(fixtureID).Return(fixtureDAG(t, tmpl), true).Once()
			f.expectClaimKind(string(kind), dailyReservation)
			f.generateResponse(llm.Response{Output: json.RawMessage(npcOutput), Model: attemptModel}, nil)
			f.completeWith(true)
			observer.EXPECT().GenerationAttempt(attemptModel, mock.Anything, mock.Anything, llm.Usage{}, generation.AttemptResultSuccess).Once()
			observer.EXPECT().GenerationBreakerState(false).Once()

			require.NoError(t, f.worker.Process(context.Background(), jobID))
		})
	}
}
