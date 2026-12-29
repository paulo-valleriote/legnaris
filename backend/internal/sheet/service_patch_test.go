package sheet_test

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/events"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/sheeterr"
	"legnaris/backend/internal/sheet/sheettest"
	"legnaris/backend/internal/sheet/template"
	templatemocks "legnaris/backend/internal/sheet/template/mocks"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"
	logmocks "legnaris/backend/shared/logger/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	patchSheetID    = "01900000-0000-7000-8000-0000000000d1"
	patchTemplateID = "patch_test_v1"
	patchRequestID  = "req-patch-1"
)

func patchDAG(t *testing.T) *template.DAG {
	t.Helper()
	fields := template.FieldGroup{
		"identity": {Children: template.FieldGroup{
			"characterName": {Schema: &template.FieldSchema{Type: "text", IsEditable: true}},
		}},
		"stats": {Children: template.FieldGroup{
			"dexterity": {Schema: &template.FieldSchema{Type: "number", IsEditable: true, Default: 10}},
		}},
		"modifiers": {Children: template.FieldGroup{
			"dexterityMod": {Schema: &template.FieldSchema{
				Type:       "number",
				IsEditable: false,
				Formula:    "floor((stats_dexterity - 10) / 2)",
				DependsOn:  [][]string{{"stats", "dexterity"}},
			}},
		}},
	}
	dag, err := template.BuildDAG(patchTemplateID, fields, engine.NewFormulaEngine())
	require.NoError(t, err)
	return dag
}

func patchSheet(version int64, name string, dexterity float64) *sheet.Sheet {
	return &sheet.Sheet{
		ID:         patchSheetID,
		TemplateID: patchTemplateID,
		OwnerID:    ownerUserID,
		Version:    version,
		Data: map[string]any{
			"identity":  map[string]any{"characterName": name},
			"stats":     map[string]any{"dexterity": dexterity},
			"modifiers": map[string]any{"dexterityMod": math.Floor((dexterity - 10) / 2)},
		},
	}
}

func dexterityPatch(value float64) sheet.PartialUpdateSheetCommand {
	return sheet.PartialUpdateSheetCommand{
		SheetID:   patchSheetID,
		OwnerID:   ownerUserID,
		RequestID: patchRequestID,
		Data:      map[string]any{"stats": map[string]any{"dexterity": value}},
	}
}

type loggedLine struct {
	level string
	msg   string
	attrs map[string]string
}

func newPatchLogger(t *testing.T) (*logmocks.MockStructuredLogger, *[]loggedLine) {
	t.Helper()
	log := logmocks.NewMockStructuredLogger(t)
	lines := &[]loggedLine{}

	register := func(level, msg string, attrCount int) {
		args := []any{mock.Anything, msg}
		for range attrCount {
			args = append(args, mock.Anything)
		}
		log.On(level, args...).Maybe().Run(func(call mock.Arguments) {
			attrs := make(map[string]string, len(call)-2)
			for _, raw := range call[2:] {
				attr := raw.(logger.Attribute)
				attrs[attr.Key] = attr.Value
			}
			*lines = append(*lines, loggedLine{level: level, msg: msg, attrs: attrs})
		})
	}
	register("Info", "sheet patched", 11)
	register("Warn", "sheet patch version conflict", 9)
	return log, lines
}

func newPatchService(t *testing.T, repo sheet.Repository, log logger.StructuredLogger, dag *template.DAG) sheet.Service {
	t.Helper()
	return sheet.NewService(repo, templatemocks.NewMockService(t), sheettest.DAGMap{patchTemplateID: dag}, log, events.NoOp{})
}

func notesPatchDAG(t *testing.T) *template.DAG {
	t.Helper()

	maxLength := 60
	fields := template.FieldGroup{
		"attacks": {Children: template.FieldGroup{
			"attack1": {Children: template.FieldGroup{
				"name":  {Schema: &template.FieldSchema{Type: "text", IsEditable: true}},
				"notes": {Schema: &template.FieldSchema{Type: "text", IsEditable: true, MaxLength: &maxLength}},
			}},
		}},
	}
	dag, err := template.BuildDAG(patchTemplateID, fields, engine.NewFormulaEngine())
	require.NoError(t, err)
	return dag
}

