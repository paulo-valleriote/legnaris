package sheet_test

import (
	"context"
	"log/slog"
	"testing"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/sheettest"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func hitPointsSheetData(t *testing.T, tmpl template.Template, dag *template.DAG, updates map[string]any) map[string]any {
	t.Helper()
	seeded := sheettest.SeedTemplateData(tmpl.Fields)
	flat, err := maputils.FlattenPathKeys(sheettest.SeedTemplateData(tmpl.Fields))
	require.NoError(t, err)
	for key, value := range flat {
		if _, isList := value.(map[string]any); isList {
			delete(flat, key)
		}
	}
	derived, err := dag.Recalculate(map[string]any{}, flat)
	require.NoError(t, err)
	require.NoError(t, maputils.ApplyUpdates(seeded, derived))
	calculation, err := dag.CalculateSave(seeded, updates)
	require.NoError(t, err)
	return calculation.Merged
}

func setHitPoints(t *testing.T, data map[string]any, path []string, current, maximum float64) {
	t.Helper()
	require.NoError(t, maputils.Set(data, append(path, "current"), current))
	require.NoError(t, maputils.Set(data, append(path, maximumKey(path)), maximum))
}

func maximumKey(path []string) string {
	if path[0] == "hitPoints" {
		return "maximum"
	}
	return "max"
}

func previewAndSavedHitPoints(t *testing.T, templateID string, dags sheettest.DAGMap, stored *sheet.Sheet, path []string, patch map[string]any) (previewCurrent float64, previewHas bool, savedCurrent, savedMaximum float64) {
	t.Helper()
	repo := mocks.NewMockRepository(t)
	repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Twice()
	var saved map[string]any
	repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, int64(1), mock.Anything).RunAndReturn(func(_ context.Context, _, _ string, _ int64, updates map[string]any) (int64, error) {
		saved, _ = updates["data"].(map[string]any)
		return 2, nil
	}).Once()
	svc := sheet.NewService(repo, nil, dags, logger.NewLogger(slog.LevelError), events.NoOp{},
		sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)),
	)
	cmd := sheet.PartialUpdateSheetCommand{SheetID: stored.ID, OwnerID: ownerUserID, Data: patch}

	preview, err := svc.Preview(context.Background(), cmd)
	require.NoError(t, err)
	_, err = svc.PartialUpdate(context.Background(), cmd)
	require.NoError(t, err)
	require.NotNil(t, saved)

	previewValue, previewHas := maputils.Get(preview, path)
	if previewHas {
		previewCurrent, _ = maputils.ToFloat64(previewValue)
	}

	savedCurrentValue, _ := maputils.Get(saved, path)
	savedCurrent, _ = maputils.ToFloat64(savedCurrentValue)
	maximumPath := append(append([]string{}, path[:len(path)-1]...), maximumKey(path))
	savedMaximumValue, _ := maputils.Get(saved, maximumPath)
	savedMaximum, _ = maputils.ToFloat64(savedMaximumValue)
	return previewCurrent, previewHas, savedCurrent, savedMaximum
}

