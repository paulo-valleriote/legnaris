package generation_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/events"
	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	sheetmocks "legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/sheettest"
	"legnaris/backend/internal/sheet/template"
	templatemocks "legnaris/backend/internal/sheet/template/mocks"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	statBlockSaveTemplateID = "fifth_stat_block_v1"
	statBlockSaveJobID      = "0190a1b2-0000-7000-8000-0000000000aa"
	statBlockSaveConcept    = "A clockwork sentry, a brass guardian with a spinning blade and a cracked crystal core, built to protect a sealed archive."
)

func statBlockSaveTemplate(t *testing.T) (*template.Template, *template.DAG) {
	t.Helper()
	templates := template.DefaultTemplates()
	for i := range templates {
		if templates[i].ID == statBlockSaveTemplateID {
			dag, err := template.BuildDAG(templates[i].ID, templates[i].Fields, engine.NewFormulaEngine())
			require.NoError(t, err)
			return &templates[i], dag
		}
	}
	require.FailNow(t, "missing fifth stat block template")
	return nil, nil
}

func statBlockSaveRaw(t *testing.T, save string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "stat_block_checker", "enemy11_clockwork_sentry_raw.json"))
	require.NoError(t, err)
	var object map[string]any
	require.NoError(t, json.Unmarshal(raw, &object))
	delete(object, "initiative")
	for _, item := range object["actions"].([]any) {
		action := item.(map[string]any)
		if save == "" {
			delete(action, "saveAbility")
			continue
		}
		action["saveAbility"] = save
	}
	out, err := json.Marshal(object)
	require.NoError(t, err)
	return out
}

func statBlockSaveReview(t *testing.T, tmpl *template.Template, dag *template.DAG, raw []byte) map[string]any {
	t.Helper()
	object, err := generation.ParseOutput(raw)
	require.NoError(t, err)
	expanded, err := generation.Expand(tmpl, plan.KindEnemy, object)
	require.NoError(t, err)
	selection, err := generation.StatBlockSelection(tmpl, statBlockSaveConcept, 0, nil, "")
	require.NoError(t, err)
	values, err := generation.AssembleSelected(tmpl, dag, plan.KindEnemy, expanded, selection)
	require.NoError(t, err)
	values, err = template.NormalizeGenerated(tmpl, dag, plan.KindEnemy, statBlockSaveConcept, values)
	require.NoError(t, err)
	return values
}

func statBlockSaveActionDC(t *testing.T, values map[string]any) float64 {
	t.Helper()
	actions, ok := values["actions"].(map[string]any)
	require.True(t, ok)
	require.NotEmpty(t, actions)
	for _, raw := range actions {
		record := raw.(map[string]any)
		dc, ok := record["saveDC"].(float64)
		require.True(t, ok, "saveDC is a number")
		return dc
	}
	return 0
}

func statBlockSaveCopy(values map[string]any) map[string]any {
	raw, _ := json.Marshal(values)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return out
}

func statBlockSaveSheets(t *testing.T, tmpl *template.Template, saved *map[string]any) sheet.Service {
	t.Helper()
	dag, err := template.BuildDAGWithActions(tmpl.ID, tmpl.Fields, tmpl.Actions, engine.NewFormulaEngine())
	require.NoError(t, err)

	active := *tmpl
	active.State = template.StateActive
	templates := templatemocks.NewMockService(t)
	templates.EXPECT().FetchTemplate(mock.Anything, &template.FetchTemplateByIDCommand{ID: tmpl.ID}).Return(&active, nil).Once()

	repo := sheetmocks.NewMockRepository(t)
	repo.EXPECT().ReserveSlot(mock.Anything, userID, plan.KindEnemy, mock.Anything).Return(nil).Once()
	repo.EXPECT().Create(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, created *sheet.Sheet) error {
		*saved = created.Data
		return nil
	}).Once()

	plans := sheetmocks.NewMockPlanSource(t)
	plans.EXPECT().PlanOf(mock.Anything, userID).Return(plan.Free, nil).Once()
	tx := sheetmocks.NewMockTransactionRunner(t)
	tx.EXPECT().WithTransaction(mock.Anything, mock.Anything).RunAndReturn(
		func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }).Once()

	return sheet.NewService(repo, templates, sheettest.DAGMap{tmpl.ID: dag}, logger.NewLogger(slog.LevelError),
		events.NoOp{}, sheet.WithPlanLimits(plans, tx))
}

