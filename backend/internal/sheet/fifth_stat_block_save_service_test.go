package sheet_test

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/sheettest"
	"legnaris/backend/internal/sheet/template"
	templatemocks "legnaris/backend/internal/sheet/template/mocks"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/maputils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	saveStatBlockID     = "01900000-0000-7000-8000-0000000000d1"
	saveStatBlockRecord = "r0123456789abcdef0123456789abcdef"
	saveStatBlockDCPath = "saveDC"
)

var saveStatBlockLegacyKeys = []string{
	"saveStrength", "saveDexterity", "saveConstitution", "saveIntelligence",
	"saveWisdom", "saveCharisma", "saveNone", "saveMisc", "saveDC",
}

func saveStatBlockFixture(t *testing.T, updates map[string]any) (template.Template, sheettest.DAGMap, map[string]any) {
	t.Helper()
	tmpl, dags := fifthAcceptTemplate(t, "fifth_stat_block_v1", template.StateActive)
	flat := map[string]any{
		"identity.challengeRating":                            float64(5),
		"abilities.strength.score":                            float64(16),
		"abilities.constitution.score":                        float64(14),
		"actions." + saveStatBlockRecord + ".name":            "Bite",
		"actions." + saveStatBlockRecord + ".abilityStrength": 1.0,
		"actions." + saveStatBlockRecord + ".proficient":      1.0,
	}
	for key, value := range updates {
		flat[key] = value
	}
	return tmpl, dags, hitPointsSheetData(t, tmpl, dags[tmpl.ID], flat)
}

func saveStatBlockLegacy(data map[string]any) map[string]any {
	legacy := make(map[string]any, len(data))
	for key, value := range data {
		legacy[key] = value
	}
	delete(legacy, "conditions")
	if actions, ok := legacy["actions"].(map[string]any); ok {
		cleaned := make(map[string]any, len(actions))
		for id, raw := range actions {
			record, isMap := raw.(map[string]any)
			if !isMap {
				cleaned[id] = raw
				continue
			}
			copied := make(map[string]any, len(record))
			for key, value := range record {
				copied[key] = value
			}
			for _, key := range saveStatBlockLegacyKeys {
				delete(copied, key)
			}
			cleaned[id] = copied
		}
		legacy["actions"] = cleaned
	}
	return legacy
}

func assertStatBlockReadsOff(t *testing.T, data map[string]any, path ...string) {
	t.Helper()
	value, ok := maputils.Get(data, path)
	if !ok {
		return
	}
	number, ok := maputils.ToFloat64(value)
	require.True(t, ok, "not numeric %v", path)
	assert.InDelta(t, 0.0, number, 1e-9, "%v", path)
}

func statBlockValue(t *testing.T, data map[string]any, path ...string) float64 {
	t.Helper()
	value, ok := maputils.Get(data, path)
	require.True(t, ok, "missing %v", path)
	number, ok := maputils.ToFloat64(value)
	require.True(t, ok, "not numeric %v", path)
	return number
}

func saveStatBlockRecordPath(field string) []string {
	return []string{"actions", saveStatBlockRecord, field}
}

func saveStatBlockStored(data map[string]any) *sheet.Sheet {
	return &sheet.Sheet{
		ID:         saveStatBlockID,
		OwnerID:    ownerUserID,
		TemplateID: "fifth_stat_block_v1",
		Kind:       plan.KindNPC,
		Name:       "Brom",
		Data:       data,
		Version:    3,
		CreatedAt:  time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:  time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
	}
}