func TestService_PreviewHitPointsMatchPatch(t *testing.T) {
	characterPath := []string{"combat", "hp", "current"}
	statBlockPath := []string{"hitPoints", "current"}

	t.Run("Happy path: a full character stays full when its hit point base rises", func(t *testing.T) {
		tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
		data := hitPointsSheetData(t, tmpl, dags["fifth_character_v1"], map[string]any{
			"identity.level":               float64(5),
			"abilities.constitution.score": float64(14),
			"combat.hp.base":               float64(10),
			"combat.hp.perLevel":           float64(6),
		})
		maxValue, _ := maputils.Get(data, []string{"combat", "hp", "max"})
		maxNumber, _ := maputils.ToFloat64(maxValue)
		setHitPoints(t, data, []string{"combat", "hp"}, maxNumber, maxNumber)
		stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000b1", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}

		previewCurrent, previewHas, savedCurrent, savedMaximum := previewAndSavedHitPoints(t, "fifth_character_v1", dags, stored, characterPath,
			map[string]any{"combat": map[string]any{"hp": map[string]any{"base": 20.0}}})
		assert.InDelta(t, savedMaximum, savedCurrent, 0)
		assert.True(t, previewHas, "a changed current is part of the preview")
		assert.InDelta(t, savedCurrent, previewCurrent, 0)
	})

	t.Run("Happy path: a new character at 1 of 1 starts following its base as the save does", func(t *testing.T) {
		tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
		data := hitPointsSheetData(t, tmpl, dags["fifth_character_v1"], map[string]any{
			"identity.level":               float64(1),
			"abilities.constitution.score": float64(10),
			"combat.hp.base":               float64(1),
			"combat.hp.perLevel":           float64(0),
		})
		setHitPoints(t, data, []string{"combat", "hp"}, 1, 1)
		stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000b2", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}

		previewCurrent, previewHas, savedCurrent, savedMaximum := previewAndSavedHitPoints(t, "fifth_character_v1", dags, stored, characterPath,
			map[string]any{"combat": map[string]any{"hp": map[string]any{"base": 20.0}}})
		assert.InDelta(t, savedMaximum, savedCurrent, 0)
		assert.True(t, previewHas, "a changed current is part of the preview")
		assert.InDelta(t, savedCurrent, previewCurrent, 0)
	})

	t.Run("Happy path: a wounded character keeps its current value in the preview and the save", func(t *testing.T) {
		tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
		data := hitPointsSheetData(t, tmpl, dags["fifth_character_v1"], map[string]any{
			"identity.level":               float64(5),
			"abilities.constitution.score": float64(14),
			"combat.hp.base":               float64(10),
			"combat.hp.perLevel":           float64(6),
		})
		setHitPoints(t, data, []string{"combat", "hp"}, 4, 40)
		stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000b3", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}

		_, previewHas, savedCurrent, _ := previewAndSavedHitPoints(t, "fifth_character_v1", dags, stored, characterPath,
			map[string]any{"combat": map[string]any{"hp": map[string]any{"base": 20.0}}})
		assert.InDelta(t, 4.0, savedCurrent, 0)
		assert.False(t, previewHas, "an unchanged current is not part of the preview")
	})

	t.Run("Happy path: a full NPC stat block stays full when its hit points rise", func(t *testing.T) {
		tmpl, dags := fifthAcceptTemplate(t, "fifth_stat_block_v1", template.StateActive)
		data := hitPointsSheetData(t, tmpl, dags["fifth_stat_block_v1"], map[string]any{
			"hitPoints.count": float64(4),
			"hitPoints.size":  float64(8),
		})
		maxValue, _ := maputils.Get(data, []string{"hitPoints", "maximum"})
		maxNumber, _ := maputils.ToFloat64(maxValue)
		setHitPoints(t, data, []string{"hitPoints"}, maxNumber, maxNumber)
		stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000b4", OwnerID: ownerUserID, TemplateID: "fifth_stat_block_v1", Kind: plan.KindNPC, Version: 1, Data: data}

		previewCurrent, previewHas, savedCurrent, savedMaximum := previewAndSavedHitPoints(t, "fifth_stat_block_v1", dags, stored, statBlockPath,
			map[string]any{"hitPoints": map[string]any{"count": 10.0}})
		assert.InDelta(t, savedMaximum, savedCurrent, 0)
		assert.True(t, previewHas, "a changed current is part of the preview")
		assert.InDelta(t, savedCurrent, previewCurrent, 0)
	})
}

func hitPointsMaximum(data map[string]any) float64 {
	return data["combat"].(map[string]any)["hp"].(map[string]any)["max"].(float64)
}

func TestPatchReturnsAndStoresClampedHitPointCurrent(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
	data := hitPointsSheetData(t, tmpl, dags["fifth_character_v1"], map[string]any{
		"identity.level":               float64(5),
		"abilities.constitution.score": float64(14),
		"combat.hp.base":               float64(10),
		"combat.hp.perLevel":           float64(6),
	})
	maximum := hitPointsMaximum(data)
	require.Positive(t, maximum)
	stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000c5", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}

	t.Run("Edge: a PATCH with current 999 saves and returns the maximum", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		var saved map[string]any
		repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, int64(1), mock.Anything).RunAndReturn(
			func(_ context.Context, _, _ string, _ int64, updates map[string]any) (int64, error) {
				saved = updates
				return 2, nil
			}).Once()
		svc := limitsSheetService(t, repo, dags)
		effects, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 999.0}}},
		})
		require.NoError(t, err)
		hp := effects["combat"].(map[string]any)["hp"].(map[string]any)
		assert.InDelta(t, maximum, hp["current"], 0)
		storedHP := saved["data"].(map[string]any)["combat"].(map[string]any)["hp"].(map[string]any)
		assert.InDelta(t, maximum, storedHP["current"], 0)
	})
}

func TestService_PreviewClampsTypedHitPointCurrentLikePatch(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
	data := hitPointsSheetData(t, tmpl, dags["fifth_character_v1"], map[string]any{
		"identity.level":               float64(5),
		"abilities.constitution.score": float64(14),
		"combat.hp.base":               float64(10),
		"combat.hp.perLevel":           float64(6),
	})
	maximum := hitPointsMaximum(data)
	stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000b5", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}

	previewCurrent, previewHas, savedCurrent, _ := previewAndSavedHitPoints(t, "fifth_character_v1", dags, stored, []string{"combat", "hp", "current"},
		map[string]any{"combat": map[string]any{"hp": map[string]any{"current": 999.0}}})
	assert.True(t, previewHas, "a typed current above the maximum is returned by the preview")
	assert.InDelta(t, maximum, previewCurrent, 0)
	assert.InDelta(t, maximum, savedCurrent, 0)
}