func notesPatchSheet() *sheet.Sheet {
	return &sheet.Sheet{
		ID:         patchSheetID,
		TemplateID: patchTemplateID,
		OwnerID:    ownerUserID,
		Data: map[string]any{
			"attacks": map[string]any{"attack1": map[string]any{"name": "", "notes": ""}},
		},
	}
}

func notesPatch(notes string) sheet.PartialUpdateSheetCommand {
	return sheet.PartialUpdateSheetCommand{
		SheetID:   patchSheetID,
		OwnerID:   ownerUserID,
		RequestID: patchRequestID,
		Data:      map[string]any{"attacks": map[string]any{"attack1": map[string]any{"notes": notes}}},
	}
}

func TestService_PartialUpdate_CompareAndSwap(t *testing.T) {
	ctx := context.Background()
	dag := patchDAG(t)

	t.Run("Happy path: the first attempt wins, bumps the version and logs the write at Info", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		log, lines := newPatchLogger(t)
		repo.EXPECT().FetchByID(ctx, patchSheetID).Return(patchSheet(3, "Aria", 14), nil).Once()
		repo.EXPECT().PartialUpdate(ctx, patchSheetID, ownerUserID, int64(3), mock.Anything).Return(int64(4), nil).Once()

		cascade, err := newPatchService(t, repo, log, dag).PartialUpdate(ctx, dexterityPatch(18))
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"modifiers": map[string]any{"dexterityMod": 4.0}}, cascade)

		require.Len(t, *lines, 1)
		assert.Equal(t, "Info", (*lines)[0].level)
		assert.Equal(t, "sheet patched", (*lines)[0].msg)
		assert.Equal(t, map[string]string{
			"sheet_id":       patchSheetID,
			"template_id":    patchTemplateID,
			"request_id":     patchRequestID,
			"version_before": "3",
			"version_after":  "4",
			"dice_replaced":  "false",
			"delta_paths":    "stats.dexterity",
			"delta_values":   "stats.dexterity=18",
			"cascade_paths":  "modifiers.dexterityMod",
			"cascade_values": "modifiers.dexterityMod=4",
		}, (*lines)[0].attrs)
	})

	t.Run("Edge: a sheet without a version field is written with expected version 0 and logs 0 to 1", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		log, lines := newPatchLogger(t)
		repo.EXPECT().FetchByID(ctx, patchSheetID).Return(patchSheet(0, "Aria", 14), nil).Once()
		repo.EXPECT().PartialUpdate(ctx, patchSheetID, ownerUserID, int64(0), mock.Anything).Return(int64(1), nil).Once()

		_, err := newPatchService(t, repo, log, dag).PartialUpdate(ctx, dexterityPatch(18))
		require.NoError(t, err)
		require.Len(t, *lines, 1)
		assert.Equal(t, "0", (*lines)[0].attrs["version_before"])
		assert.Equal(t, "1", (*lines)[0].attrs["version_after"])
	})

	t.Run("Edge: a text leaf in the delta is logged by path only, never by value", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		log, lines := newPatchLogger(t)
		repo.EXPECT().FetchByID(ctx, patchSheetID).Return(patchSheet(0, "Aria", 14), nil).Once()
		repo.EXPECT().PartialUpdate(ctx, patchSheetID, ownerUserID, int64(0), mock.Anything).Return(int64(1), nil).Once()

		_, err := newPatchService(t, repo, log, dag).PartialUpdate(ctx, sheet.PartialUpdateSheetCommand{
			SheetID:   patchSheetID,
			OwnerID:   ownerUserID,
			RequestID: patchRequestID,
			Data:      map[string]any{"identity": map[string]any{"characterName": "Bryn the Secret"}},
		})
		require.NoError(t, err)
		require.Len(t, *lines, 1)
		assert.Equal(t, "identity.characterName", (*lines)[0].attrs["delta_paths"])
		assert.Empty(t, (*lines)[0].attrs["delta_values"])
		for key, value := range (*lines)[0].attrs {
			assert.NotContains(t, value, "Bryn", "attribute %s leaked a string value", key)
		}
	})

	t.Run("Error: a lost race returns 409 CONFLICT with Retry-After, without re-reading or rewriting", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		log, lines := newPatchLogger(t)
		repo.EXPECT().FetchByID(ctx, patchSheetID).Return(patchSheet(3, "Aria", 14), nil).Once()
		repo.EXPECT().PartialUpdate(ctx, patchSheetID, ownerUserID, int64(3), mock.Anything).Return(0, sheeterr.ErrVersionConflict).Once()

		cascade, err := newPatchService(t, repo, log, dag).PartialUpdate(ctx, dexterityPatch(18))
		require.Error(t, err)
		assert.Nil(t, cascade)
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeConflict, appErr.Code)
		assert.Equal(t, 409, appErr.HttpStatus())
		assert.Equal(t, time.Second, appErr.RetryAfter)
		require.ErrorIs(t, err, sheeterr.ErrVersionConflict)

		require.Len(t, *lines, 1)
		assert.Equal(t, "Warn", (*lines)[0].level)
		assert.Equal(t, "3", (*lines)[0].attrs["version_before"])
	})

	t.Run("Error: a storage failure is not retried and stays an internal error", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		log, lines := newPatchLogger(t)
		repo.EXPECT().FetchByID(ctx, patchSheetID).Return(patchSheet(3, "Aria", 14), nil).Once()
		repo.EXPECT().PartialUpdate(ctx, patchSheetID, ownerUserID, int64(3), mock.Anything).Return(0, errors.New("connection reset")).Once()

		_, err := newPatchService(t, repo, log, dag).PartialUpdate(ctx, dexterityPatch(18))
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeInternal, appErr.Code)
		assert.Empty(t, *lines)
	})
}