func TestFifthStatBlockLegacySheetLifecycle(t *testing.T) {
	tmpl, dags, full := saveStatBlockFixture(t, nil)
	legacy := saveStatBlockLegacy(full)
	stored := saveStatBlockStored(legacy)
	wantToHit := statBlockValue(t, full, saveStatBlockRecordPath("toHit")...)

	t.Run("Happy path: a sheet saved before the change opens and previews with conditions and saveDC at 0", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		svc := limitsSheetService(t, repo, dags)

		opened, err := svc.FetchByID(context.Background(), stored.ID, ownerUserID)
		require.NoError(t, err)
		require.NotNil(t, opened)
		assertStatBlockReadsOff(t, opened.Data, "conditions", "poisoned")
		assertStatBlockReadsOff(t, opened.Data, saveStatBlockRecordPath(saveStatBlockDCPath)...)

		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		preview, err := svc.Preview(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"abilities": map[string]any{"strength": map[string]any{"score": 18.0}}},
		})
		require.NoError(t, err)
		assert.InDelta(t, wantToHit+1, statBlockValue(t, preview, saveStatBlockRecordPath("toHit")...), 1e-9)
		assertStatBlockReadsOff(t, preview, "conditions", "poisoned")
		assertStatBlockReadsOff(t, preview, saveStatBlockRecordPath(saveStatBlockDCPath)...)
	})

	t.Run("Happy path: a PATCH of an unrelated field and of the action saves on the old sheet", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, stored.Version, mock.Anything).Return(stored.Version+1, nil).Once()
		svc := limitsSheetService(t, repo, dags)

		saved, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{
				"speed":   map[string]any{"walk": 40.0},
				"actions": map[string]any{saveStatBlockRecord: map[string]any{"damage": "1d6 + 3"}},
			},
		})
		require.NoError(t, err)
		assertStatBlockReadsOff(t, saved, saveStatBlockRecordPath(saveStatBlockDCPath)...)
	})

	t.Run("Edge: a condition can be turned on in a sheet that never stored conditions", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		var written map[string]any
		repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, stored.Version, mock.Anything).RunAndReturn(
			func(_ context.Context, _, _ string, _ int64, updates map[string]any) (int64, error) {
				written = updates
				return stored.Version + 1, nil
			}).Once()
		svc := limitsSheetService(t, repo, dags)

		_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"conditions": map[string]any{"poisoned": 1.0}},
		})
		require.NoError(t, err)
		data, ok := written["data"].(map[string]any)
		require.True(t, ok)
		assert.InDelta(t, 1.0, statBlockValue(t, data, "conditions", "poisoned"), 1e-9)
	})

	t.Run("Happy path: a duplicate of the old sheet keeps the action and its to-hit", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		repo.EXPECT().ReserveSlot(mock.Anything, ownerUserID, plan.KindNPC, mock.Anything).Return(nil).Once()
		var created *sheet.Sheet
		repo.EXPECT().Create(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s *sheet.Sheet) error {
			created = s
			return nil
		}).Once()
		templates := templatemocks.NewMockService(t)
		templates.EXPECT().FetchTemplate(mock.Anything, &template.FetchTemplateByIDCommand{ID: tmpl.ID}).Return(&tmpl, nil).Maybe()
		svc := sheet.NewService(repo, templates, dags, testLog, eventsNoop(),
			sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)))

		_, err := svc.Duplicate(context.Background(), sheet.DuplicateSheetCommand{SheetID: stored.ID, OwnerID: ownerUserID})
		require.NoError(t, err)
		require.NotNil(t, created)
		assert.InDelta(t, wantToHit, statBlockValue(t, created.Data, saveStatBlockRecordPath("toHit")...), 1e-9)
	})

	t.Run("Happy path: an export and an import of the old sheet keep the action and read conditions and saveDC as off", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
		templates := templatemocks.NewMockService(t)
		templates.EXPECT().FetchTemplate(mock.Anything, &template.FetchTemplateByIDCommand{ID: tmpl.ID}).Return(&tmpl, nil).Maybe()
		svc := sheet.NewService(repo, templates, dags, testLog, eventsNoop(),
			sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)))

		doc, err := svc.Export(context.Background(), ownerUserID, stored.ID)
		require.NoError(t, err)
		require.Equal(t, sheet.ExportSchemaVersion, doc.SchemaVersion)

		repo.EXPECT().ReserveSlot(mock.Anything, ownerUserID, plan.KindNPC, mock.Anything).Return(nil).Once()
		var created *sheet.Sheet
		repo.EXPECT().Create(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, s *sheet.Sheet) error {
			created = s
			return nil
		}).Once()
		schema := doc.SchemaVersion
		_, err = svc.Import(context.Background(), sheet.ImportCommand{
			OwnerID:       ownerUserID,
			SchemaVersion: &schema,
			ExportedAt:    doc.ExportedAt.Format(time.RFC3339),
			Sheet: &sheet.ImportSheet{
				TemplateID: doc.Sheet.TemplateID,
				Kind:       doc.Sheet.Kind,
				Name:       doc.Sheet.Name,
				Data:       doc.Sheet.Data,
				Layout:     doc.Sheet.Layout,
				Dice:       &doc.Sheet.Dice,
				CreatedAt:  doc.Sheet.CreatedAt.Format(time.RFC3339),
				UpdatedAt:  doc.Sheet.UpdatedAt.Format(time.RFC3339),
			},
		})
		require.NoError(t, err)
		require.NotNil(t, created)
		assertStatBlockReadsOff(t, created.Data, "conditions", "poisoned")
		assertStatBlockReadsOff(t, created.Data, saveStatBlockRecordPath(saveStatBlockDCPath)...)
		assert.InDelta(t, wantToHit, statBlockValue(t, created.Data, saveStatBlockRecordPath("toHit")...), 1e-9)
	})
}

