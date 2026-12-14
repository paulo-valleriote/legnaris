package sheet_test

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/events"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/sheeterr"
	"legnaris/backend/shared/logger"
)

func TestService_Export(t *testing.T) {
	now := time.Date(2026, 11, 29, 18, 0, 0, 0, time.UTC)
	section := "1d20"
	stored := sheet.Sheet{
		ID:         "01900000-0000-7000-8000-0000000000aa",
		OwnerID:    "01900000-0000-7000-8000-0000000000bb",
		TemplateID: "fifth_stat_block_v1",
		Kind:       plan.KindNPC,
		Name:       "Brom",
		Data:       map[string]any{"attributes": map[string]any{"ac": 15.0}},
		Layout:     &sheet.Layout{SectionOrder: []string{"attributes"}},
		Dice:       &sheet.Dice{Section: map[string]*string{"attributes": &section}},
		CreatedAt:  now.Add(-time.Hour),
		UpdatedAt:  now,
	}
	repo := mocks.NewMockRepository(t)
	repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(&stored, nil).Once()
	service := sheet.NewService(repo, nil, nil, logger.NewLogger(slog.LevelError), events.NoOp{})

	doc, err := service.Export(context.Background(), stored.OwnerID, stored.ID)
	require.NoError(t, err)
	assert.Equal(t, sheet.ExportSchemaVersion, doc.SchemaVersion)
	assert.False(t, doc.ExportedAt.IsZero())
	assert.Equal(t, stored.TemplateID, doc.Sheet.TemplateID)
	assert.Equal(t, string(stored.Kind), doc.Sheet.Kind)
	assert.Equal(t, stored.Name, doc.Sheet.Name)
	assert.Equal(t, stored.Layout, doc.Sheet.Layout)
	assert.Equal(t, stored.Dice.Section, doc.Sheet.Dice.Section)
	assert.Empty(t, doc.Sheet.Dice.Row)

	doc.Sheet.Data["attributes"] = map[string]any{"ac": 1.0}
	assert.InDelta(t, 15.0, stored.Data["attributes"].(map[string]any)["ac"], 1e-9)
}

func TestService_Export_RejectsForeignSheet(t *testing.T) {
	repo := mocks.NewMockRepository(t)
	repo.EXPECT().FetchByID(mock.Anything, mock.Anything).Return(nil, sheeterr.ErrSheetNotFound).Once()
	service := sheet.NewService(repo, nil, nil, logger.NewLogger(slog.LevelError), events.NoOp{})

	_, err := service.Export(context.Background(), "01900000-0000-7000-8000-0000000000bb", "01900000-0000-7000-8000-0000000000aa")
	require.Error(t, err)
}

func TestExportFilename(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		encoded string
	}{
		{name: "Happy path: spaces and case become a lowercase slug", input: "Aria de Lys", want: "aria-de-lys", encoded: "Aria%20de%20Lys"},
		{name: "Edge: accents and symbols are dropped", input: "Jo\u00e3o \u2014 Aventureiro!", want: "joo-aventureiro", encoded: "Jo%C3%A3o%20%E2%80%94%20Aventureiro!"},
		{name: "Edge: an empty name falls back to sheet", input: "   ", want: "sheet", encoded: "sheet"},
		{name: "Edge: the slug is capped at 60 characters", input: strings.Repeat("a", 72), want: strings.Repeat("a", 60), encoded: strings.Repeat("a", 72)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			slug, encoded := sheet.ExportFilename(tc.input)
			assert.Equal(t, tc.want, slug)
			assert.Equal(t, tc.encoded, encoded)
		})
	}
}

func TestService_Export_KeepsConceptNotes(t *testing.T) {
	stored := sheet.Sheet{
		ID: "01900000-0000-7000-8000-0000000000aa", OwnerID: "01900000-0000-7000-8000-0000000000bb",
		TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Name: "Bran",
		Data: map[string]any{"identity": map[string]any{"conceptNotes": "Longsword and shield; served in the city guard."}},
	}
	repo := mocks.NewMockRepository(t)
	repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(&stored, nil).Once()
	service := sheet.NewService(repo, nil, nil, logger.NewLogger(slog.LevelError), events.NoOp{})

	doc, err := service.Export(context.Background(), stored.OwnerID, stored.ID)
	require.NoError(t, err)
	identity := doc.Sheet.Data["identity"].(map[string]any)
	assert.Equal(t, "Longsword and shield; served in the city guard.", identity["conceptNotes"])
	identity["conceptNotes"] = "changed"
	assert.Equal(t, "Longsword and shield; served in the city guard.", stored.Data["identity"].(map[string]any)["conceptNotes"])
}