func TestService_PartialUpdate_TextMaxLength(t *testing.T) {
	ctx := context.Background()
	dag := notesPatchDAG(t)

	t.Run("Happy path: a note on an otherwise empty attack slot saves", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		log, lines := newPatchLogger(t)
		repo.EXPECT().FetchByID(ctx, patchSheetID).Return(notesPatchSheet(), nil).Once()
		repo.EXPECT().
			PartialUpdate(ctx, patchSheetID, mock.Anything, int64(0), mock.MatchedBy(func(updates map[string]any) bool {
				data, ok := updates["data"].(map[string]any)
				if !ok {
					return false
				}
				attacks, ok := data["attacks"].(map[string]any)
				if !ok {
					return false
				}
				slot, ok := attacks["attack1"].(map[string]any)
				return ok && slot["notes"] == "ranged · 150/600"
			})).
			Return(int64(1), nil).
			Once()

		cascade, err := newPatchService(t, repo, log, dag).PartialUpdate(ctx, notesPatch("ranged · 150/600"))
		require.NoError(t, err)
		assert.Equal(t, map[string]any{}, cascade)
		require.Len(t, *lines, 1)
		assert.Equal(t, "attacks.attack1.notes", (*lines)[0].attrs["delta_paths"])
		assert.Empty(t, (*lines)[0].attrs["delta_values"])
	})

	t.Run("Error: an over-length note is 400 INVALID_REQUEST and writes nothing", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		log, lines := newPatchLogger(t)
		repo.EXPECT().FetchByID(ctx, patchSheetID).Return(notesPatchSheet(), nil).Once()

		_, err := newPatchService(t, repo, log, dag).PartialUpdate(ctx, notesPatch(strings.Repeat("a", 61)))
		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, apperr.CodeInvalidRequest, appErr.Code)
		assert.Equal(t, 400, appErr.HttpStatus())
		assert.Contains(t, appErr.Message, "attacks.attack1.notes")
		assert.Contains(t, appErr.Message, "limit 60")
		assert.Empty(t, *lines)

		repo.AssertNotCalled(t, "PartialUpdate", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})
}

func TestService_Preview_NeverWritesOrRetries(t *testing.T) {
	ctx := context.Background()
	dag := patchDAG(t)

	t.Run("Happy path: a preview reads once, returns the cascade and writes nothing", func(t *testing.T) {
		repo := mocks.NewMockRepository(t)
		log, lines := newPatchLogger(t)
		repo.EXPECT().FetchByID(ctx, patchSheetID).Return(patchSheet(3, "Aria", 14), nil).Once()

		cascade, err := newPatchService(t, repo, log, dag).Preview(ctx, dexterityPatch(18))
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"modifiers": map[string]any{"dexterityMod": 4.0}}, cascade)
		assert.Empty(t, *lines)
		repo.AssertNotCalled(t, "PartialUpdate", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})
}