func TestFifthStatBlockSaveLimits(t *testing.T) {
	_, dags, full := saveStatBlockFixture(t, map[string]any{
		"actions." + saveStatBlockRecord + ".saveDexterity": 1.0,
	})
	stored := saveStatBlockStored(saveStatBlockLegacy(full))
	stored.Data = full

	recordSave := func(field string, value any) map[string]any {
		return map[string]any{"actions": map[string]any{saveStatBlockRecord: map[string]any{field: value}}}
	}

	tests := []struct {
		name    string
		data    map[string]any
		wantErr bool
	}{
		{name: "Error: a condition flag of 2 is refused", data: map[string]any{"conditions": map[string]any{"poisoned": 2.0}}, wantErr: true},
		{name: "Error: a save flag of 2 is refused", data: recordSave("saveStrength", 2.0), wantErr: true},
		{name: "Error: two save abilities at once are refused", data: map[string]any{"actions": map[string]any{saveStatBlockRecord: map[string]any{
			"saveStrength": 1.0, "saveDexterity": 1.0,
		}}}, wantErr: true},
		{name: "Error: a save DC adjustment of 21 is refused", data: recordSave("saveMisc", 21.0), wantErr: true},
		{name: "Error: a save DC adjustment of -21 is refused", data: recordSave("saveMisc", -21.0), wantErr: true},
		{name: "Error: a save DC adjustment of 1.5 is refused", data: recordSave("saveMisc", 1.5), wantErr: true},
		{name: "Edge: a save DC adjustment of -20 is accepted", data: recordSave("saveMisc", -20.0)},
		{name: "Edge: a save DC adjustment of 20 is accepted", data: recordSave("saveMisc", 20.0)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewMockRepository(t)
			repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
			if !tc.wantErr {
				repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, stored.Version, mock.Anything).Return(stored.Version+1, nil).Once()
			}
			svc := limitsSheetService(t, repo, dags)
			_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
				SheetID: stored.ID, OwnerID: ownerUserID, Data: tc.data,
			})
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			var appErr *apperr.Error
			require.ErrorAs(t, err, &appErr)
			assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
		})
	}
}

func TestFifthStatBlockSaveDCRecalculates(t *testing.T) {
	_, dags, full := saveStatBlockFixture(t, map[string]any{
		"identity.challengeRating":                                float64(5),
		"actions." + saveStatBlockRecord + ".abilityStrength":     0.0,
		"actions." + saveStatBlockRecord + ".abilityConstitution": 1.0,
		"actions." + saveStatBlockRecord + ".saveDexterity":       1.0,
	})
	stored := saveStatBlockStored(full)
	require.InDelta(t, 8+3+2, statBlockValue(t, full, saveStatBlockRecordPath(saveStatBlockDCPath)...), 1e-9)

	t.Run("Happy path: a challenge rating change recalculates saveDC in preview and save", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Twice()
		repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, stored.Version, mock.Anything).Return(stored.Version+1, nil).Once()
		svc := limitsSheetService(t, repo, dags)
		cmd := sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"identity": map[string]any{"challengeRating": 17.0}},
		}

		preview, err := svc.Preview(context.Background(), cmd)
		require.NoError(t, err)
		assert.InDelta(t, 8+6+2, statBlockValue(t, preview, saveStatBlockRecordPath(saveStatBlockDCPath)...), 1e-9)

		saved, err := svc.PartialUpdate(context.Background(), cmd)
		require.NoError(t, err)
		assert.InDelta(t, 8+6+2, statBlockValue(t, saved, saveStatBlockRecordPath(saveStatBlockDCPath)...), 1e-9)
	})

	t.Run("Happy path: an ability change recalculates saveDC in preview and save", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Twice()
		repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, stored.Version, mock.Anything).Return(stored.Version+1, nil).Once()
		svc := limitsSheetService(t, repo, dags)
		cmd := sheet.PartialUpdateSheetCommand{
			SheetID: stored.ID, OwnerID: ownerUserID,
			Data: map[string]any{"abilities": map[string]any{"constitution": map[string]any{"score": 18.0}}},
		}

		preview, err := svc.Preview(context.Background(), cmd)
		require.NoError(t, err)
		assert.InDelta(t, 8+3+4, statBlockValue(t, preview, saveStatBlockRecordPath(saveStatBlockDCPath)...), 1e-9)

		saved, err := svc.PartialUpdate(context.Background(), cmd)
		require.NoError(t, err)
		assert.InDelta(t, 8+3+4, statBlockValue(t, saved, saveStatBlockRecordPath(saveStatBlockDCPath)...), 1e-9)
	})
}

func eventsNoop() events.Publisher {
	return events.NoOp{}
}
