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
	templatemocks "legnaris/backend/internal/sheet/template/mocks"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func limitsSheetService(t *testing.T, repo *mocks.MockRepository, dags sheettest.DAGMap) sheet.Service {
	t.Helper()
	return sheet.NewService(repo, nil, dags, logger.NewLogger(slog.LevelError), events.NoOp{},
		sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)),
	)
}

func requireFieldRange(t *testing.T, err error, field string, min, max float64) {
	t.Helper()
	require.Error(t, err)
	var appErr *apperr.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
	assert.Equal(t, field, appErr.Details["field"])
	assert.InDelta(t, min, appErr.Details["min"], 0)
	assert.InDelta(t, max, appErr.Details["max"], 0)
}

func TestFifthCharacterLimitsRefusePatchAndPreview(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
	data := hitPointsSheetData(t, tmpl, dags["fifth_character_v1"], map[string]any{
		"identity.level":               float64(5),
		"abilities.constitution.score": float64(14),
		"combat.hp.base":               float64(10),
		"combat.hp.perLevel":           float64(6),
	})
	stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000c1", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}

	t.Run("Error: a PATCH with strength 999 is refused with the field and its bounds", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		svc := limitsSheetService(t, repo, dags)
		_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"abilities": map[string]any{"strength": map[string]any{"score": 999.0}}},
		})
		requireFieldRange(t, err, "abilities.strength.score", 1, 30)
	})

	t.Run("Error: a Preview with level 0 is refused with the field and its bounds", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		svc := limitsSheetService(t, repo, dags)
		_, err := svc.Preview(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"identity": map[string]any{"level": 0.0}},
		})
		requireFieldRange(t, err, "identity.level", 1, 20)
	})

	t.Run("Error: a PATCH with gold -10 is refused with the declared bounds", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		svc := limitsSheetService(t, repo, dags)
		_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"coins": map[string]any{"gp": -10.0}},
		})
		require.Error(t, err)
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, "coins.gp", appErr.Details["field"])
		assert.InDelta(t, 0.0, appErr.Details["min"], 0)
		assert.InDelta(t, 1000000.0, appErr.Details["max"], 0)
	})
}

func TestFifthCharacterLimitsLeaveUnchangedInvalidValuesAlone(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
	data := hitPointsSheetData(t, tmpl, dags["fifth_character_v1"], map[string]any{
		"identity.level":               float64(5),
		"abilities.constitution.score": float64(14),
		"combat.hp.base":               float64(10),
		"combat.hp.perLevel":           float64(6),
	})
	require.NoError(t, maputils.Set(data, []string{"abilities", "strength", "score"}, 999.0))
	stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000c2", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}

	t.Run("Edge: a legacy sheet with strength 999 still saves a change to another field", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, int64(1), mock.Anything).Return(int64(2), nil).Once()
		svc := limitsSheetService(t, repo, dags)
		_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"identity": map[string]any{"name": "Bran"}},
		})
		require.NoError(t, err)
	})
}

func TestFifthCharacterLimitsRefuseCreateWithValues(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
	templates := templatemocks.NewMockService(t)
	templates.EXPECT().FetchTemplate(mock.Anything, &template.FetchTemplateByIDCommand{ID: "fifth_character_v1"}).Return(&tmpl, nil).Maybe()
	repo := mocks.NewMockRepository(t)
	repo.EXPECT().ReserveSlot(mock.Anything, ownerUserID, plan.KindCharacter, mock.Anything).Return(nil).Maybe()
	svc := sheet.NewService(repo, templates, dags, logger.NewLogger(slog.LevelError), events.NoOp{},
		sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)),
	)

	t.Run("Error: creating a sheet with strength 999 is refused, so an accepted draft cannot carry it", func(t *testing.T) {
		_, err := svc.CreateWithValues(context.Background(), sheet.CreateWithValuesCommand{
			TemplateID: "fifth_character_v1", Kind: "character", SheetName: "Bran", OwnerID: ownerUserID,
			Values: map[string]any{"abilities": map[string]any{"strength": map[string]any{"score": 999.0}}},
		}, nil)
		requireFieldRange(t, err, "abilities.strength.score", 1, 30)
	})
}

func TestFifthCharacterLimitsRefuseWholeAndAllowedValues(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
	data := hitPointsSheetData(t, tmpl, dags["fifth_character_v1"], map[string]any{
		"identity.level":               float64(5),
		"abilities.constitution.score": float64(14),
		"combat.hp.base":               float64(10),
		"combat.hp.perLevel":           float64(6),
	})
	stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000c3", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}

	t.Run("Error: a PATCH with hit die size 7 is refused with the allowed sizes", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		svc := limitsSheetService(t, repo, dags)
		_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"hitDice": map[string]any{"primary": map[string]any{"size": 7.0}}},
		})
		require.Error(t, err)
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
		assert.Equal(t, "hitDice.primary.size", appErr.Details["field"])
		assert.Equal(t, []float64{6, 8, 10, 12}, appErr.Details["allowed"])
	})

	t.Run("Error: a PATCH with level 1.5 is refused with the field and no range details", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		svc := limitsSheetService(t, repo, dags)
		_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"identity": map[string]any{"level": 1.5}},
		})
		require.Error(t, err)
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
		assert.Equal(t, "identity.level", appErr.Details["field"])
		assert.NotContains(t, appErr.Details, "min")
		assert.NotContains(t, appErr.Details, "max")
	})
}

func TestFifthCharacterLimitsRefuseFractionalAttributeAndLevel(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
	data := hitPointsSheetData(t, tmpl, dags["fifth_character_v1"], map[string]any{
		"identity.level":               float64(5),
		"abilities.constitution.score": float64(14),
		"combat.hp.base":               float64(10),
		"combat.hp.perLevel":           float64(6),
	})
	stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000c4", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}

	for _, tc := range []struct {
		name  string
		data  map[string]any
		field string
	}{
		{"Error: a PATCH with strength 1.5 is refused as not a whole number", map[string]any{"abilities": map[string]any{"strength": map[string]any{"score": 1.5}}}, "abilities.strength.score"},
		{"Error: a PATCH with level 1.5 is refused as not a whole number", map[string]any{"identity": map[string]any{"level": 1.5}}, "identity.level"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewMockRepository(t)
			repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
			svc := limitsSheetService(t, repo, dags)
			_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
				SheetID: stored.ID, OwnerID: ownerUserID, Data: tc.data,
			})
			require.Error(t, err)
			var appErr *apperr.Error
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
			assert.Equal(t, tc.field, appErr.Details["field"])
			assert.NotContains(t, appErr.Details, "min")
			assert.NotContains(t, appErr.Details, "max")
		})
	}
}