func statBlockSaveAccept(t *testing.T, doc generation.Document, tmpl *template.Template) (generation.AcceptResult, map[string]any) {
	t.Helper()
	f := newFixture(t, defaultCfg())
	f.store.EXPECT().FindOwned(mock.Anything, userID, statBlockSaveJobID).Return(doc, nil).Once()
	var saved map[string]any
	sheets := statBlockSaveSheets(t, tmpl, &saved)
	f.sheets.EXPECT().CreateWithValues(mock.Anything, mock.Anything, mock.Anything).RunAndReturn(sheets.CreateWithValues).Once()
	f.store.EXPECT().MarkAccepted(mock.Anything, userID, statBlockSaveJobID, mock.Anything).Return(true, nil).Once()

	result, err := f.svc.Accept(context.Background(), generation.AcceptCommand{
		UserID: userID, ID: statBlockSaveJobID, SheetName: "Clockwork Sentry", Values: statBlockSaveCopy(doc.Values),
	})
	require.NoError(t, err)
	return result, saved
}

func TestStatBlockSaveService_ReviewDCMatchesSavedSheet(t *testing.T) {
	tmpl, dag := statBlockSaveTemplate(t)

	tests := []struct {
		name     string
		save     string
		wantZero bool
	}{
		{name: "Happy path: an action save gets the DC on the review and on the saved Sheet", save: "saveDexterity"},
		{name: "Edge: an action with no save keeps a DC of 0 on both", save: "saveNone", wantZero: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			review := statBlockSaveReview(t, tmpl, dag, statBlockSaveRaw(t, tc.save))
			reviewDC := statBlockSaveActionDC(t, review)
			if tc.wantZero {
				assert.InDelta(t, 0.0, reviewDC, 1e-9)
			} else {
				assert.Greater(t, reviewDC, 0.0)
			}

			doc := generation.Document{
				ID: statBlockSaveJobID, UserID: userID, TemplateID: statBlockSaveTemplateID,
				Kind: string(plan.KindEnemy), Status: generation.StatusSucceeded, Values: review,
			}
			result, saved := statBlockSaveAccept(t, doc, tmpl)
			assert.True(t, result.Created)
			assert.InDelta(t, reviewDC, statBlockSaveActionDC(t, saved), 1e-9)
		})
	}
}

func TestStatBlockSaveService_InvalidSaveNeverReachesTheSheet(t *testing.T) {
	tmpl, _ := statBlockSaveTemplate(t)

	tests := []struct {
		name string
		save string
	}{
		{name: "Error: an unknown save ability is refused as output", save: "saveStealth"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			object, err := generation.ParseOutput(statBlockSaveRaw(t, tc.save))
			require.NoError(t, err)
			_, err = generation.Expand(tmpl, plan.KindEnemy, object)
			var outErr *generation.OutputError
			require.ErrorAs(t, err, &outErr)
		})
	}
}

func TestStatBlockSaveService_GenerationBeforeDeployStillSaves(t *testing.T) {
	tmpl, dag := statBlockSaveTemplate(t)

	t.Run("Edge: a draft created before the save fields still accepts, with no DC", func(t *testing.T) {
		review := statBlockSaveReview(t, tmpl, dag, statBlockSaveRaw(t, "saveNone"))
		for _, raw := range review["actions"].(map[string]any) {
			record := raw.(map[string]any)
			delete(record, "saveDC")
			delete(record, "saveNone")
			delete(record, "saveDexterity")
			record["notes"] = "Dexterity save, DC 13, on a failed roll."
		}

		doc := generation.Document{
			ID: statBlockSaveJobID, UserID: userID, TemplateID: statBlockSaveTemplateID,
			Kind: string(plan.KindEnemy), Status: generation.StatusSucceeded, Values: review,
		}
		result, saved := statBlockSaveAccept(t, doc, tmpl)
		assert.True(t, result.Created)
		assert.NotEmpty(t, result.SheetID)
		assert.InDelta(t, 0.0, statBlockSaveActionDC(t, saved), 1e-9)
	})
}
