package sheet_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/sheettest"
	"legnaris/backend/internal/sheet/template"
	templatemocks "legnaris/backend/internal/sheet/template/mocks"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func wrongTypeCases() []struct {
	name   string
	values map[string]any
} {
	return []struct {
		name   string
		values map[string]any
	}{
		{name: "Error: a text in a number field is rejected", values: map[string]any{"stats": map[string]any{"dexterity": "14"}}},
		{name: "Error: a boolean in a number field is rejected", values: map[string]any{"stats": map[string]any{"dexterity": true}}},
		{name: "Error: a null in a number field is rejected", values: map[string]any{"stats": map[string]any{"dexterity": nil}}},
		{name: "Error: a list in a number field is rejected", values: map[string]any{"stats": map[string]any{"dexterity": []any{1}}}},
	}
}

func assertInvalidRequest(t *testing.T, err error) {
	t.Helper()
	var appErr *apperr.Error
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
	assert.Equal(t, 400, appErr.HttpStatus())
}

func TestService_PartialUpdate_RejectsWrongType(t *testing.T) {
	dag := patchDAG(t)
	cases := append(wrongTypeCases(), struct {
		name   string
		values map[string]any
	}{name: "Error: a number in a text field is rejected", values: map[string]any{"identity": map[string]any{"characterName": 7}}})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewMockRepository(t)
			repo.EXPECT().FetchByID(mock.Anything, patchSheetID).Return(patchSheet(3, "Aria", 10), nil).Once()
			command := dexterityPatch(10)
			command.Data = tc.values

			_, err := newPatchService(t, repo, logger.NewLogger(slog.LevelError), dag).PartialUpdate(context.Background(), command)

			assertInvalidRequest(t, err)
		})
	}
}

func TestService_CreateWithValues_RejectsWrongType(t *testing.T) {
	for _, tc := range wrongTypeCases() {
		t.Run(tc.name, func(t *testing.T) {
			svc := newLimitedService(mocks.NewMockRepository(t), limitTemplateService(t, plan.KindCharacter), limitDAG(t),
				planFor(t, ownerUserID, plan.Free), runInline(t))

			created, err := svc.CreateWithValues(context.Background(), sheet.CreateWithValuesCommand{
				TemplateID: limitTemplateID, Kind: string(plan.KindCharacter), SheetName: "hero", OwnerID: ownerUserID, Values: tc.values,
			}, nil)

			assert.Nil(t, created)
			assertInvalidRequest(t, err)
		})
	}
}

func TestService_Import_RejectsWrongType(t *testing.T) {
	version := sheet.ExportSchemaVersion
	for _, tc := range wrongTypeCases() {
		t.Run(tc.name, func(t *testing.T) {
			svc := newLimitedService(mocks.NewMockRepository(t), limitTemplateService(t, plan.KindCharacter), limitDAG(t),
				planFor(t, ownerUserID, plan.Free), runInline(t))

			created, err := svc.Import(context.Background(), sheet.ImportCommand{
				OwnerID:       ownerUserID,
				SchemaVersion: &version,
				ExportedAt:    time.Now().Format(time.RFC3339),
				Sheet:         &sheet.ImportSheet{TemplateID: limitTemplateID, Kind: string(plan.KindCharacter), Name: "hero", Data: tc.values},
			})

			assert.Nil(t, created)
			assertInvalidRequest(t, err)
		})
	}
}

func TestService_CreateWithValues_AcceptsEveryShippedSeed(t *testing.T) {
	registry, err := template.BuildRegistry(engine.NewFormulaEngine())
	require.NoError(t, err)
	templates := templatemocks.NewMockService(t)

	for _, listed := range registry.List() {
		t.Run("Happy path: "+listed.ID+" saves its own seeded values", func(t *testing.T) {
			tmpl, ok := registry.FetchByID(listed.ID)
			require.True(t, ok)
			if !tmpl.Creatable(false) {
				t.Skip("template is not creatable")
			}
			templates.EXPECT().FetchTemplate(mock.Anything, &template.FetchTemplateByIDCommand{ID: tmpl.ID}).Return(tmpl, nil).Maybe()
			dag, ok := registry.DAG(tmpl.ID)
			require.True(t, ok)

			var seeded *sheet.Sheet
			repo := mocks.NewMockRepository(t)
			repo.EXPECT().ReserveSlot(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Twice()
			repo.EXPECT().Create(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, created *sheet.Sheet) error {
				seeded = created
				return nil
			}).Twice()
			kind := plan.KindCharacter
			if !tmpl.AcceptsKind(kind) {
				kind = plan.KindNPC
			}
			svc := newLimitedService(repo, templates, sheettest.DAGMap{tmpl.ID: dag}, planFor(t, ownerUserID, plan.Free), runInline(t))
			command := sheet.CreateWithValuesCommand{TemplateID: tmpl.ID, Kind: string(kind), SheetName: "hero", OwnerID: ownerUserID}

			_, err := svc.CreateWithValues(context.Background(), command, nil)
			require.NoError(t, err)
			command.Values = seeded.Data
			_, err = svc.CreateWithValues(context.Background(), command, nil)
			require.NoError(t, err)
		})
	}
}
