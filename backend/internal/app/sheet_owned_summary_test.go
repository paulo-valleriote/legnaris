package app_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/template"
)

func TestListOwnedSummary_HTTP(t *testing.T) {
	classTemplate := &template.Template{
		Fields: template.FieldGroup{
			"identity": {Children: template.FieldGroup{
				"class": {Schema: &template.FieldSchema{Type: "text"}},
				"level": {Schema: &template.FieldSchema{Type: "number"}},
			}},
		},
		ClassSubclass: &template.ClassSubclassRule{
			Class: []string{"identity", "class"},
			Level: []string{"identity", "level"},
		},
	}

	tests := []struct {
		name        string
		sheets      []sheet.Sheet
		templateErr error
		wantStatus  int
		wantSummary []string
	}{
		{
			name: "Happy path: each owned sheet carries its server-computed summary",
			sheets: []sheet.Sheet{
				{ID: "0190c5a0-0000-7000-8000-000000000001", TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Name: "Mira",
					Data: map[string]any{"identity": map[string]any{"class": "Wizard", "level": int64(3)}}},
				{ID: "0190c5a0-0000-7000-8000-000000000002", TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Name: "Tomas",
					Data: map[string]any{"identity": map[string]any{"class": "Wizard", "level": int64(0)}}},
			},
			wantStatus:  http.StatusOK,
			wantSummary: []string{"Wizard 3", ""},
		},
		{
			name: "Edge: a sheet whose template is unknown is listed with an empty summary",
			sheets: []sheet.Sheet{
				{ID: "0190c5a0-0000-7000-8000-000000000003", TemplateID: "retired_gone", Kind: plan.KindCharacter, Name: "Old"},
			},
			templateErr: template.ErrTemplateNotFound,
			wantStatus:  http.StatusOK,
			wantSummary: []string{""},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewMockRepository(t)
			repo.EXPECT().ListByOwnerKind(mock.Anything, errorTestOwnerID, plan.KindCharacter).Return(tc.sheets, nil).Once()
			router, templates := newSheetErrorRouter(t, repo, newErrorTestDAG(t))
			if tc.templateErr != nil {
				templates.EXPECT().FetchTemplate(mock.Anything, mock.Anything).Return(nil, tc.templateErr).Times(len(tc.sheets))
			} else {
				templates.EXPECT().FetchTemplate(mock.Anything, mock.Anything).Return(classTemplate, nil).Times(len(tc.sheets))
			}

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/sheets/owned?kind=character", nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code)
			var payload struct {
				Data []map[string]any `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
			require.Len(t, payload.Data, len(tc.wantSummary))
			for i, item := range payload.Data {
				summary, ok := item["summary"]
				require.True(t, ok, "summary key must always be present")
				assert.Equal(t, tc.wantSummary[i], summary)
			}
		})
	}
}
