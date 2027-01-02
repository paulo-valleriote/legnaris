package generation

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/plan"
)

func scriptedCalls(outputs []string, calls *int) ProviderCall {
	return func(_ context.Context, _ int, _ llm.Request, budget *CallBudget) (llm.Response, error) {
		budget.Spend()
		index := *calls
		*calls++
		if index >= len(outputs) {
			return llm.Response{}, errors.New("unexpected provider call")
		}
		return llm.Response{Output: []byte(outputs[index]), Model: "probe/model"}, nil
	}
}

func TestDraftCharacterRejectsInvalidOutputWithinTheBudget(t *testing.T) {
	cases := []struct {
		name      string
		outputs   []string
		wantCalls int
		wantErr   bool
	}{
		{name: "Error: three invalid replies spend the three calls and reject", outputs: []string{"not json", "not json", "not json", "not json"}, wantCalls: 3, wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			calls := 0
			var attempts []Attempt
			_, err := DraftCharacter(context.Background(), CharacterInput{
				Concept:   "a veteran city guard",
				Selection: ReadSelection("a veteran city guard", 0),
				Call:      scriptedCalls(testCase.outputs, &calls),
				Budget:    NewCallBudget(),
				Report:    func(a Attempt) { attempts = append(attempts, a) },
			})
			assert.Equal(t, testCase.wantCalls, calls)
			require.Error(t, err)
			require.ErrorIs(t, err, ErrInvalidOutput)
			var rejected *OutputRejectedError
			require.ErrorAs(t, err, &rejected)
			require.Len(t, attempts, testCase.wantCalls)
			assert.Equal(t, AttemptRepair, attempts[0].Outcome)
			assert.Equal(t, AttemptRejected, attempts[len(attempts)-1].Outcome)
		})
	}
}

func TestDraftSheetSpendsOneBudgetAcrossAttempts(t *testing.T) {
	parse := func(output []byte) (map[string]any, error) {
		if string(output) == "valid" {
			return map[string]any{"identity": map[string]any{"name": "Probe"}}, nil
		}
		return nil, &OutputError{Problems: []string{"not valid"}}
	}
	cases := []struct {
		name      string
		outputs   []string
		wantCalls int
		wantErr   bool
	}{
		{name: "Happy path: a valid sheet on the first call", outputs: []string{"valid"}, wantCalls: 1},
		{name: "Edge: a rejected reply is repaired on the second call", outputs: []string{"bad", "valid"}, wantCalls: 2},
		{name: "Error: three rejected replies stop at three calls", outputs: []string{"bad", "bad", "bad", "valid"}, wantCalls: 3, wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			calls := 0
			draft, err := DraftSheet(context.Background(), SheetInput{
				Kind:    plan.KindNPC,
				Concept: "a veteran city guard",
				Parse:   parse,
				Call:    scriptedCalls(testCase.outputs, &calls),
				Budget:  NewCallBudget(),
			})
			assert.Equal(t, testCase.wantCalls, calls)
			if testCase.wantErr {
				require.Error(t, err)
				require.ErrorIs(t, err, ErrInvalidOutput)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "Probe", draft.Values["identity"].(map[string]any)["name"])
		})
	}
}

func TestDraftSheetStopsWhenTheBudgetIsSpentOnTransport(t *testing.T) {
	calls := 0
	transport := func(_ context.Context, _ int, _ llm.Request, budget *CallBudget) (llm.Response, error) {
		budget.Spend()
		calls++
		return llm.Response{}, errors.New("transport")
	}
	budget := NewCallBudget()
	budget.left = 1
	_, err := DraftSheet(context.Background(), SheetInput{Kind: plan.KindEnemy, Concept: "x", Parse: nil, Call: transport, Budget: budget})
	require.Error(t, err)
	assert.Equal(t, 1, calls)
	assert.True(t, budget.Exhausted())
}

func TestDraftSheetRejectionReportsTheAttemptsMade(t *testing.T) {
	parse := func([]byte) (map[string]any, error) {
		return nil, &OutputError{Problems: []string{"not valid"}}
	}
	cases := []struct {
		name      string
		calls     int
		wantError string
	}{
		{name: "Error: one call says 1 attempt", calls: 1, wantError: "output rejected after 1 attempt: not valid"},
		{name: "Error: three calls say 3 attempts", calls: 3, wantError: "output rejected after 3 attempts: not valid"},
	}
	for _, kind := range []plan.SheetKind{plan.KindNPC, plan.KindEnemy} {
		for _, testCase := range cases {
			t.Run(string(kind)+" "+testCase.name, func(t *testing.T) {
				calls := 0
				budget := NewCallBudget()
				budget.left = testCase.calls
				_, err := DraftSheet(context.Background(), SheetInput{
					Kind:   kind,
					Parse:  parse,
					Call:   scriptedCalls([]string{"bad", "bad", "bad"}, &calls),
					Budget: budget,
				})
				require.ErrorIs(t, err, ErrInvalidOutput)
				require.EqualError(t, err, testCase.wantError)
				assert.Equal(t, testCase.calls, calls)
			})
		}
	}
}

func TestDraftCharacterRejectionReportsTheAttemptsMade(t *testing.T) {
	cases := []struct {
		name      string
		calls     int
		wantError string
	}{
		{name: "Error: one call says 1 attempt", calls: 1, wantError: "output rejected after 1 attempt: "},
		{name: "Error: three calls say 3 attempts", calls: 3, wantError: "output rejected after 3 attempts: "},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			calls := 0
			budget := NewCallBudget()
			budget.left = testCase.calls
			_, err := DraftCharacter(context.Background(), CharacterInput{
				Concept:   "a veteran city guard",
				Selection: ReadSelection("a veteran city guard", 0),
				Call:      scriptedCalls([]string{"not json", "not json", "not json"}, &calls),
				Budget:    budget,
			})
			require.ErrorIs(t, err, ErrInvalidOutput)
			assert.Contains(t, err.Error(), testCase.wantError)
			assert.Equal(t, testCase.calls, calls)
		})
	}
}
