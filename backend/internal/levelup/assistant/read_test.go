package assistant_test

import (
	"testing"
	"time"

	"legnaris/backend/internal/levelup/assistant"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/shared/apperr"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const jobID = "0196e4f2-6a1b-7c3d-8e4f-5a6b7c8d9e22"

func advice(choice string, suggested []string, options ...string) assistant.Advice {
	reasons := []assistant.Reason{}
	for _, id := range options {
		reasons = append(reasons, assistant.Reason{OptionID: id, Text: "because", PassageID: "p-" + id})
	}
	return assistant.Advice{ChoiceID: choice, Suggested: suggested, Options: reasons}
}

func succeeded(result assistant.Result) assistant.Job {
	return assistant.Job{
		ID: jobID, UserID: player, SheetID: sheetID, Status: assistant.StatusSucceeded, Step: assistant.StepChecking, SheetVersion: 7,
		CreatedAt: lateNight.Add(-time.Hour), ExpiresAt: lateNight.Add(time.Hour), Result: &result,
	}
}

func (r *rig) finds(job assistant.Job, err error) {
	r.paid()
	r.store.EXPECT().FindOwned(mock.Anything, player, jobID).Return(job, err).Once()
}

func TestService_FetchRefusals(t *testing.T) {
	gone := succeeded(assistant.Result{})
	gone.ExpiresAt = lateNight
	empty := succeeded(assistant.Result{})
	empty.Result = nil
	tests := []struct {
		name  string
		id    string
		given func(r *rig)
		code  apperr.Code
	}{
		{name: "Edge: a disabled feature refuses", given: func(r *rig) { r.cfg.Enabled = false }, code: apperr.CodeProviderUnavailable},
		{name: "Error: a Free account is refused", given: func(r *rig) {
			r.plans.EXPECT().PlanOf(mock.Anything, player).Return(plan.Plan{ID: plan.IDFree}, nil).Once()
		}, code: apperr.CodePlanUpgradeRequired},
		{name: "Error: a malformed id is not found", id: "abc", given: func(r *rig) { r.paid() }, code: apperr.CodeNotFound},
		{name: "Error: a job of another player is not found", given: func(r *rig) { r.finds(assistant.Job{}, assistant.ErrNotFound) }, code: apperr.CodeNotFound},
		{name: "Error: a store failure is internal", given: func(r *rig) { r.finds(assistant.Job{}, errBroken) }, code: apperr.CodeInternal},
		{name: "Edge: an expired job not yet removed is not found", given: func(r *rig) { r.finds(gone, nil) }, code: apperr.CodeNotFound},
		{name: "Error: a succeeded job without a result is internal", given: func(r *rig) { r.finds(empty, nil) }, code: apperr.CodeInternal},
		{name: "Error: a removed sheet is not found", given: func(r *rig) {
			r.finds(succeeded(assistant.Result{}), nil)
			r.sheets.EXPECT().FetchByID(mock.Anything, sheetID, player).
				Return(nil, apperr.NewError(apperr.CodeNotFound, "sheet not found", nil)).Once()
		}, code: apperr.CodeNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			tc.given(r)
			id := tc.id
			if id == "" {
				id = jobID
			}

			_, err := r.service().Fetch(t.Context(), player, id)

			_ = requireCode(t, err, tc.code)
		})
	}
}

func TestService_FetchUnfinished(t *testing.T) {
	for _, status := range []assistant.Status{assistant.StatusQueued, assistant.StatusRunning, assistant.StatusFailed} {
		t.Run("Edge: a "+string(status)+" job answers its state without reading the sheet", func(t *testing.T) {
			r := newRig(t)
			job := succeeded(assistant.Result{})
			job.Status, job.Step, job.ErrorCode, job.Result = status, assistant.StepSearchingRules, "SOME_CODE", nil
			r.finds(job, nil)

			view, err := r.service().Fetch(t.Context(), player, jobID)

			require.NoError(t, err)
			assert.Equal(t, status, view.Status)
			assert.Equal(t, assistant.StepSearchingRules, view.Step)
			assert.Equal(t, "SOME_CODE", view.ErrorCode)
			assert.Nil(t, view.Plan)
			assert.False(t, view.Stale)
		})
	}
}

func TestService_FetchRevalidates(t *testing.T) {
	const berserker = "barbarian_path_of_the_berserker"
	atThree := assistant.Result{Class: "Barbarian", From: 2, Advice: []assistant.Advice{
		advice("subclass", []string{berserker}, berserker),
		advice("skills", []string{"athletics"}, "athletics", "nature"),
	}}
	atFour := assistant.Result{Class: "Barbarian", From: 3, Advice: []assistant.Advice{
		advice("ability_increase", []string{"strength", "strength"}, "strength"),
		advice("feat", []string{"ability_score_improvement"}, "ability_score_improvement", "alert"),
	}}
	withSkill := func(s *sheet.Sheet) {
		s.Data["skills"] = map[string]any{"athletics": map[string]any{"rank": 1}}
	}

	classed := func(class string) func(s *sheet.Sheet) {
		return func(s *sheet.Sheet) { s.Data["identity"].(map[string]any)["class"] = class }
	}

	tests := []struct {
		name      string
		level     int
		edited    bool
		change    func(s *sheet.Sheet)
		result    assistant.Result
		stale     bool
		whole     bool
		suggested map[string][]string
		reasons   map[string]int
	}{
		{name: "Happy path: an unchanged sheet keeps every suggestion", level: 2, result: atThree,
			suggested: map[string][]string{"subclass": {berserker}, "skills": {"athletics"}}, reasons: map[string]int{"subclass": 1, "skills": 2}},
		{name: "Happy path: changed hit points drop nothing", level: 2, result: atThree,
			change:    func(s *sheet.Sheet) { s.Data["combat"] = map[string]any{"hp": map[string]any{"current": 1}} },
			suggested: map[string][]string{"subclass": {berserker}, "skills": {"athletics"}}, reasons: map[string]int{"subclass": 1, "skills": 2}},
		{name: "Edge: a suggestion now on the sheet is dropped", level: 2, edited: true, result: atThree, change: withSkill, stale: true,
			suggested: map[string][]string{"subclass": {berserker}, "skills": {}}, reasons: map[string]int{"subclass": 1, "skills": 1}},
		{name: "Happy path: a choice opened by a pick is advised even when stored first", level: 3, result: atFour,
			suggested: map[string][]string{"feat": {"ability_score_improvement"}, "ability_increase": {"strength", "strength"}},
			reasons:   map[string]int{"feat": 2, "ability_increase": 1}},
		{name: "Happy path: suggestions of one choice that depend on each other are all kept", level: 4, change: classed("Warlock"),
			result: assistant.Result{Class: "Warlock", From: 4, Advice: []assistant.Advice{
				advice("eldritch_invocations", []string{"thirsting_blade", "pact_of_the_blade"}, "thirsting_blade", "pact_of_the_blade")}},
			suggested: map[string][]string{"eldritch_invocations": {"pact_of_the_blade", "thirsting_blade"}},
			reasons:   map[string]int{"eldritch_invocations": 2}},
		{name: "Edge: an alternative a later pick takes away is dropped without blaming the sheet", level: 2, change: classed("Druid"),
			result: assistant.Result{Class: "Druid", From: 2, Advice: []assistant.Advice{
				advice("subclass", []string{"druid_circle_of_the_land"}, "druid_circle_of_the_land"),
				advice("prepared_spells", []string{}, "fog_cloud", "augury"),
				advice("land", []string{"polar"}, "polar")}},
			suggested: map[string][]string{"subclass": {"druid_circle_of_the_land"}, "prepared_spells": {}, "land": {"polar"}},
			reasons:   map[string]int{"subclass": 1, "prepared_spells": 1, "land": 1}},
		{name: "Happy path: a suggestion made legal by a later stored pick is kept", level: 2, change: classed("Wizard"),
			result: assistant.Result{Class: "Wizard", From: 2, Advice: []assistant.Advice{
				advice("prepared_spells", []string{"acid_arrow"}, "acid_arrow"),
				advice("spellbook", []string{"acid_arrow"}, "acid_arrow")}},
			suggested: map[string][]string{"prepared_spells": {"acid_arrow"}, "spellbook": {"acid_arrow"}},
			reasons:   map[string]int{"prepared_spells": 1, "spellbook": 1}},
		{name: "Edge: a choice that no longer exists makes the plan stale", level: 2, edited: true, stale: true,
			result:    assistant.Result{Class: "Barbarian", From: 2, Advice: []assistant.Advice{advice("gone", []string{"x"}, "x")}},
			suggested: map[string][]string{}, reasons: map[string]int{}},
		{name: "Edge: picks beyond the count are dropped", level: 2, edited: true, stale: true,
			result:    assistant.Result{Class: "Barbarian", From: 2, Advice: []assistant.Advice{advice("skills", []string{"athletics", "nature"}, "athletics")}},
			suggested: map[string][]string{"skills": {"athletics"}}, reasons: map[string]int{"skills": 1}},
		{name: "Edge: a changed level makes the whole result stale", level: 3, result: atThree, stale: true, whole: true},
		{name: "Edge: a changed class makes the whole result stale", level: 2, result: atThree, stale: true, whole: true,
			change: func(s *sheet.Sheet) { s.Data["identity"].(map[string]any)["class"] = "Fighter" }},
		{name: "Edge: a sheet that can no longer level up makes it stale", level: 20, result: atThree, stale: true, whole: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			r.finds(succeeded(tc.result), nil)
			stored := barbarian(tc.level)
			if tc.edited {
				stored.Version++
			}
			if tc.change != nil {
				tc.change(stored)
			}
			r.sheets.EXPECT().FetchByID(mock.Anything, sheetID, player).Return(stored, nil).Once()

			view, err := r.service().Fetch(t.Context(), player, jobID)

			require.NoError(t, err)
			assert.Equal(t, tc.stale, view.Stale)
			if tc.whole {
				assert.Nil(t, view.Plan)
				assert.Empty(t, view.Advice)
				return
			}
			require.NotNil(t, view.Plan)
			suggested, reasons := map[string][]string{}, map[string]int{}
			for _, a := range view.Advice {
				suggested[a.ChoiceID], reasons[a.ChoiceID] = a.Suggested, len(a.Options)
			}
			assert.Equal(t, tc.suggested, suggested)
			assert.Equal(t, tc.reasons, reasons)
		})
	}
}

func TestService_Allowance(t *testing.T) {
	midnight := time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		usage     assistant.Usage
		used      int
		remaining int
	}{
		{name: "Happy path: a fresh day has every request", remaining: 5},
		{name: "Happy path: requests spend the allowance", usage: assistant.Usage{Requests: 2, Starts: 2}, used: 2, remaining: 3},
		{name: "Edge: the start limit lowers what remains", usage: assistant.Usage{Requests: 1, Starts: 9}, used: 1, remaining: 1},
		{name: "Edge: nothing remains below zero", usage: assistant.Usage{Requests: 6, Starts: 11}, used: 6, remaining: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			r.store.EXPECT().DailyUsage(mock.Anything, player, today).Return(tc.usage, nil).Once()

			got, err := r.service().Allowance(t.Context(), player)

			require.NoError(t, err)
			assert.Equal(t, assistant.Allowance{Used: tc.used, Remaining: tc.remaining, ResetsAt: midnight}, got)
		})
	}

	t.Run("Error: a store failure is internal", func(t *testing.T) {
		r := newRig(t)
		r.store.EXPECT().DailyUsage(mock.Anything, player, today).Return(assistant.Usage{}, errBroken).Once()

		_, err := r.service().Allowance(t.Context(), player)

		_ = requireCode(t, err, apperr.CodeInternal)
	})
}
